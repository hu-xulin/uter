#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { scanText } from './rules.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(HERE, '../..');
const SCANNER = path.join(HERE, 'scan.mjs');
const BASELINE = path.join(ROOT, '.uap/reports/git-compliance/scan-baseline.json');
const HOOK_REPORT_DIR = path.join(ROOT, '.uap/reports/git-compliance/hooks');

function fail(message, code = 2) {
  process.stderr.write(`GIT-SECURITY-BLOCKED: ${message}\n`);
  process.exit(code);
}

function runScanner(mode, extraArgs = []) {
  const output = path.join(HOOK_REPORT_DIR, mode);
  fs.mkdirSync(output, { recursive: true });
  // scan.mjs implements reviewed-false-positive suppression, but it only takes
  // effect when the baseline path is passed explicitly. Without this flag the
  // pre-commit/pre-push hooks report every already-reviewed HEAD finding again.
  // 钩子报告是受版本控制文件：必须使用确定性输出，避免时间戳/HEAD/临时路径
  // 在每次提交或推送后把报告重新标记为未提交。人工独立扫描仍保留完整时间信息。
  const result = spawnSync(process.execPath, [SCANNER, `--root=${ROOT}`, `--output=${output}`, `--baseline=${BASELINE}`, `--mode=${mode}`, '--quiet', '--deterministic', ...extraArgs], {
    cwd: ROOT,
    encoding: 'utf8',
    timeout: 600000,
  });
  if (result.error) fail(`scanner execution failed: ${result.error.message}`);
  if (result.status === 0) return;
  if (result.status === 1) fail('secrets or forbidden files detected in staged content', 1);
  fail(`scanner blocked with exit ${result.status}: ${String(result.stderr ?? '').trim().slice(0, 400)}`, result.status);
}

function checkCommitMessage(argv) {
  const file = argv[0];
  if (!file || !fs.existsSync(file)) fail('commit message file is missing');
  const message = fs.readFileSync(file, 'utf8');
  if (!message.trim()) fail('commit message is empty');
  if (message.length > 20000) fail('commit message is too large');
  const findings = scanText(message, '.git/COMMIT_EDITMSG');
  if (findings.length > 0) fail(`commit message contains secret-like content (${findings.length} finding(s))`, 1);
}

function readPushInput() {
  try {
    return fs.readFileSync(0, 'utf8');
  } catch {
    return '';
  }
}

function checkPushRange() {
  const input = readPushInput();
  const lines = input.split(/\r?\n/).filter(Boolean);
  if (lines.length === 0) fail('pre-push did not receive ref update data');
  let checked = 0;
  for (const line of lines) {
    const [localSha, , remoteSha] = line.split(/\s+/);
    if (!localSha || /^0+$/.test(localSha)) continue;
    const base = remoteSha && !/^0+$/.test(remoteSha) ? remoteSha : `${localSha}^`;
    const range = `${base}..${localSha}`;
    runScanner('range', [`--range=${range}`]);
    checked += 1;
  }
  if (checked === 0) fail('no push range could be checked');
}

const hook = process.argv[2] ?? '';
const args = process.argv.slice(3);
if (hook === 'pre-commit') runScanner('staged');
else if (hook === 'commit-msg') checkCommitMessage(args);
else if (hook === 'pre-push') checkPushRange();
else fail(`unknown hook: ${hook}`);
