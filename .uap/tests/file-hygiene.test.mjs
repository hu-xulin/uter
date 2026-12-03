/**
 * UAP file governance tests (存量治理 + 未来零冗余增长).
 *
 * These lock the behavioural contract introduced by the file-hygiene work:
 *   1. an ordinary execution does not add a permanent evidence file;
 *   2. formal evidence is still written to .uap/evidence/ and never pruned;
 *   3. duplicate IDs are still rejected in both retention classes;
 *   4. the retention pruner only ever touches guarded runtime paths;
 *   5. classification covers every directory the platform writes to;
 *   6. byte-identical duplicates are detected;
 *   7. repeated runs converge (no per-run file multiplication).
 */
import { test, describe, after } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { ROOT, EVIDENCE, RUNTIME_EVIDENCE, STATE } from '../runtime/_lib/paths.mjs';
import { record, get, verify, list, pruneRuntimeEvidence, PERMANENT_EVIDENCE_KINDS } from '../runtime/evidence-engine/index.mjs';
import { classify, duplicates, inventory } from '../tools/file-hygiene.mjs';
import { newId } from '../runtime/_lib/util.mjs';
import { currentExecution } from '../runtime/status-engine/execution.mjs';

function permanentCount() {
  if (!fs.existsSync(EVIDENCE)) return 0;
  return fs.readdirSync(EVIDENCE).filter((f) => f.endsWith('.json')).length;
}

// The suite writes real formal evidence to prove the PERMANENT path works.
// Remove only its own fixtures so the test itself does not grow the repo.
after(() => {
  if (!fs.existsSync(EVIDENCE)) return;
  for (const f of fs.readdirSync(EVIDENCE)) {
    if (f.startsWith('UAP-EV-TEST-')) fs.rmSync(path.join(EVIDENCE, f), { force: true });
  }
});

function runtimeLineCount() {
  if (!fs.existsSync(RUNTIME_EVIDENCE)) return 0;
  let n = 0;
  for (const f of fs.readdirSync(RUNTIME_EVIDENCE).filter((x) => x.endsWith('.jsonl'))) {
    n += fs.readFileSync(path.join(RUNTIME_EVIDENCE, f), 'utf8').split('\n').filter(Boolean).length;
  }
  return n;
}

describe('证据分级：普通执行不增加永久文件', () => {
  test('连续 10 次普通 record 不写入永久目录，但运行时证据可见', () => {
    const ids = [];
    for (let i = 0; i < 10; i += 1) {
      const ev = record({ kind: 'uap_tester_probe', command: `hygiene probe ${i}`, exit_code: 0 });
      ids.push(ev.evidence_id);
      assert.equal(ev.retention, 'RUNTIME');
    }
    // Assert per ID rather than a global count: sibling subtests run
    // concurrently and legitimately write their own permanent evidence.
    for (const id of ids) {
      assert.equal(fs.existsSync(path.join(EVIDENCE, `${id}.json`)), false, `普通证据 ${id} 不得写入 .uap/evidence`);
      assert.ok(get(id), `运行时证据 ${id} 必须可读`);
      assert.equal(verify(id).valid, true);
      assert.ok(list().includes(id));
    }
  });

  test('正式证据类型写入 .uap/evidence 且 retention=PERMANENT', () => {
    const id = newId('UAP-EV-TEST-PERM');
    const ev = record({ evidence_id: id, kind: 'final_acceptance', command: 'formal acceptance', exit_code: 0 });
    assert.equal(ev.retention, 'PERMANENT');
    assert.ok(fs.existsSync(path.join(EVIDENCE, `${id}.json`)), '正式证据必须落在永久目录');
    assert.equal(get(id).kind, 'final_acceptance');
    assert.equal(get(id).retention, 'PERMANENT');
    assert.ok(PERMANENT_EVIDENCE_KINDS.includes('final_acceptance'));
  });

  test('retain:true 可显式保留任意类型的正式证据', () => {
    const id = newId('UAP-EV-TEST-RETAIN');
    const ev = record({ evidence_id: id, kind: 'security_event', retain: true, exit_code: 0 });
    assert.equal(ev.retention, 'PERMANENT');
  });

  test('两类存储都拒绝同一 ID 二次写入（不可覆盖）', () => {
    const runtimeId = newId('UAP-EV-TEST-DUP');
    record({ evidence_id: runtimeId, kind: 'uap_tester_probe', exit_code: 0 });
    assert.throws(
      () => record({ evidence_id: runtimeId, kind: 'uap_tester_probe', exit_code: 0 }),
      /must not be overwritten|already exists/,
    );

    const permId = newId('UAP-EV-TEST-DUP-PERM');
    record({ evidence_id: permId, kind: 'release_evidence', exit_code: 0 });
    assert.throws(
      () => record({ evidence_id: permId, kind: 'release_evidence', exit_code: 0 }),
      /must not be overwritten|already exists/,
    );
  });
});

