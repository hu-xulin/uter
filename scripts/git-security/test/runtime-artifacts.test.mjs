import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..');

// 运行产物目录：由 git 钩子 / UAP 校验器每次执行重写，scanned_files 与 stats
// 随本次暂存或推送范围变化。只要它们被 Git 跟踪，每次提交后工作区必然又出现
// 改动，形成「提交—变脏—再提交」的循环。规范 2.4 明确要求运行产物不入库。
const RUNTIME_ARTIFACT_DIRS = [
  '.uap/reports/git-compliance/hooks',
  '.uap/reports/git-submission-validator',
];

// git-sync.sh 不带 --output 时扫描器回落到 .uap/reports/git-compliance 根目录，
// 直接覆盖这两个文件；它们同样不能入库。
const RUNTIME_ARTIFACT_FILES = [
  '.uap/reports/git-compliance/scan-results.json',
  '.uap/reports/git-compliance/secret-scan-report.md',
];

function git(args) {
  return spawnSync('git', ['-C', REPO_ROOT, ...args], { encoding: 'utf8' });
}

const insideWorkTree = git(['rev-parse', '--is-inside-work-tree']).status === 0;
const skip = insideWorkTree ? false : 'not inside a git work tree';

test('钩子与校验器的运行产物目录必须被 Git 忽略', { skip }, () => {
  const probes = [
    ...RUNTIME_ARTIFACT_DIRS.map((dir) => `${dir}/staged/scan-results.json`),
    ...RUNTIME_ARTIFACT_FILES,
  ];
  for (const probe of probes) {
    // --no-index 让规则检查独立于当前跟踪状态：即使有人重新 add，
    // 这里仍然只回答「忽略规则是否覆盖该路径」。
    const result = git(['check-ignore', '--no-index', '-q', '--', probe]);
    assert.equal(
      result.status,
      0,
      `${probe} 未被 .gitignore 忽略：钩子/校验器每次重写它，入库会让提交后工作区恒脏`,
    );
  }
});

test('钩子与校验器的运行产物不得被 Git 跟踪', { skip }, () => {
  const result = git(['ls-files', '--', ...RUNTIME_ARTIFACT_DIRS, ...RUNTIME_ARTIFACT_FILES]);
  assert.equal(result.status, 0, `git ls-files 失败：${result.stderr}`);
  assert.equal(
    result.stdout.trim(),
    '',
    `以下运行产物仍被 Git 跟踪，必须 git rm --cached 并确认已被忽略：\n${result.stdout}`,
  );
});

test('报告生成路径必须落在被忽略的目录内', async () => {
  const hooksSource = fs.readFileSync(path.join(REPO_ROOT, 'scripts/git-security/hooks.mjs'), 'utf8');
  assert.match(
    hooksSource,
    /\.uap\/reports\/git-compliance\/hooks/,
    'hooks.mjs 的报告目录必须保持为被忽略的 .uap/reports/git-compliance/hooks',
  );

  // validator 用 REPORTS 常量拼接子目录；两者任一被改到别处都会让报告重新入库，
  // 所以同时锁住常量指向与子目录名。
  const { REPORTS } = await import(path.join(REPO_ROOT, '.uap/runtime/_lib/paths.mjs'));
  assert.equal(
    path.resolve(REPORTS),
    path.join(REPO_ROOT, '.uap/reports'),
    'UAP 的 REPORTS 必须指向 .uap/reports，否则校验器报告会写到别处',
  );
  const validatorSource = fs.readFileSync(
    path.join(REPO_ROOT, '.uap/validators/security/git-submission.mjs'),
    'utf8',
  );
  assert.match(
    validatorSource,
    /'git-submission-validator'/,
    'git-submission 校验器必须继续写入被忽略的 git-submission-validator 目录',
  );
});
