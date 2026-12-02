import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { classifyFile } from '../file-classifier.mjs';

const SECURITY_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const REPO_ROOT = path.resolve(SECURITY_DIR, '../..');
const RESULT_FILE = process.env.PHASE8_RESULT_FILE || '/tmp/uter-phase8-results.jsonl';

function record(caseId, scenario, command, exitCode, report, category) {
  fs.appendFileSync(`${RESULT_FILE}`, `${JSON.stringify({
    caseId,
    scenario,
    command,
    exitCode,
    scannerStatus: report?.status ?? 'UNKNOWN',
    findingRules: [...new Set((report?.findings ?? []).map((item) => item.rule_id))],
    blocked: (report?.blocked ?? []).map((item) => `${item.file}: ${item.reason}`),
    classifyCategory: category,
    evidence: RESULT_FILE,
  })}\n`);
}

function git(cwd, args) {
  const result = spawnSync('git', args, { cwd, encoding: 'utf8' });
  assert.equal(result.status, 0, `git ${args.join(' ')} failed: ${result.stderr ?? ''}`);
  return result;
}

function setup() {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-phase8-allow-'));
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

  const scan = () => {
    const out = path.join(temp, 'out');
    const args = [path.join(scannerDir, 'scan.mjs'), `--root=${temp}`, `--output=${out}`, '--mode=staged', '--quiet'];
    const result = spawnSync(process.execPath, args, { cwd: temp, encoding: 'utf8', timeout: 600000 });
    let report = null;
    try {
      report = JSON.parse(fs.readFileSync(path.join(out, 'scan-results.json'), 'utf8'));
    } catch {
      report = null;
    }
    return { result, report, out, command: 'node scripts/git-security/scan.mjs --mode=staged --quiet' };
  };
  return { temp, scan };
}

function stage(temp, relative, content) {
  const full = path.join(temp, relative);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content);
  git(temp, ['add', relative]);
}

function assertAllowed(caseId, scenario, relative, run) {
  const { result, report } = run;
  assert.ok(report, `${scenario}: 缺少 scan-results.json`);
  assert.equal(report.status, 'PASS', `${scenario}: 期望 PASS，实际 ${report.status}; findings=${JSON.stringify(report.findings)} blocked=${JSON.stringify(report.blocked)}`);
  assert.equal(result.status, 0, `${scenario}: 期望退出码 0，实际 ${result.status}; stderr=${result.stderr ?? ''}`);
  const category = classifyFile(relative).category;
  assert.notEqual(category, 'B', `${scenario}: ${relative} 被误判为 B 类`);
  record(caseId, scenario, run.command, result.status, report, category);
}

test('A01 放行 Go 源码', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'service/example.go', 'package service\n\nfunc Example() string { return "ok" }\n');
    assertAllowed('A01', 'Go 源码', 'service/example.go', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A02 放行 TypeScript 源码', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'web/src/example.ts', 'export const answer: number = 42;\n');
    assertAllowed('A02', 'TypeScript 源码', 'web/src/example.ts', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A03 放行 .env.example 模板', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, '.env.example', 'API_KEY=your-api-key\nDATABASE_URL=your-database-url\n');
    assertAllowed('A03', '.env.example 模板', '.env.example', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A04 放行 UAP 规范文件', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, '.uap/specs/UAP-01.md', '# UAP-01 规范\n\n合成内容，仅用于测试。\n');
    assertAllowed('A04', 'UAP 规范', '.uap/specs/UAP-01.md', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A05 放行 UDS 设计文件', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'docs/design-system/uds-8.md', '# UDS 8.0 设计\n\n合成内容，仅用于测试。\n');
    assertAllowed('A05', 'UDS 设计文件', 'docs/design-system/uds-8.md', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A06 放行测试代码', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'service/example_test.go', 'package service\n\nimport "testing"\n\nfunc TestExample(t *testing.T) {}\n');
    assertAllowed('A06', '测试代码', 'service/example_test.go', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A07 放行合成 fixture', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'tests/fixtures/sample.json', '{"value":"placeholder"}\n');
    assertAllowed('A07', '合成 fixture', 'tests/fixtures/sample.json', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A08 放行视觉回归基线', () => {
  const { temp, scan } = setup();
  try {
    const png = Buffer.from('89504e470d0a1a0a0000000d49484452', 'hex');
    stage(temp, 'web/e2e/visual/authed.spec.ts-snapshots/page-chromium-darwin.png', png);
    assertAllowed('A08', '视觉回归基线', 'web/e2e/visual/authed.spec.ts-snapshots/page-chromium-darwin.png', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A09 放行 go.mod', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'go.mod', 'module example.com/uter-test\n\ngo 1.22\n');
    assertAllowed('A09', 'go.mod', 'go.mod', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A10 放行 go.sum', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'go.sum', 'example.com/dep v1.0.0 h1:ULTRAZULUSYNTHETIC=\n');
    assertAllowed('A10', 'go.sum', 'go.sum', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A11 放行 web/bun.lock', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'web/bun.lock', '{\n  "lockfileVersion": 1,\n  "packages": {}\n}\n');
    assertAllowed('A11', 'web/bun.lock', 'web/bun.lock', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A12 放行 Dockerfile 与 GitHub Actions YAML', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'Dockerfile', 'FROM alpine:3.20\nCMD ["true"]\n');
    stage(temp, '.github/workflows/ci.yml', 'name: ci\non: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo ok\n');
    const category = classifyFile('Dockerfile').category;
    assert.notEqual(category, 'B');
    assert.notEqual(classifyFile('.github/workflows/ci.yml').category, 'B');
    const run = scan();
    assert.ok(run.report, '缺少 scan-results.json');
    assert.equal(run.report.status, 'PASS', `期望 PASS，实际 ${run.report.status}`);
    assert.equal(run.result.status, 0);
    record('A12', 'Dockerfile 与 GitHub Actions YAML', run.command, run.result.status, run.report, `${category}/C`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A13 放行公开公钥/证书', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'certs/public.pem', '-----BEGIN PUBLIC KEY-----\nULTRAZULU-SYNTHETIC-PUBLIC-KEY\n-----END PUBLIC KEY-----\n');
    assertAllowed('A13', '公开公钥/证书', 'certs/public.pem', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A14 放行已跟踪的路由测试夹具 HTML', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, 'router/web/dist/index.html', '<!doctype html><html><body>test fixture</body></html>\n');
    assertAllowed('A14', 'router/web/dist 测试夹具', 'router/web/dist/index.html', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});

test('A15 放行 .claude/skills 正式协作资产', () => {
  const { temp, scan } = setup();
  try {
    stage(temp, '.claude/skills/i18n-translate/SKILL.md', '# i18n translate skill\n\n合成内容，仅用于测试。\n');
    assertAllowed('A15', '.claude/skills/SKILL.md', '.claude/skills/i18n-translate/SKILL.md', scan());
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
});
