#!/usr/bin/env node
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { classifyFile } from './file-classifier.mjs';
import { getStagedEntries, readStagedFile, stagedDiffCheck } from './staged-diff.mjs';
import { isArchive, scanArchive } from './archive-scan.mjs';
import { MAX_FILE_BYTES, dedupeFindings, redact, scanText, sha256 } from './rules.mjs';
import { buildReport, exitCodeForStatus, writeReports } from './report.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const DEFAULT_ROOT = path.resolve(HERE, '../..');
const DEFAULT_OUTPUT = path.join(DEFAULT_ROOT, '.uap/reports/git-compliance');
const GITLEAKS_CONFIG = path.join(DEFAULT_ROOT, '.quality/gitleaks.toml');
const GITLEAKS_TIMEOUT_MS = 600000;
// 钩子生成的报告是本地运行产物，不入库（.gitignore 已忽略报告目录）。即便
// 如此仍使用固定占位符：时间戳、HEAD 与临时报告路径会让同一份扫描结果每次
// 都不同，本机重复运行难以 diff。真实值只保留在当次进程日志，不写入报告。
const VOLATILE_PLACEHOLDER = '<hook-deterministic>';
// 全历史扫描需要遍历所有 refs 的 patch，10 分钟对大型仓库偏短。
// 单独放宽 history 模式，仍保留硬超时，超时即 BLOCKED（绝不伪造 PASS）。
const GITLEAKS_HISTORY_TIMEOUT_MS = 1800000;

function parseArgs(argv) {
  const args = {
    mode: 'staged',
    root: DEFAULT_ROOT,
    output: DEFAULT_OUTPUT,
    range: null,
    baseline: null,
    quiet: false,
    deterministic: false,
  };
  for (const raw of argv.slice(2)) {
    if (raw === '--quiet') args.quiet = true;
    else if (raw === '--deterministic') args.deterministic = true;
    else if (raw.startsWith('--mode=')) args.mode = raw.slice('--mode='.length);
    else if (raw.startsWith('--root=')) args.root = path.resolve(raw.slice('--root='.length));
    else if (raw.startsWith('--output=')) args.output = path.resolve(raw.slice('--output='.length));
    else if (raw.startsWith('--range=')) args.range = raw.slice('--range='.length);
    else if (raw.startsWith('--baseline=')) args.baseline = path.resolve(raw.slice('--baseline='.length));
  }
  if (!['staged', 'workspace', 'history', 'range', 'all'].includes(args.mode)) {
    throw new Error(`unsupported mode: ${args.mode}`);
  }
  return args;
}

function run(command, commandArgs, cwd, timeout = GITLEAKS_TIMEOUT_MS) {
  return spawnSync(command, commandArgs, {
    cwd,
    encoding: 'utf8',
    maxBuffer: 128 * 1024 * 1024,
    timeout,
  });
}

function commandText(command, args) {
  return [command, ...args].map((part) => (/\s/.test(part) ? JSON.stringify(part) : part)).join(' ');
}

function gitText(root, args) {
  const result = run('git', args, root, 120000);
  if (result.status !== 0 || result.error) {
    throw new Error(`git ${args.join(' ')} failed: ${result.error?.message ?? String(result.stderr ?? '').trim()}`);
  }
  return String(result.stdout ?? '').trim();
}

function listWorkspaceFiles(root) {
  const tracked = run('git', ['ls-files', '-z'], root, 120000);
  const untracked = run('git', ['ls-files', '--others', '--exclude-standard', '-z'], root, 120000);
  if (tracked.error || tracked.status !== 0 || untracked.error || untracked.status !== 0) {
    throw new Error('cannot enumerate workspace files');
  }
  const files = new Set();
  for (const chunk of [tracked.stdout, untracked.stdout]) {
    for (const item of String(chunk ?? '').split('\0')) {
      if (item) files.add(item);
    }
  }
  return [...files].sort();
}

