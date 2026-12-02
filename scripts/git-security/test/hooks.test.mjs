import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const SECURITY_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const REPO_ROOT = path.resolve(SECURITY_DIR, '../..');
const SYNTHETIC_SECRET = 'sk-ULTRAZULUKEY00012345'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31

function makeTempRepo() {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-hook-test-'));
  fs.cpSync(SECURITY_DIR, path.join(temp, 'scripts/git-security'), { recursive: true });
  fs.mkdirSync(path.join(temp, '.quality'), { recursive: true });
  fs.copyFileSync(path.join(REPO_ROOT, '.quality/gitleaks.toml'), path.join(temp, '.quality/gitleaks.toml'));
  fs.mkdirSync(path.join(temp, '.githooks'), { recursive: true });
  for (const hook of ['pre-commit', 'commit-msg', 'pre-push']) {
    fs.copyFileSync(path.join(REPO_ROOT, '.githooks', hook), path.join(temp, '.githooks', hook));
    fs.chmodSync(path.join(temp, '.githooks', hook), 0o755);
  }
  for (const args of [
    ['init', '-q'],
    ['config', 'user.email', 'security@example.invalid'],
    ['config', 'user.name', 'Security Test'],
  ]) {
    const result = spawnSync('git', args, { cwd: temp, encoding: 'utf8' });
    assert.equal(result.status, 0, args.join(' '));
  }
  const initCommit = spawnSync('git', ['commit', '--allow-empty', '-q', '-m', 'init'], {
    cwd: temp,
    encoding: 'utf8',
  });
  assert.equal(initCommit.status, 0, `initial empty commit: ${initCommit.stderr ?? ''}`);
  const hooksPath = spawnSync('git', ['config', 'core.hooksPath', '.githooks'], {
    cwd: temp,
    encoding: 'utf8',
  });
  assert.equal(hooksPath.status, 0);
  return temp;
}

test('pre-commit：暂存合成秘密时真实提交被阻断', () => {
  const temp = makeTempRepo();
  try {
    fs.writeFileSync(path.join(temp, 'secret.txt'), `token=${SYNTHETIC_SECRET}\n`);
    assert.equal(spawnSync('git', ['add', 'secret.txt'], { cwd: temp, encoding: 'utf8' }).status, 0);
    const result = spawnSync('git', ['commit', '-m', 'add secret'], {
      cwd: temp,
      encoding: 'utf8',
      timeout: 600000,
    });
    assert.notEqual(result.status, 0);
    assert.ok(!`${result.stdout ?? ''}${result.stderr ?? ''}`.includes(SYNTHETIC_SECRET));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('pre-commit：正常文件可以提交', () => {
  const temp = makeTempRepo();
  try {
    fs.writeFileSync(path.join(temp, 'notes.txt'), 'normal content\n');
    assert.equal(spawnSync('git', ['add', 'notes.txt'], { cwd: temp, encoding: 'utf8' }).status, 0);
    const result = spawnSync('git', ['commit', '-m', 'add notes'], {
      cwd: temp,
      encoding: 'utf8',
      timeout: 600000,
    });
    assert.equal(result.status, 0, `${result.stdout ?? ''}${result.stderr ?? ''}`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('commit-msg：提交信息含疑似秘密时阻断', () => {
  const temp = makeTempRepo();
  try {
    const msgPath = path.join(temp, 'commit-msg.txt');
    fs.writeFileSync(msgPath, `bad message ${SYNTHETIC_SECRET}\n`);
    const result = spawnSync(process.execPath, [
      path.join(temp, 'scripts/git-security/hooks.mjs'),
      'commit-msg',
      msgPath,
    ], { cwd: temp, encoding: 'utf8' });
    assert.notEqual(result.status, 0);
    assert.ok(!`${result.stdout ?? ''}${result.stderr ?? ''}`.includes(SYNTHETIC_SECRET));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});
