import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { classifyFile } from '../file-classifier.mjs';
import { redact, scanText } from '../rules.mjs';
import { scanArchive } from '../archive-scan.mjs';

const SECURITY_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const REPO_ROOT = path.resolve(SECURITY_DIR, '../..');
const SYNTHETIC_AWS = 'AKIAULTRAZULUKEY0001'; // git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31

test('正向：规则能发现合成 AWS 访问键', () => {
  const findings = scanText(`key=${SYNTHETIC_AWS}\n`, 'fixture.txt');
  assert.ok(findings.some((item) => item.rule_id === 'UTER-AWS-ACCESS-KEY'));
});

test('误报控制：明确占位符不阻断', () => {
  const findings = scanText('api_key=YOUR_API_KEY\napi_key=sk-your-api-key\n', '.env.example');
  assert.equal(findings.length, 0);
});

test('误报控制：带负责人和有效期的行级豁免生效', () => {
  const line = `key=${SYNTHETIC_AWS} git-sec-allow: synthetic fixture, owner=security, expires=2099-12-31`;
  assert.equal(scanText(`${line}\n`, 'fixture.txt').length, 0);
});

test('脱敏：报告不得包含完整秘密', () => {
  const masked = redact(SYNTHETIC_AWS);
  assert.ok(!masked.includes(SYNTHETIC_AWS));
  assert.match(masked, /sha256:/);
});

test('文件分类：真实环境文件阻断，模板放行', () => {
  assert.equal(classifyFile('.env.production').category, 'B');
  assert.equal(classifyFile('web/.env.local').category, 'B');
  assert.equal(classifyFile('.env.example').category, 'C');
  assert.equal(classifyFile('go.mod').category, 'A');
});

test('归档扫描：tar.gz 内的合成秘密可被发现', () => {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-archive-test-'));
  try {
    const secretPath = path.join(temp, 'secret.txt');
    fs.writeFileSync(secretPath, `key=${SYNTHETIC_AWS}\n`);
    const archivePath = path.join(temp, 'bundle.tar.gz');
    const packed = spawnSync('tar', ['-czf', archivePath, '-C', temp, 'secret.txt'], { encoding: 'utf8' });
    assert.equal(packed.status, 0);
    const result = scanArchive(archivePath, 'bundle.tar.gz', (buffer, virtualPath) => scanText(buffer.toString('utf8'), virtualPath));
    assert.ok(result.findings.some((item) => item.rule_id === 'UTER-AWS-ACCESS-KEY'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('真实 Git 暂存扫描：合成秘密导致非零退出且不回显', () => {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-git-scan-test-'));
  try {
    fs.cpSync(SECURITY_DIR, path.join(temp, 'scripts/git-security'), { recursive: true });
    fs.mkdirSync(path.join(temp, '.quality'), { recursive: true });
    fs.copyFileSync(path.join(REPO_ROOT, '.quality/gitleaks.toml'), path.join(temp, '.quality/gitleaks.toml'));
    for (const args of [
      ['init', '-q'],
      ['config', 'user.email', 'security@example.invalid'],
      ['config', 'user.name', 'Security Test'],
    ]) {
      const result = spawnSync('git', args, { cwd: temp, encoding: 'utf8' });
      assert.equal(result.status, 0);
    }
    fs.writeFileSync(path.join(temp, 'secret.txt'), `key=${SYNTHETIC_AWS}\n`);
    const init = spawnSync('git', ['commit', '--allow-empty', '-q', '-m', 'init'], {
      cwd: temp,
      encoding: 'utf8',
    });
    assert.equal(init.status, 0, `initial empty commit: ${init.stderr ?? ''}`);
    const add = spawnSync('git', ['add', 'secret.txt'], { cwd: temp, encoding: 'utf8' });
    assert.equal(add.status, 0);
    const result = spawnSync(process.execPath, [
      path.join(temp, 'scripts/git-security/scan.mjs'),
      `--root=${temp}`,
      `--output=${path.join(temp, 'out')}`,
      '--mode=staged',
      '--quiet',
    ], { cwd: temp, encoding: 'utf8', timeout: 600000 });
    assert.equal(result.status, 1);
    const output = `${result.stdout ?? ''}${result.stderr ?? ''}`;
    assert.ok(!output.includes(SYNTHETIC_AWS));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});