function readFileSafe(root, relativePath) {
  const absolute = path.join(root, relativePath);
  let stat;
  try {
    stat = fs.statSync(absolute);
  } catch (error) {
    return { blocked: { file: relativePath, reason: `stat failed: ${error.message}` } };
  }
  if (!stat.isFile()) {
    if (stat.isSymbolicLink()) return { blocked: { file: relativePath, reason: 'symbolic link requires manual review' } };
    return {};
  }
  if (stat.size > MAX_FILE_BYTES) {
    return { blocked: { file: relativePath, reason: `file size ${stat.size} exceeds ${MAX_FILE_BYTES}` } };
  }
  try {
    return { buffer: fs.readFileSync(absolute) };
  } catch (error) {
    return { blocked: { file: relativePath, reason: `read failed: ${error.message}` } };
  }
}

function gitleaksCommand(root, mode, range, reportPath, maxTargetMb = 64) {
  const common = [
    '--no-banner',
    '--no-color',
    `--config=${GITLEAKS_CONFIG}`,
    '--redact=100',
    '--max-archive-depth=3',
    `--max-target-megabytes=${maxTargetMb}`,
    '--report-format=json',
    `--report-path=${reportPath}`,
  ];
  if (mode === 'staged') return ['git', '--staged', ...common, '.'];
  if (mode === 'pre-commit') return ['git', '--pre-commit', ...common, '.'];
  if (mode === 'history') return ['git', ...common, '.'];
  if (mode === 'range') return ['git', ...common, `--log-opts=${range ?? 'HEAD^..HEAD'}`, '.'];
  return ['dir', ...common, '.'];
}

function runGitleaks(root, mode, range, commands, maxTargetMb = 64, deterministic = false) {
  const reportPath = path.join(root, '.uap/reports/git-compliance', `.gitleaks-${process.pid}-${Date.now()}.json`);
  fs.mkdirSync(path.dirname(reportPath), { recursive: true });
  fs.rmSync(reportPath, { force: true });
  const args = gitleaksCommand(root, mode, range, reportPath, maxTargetMb);
  const timeout = mode === 'history' ? GITLEAKS_HISTORY_TIMEOUT_MS : GITLEAKS_TIMEOUT_MS;
  const result = run('gitleaks', args, root, timeout);
  const findings = [];
  const blocked = [];

  if (result.error) {
    blocked.push({ file: 'gitleaks', reason: `scanner unavailable: ${result.error.message}` });
  } else if (result.status === 0) {
    // no findings
  } else if (result.status === 1) {
    try {
      const raw = JSON.parse(fs.readFileSync(reportPath, 'utf8'));
      for (const item of raw) {
        const value = item.Secret ?? item.Match ?? '';
        findings.push({
          rule_id: `GITLEAKS:${item.RuleID ?? 'unknown'}`,
          severity: 'BLOCKER',
          kind: 'gitleaks',
          file: item.File ?? 'unknown',
          line: item.StartLine ?? null,
          column: item.StartColumn ?? null,
          redacted: redact(value),
          fingerprint: item.Fingerprint ?? sha256(`${item.File}:${item.StartLine}:${value}`).slice(0, 24),
          source: 'gitleaks',
        });
      }
    } catch (error) {
      blocked.push({ file: 'gitleaks-report', reason: `cannot parse report: ${error.message}` });
    }
  } else {
    blocked.push({
      file: 'gitleaks',
      reason: `exit ${result.status}: ${String(result.stderr ?? '').trim().slice(0, 400)}`,
    });
  }

  fs.rmSync(reportPath, { force: true });
  const displayArgs = deterministic
    ? args.map((part) => {
        if (part.startsWith(`--report-path=${reportPath}`)) return `--report-path=${VOLATILE_PLACEHOLDER}`;
        if (part.startsWith('--log-opts=')) return `--log-opts=${VOLATILE_PLACEHOLDER}`;
        return part;
      })
    : args;
  commands.push({
    command: commandText('gitleaks', displayArgs),
    exit_code: result.status ?? -1,
    result: result.status === 0 ? 'no findings' : result.status === 1 ? `${findings.length} findings` : 'blocked',
  });
  return { findings, blocked };
}

