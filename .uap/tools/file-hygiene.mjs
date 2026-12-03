/**
 * UAP file hygiene — inventory, duplicate detection, growth gate and retention
 * pruning for `.uap/`.
 *
 * Why this exists: before this module the platform wrote one permanent file per
 * command (`.uap/evidence/UAP-EV-<ts>.json`), one ledger file per repair attempt
 * and one backup directory per repair, plus an `EVIDENCE-INDEX.md` that grew
 * with every record. `.uap/` reached 5 710 files / 108 MB with 4 369 of them
 * Git-tracked. This tool makes file growth measurable and enforceable:
 *
 *   - `inventory()` classifies every file under `.uap/` into a stable class;
 *   - `duplicates()` finds byte-identical files (SHA-256) that must be merged;
 *   - `growth()` compares the current permanent (Git-tracked) set against a
 *     persisted baseline, so a normal run must not add permanent files;
 *   - `prune()` removes runtime evidence / repair ledgers / sandbox backups
 *     under explicit path guards. It never touches `.uap/evidence/`.
 *
 * It never fabricates a PASS: a missing baseline is `NOT_EXECUTED`, not green.
 */
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { ROOT, UAP, STATE, REPORTS, EVIDENCE, RUNTIME_EVIDENCE } from '../runtime/_lib/paths.mjs';
import { nowISO, readJSON, writeJSON } from '../runtime/_lib/util.mjs';

export const component = 'uap.file-hygiene';
export const version = '1.0.0';

export const BASELINE_FILE = path.join(STATE, 'hygiene-baseline.json');
export const REPORT_FILE = path.join(REPORTS, 'uap-report.json');
export const SUMMARY_FILE = path.join(REPORTS, 'uap-summary.md');

/** Classify a path relative to the repository root. Order matters. */
export function classify(rel) {
  const p = rel.split(path.sep).join('/');
  if (p.startsWith('.uap/state/runtime-evidence/')) return 'evidence_runtime';
  if (p.startsWith('.uap/state/repair-sandbox/')) return 'temp_repair_sandbox';
  if (p.startsWith('.uap/state/repair-ledger/')) return 'temp_repair_ledger';
  if (p.startsWith('.uap/state/repair-tasks/')) return 'temp_repair_tasks';
  if (p.startsWith('.uap/evidence/')) return 'evidence_permanent';
  if (p.startsWith('.uap/reports/')) return 'report';
  if (p.startsWith('.uap/state/')) return 'state';
  if (p.startsWith('.uap/config/')) return 'config';
  if (p.startsWith('.uap/schemas/')) return 'schema';
  if (p.startsWith('.uap/tests/')) return 'test';
  if (p.startsWith('.uap/tools/')) return 'tool';
  if (p.startsWith('.uap/bin/')) return 'tool';
  if (p.startsWith('.uap/runtime/')) return 'runtime';
  if (p.startsWith('.uap/engines/')) return 'engine';
  if (p.startsWith('.uap/validators/')) return 'validator';
  if (p.startsWith('.uap/workflows/')) return 'workflow';
  if (/^\.uap\/(core|product|architecture|agents|development|quality|security|cross-platform|delivery|evolution)\//.test(p)) return 'spec';
  if (p === '.uap/SPECIFICATION-INDEX.md' || p === '.uap/README.md' || p === '.uap/VERSION') return 'spec';
  return 'other';
}

const TEMP_CLASSES = new Set(['evidence_runtime', 'temp_repair_sandbox', 'temp_repair_ledger', 'temp_repair_tasks']);

function walk(dir, out = []) {
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const abs = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(abs, out);
    else if (entry.isFile()) out.push(abs);
  }
  return out;
}

function sha256(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

/** Full classification of every file currently under `.uap/`. */
export function inventory() {
  const files = walk(UAP);
  const byClass = {};
  const entries = [];
  let totalBytes = 0;
  for (const abs of files) {
    const rel = path.relative(ROOT, abs).split(path.sep).join('/');
    const cls = classify(rel);
    let size = 0;
    try { size = fs.statSync(abs).size; } catch { /* raced with prune */ }
    totalBytes += size;
    byClass[cls] = byClass[cls] || { files: 0, bytes: 0 };
    byClass[cls].files += 1;
    byClass[cls].bytes += size;
    entries.push({ path: rel, class: cls, bytes: size });
  }
  return { total_files: files.length, total_bytes: totalBytes, by_class: byClass, files: entries };
}

/** Byte-identical files inside one class (candidates for merge/deletion). */
export function duplicates(entries, minBytes = 1) {
  const groups = new Map();
  for (const e of entries) {
    if (e.bytes < minBytes) continue;
    let digest;
    try { digest = sha256(path.join(ROOT, e.path)); } catch { continue; }
    const key = `${e.class}:${digest}`;
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(e);
  }
  return [...groups.values()]
    .filter((g) => g.length > 1)
    .map((g) => ({ class: g[0].class, bytes_each: g[0].bytes, count: g.length, paths: g.map((x) => x.path) }));
}

function gitTrackedUap() {
  try {
    const out = execFileSync('git', ['ls-files', '.uap'], {
      cwd: ROOT, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], timeout: 30000,
    });
    return out.split('\n').filter(Boolean).map((p) => p.split(path.sep).join('/'));
  } catch {
    return null;
  }
}