describe('证据保留策略：清理只作用于运行时且保护正式证据', () => {
  test('pruneRuntimeEvidence 只删除过期运行时文件，正式证据不受影响', () => {
    const permId = newId('UAP-EV-TEST-PRUNE-KEEP');
    record({ evidence_id: permId, kind: 'release_evidence', exit_code: 0 });
    // Create a runtime file with an old mtime so the retention window drops it.
    const oldFile = path.join(RUNTIME_EVIDENCE, 'UAP-EXEC-19700101000000-deadbeef.jsonl');
    fs.mkdirSync(RUNTIME_EVIDENCE, { recursive: true });
    fs.writeFileSync(oldFile, `${JSON.stringify({ evidence_id: 'UAP-EV-OLD', kind: 'cli_command' })}\n`, 'utf8');
    const old = new Date(Date.now() - 30 * 24 * 60 * 60 * 1000);
    fs.utimesSync(oldFile, old, old);

    const result = pruneRuntimeEvidence({ keepDays: 7 });
    assert.ok(result.removed.includes('UAP-EXEC-19700101000000-deadbeef.jsonl'));
    assert.equal(fs.existsSync(oldFile), false);
    assert.ok(get(permId), '清理不得触碰 .uap/evidence');
    assert.equal(verify(permId).valid, true);
  });

  test('清理后正式证据仍可通过 get/verify 读取', () => {
    const id = newId('UAP-EV-TEST-KEEP');
    record({ evidence_id: id, kind: 'acceptance_batch', exit_code: 0 });
    pruneRuntimeEvidence({ keepDays: 7 });
    assert.ok(get(id));
    assert.equal(verify(id).valid, true);
  });
});

describe('文件分类与重复检测', () => {
  test('classify 覆盖平台实际写入的每一类路径', () => {
    const cases = {
      '.uap/core/UAP-00-001-CORE-ARCHITECTURE.md': 'spec',
      '.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md': 'spec',
      '.uap/config/specification-registry.yaml': 'config',
      '.uap/runtime/evidence-engine/index.mjs': 'runtime',
      '.uap/engines/security/index.mjs': 'engine',
      '.uap/validators/security/git-submission.mjs': 'validator',
      '.uap/tools/file-hygiene.mjs': 'tool',
      '.uap/tests/runtime.test.mjs': 'test',
      '.uap/schemas/task.schema.json': 'schema',
      '.uap/evidence/UAP-EV-1.json': 'evidence_permanent',
      '.uap/state/runtime-evidence/UAP-EXEC-1.jsonl': 'evidence_runtime',
      '.uap/state/repair-ledger/UAP-RREPAIR-1.json': 'temp_repair_ledger',
      '.uap/state/repair-sandbox/backups/x/a.txt': 'temp_repair_sandbox',
      '.uap/state/tasks.json': 'state',
      '.uap/reports/uap-report.json': 'report',
    };
    for (const [p, expected] of Object.entries(cases)) {
      assert.equal(classify(p), expected, `${p} 应归类为 ${expected}`);
    }
  });

  test('duplicates 能识别字节相同的文件', () => {
    const dir = path.join(STATE, 'hygiene-dup-probe');
    fs.mkdirSync(dir, { recursive: true });
    const payload = 'x'.repeat(4096);
    const a = path.join(dir, 'a.txt');
    const b = path.join(dir, 'b.txt');
    fs.writeFileSync(a, payload);
    fs.writeFileSync(b, payload);
    const entries = [
      { path: path.relative(ROOT, a), class: 'state', bytes: 4096 },
      { path: path.relative(ROOT, b), class: 'state', bytes: 4096 },
    ];
    const groups = duplicates(entries, 1024);
    assert.equal(groups.length, 1);
    assert.equal(groups[0].count, 2);
    fs.rmSync(dir, { recursive: true, force: true });
  });

  test('inventory 的 by_class 汇总与总文件数一致', () => {
    const inv = inventory();
    const sum = Object.values(inv.by_class).reduce((n, v) => n + v.files, 0);
    assert.equal(sum, inv.total_files);
    assert.ok(inv.total_files > 0);
    assert.ok(inv.by_class.spec.files >= 36, '至少 36 份注册规范');
  });
});

describe('重复执行收敛：不产生重复文件', () => {
  test('同一命令重复执行后运行时证据只追加到同一执行文件', () => {
    const execId = currentExecution().execution_id;
    const file = path.join(RUNTIME_EVIDENCE, `${execId}.jsonl`);
    const lines = () => (fs.existsSync(file)
      ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean).length
      : 0);
    const before = lines();
    for (let i = 0; i < 3; i += 1) record({ kind: 'cli_command', command: 'uap status', exit_code: 0 });
    assert.equal(lines(), before + 3, '每次执行追加一行，不新建文件');
    const matching = fs.readdirSync(RUNTIME_EVIDENCE).filter((f) => f === `${execId}.jsonl`);
    assert.equal(matching.length, 1, '当前执行只应有一个滚动证据文件');
  });
});
