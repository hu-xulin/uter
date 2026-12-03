import fs from 'node:fs';
import path from 'node:path';
import { EVIDENCE, RUNTIME_EVIDENCE, ROOT } from '../_lib/paths.mjs';
import { newId, nowISO, hash, writeEvidence, readJSON, readText, redact, appendJSONL } from '../_lib/util.mjs';
import { currentExecution } from '../status-engine/execution.mjs';

export const component = 'evidence-engine';
export const version = '1.0.0';

/**
 * Evidence retention classes.
 *
 * Permanent evidence is Git-tracked, append-only and never pruned: it is the
 * only class allowed to substantiate a formal acceptance, release or security
 * event. Every other record is execution-scoped runtime evidence written to
 * `.uap/state/runtime-evidence/<execution_id>.jsonl` — one rolling file per
 * execution, pruned by retention — so an ordinary command never adds a
 * permanent file to the repository.
 */
export const PERMANENT_EVIDENCE_KINDS = Object.freeze([
  'final_acceptance',
  'acceptance_batch',
  'release_evidence',
  'security_event',
  'defect_repair_attestation',
]);

const PERMANENT_KIND_SET = new Set(PERMANENT_EVIDENCE_KINDS);

function isPermanent(input, kind) {
  return input.retain === true || PERMANENT_KIND_SET.has(kind);
}

function runtimeFile() {
  let executionId = 'unbound';
  try {
    executionId = currentExecution().execution_id || 'unbound';
  } catch { /* unbound execution still gets a rolling file */ }
  return path.join(RUNTIME_EVIDENCE, `${executionId}.jsonl`);
}

function runtimeFiles() {
  if (!fs.existsSync(RUNTIME_EVIDENCE)) return [];
  return fs.readdirSync(RUNTIME_EVIDENCE).filter((f) => f.endsWith('.jsonl')).sort();
}

function readRuntimeFile(file) {
  let text;
  try { text = readText(file); } catch { return []; }
  const out = [];
  for (const line of text.split('\n')) {
    if (!line.trim()) continue;
    try { out.push(JSON.parse(line)); } catch { /* torn final line after a crash */ }
  }
  return out;
}

function findRuntime(evidenceId) {
  for (const f of runtimeFiles()) {
    for (const rec of readRuntimeFile(path.join(RUNTIME_EVIDENCE, f))) {
      if (rec.evidence_id === evidenceId) return rec;
    }
  }
  return null;
}

/**
 * Evidence is immutable and append-only. A second write with the same ID
 * throws rather than silently overwriting history — in either retention class.
 */
