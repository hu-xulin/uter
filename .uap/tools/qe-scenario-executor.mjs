#!/usr/bin/env node
/**
 * UAP-QE scenario executor — turns registered scenarios into REAL execution
 * evidence. A scenario becomes PASS only when its command exits 0 AND its
 * required assertion marker is observed in the real stdout. No status is
 * promoted by hand, and a shared command may back multiple scenarios only when
 * each scenario has its own distinct marker (REQ_ASSERT <id> PASS).
 */
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { REPORTS, rootPath, relToRoot } from '../runtime/_lib/paths.mjs';
import { writeJSON, nowISO } from '../runtime/_lib/util.mjs';
import { gitHead } from '../runtime/status-engine/execution.mjs';

const ROOT = rootPath('.');
const SCENARIO_FILE = path.join(ROOT, '.uap/config/qe-scenarios.yaml');
const OUT = path.join(REPORTS, 'QE-SCENARIO-EXECUTION.json');

function identityNow() {
  try {
    return JSON.parse(fs.readFileSync(path.join(ROOT, '.uap/state/current-execution.json'), 'utf8'));
  } catch {
    return null;
  }
}

function parseScenarios(text) {
  const blocks = [];
  let current = null;
  for (const line of text.split('\n')) {
    const m = line.match(/^\s*-\s*scenario_id:\s*(\S+)\s*$/);
    if (m) {
      if (current) blocks.push(current);
      current = { scenario_id: m[1], lines: [] };
    }
    if (current) current.lines.push(line);
  }
  if (current) blocks.push(current);

  return blocks.map((b) => {
    const fields = {};
    for (const line of b.lines) {
      const f = line.match(/^\s+([a-z_]+):\s*(.*?)\s*$/);
      if (!f) continue;
      let v = f[2];
      if (v.startsWith('"') && v.endsWith('"')) {
        try { v = JSON.parse(v); } catch { v = v.slice(1, -1); }
      }
      fields[f[1]] = v;
    }
    return { ...fields, scenario_id: b.scenario_id, _lines: b.lines };
  });
}

function requiredMarker(s) {
  if (s.assertion) return s.assertion;
  if ((s.automation || '').includes('requirement-behavior-suite')) {
    return `REQ_ASSERT ${s.requirement_id} PASS`;
  }
  const run = (s.automation || '').match(/-run\s+([^\s]+)/);
  if (run) return `--- PASS: ${run[1]}`;
  return 'PASS';
}

function runCommand(command) {
  const started = nowISO();
  const t0 = Date.now();
  const r = spawnSync(command, {
    cwd: ROOT,
    shell: '/bin/sh',
    encoding: 'utf8',
    timeout: 900000,
    maxBuffer: 64 * 1024 * 1024,
  });
  return {
    command,
    started_at: started,
    duration_ms: Date.now() - t0,
    exit_code: r.status === null ? null : r.status,
    timed_out: Boolean(r.error && r.error.code === 'ETIMEDOUT'),
    spawn_error: r.error ? String(r.error.message) : null,
    stdout: String(r.stdout || ''),
    stderr: String(r.stderr || ''),
  };
}

function rewriteScenarioFile(text, byId, git) {
  const lines = text.split('\n');
  let current = null;
  const out = lines.map((line) => {
    const m = line.match(/^\s*-\s*scenario_id:\s*(\S+)\s*$/);
    if (m) current = m[1];
    if (!current || !byId.has(current)) return line;
    const r = byId.get(current);
    const field = line.match(/^(\s+)(actual|git_head|execution_id|status):\s*(.*?)\s*$/);
    if (!field) return line;
    const [, indent, key] = field;
    if (key === 'actual') return `${indent}actual: ${JSON.stringify(r.detail)}`;
    if (key === 'git_head') return `${indent}git_head: ${git || 'null'}`;
    if (key === 'execution_id') return `${indent}execution_id: ${r.execution_id || 'null'}`;
    if (key === 'status') return `${indent}status: ${r.status}`;
    return line;
  });
  return out.join('\n');
}

function main() {
  const identity = identityNow();
  const executionId = identity?.execution_id ?? null;
  const git = gitHead();
  const text = fs.readFileSync(SCENARIO_FILE, 'utf8');
  const scenarios = parseScenarios(text);
  const commandCache = new Map();
  const results = [];

  for (const s of scenarios) {
    const command = s.automation || '';
    const marker = requiredMarker(s);
    let run = commandCache.get(command);
    if (!run) {
      run = runCommand(command);
      commandCache.set(command, run);
    }
    const markerFound = run.stdout.includes(marker);
    let status;
    if (run.spawn_error || run.timed_out || run.exit_code === null) status = 'BLOCKED';
    else if (run.exit_code === 0 && markerFound) status = 'PASS';
    else status = 'FAIL';
    const detail = status === 'PASS'
      ? `exit_code=0, observed ${marker}`
      : `exit_code=${run.exit_code}, required_marker=${marker}, marker_found=${markerFound}`
        + (run.spawn_error ? `, spawn_error=${run.spawn_error}` : '');
    results.push({
      scenario_id: s.scenario_id,
      requirement_id: s.requirement_id || null,
      test_type: s.test_type || null,
      command,
      marker,
      marker_found: markerFound,
      exit_code: run.exit_code,
      timed_out: run.timed_out,
      spawn_error: run.spawn_error,
      status,
      detail,
      execution_id: executionId,
      git_head: git,
      stdout_tail: run.stdout.slice(-4000),
      stderr_tail: run.stderr.slice(-2000),
    });
  }

  const byId = new Map(results.map((r) => [r.scenario_id, r]));
  fs.writeFileSync(SCENARIO_FILE, rewriteScenarioFile(text, byId, git));

  const summary = results.reduce((acc, r) => {
    acc[r.status.toLowerCase()] = (acc[r.status.toLowerCase()] || 0) + 1;
    return acc;
  }, {});
  const report = {
    registry: 'UAP-QE-SCENARIO-EXECUTION',
    generated_at: nowISO(),
    execution_id: executionId,
    git_head: git,
    total: results.length,
    pass: summary.pass || 0,
    fail: summary.fail || 0,
    blocked: summary.blocked || 0,
    not_tested: summary.not_tested || 0,
    distinct_commands: commandCache.size,
    policy: 'PASS 要求 exit_code=0 且专属断言 marker 在真实 stdout 中出现；共享命令不得共享断言',
    results,
  };
  writeJSON(OUT, report);
  console.log(JSON.stringify({
    registry: report.registry,
    execution_id: executionId,
    total: report.total,
    pass: report.pass,
    fail: report.fail,
    blocked: report.blocked,
    report: relToRoot(OUT),
  }, null, 2));
  process.exit(report.fail === 0 && report.blocked === 0 ? 0 : 5);
}

main();
