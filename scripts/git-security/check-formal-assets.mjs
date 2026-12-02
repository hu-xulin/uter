#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

const CRITICAL_ASSETS = [
  'go.mod',
  'go.sum',
  'web/bun.lock',
  'web/package.json',
  'Dockerfile',
  // 仓库中实际文件名是小写 makefile；Linux 大小写敏感，不能写成 Makefile。
  'makefile',
  '.github/workflows/ci.yml',
  '.uap/README.md',
  '.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md',
  '.uap/config/specification-registry.yaml',
  'docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md',
  'docs/design-system/TOKEN-MANIFEST.json',
  'web/e2e/visual/authed.spec.ts-snapshots/pricing-desktop-chromium-darwin.png',
  'scripts/git-security/scan.mjs',
  '.githooks/pre-commit',
  '.githooks/commit-msg',
  '.githooks/pre-push',
  'scripts/git-sync.sh',
  '.env.example',
];

let failed = 0;
for (const asset of CRITICAL_ASSETS) {
  const absolute = path.join(ROOT, asset);
  if (!fs.existsSync(absolute)) {
    process.stderr.write(`MISSING ${asset}\n`);
    failed += 1;
    continue;
  }
  const result = spawnSync('git', ['check-ignore', '-q', '--no-index', '--', asset], {
    cwd: ROOT,
    encoding: 'utf8',
  });
  if (result.status === 0) {
    process.stderr.write(`IGNORED ${asset}\n`);
    failed += 1;
  } else {
    process.stdout.write(`OK ${asset}\n`);
  }
}

if (failed > 0) {
  process.stderr.write(`FORMAL_ASSET_CHECK_FAILED count=${failed}\n`);
  process.exit(1);
}
process.stdout.write(`FORMAL_ASSET_CHECK_PASS count=${CRITICAL_ASSETS.length}\n`);
