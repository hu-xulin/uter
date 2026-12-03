import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { classifyFile } from '../file-classifier.mjs';
import { getStagedEntries, readStagedFile } from '../staged-diff.mjs';

const SECURITY_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const REPO_ROOT = path.resolve(SECURITY_DIR, '../..');
const RESULT_FILE = process.env.PHASE8_RESULT_FILE || '/tmp/uter-phase8-results.jsonl';
const AWS = 'AKIAULTRAZULUKEY0001'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31
const OPENAI = 'sk-ULTRAZULUKEY00012345'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31

function record(caseId, scenario, command, exitCode, report, extra = {}) {
  fs.appendFileSync(RESULT_FILE, `${JSON.stringify({
    caseId,
    scenario,
    command,
    exitCode,
    scannerStatus: report?.status ?? 'UNKNOWN',
    findingRules: [...new Set((report?.findings ?? []).map((item) => item.rule_id))],
    blocked: (report?.blocked ?? []).map((item) => `${item.file}: ${item.reason}`),
    ...extra,
  })}\n`);
}

function git(cwd, args) {
  const result = spawnSync('git', args, { cwd, encoding: 'utf8' });
  assert.equal(result.status, 0, `git ${args.join(' ')} failed: ${result.stderr ?? ''}`);
  return result;
}

function setup() {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-phase8-edge-'));
  const scannerDir = path.join(temp, 'scripts', 'git-security');
  fs.mkdirSync(scannerDir, { recursive: true });
  for (const name of fs.readdirSync(SECURITY_DIR)) {
    if (name.endsWith('.mjs')) fs.copyFileSync(path.join(SECURITY_DIR, name), path.join(scannerDir, name));
  }
  fs.mkdirSync(path.join(temp, '.quality'), { recursive: true });
  fs.copyFileSync(path.join(REPO_ROOT, '.quality', 'gitleaks.toml'), path.join(temp, '.quality', 'gitleaks.toml'));
  git(temp, ['init', '-q']);
  git(temp, ['config', 'user.email', 'security@example.invalid']);
  git(temp, ['config', 'user.name', 'Security Test']);
  git(temp, ['commit', '--allow-empty', '-q', '-m', 'init']);

  const scan = (mode = 'staged', extra = []) => {
    const out = path.join(temp, 'out');
    const args = [path.join(scannerDir, 'scan.mjs'), `--root=${temp}`, `--output=${out}`, `--mode=${mode}`, '--quiet', ...extra];
    const result = spawnSync(process.execPath, args, { cwd: temp, encoding: 'utf8', timeout: 600000 });
    let report = null;
    try {
      report = JSON.parse(fs.readFileSync(path.join(out, 'scan-results.json'), 'utf8'));
    } catch {
      report = null;
    }
    return {
      result,
      report,
      out,
      command: `node scripts/git-security/scan.mjs --mode=${mode} --quiet${extra.length ? ` ${extra.join(' ')}` : ''}`,
    };
  };
  return { temp, scan };
}

