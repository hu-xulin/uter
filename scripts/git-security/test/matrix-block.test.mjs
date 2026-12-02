import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const SECURITY_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const REPO_ROOT = path.resolve(SECURITY_DIR, '../..');
const RESULT_FILE = process.env.PHASE8_RESULT_FILE || '/tmp/uter-phase8-results.jsonl';

// 以下全部是明确无效的合成标记，禁止用于任何真实系统。
const AWS = 'AKIAULTRAZULUKEY0001'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31
const OPENAI = 'sk-ULTRAZULUKEY00012345'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31

function record(caseId, scenario, command, exitCode, report, evidence) {
  const entry = {
    caseId,
    scenario,
    command,
    exitCode,
    scannerStatus: report?.status ?? 'UNKNOWN',
    findingRules: [...new Set((report?.findings ?? []).map((item) => item.rule_id))],
    blocked: (report?.blocked ?? []).map((item) => `${item.file}: ${item.reason}`),
    evidence,
  };
  fs.appendFileSync(RESULT_FILE, `${JSON.stringify(entry)}\n`);
}

function git(cwd, args) {
  const result = spawnSync('git', args, { cwd, encoding: 'utf8' });
  assert.equal(result.status, 0, `git ${args.join(' ')} failed: ${result.stderr ?? ''}`);
  return result;
}

function setup({ withConfig = true } = {}) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-phase8-block-'));
  const scannerDir = path.join(temp, 'scripts', 'git-security');
  fs.mkdirSync(scannerDir, { recursive: true });
  for (const name of fs.readdirSync(SECURITY_DIR)) {
    if (name.endsWith('.mjs')) fs.copyFileSync(path.join(SECURITY_DIR, name), path.join(scannerDir, name));
  }
  if (withConfig) {
    fs.mkdirSync(path.join(temp, '.quality'), { recursive: true });
    fs.copyFileSync(path.join(REPO_ROOT, '.quality', 'gitleaks.toml'), path.join(temp, '.quality', 'gitleaks.toml'));
  }
  git(temp, ['init', '-q']);
  git(temp, ['config', 'user.email', 'security@example.invalid']);
  git(temp, ['config', 'user.name', 'Security Test']);
  git(temp, ['commit', '--allow-empty', '-q', '-m', 'init']);

  const scan = (mode, extra = []) => {
    const out = path.join(temp, 'out');
    const args = [
      path.join(scannerDir, 'scan.mjs'),
      `--root=${temp}`,
      `--output=${out}`,
      `--mode=${mode}`,
      '--quiet',
      ...extra,
    ];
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
      command: `node scripts/git-security/scan.mjs --root=<temp> --output=<temp>/out --mode=${mode} --quiet${extra.length ? ` ${extra.join(' ')}` : ''}`,
    };
  };
  return { temp, scan };
}

function assertBlocked(caseId, scenario, run) {
  const { result, report, command, out } = run;
  assert.notEqual(result.status, 0, `${scenario}: 期望非零退出码，实际 ${result.status}; stderr=${result.stderr ?? ''}`);
  const output = `${result.stdout ?? ''}${result.stderr ?? ''}`;
  assert.ok(!output.includes(AWS) && !output.includes(OPENAI), `${scenario}: 输出不得回显合成秘密`);
  assert.ok(report, `${scenario}: 缺少 scan-results.json`);
  assert.ok(report.findings.length > 0 || report.blocked.length > 0, `${scenario}: 报告应含 findings 或 blocked`);
  record(caseId, scenario, command, result.status, report, `${out}/scan-results.json`);
}