function findingForPath(classification, file) {
  return {
    rule_id: classification.rule_id,
    severity: 'BLOCKER',
    kind: 'forbidden_path',
    file,
    line: 1,
    column: 1,
    redacted: classification.reason,
    fingerprint: sha256(`${file}:${classification.rule_id}`).slice(0, 24),
  };
}

/**
 * Load a reviewed-false-positive baseline. Only sha256 fingerprints are stored
 * (never secret text). Each entry must carry reviewer + expiry; expired entries
 * are ignored so suppressions cannot silently live forever.
 */
function loadBaseline(baselinePath) {
  if (!baselinePath) return { fingerprints: new Set(), stats: null };
  const raw = JSON.parse(fs.readFileSync(baselinePath, 'utf8'));
  if (raw.schema_version !== '1.0' || !Array.isArray(raw.entries)) {
    throw new Error('invalid baseline schema');
  }
  const today = new Date().toISOString().slice(0, 10);
  const fingerprints = new Set();
  let expired = 0;
  for (const entry of raw.entries) {
    if (!entry.fingerprint || !entry.reviewer || !entry.expires) {
      throw new Error('baseline entry missing fingerprint/reviewer/expires');
    }
    if (entry.expires < today) { expired += 1; continue; }
    fingerprints.add(entry.fingerprint);
  }
  return { fingerprints, stats: { total: raw.entries.length, active: fingerprints.size, expired } };
}