export function record(input = {}) {
  const evidence_id = input.evidence_id || newId('UAP-EV');
  const file = path.join(EVIDENCE, `${evidence_id}.json`);
  const finished_at = nowISO();
  const duration = Number(input.duration_ms) || 0;
  const started_at = new Date(new Date(finished_at).getTime() - duration).toISOString();

  // §8: every evidence record is bound to the exact execution, HEAD and
  // business-code fingerprint it was produced against. Fail-closed: if the
  // identity cannot be established, the record is still written but is marked
  // BINDING_FAILED and can never be counted as a current PASS.
  let binding;
  try {
    const e = currentExecution();
    binding = {
      execution_id: e.execution_id,
      git_head: e.git_head,
      worktree_fingerprint: e.worktree_fingerprint,
      environment_fingerprint: e.environment_fingerprint,
      binding_status: 'BOUND',
      binding_error: null,
    };
  } catch (error) {
    binding = {
      execution_id: null, git_head: null, worktree_fingerprint: null,
      environment_fingerprint: null,
      binding_status: 'BINDING_FAILED', binding_error: error.message,
    };
  }

  const record = {
    evidence_id,
    kind: input.kind || 'command_result',
    task_id: input.task_id || null,
    trace_id: input.trace_id || null,
    specification_ids: input.specification_ids || [],
    requirement_ids: input.requirement_ids || [],
    recorded_at: finished_at,
    started_at,
    finished_at,
    execution: binding,
    execution_id: binding.execution_id,
    git_head: binding.git_head,
    worktree_fingerprint: binding.worktree_fingerprint,
    environment_fingerprint: binding.environment_fingerprint,
    modified_files: input.modified_files || [],
    environment: {
      platform: process.platform,
      node: process.version,
      cwd: ROOT,
      uap_root: process.env.UAP_ROOT || null,
    },
    command: input.command || null,
    exit_code: input.exit_code === undefined ? null : input.exit_code,
    duration_ms: input.duration_ms === undefined ? null : input.duration_ms,
    inputs: redact(JSON.stringify(input.inputs || {})),
    stdout: redact(String(input.stdout || '').slice(0, 200000)),
    stderr: redact(String(input.stderr || '').slice(0, 200000)),
    artifacts: input.artifacts || [],
    findings: input.findings || [],
    summary: input.summary || '',
    content_hash: null,
  };
  record.retention = isPermanent(input, record.kind) ? 'PERMANENT' : 'RUNTIME';
  record.content_hash = hash(JSON.stringify({ ...record, content_hash: null }));
  if (record.retention === 'PERMANENT') {
    writeEvidence(file, record);
  } else {
    // Runtime evidence must stay append-only too: refuse a duplicate ID rather
    // than appending a second row that would make `get()` ambiguous.
    if (fs.existsSync(file) || findRuntime(evidence_id)) {
      throw new Error(`evidence already exists and must not be overwritten: ${evidence_id}`);
    }
    appendJSONL(runtimeFile(), record);
  }
  const written = record.retention === 'PERMANENT' ? file : runtimeFile();
  return {
    evidence_id,
    file: path.relative(ROOT, written),
    retention: record.retention,
    content_hash: record.content_hash,
  };
}

export function get(evidence_id) {
  const file = path.join(EVIDENCE, `${evidence_id}.json`);
  if (fs.existsSync(file)) return readJSON(file);
  return findRuntime(evidence_id);
}

export function verify(evidence_id) {
  const rec = get(evidence_id);
  if (!rec) return { valid: false, reason: 'not_found' };
  const expected = hash(JSON.stringify({ ...rec, content_hash: null }));
  const hashValid = expected === rec.content_hash;
  // Hash integrity and execution binding are reported separately: a historical
  // record may be untampered yet unusable as evidence for the CURRENT run.
  const bindingValid = rec.execution?.binding_status === 'BOUND'
    && Boolean(rec.execution_id) && Boolean(rec.git_head)
    && Boolean(rec.worktree_fingerprint) && Boolean(rec.environment_fingerprint);
  return {
    valid: hashValid,
    reason: hashValid ? 'hash_match' : 'hash_mismatch',
    hash_valid: hashValid,
    binding_valid: bindingValid,
    binding_status: rec.execution?.binding_status || 'LEGACY_UNBOUND',
    evidence_id,
  };
}

/** Structured evidence records that belong to the current execution. */
export function currentEvidence() {
  let e;
  try { e = currentExecution(); } catch { return []; }
  const records = [];
  if (fs.existsSync(EVIDENCE)) {
    for (const f of fs.readdirSync(EVIDENCE).filter((x) => x.endsWith('.json'))) {
      try {
        const rec = JSON.parse(readText(path.join(EVIDENCE, f)));
        if (rec.execution_id === e.execution_id) records.push(rec);
      } catch { /* ignore unreadable historical record */ }
    }
  }
  for (const rec of readRuntimeFile(runtimeFile())) {
    if (rec.execution_id === e.execution_id) records.push(rec);
  }
  return records.map((rec) => {
    const v = verify(rec.evidence_id);
    return {
      evidence_id: rec.evidence_id,
      execution_id: rec.execution_id,
      git_head: rec.git_head,
      worktree_fingerprint: rec.worktree_fingerprint,
      recorded_at: rec.recorded_at,
      retention: rec.retention || 'LEGACY_PERMANENT',
      hash_valid: v.hash_valid,
      binding_valid: v.binding_valid,
      exit_code: rec.exit_code,
      command: rec.command,
      specification_ids: rec.specification_ids || [],
      requirement_ids: rec.requirement_ids || [],
      modified_files: rec.modified_files || [],
    };
  });
}