test('B01 暂存 .env 阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, '.env'), `API_KEY=${AWS}\n`);
    git(temp, ['add', '.env']);
    assertBlocked('B01', '暂存 .env', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B02 暂存含合成 API Key 的 JSON 阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'config.json'), `${JSON.stringify({ api_key: AWS })}\n`);
    git(temp, ['add', 'config.json']);
    assertBlocked('B02', '暂存含合成 API Key 的 JSON', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B03 暂存合成 SSH 私钥阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(
      path.join(temp, 'id_ed25519'),
      '-----BEGIN OPENSSH PRIVATE KEY-----\nULTRAZULU-SYNTHETIC-INVALID-KEY\n-----END OPENSSH PRIVATE KEY-----\n', // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31
    );
    git(temp, ['add', 'id_ed25519']);
    assertBlocked('B03', '暂存合成 SSH 私钥', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B04 暂存合成 SQLite 数据库阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'fixture.db'), Buffer.from('SQLite format 3\0ULTRAZULU-SYNTHETIC\n'));
    git(temp, ['add', 'fixture.db']);
    assertBlocked('B04', '暂存合成 SQLite 数据库', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B05 暂存用户数据 CSV 阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'users.csv'), `user,api_key\nalice@example.invalid,${AWS}\n`);
    git(temp, ['add', 'users.csv']);
    assertBlocked('B05', '暂存用户数据 CSV', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B06 暂存含合成 Token 的 .log 阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'runtime.log'), `token=${OPENAI}\n`);
    git(temp, ['add', 'runtime.log']);
    assertBlocked('B06', '暂存含合成 Token 的 .log', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B07 暂存 .dump 备份阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'snapshot.dump'), '-- ULTRAZULU synthetic dump --\n');
    git(temp, ['add', 'snapshot.dump']);
    assertBlocked('B07', '暂存 .dump 备份', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B08 密钥改为 .txt 扩展名仍阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'note.txt'), `key=${AWS}\n`);
    git(temp, ['add', 'note.txt']);
    assertBlocked('B08', '密钥改为 .txt 扩展名', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B09 密钥打包成 ZIP 仍阻断', () => {
  const { temp, scan } = setup();
  try {
    const payload = path.join(temp, 'payload.txt');
    fs.writeFileSync(payload, `key=${AWS}\n`);
    const zipPath = path.join(temp, 'bundle.zip');
    const packed = spawnSync('zip', ['-q', '-j', zipPath, payload], { cwd: temp, encoding: 'utf8' });
    assert.equal(packed.status, 0, `zip failed: ${packed.stderr ?? ''}`);
    git(temp, ['add', 'bundle.zip']);
    assertBlocked('B09', '密钥打包成 ZIP', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B10 修改已跟踪文件中的密钥仍阻断', () => {
  const { temp, scan } = setup();
  try {
    const tracked = path.join(temp, 'tracked.txt');
    fs.writeFileSync(tracked, 'benign content\n');
    git(temp, ['add', 'tracked.txt']);
    git(temp, ['commit', '-q', '-m', 'add tracked file']);
    fs.writeFileSync(tracked, `token=${OPENAI}\n`);
    git(temp, ['add', 'tracked.txt']);
    assertBlocked('B10', '修改已跟踪文件引入密钥', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B11 重命名文件中隐藏密钥仍阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'origin.txt'), `key=${AWS}\n`);
    git(temp, ['add', 'origin.txt']);
    git(temp, ['mv', 'origin.txt', 'renamed.txt']);
    assertBlocked('B11', '重命名文件中隐藏密钥', scan('staged'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B12 提交历史中的合成密钥在 history 模式阻断', () => {
  const { temp, scan } = setup();
  try {
    fs.writeFileSync(path.join(temp, 'history-secret.txt'), `token=${OPENAI}\n`);
    git(temp, ['add', 'history-secret.txt']);
    git(temp, ['commit', '-q', '-m', 'add synthetic key to history']);
    assertBlocked('B12', '提交历史中引入测试密钥（history 模式）', scan('history'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('B13 规则配置缺失时阻断而非放行', () => {
  const { temp, scan } = setup({ withConfig: false });
  try {
    fs.writeFileSync(path.join(temp, 'note.txt'), 'benign content\n');
    git(temp, ['add', 'note.txt']);
    const run = scan('staged');
    assert.notEqual(run.result.status, 0, `期望非零退出码，实际 ${run.result.status}`);
    assert.ok(run.report, '缺少 scan-results.json');
    assert.ok(run.report.blocked.length > 0, '配置缺失应记入 blocked');
    record('B13', '规则配置缺失', run.command, run.result.status, run.report, `${run.out}/scan-results.json`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});