async function main() {
  const args = parseArgs(process.argv);
  const startedAt = args.deterministic ? VOLATILE_PLACEHOLDER : new Date().toISOString();
  const findings = [];
  const blocked = [];
  const unverified = [];
  const commands = [];
  const stats = { categories: {}, archive_entries: 0, staged_files: 0, workspace_files: 0 };
  let scannedFiles = 0;
  let scannedCommits = null;

  // A repository with no commit yet (first commit, CI shallow checkout of an
  // empty root) has no HEAD. That is a valid state for staged scanning and must
  // not be treated as a blocked scan; only an unexpected git failure is blocked.
  let head = null;
  let branch = null;
  try {
    head = gitText(args.root, ['rev-parse', 'HEAD']) || null;
  } catch (error) {
    const probe = spawnSync('git', ['rev-parse', '--verify', 'HEAD'], { cwd: args.root, encoding: 'utf8' });
    if (probe.status === 0) blocked.push({ file: 'git', reason: error.message });
    else head = null;
  }
  try {
    branch = gitText(args.root, ['branch', '--show-current']) || null;
  } catch (error) {
    blocked.push({ file: 'git', reason: error.message });
  }

  const scanBuffer = (buffer, virtualPath) => {
    if (!Buffer.isBuffer(buffer)) return [];
    if (buffer.length > MAX_FILE_BYTES) {
      blocked.push({ file: virtualPath, reason: 'binary entry exceeds max file size' });
      return [];
    }
    const utf8 = buffer.toString('utf8');
    const found = scanText(utf8, virtualPath);
    if (utf8.includes('\uFFFD')) {
      found.push(...scanText(buffer.toString('latin1'), virtualPath));
    }
    return found;
  };

  const scanOne = (file, loader) => {
    scannedFiles += 1;
    const classification = classifyFile(file);
    stats.categories[classification.category] = (stats.categories[classification.category] ?? 0) + 1;
    if (classification.category === 'B') {
      findings.push(findingForPath(classification, file));
      return;
    }
    if (isArchive(file)) {
      let tempDir = null;
      try {
        let archivePath;
        if (loader) {
          tempDir = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-staged-archive-'));
          archivePath = path.join(tempDir, path.basename(file));
          fs.writeFileSync(archivePath, loader(file));
        } else {
          archivePath = path.join(args.root, file);
        }
        const result = scanArchive(archivePath, file, scanBuffer);
        findings.push(...result.findings);
        blocked.push(...result.blocked);
        stats.archive_entries += result.entries;
      } catch (error) {
        blocked.push({ file, reason: `archive scan failed: ${error.message}` });
      } finally {
        if (tempDir) fs.rmSync(tempDir, { recursive: true, force: true });
      }
      return;
    }
    const loaded = loader ? { buffer: loader(file) } : readFileSafe(args.root, file);
    if (loaded.blocked) blocked.push(loaded.blocked);
    if (loaded.buffer) findings.push(...scanBuffer(loaded.buffer, file));
  };

  const needWorkspace = args.mode === 'workspace' || args.mode === 'all';
  const needStaged = args.mode === 'staged' || args.mode === 'all';
  const needHistory = args.mode === 'history' || args.mode === 'all' || args.mode === 'range';

  if (needWorkspace) {
    try {
      const files = listWorkspaceFiles(args.root);
      stats.workspace_files = files.length;
      for (const file of files) scanOne(file);
    } catch (error) {
      blocked.push({ file: 'workspace', reason: error.message });
    }
  }

  if (needStaged) {
    try {
      const entries = getStagedEntries(args.root);
      stats.staged_files = entries.length;
      for (const entry of entries) {
        if (entry.status.startsWith('D')) continue;
        const buffer = readStagedFile(args.root, entry.path);
        scanOne(entry.path, () => buffer);
      }
      const check = stagedDiffCheck(args.root);
      commands.push(check);
      if (!check.passed) blocked.push({ file: 'staged-diff', reason: 'git diff --cached --check failed' });
    } catch (error) {
      blocked.push({ file: 'staged', reason: error.message });
    }
  }

  if (needHistory) {
    if (args.mode === 'history') {
      try {
        scannedCommits = Number(gitText(args.root, ['rev-list', '--all', '--count']));
      } catch (error) {
        blocked.push({ file: 'history', reason: error.message });
      }
    }
    // 全历史用有界 blob 上限：超大 blob（数据库快照/巨型报告）由单独的文件类型审计
    // 覆盖，这里跳过并显式登记为 unverified，绝不在超时后伪造 PASS。
    const isHistory = args.mode === 'history';
    const gl = runGitleaks(args.root, args.mode, args.range, commands, isHistory ? 2 : 64, args.deterministic);
    findings.push(...gl.findings);
    blocked.push(...gl.blocked);
    if (isHistory && gl.findings.length === 0 && gl.blocked.length === 0) {
      unverified.push({
        file: 'history-large-blobs',
        reason: 'gitleaks --max-target-megabytes=2 skipped blobs larger than 2MB; see git-history-audit.md for the file-type audit of those blobs',
        blocking: false, // 已知覆盖限制，由独立文件类型审计覆盖；不冒充完整历史扫描
      });
    }
  }

  if (args.mode === 'staged') {
    const gl = runGitleaks(args.root, 'staged', null, commands, 64, args.deterministic);
    findings.push(...gl.findings);
    blocked.push(...gl.blocked);
  }

  const baseline = loadBaseline(args.baseline);
  const allFindings = dedupeFindings(findings);
  const suppressed = allFindings.filter((item) => baseline.fingerprints.has(item.fingerprint));
  const activeFindings = allFindings.filter((item) => !baseline.fingerprints.has(item.fingerprint));
  if (baseline.stats) {
    stats.baseline_entries = baseline.stats.total;
    stats.baseline_active = baseline.stats.active;
    stats.baseline_expired = baseline.stats.expired;
    stats.suppressed_findings = suppressed.length;
  }

  const report = buildReport({
    mode: args.mode,
    started_at: startedAt,
    ended_at: args.deterministic ? VOLATILE_PLACEHOLDER : undefined,
    git_head: args.deterministic ? VOLATILE_PLACEHOLDER : head,
    deterministic: args.deterministic,
    branch,
    scanned_files: scannedFiles,
    scanned_commits: scannedCommits,
    commands,
    findings: activeFindings,
    blocked,
    unverified,
    stats,
  });

  const { mdPath } = writeReports(report, args.output);
  if (!args.quiet) {
    process.stdout.write(`${report.status} mode=${report.mode} files=${scannedFiles} findings=${report.findings.length} blocked=${blocked.length} report=${mdPath}\n`);
  }
  process.exit(exitCodeForStatus(report.status));
}

main().catch((error) => {
  process.stderr.write(`BLOCKED scanner failed: ${error.message}\n`);
  process.exit(2);
});