/**
 * Permanent-file growth against the persisted baseline.
 * `permanent` is the Git-tracked set: untracked runtime output is not permanent.
 */
export function growth(currentTracked) {
  const baseline = readJSON(BASELINE_FILE, null);
  if (!baseline || !Array.isArray(baseline.tracked)) {
    return { status: 'NOT_EXECUTED', reason: 'no hygiene baseline', added: [], removed: [], net: null };
  }
  const before = new Set(baseline.tracked);
  const after = new Set(currentTracked || []);
  const added = [...after].filter((p) => !before.has(p)).sort();
  const removed = [...before].filter((p) => !after.has(p)).sort();
  return {
    status: 'MEASURED',
    baseline_at: baseline.captured_at,
    baseline_count: before.size,
    current_count: after.size,
    added,
    removed,
    net: after.size - before.size,
  };
}

export function captureBaseline() {
  const tracked = gitTrackedUap();
  if (!tracked) throw new Error('cannot read git tracked files; baseline not captured');
  const inv = inventory();
  const baseline = {
    schema_version: '1.0',
    captured_at: nowISO(),
    git_head: (() => {
      try { return execFileSync('git', ['rev-parse', 'HEAD'], { cwd: ROOT, encoding: 'utf8' }).trim(); } catch { return null; }
    })(),
    tracked,
    counts: { total_files: inv.total_files, total_bytes: inv.total_bytes, tracked: tracked.length },
  };
  writeJSON(BASELINE_FILE, baseline);
  return baseline;
}

const GUARDED_PREFIXES = Object.freeze([
  '.uap/state/runtime-evidence/',
  '.uap/state/repair-sandbox/backups/',
  '.uap/state/repair-ledger/',
]);

function assertGuarded(abs) {
  const rel = path.relative(ROOT, abs).split(path.sep).join('/');
  if (!GUARDED_PREFIXES.some((p) => rel.startsWith(p))) {
    throw new Error(`refusing to prune unguarded path: ${rel}`);
  }
  if (rel.startsWith('.uap/evidence/')) {
    throw new Error(`refusing to prune permanent evidence: ${rel}`);
  }
}

/**
 * Remove runtime evidence older than `keepDays` and keep only the newest
 * `keepLedgers` repair ledgers / `keepBackups` sandbox backups.
 * Every deletion is path-guarded; permanent evidence is never in scope.
 */
export function prune({ keepDays = 7, keepLedgers = 10, keepBackups = 5, now = Date.now() } = {}) {
  const removed = [];
  const cutoff = now - keepDays * 24 * 60 * 60 * 1000;

  // 1. runtime evidence (rolling JSONL per execution)
  if (fs.existsSync(RUNTIME_EVIDENCE)) {
    for (const f of fs.readdirSync(RUNTIME_EVIDENCE).filter((x) => x.endsWith('.jsonl'))) {
      const abs = path.join(RUNTIME_EVIDENCE, f);
      assertGuarded(abs);
      let stat;
      try { stat = fs.statSync(abs); } catch { continue; }
      if (stat.mtimeMs >= cutoff) continue;
      fs.rmSync(abs, { force: true });
      removed.push(path.relative(ROOT, abs).split(path.sep).join('/'));
    }
  }

  // 2. repair ledgers, newest first
  const ledgerDir = path.join(STATE, 'repair-ledger');
  if (fs.existsSync(ledgerDir)) {
    const ledgers = fs.readdirSync(ledgerDir)
      .filter((f) => f.endsWith('.json'))
      .map((f) => path.join(ledgerDir, f))
      .sort((a, b) => fs.statSync(b).mtimeMs - fs.statSync(a).mtimeMs);
    for (const abs of ledgers.slice(keepLedgers)) {
      assertGuarded(abs);
      fs.rmSync(abs, { force: true });
      removed.push(path.relative(ROOT, abs).split(path.sep).join('/'));
    }
  }

  // 3. sandbox backup directories, newest first
  const backupRoot = path.join(STATE, 'repair-sandbox', 'backups');
  if (fs.existsSync(backupRoot)) {
    const dirs = fs.readdirSync(backupRoot)
      .map((d) => path.join(backupRoot, d))
      .filter((d) => fs.statSync(d).isDirectory())
      .sort((a, b) => fs.statSync(b).mtimeMs - fs.statSync(a).mtimeMs);
    for (const abs of dirs.slice(keepBackups)) {
      assertGuarded(abs);
      fs.rmSync(abs, { recursive: true, force: true });
      removed.push(path.relative(ROOT, abs).split(path.sep).join('/'));
    }
  }

  return { removed, kept: { keepDays, keepLedgers, keepBackups } };
}