/** All evidence IDs across both retention classes, de-duplicated. */
export function list() {
  const ids = new Set();
  if (fs.existsSync(EVIDENCE)) {
    for (const f of fs.readdirSync(EVIDENCE)) {
      if (f.endsWith('.json')) ids.add(f.replace(/\.json$/, ''));
    }
  }
  for (const f of runtimeFiles()) {
    for (const rec of readRuntimeFile(path.join(RUNTIME_EVIDENCE, f))) {
      if (rec.evidence_id) ids.add(rec.evidence_id);
    }
  }
  return [...ids];
}

/**
 * Delete execution-scoped runtime evidence older than `keepDays`, always
 * keeping the current execution. Permanent evidence is never touched: this
 * function only ever operates inside RUNTIME_EVIDENCE.
 */
export function pruneRuntimeEvidence({ keepDays = 7, now = Date.now() } = {}) {
  if (!fs.existsSync(RUNTIME_EVIDENCE)) return { removed: [], kept: [], freed_bytes: 0 };
  let currentId = null;
  try { currentId = currentExecution().execution_id; } catch { /* no execution */ }
  const cutoff = now - keepDays * 24 * 60 * 60 * 1000;
  const removed = [];
  const kept = [];
  let freed = 0;
  for (const f of runtimeFiles()) {
    const file = path.join(RUNTIME_EVIDENCE, f);
    const executionId = f.replace(/\.jsonl$/, '');
    const stat = fs.statSync(file);
    if (executionId === currentId || stat.mtimeMs >= cutoff) {
      kept.push(f);
      continue;
    }
    freed += stat.size;
    fs.rmSync(file, { force: true });
    removed.push(f);
  }
  return { removed, kept, freed_bytes: freed };
}

export function resolveAll(refs) {
  return refs.map((ref) => ({ ref, found: Boolean(get(ref)), verification: verify(ref) }));
}

export function health() {
  const probe = record({ kind: 'health_probe', command: 'evidence-engine.health()', exit_code: 0, summary: 'immutability probe', inputs: { secret: 'EXAMPLE_ONLY_NOT_A_REAL_KEY' } });
  const first = get(probe.evidence_id);
  const verified = verify(probe.evidence_id);
  let overwriteRejected = false;
  try {
    record({ evidence_id: probe.evidence_id, kind: 'tamper', exit_code: 0 });
  } catch {
    overwriteRejected = true;
  }
  const untouched = get(probe.evidence_id).kind === 'health_probe';
  const redactionWorks = redact('token: SUPERSECRETVALUE123') !== 'token: SUPERSECRETVALUE123';
  return {
    component,
    version,
    ok: verified.valid && overwriteRejected && untouched && Boolean(first.environment.node) && redactionWorks,
    checks: {
      persisted: Boolean(first),
      hash_verified: verified.valid,
      overwrite_rejected: overwriteRejected,
      original_untouched: untouched,
      environment_recorded: Boolean(first.environment.node),
      command_and_exit_recorded: first.command === 'evidence-engine.health()' && first.exit_code === 0,
      secret_redaction: redactionWorks,
    },
    checked_at: nowISO(),
    probe_evidence_id: probe.evidence_id,
  };
}

export async function execute(task) {
  const probe = record({
    kind: task?.inputs?.kind || 'task_evidence',
    task_id: task?.task_id,
    command: task?.inputs?.command || null,
    exit_code: task?.inputs?.exit_code ?? null,
    summary: task?.inputs?.summary || '',
  });
  return { status: 'SUCCEEDED', summary: `recorded ${probe.evidence_id}`, outputs: probe };
}