test('E01 超大文件超过 MAX_FILE_BYTES 时阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'huge.txt'), Buffer.alloc(64 * 1024 * 1024 + 1, 0x61));
    git(temp, ['add', 'huge.txt']);
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.notEqual(run.result.status, 0, `期望非零退出码，实际 ${run.result.status}`);
    assert.ok(run.report.blocked.some((item) => /exceeds/i.test(item.reason)), '应记录超大文件阻断');
    record('E01', '超大文件（>64MiB）', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E02 二进制文件不产生文本误报', () => {
  const { temp, scan } = setup();
  try {
    const bytes = Buffer.from([0xff, 0xfe, 0x00, 0x01, 0x02, 0x00, 0x89, 0x50, 0x4e, 0x47]);
    fs.writeFileSync(path.join(temp, 'blob.bin'), bytes);
    git(temp, ['add', 'blob.bin']);
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    record('E02', '二进制文件', run.command, run.result.status, run.report, { classifyCategory: classifyFile('blob.bin').category });
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E03 中文文件名正常扫描', () => {
  const { temp, scan } = setup();
  try {
    const relative = '报告-2026-合规说明.txt';
    fs.writeFileSync(path.join(temp, relative), '合成内容，仅用于测试。\n');
    git(temp, ['add', relative]);
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    assert.notEqual(classifyFile(relative).category, 'B');
    record('E03', '中文文件名', run.command, run.result.status, run.report, { path: relative });
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E04 悬空符号链接在 workspace 模式阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.symlinkSync('missing-target', path.join(temp, 'dangling-link'));
    const run = scan('workspace');
    assert.ok(run.report, '缺少 scan-results.json');
    assert.notEqual(run.result.status, 0, `期望非零退出码，实际 ${run.result.status}`);
    assert.ok(run.report.blocked.some((item) => item.file.includes('dangling-link')), '应记录符号链接阻断');
    record('E04', '符号链接（悬空）', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

// 重命名语义：getStagedEntries 应返回 path=新路径、originPath=旧路径，良性重命名须放行。
test('E05 良性文件重命名后正常放行', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'old.txt'), 'benign content\n');
    git(temp, ['add', 'old.txt']);
    git(temp, ['commit', '-q', '-m', 'add old file']);
    git(temp, ['mv', 'old.txt', 'new.txt']);
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    record('E05', '文件重命名（良性）', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

// 回归：getStagedEntries 旧实现用 /^[AMDRTCU]/ 匹配状态，路径首字母为
// A/M/D/R/T/C/U（如 CLAUDE.md、README.md）时被误判为状态，导致字段错位、
// git show :<path> 失败、验证器 BLOCKED。状态必须完整匹配，顺序消费字段。
test('E05b 以状态字母开头的路径不得被误判为 git 状态', async () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'CLAUDE.md'), '# agent instructions\n');
    fs.writeFileSync(path.join(temp, 'README.md'), '# docs\n');
    fs.writeFileSync(path.join(temp, 'to-delete.txt'), 'will be removed\n');
    git(temp, ['add', 'CLAUDE.md', 'README.md', 'to-delete.txt']);
    git(temp, ['commit', '-q', '-m', 'seed files']);
    fs.writeFileSync(path.join(temp, 'CLAUDE.md'), '# updated\n');
    git(temp, ['add', 'CLAUDE.md']);
    git(temp, ['rm', '-q', 'to-delete.txt']);
    const entries = getStagedEntries(temp);
    for (const entry of entries) {
      assert.match(entry.status, /^[AMDRTCU]\d{0,3}$/,
        `状态字段必须是完整状态码，不得是路径: ${entry.status}`);
    }
    assert.ok(entries.some((e) => e.path === 'CLAUDE.md' && e.status === 'M'),
      'CLAUDE.md 应解析为 M + 路径，不得把 CLAUDE.md 当状态');
    assert.ok(entries.some((e) => e.path === 'to-delete.txt' && e.status === 'D'));
    for (const entry of entries.filter((e) => !e.status.startsWith('D'))) {
      assert.doesNotThrow(() => readStagedFile(temp, entry.path),
        `所有非删除条目都应能从索引读取: ${entry.path}`);
    }
    const run = scan();
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    record('E05b', '状态字母开头路径不误判', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E06 嵌套 .gitignore 在 workspace 模式生效', () => {
  const { temp, scan } = setup();
  try {
    fs.mkdirSync(path.join(temp, 'sub'), { recursive: true });
    fs.writeFileSync(path.join(temp, 'sub', '.gitignore'), '*.log\n');
    fs.writeFileSync(path.join(temp, 'sub', 'ignored.log'), `token=${AWS}\n`);
    fs.writeFileSync(path.join(temp, 'sub', 'keep.txt'), 'benign content\n');
    const run = scan('workspace');
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    assert.ok(!run.report.findings.some((item) => item.file.includes('ignored.log')), '被忽略文件不应被扫描');
    record('E06', '嵌套 .gitignore', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E07 多目录下文件正常扫描', () => {
  const { temp, scan } = setup();
  try {
    const files = [
      ['a/b/c.go', 'package c\n\nfunc C() {}\n'],
      ['x/y/z.ts', 'export const z = 1;\n'],
      ['docs/guide.md', '# 指南\n\n合成内容。\n'],
    ];
    for (const [relative, content] of files) {
      const full = path.join(temp, relative);
      fs.mkdirSync(path.dirname(full), { recursive: true });
      fs.writeFileSync(full, content);
      git(temp, ['add', relative]);
    }
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    assert.equal(run.report.scanned_files, files.length);
    record('E07', '多目录', run.command, run.result.status, run.report, { scanned_files: run.report.scanned_files });
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('E08 远程分支领先的历史提交在 history 模式阻断', () => {
  const { temp, scan } = setup();
  try {
    const bare = path.join(temp, 'remote.git');
    git(temp, ['init', '--bare', '-q', bare]);
    git(bare, ['symbolic-ref', 'HEAD', 'refs/heads/main']);
    git(temp, ['remote', 'add', 'origin', bare]);
    git(temp, ['push', '-q', 'origin', 'HEAD:refs/heads/main']);
    const cloneDir = path.join(temp, 'clone');
    git(temp, ['clone', '-q', bare, cloneDir]);
    git(cloneDir, ['config', 'user.email', 'security@example.invalid']);
    git(cloneDir, ['config', 'user.name', 'Security Test']);
    fs.writeFileSync(path.join(cloneDir, 'remote-secret.txt'), `token=${OPENAI}\n`);
    git(cloneDir, ['add', 'remote-secret.txt']);
    git(cloneDir, ['commit', '-q', '-m', 'remote synthetic key']);
    git(cloneDir, ['push', '-q', 'origin', 'HEAD:refs/heads/main']);
    git(temp, ['fetch', '-q', 'origin']);

    const run = scan('history');
    assert.ok(run.report, '缺少 scan-results.json');
    assert.notEqual(run.result.status, 0, `远程领先分支中的密钥应阻断，实际退出码 ${run.result.status}`);
    assert.ok(run.report.findings.length > 0, '应发现远程提交中的合成密钥');
    record('E08', '远程分支领先（history 模式）', run.command, run.result.status, run.report);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});