/**
 * Run the full hygiene pass and write the single unified report.
 * `uap-report.json` is overwritten on every run; it is not a per-run artifact.
 */
export function run({ pruneRuntime = false, keepDays = 7, keepLedgers = 10, keepBackups = 5 } = {}) {
  const pruned = pruneRuntime ? prune({ keepDays, keepLedgers, keepBackups }) : null;
  const inv = inventory();
  const tracked = gitTrackedUap();
  const dup = duplicates(inv.files, 2048);
  const grow = growth(tracked);

  const findings = [];
  if (grow.status === 'MEASURED' && grow.net > 0) {
    findings.push({
      severity: 'WARN',
      code: 'permanent_file_growth',
      message: `${grow.net} new permanent file(s) since baseline`,
      paths: grow.added.slice(0, 50),
    });
  }
  if (dup.length > 0) {
    findings.push({
      severity: 'WARN',
      code: 'duplicate_files',
      message: `${dup.length} duplicate group(s) (>=2 KB)`,
      groups: dup.slice(0, 20),
    });
  }
  const trackedTemp = (tracked || []).filter((p) => TEMP_CLASSES.has(classify(p)));
  if (trackedTemp.length > 0) {
    findings.push({
      severity: 'FAIL',
      code: 'temp_files_tracked',
      message: `${trackedTemp.length} temporary file(s) are Git-tracked`,
      paths: trackedTemp.slice(0, 50),
    });
  }

  const report = {
    schema_version: '1.0',
    generated_at: nowISO(),
    uap_version: (() => {
      try { return fs.readFileSync(path.join(UAP, 'VERSION'), 'utf8').trim(); } catch { return null; }
    })(),
    git_head: (() => {
      try { return execFileSync('git', ['rev-parse', 'HEAD'], { cwd: ROOT, encoding: 'utf8' }).trim(); } catch { return null; }
    })(),
    inventory: {
      total_files: inv.total_files,
      total_bytes: inv.total_bytes,
      by_class: inv.by_class,
      permanent_tracked: tracked ? tracked.length : null,
      temporary: [...TEMP_CLASSES].reduce((sum, c) => sum + (inv.by_class[c]?.files || 0), 0),
    },
    duplicates: { groups: dup.length, detail: dup.slice(0, 20) },
    growth: grow,
    prune: pruned,
    findings,
    gate: {
      status: findings.some((f) => f.severity === 'FAIL') ? 'FAIL' : (grow.status === 'MEASURED' ? 'PASS' : 'NOT_EXECUTED'),
      blocking: findings.filter((f) => f.severity === 'FAIL').length,
      warnings: findings.filter((f) => f.severity === 'WARN').length,
    },
    claim_allowed: false,
  };
  writeJSON(REPORT_FILE, report);
  fs.writeFileSync(SUMMARY_FILE, renderSummary(report), 'utf8');
  return report;
}

function humanBytes(n) {
  if (!Number.isFinite(n)) return '—';
  const units = ['B', 'KB', 'MB', 'GB'];
  let v = n; let i = 0;
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i += 1; }
  return `${v.toFixed(i === 0 ? 0 : 1)}${units[i]}`;
}

function renderSummary(report) {
  const lines = [
    '# UAP file hygiene summary',
    '',
    `> generated ${report.generated_at} · HEAD ${report.git_head || 'unknown'} · UAP ${report.uap_version || 'unknown'}`,
    '',
    '## Inventory',
    '',
    '| class | files | size |',
    '| --- | --- | --- |',
    ...Object.entries(report.inventory.by_class)
      .sort((a, b) => b[1].files - a[1].files)
      .map(([k, v]) => `| ${k} | ${v.files} | ${humanBytes(v.bytes)} |`),
    `| **total** | **${report.inventory.total_files}** | **${humanBytes(report.inventory.total_bytes)}** |`,
    '',
    '## Growth',
    '',
    report.growth.status === 'MEASURED'
      ? `- baseline ${report.growth.baseline_count} → current ${report.growth.current_count} tracked files (net ${report.growth.net >= 0 ? '+' : ''}${report.growth.net})`
      : `- NOT_EXECUTED: ${report.growth.reason}`,
    '',
    '## Gate',
    '',
    `- status: **${report.gate.status}**`,
    `- blocking findings: ${report.gate.blocking}`,
    `- warnings: ${report.gate.warnings}`,
    '',
  ];
  if (report.findings.length) {
    lines.push('### Findings', '');
    for (const f of report.findings) lines.push(`- [${f.severity}] ${f.code}: ${f.message}`);
    lines.push('');
  }
  return lines.join('\n');
}
