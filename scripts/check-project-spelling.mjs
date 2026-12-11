#!/usr/bin/env node
// 项目名拼写门禁：禁止在源码、文档与配置中引入多一个 t 的错误品牌拼写。
// 根因：2026-12-04 的比较 API 首次误命名后被后续代码/文档复制扩散。
// 这里按词首匹配，避免误伤 gutter 等无关英文单词。

import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const badToken = 'ut' + 'ter';
const pattern = new RegExp(`\\b${badToken}`, 'i');
const extensions = new Set([
  '.go', '.ts', '.tsx', '.js', '.mjs', '.cjs', '.jsx',
  '.md', '.mdx', '.json', '.yaml', '.yml', '.html', '.css',
  '.sh', '.sql', '.py', '.rb', '.txt', '.toml', '.xml',
]);
const ignoredPrefixes = [
  '.git/', '.uap/evidence/', '.uap/state/', '.uap/reports/',
  '.workbuddy/', '.workbuddy-ai/', 'node_modules/', 'web/dist/',
];

function listFiles() {
  const tracked = execFileSync('git', ['ls-files', '-z'], {
    cwd: root, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024,
  });
  let untracked = '';
  try {
    untracked = execFileSync('git', ['ls-files', '--others', '--exclude-standard', '-z'], {
      cwd: root, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024,
    });
  } catch {
    untracked = '';
  }
  return [...new Set(`${tracked}\0${untracked}`.split('\0').filter(Boolean))];
}

function relevant(rel) {
  if (ignoredPrefixes.some((prefix) => rel.startsWith(prefix))) return false;
  if (rel.includes('/node_modules/')) return false;
  const dot = rel.lastIndexOf('.');
  return dot >= 0 && extensions.has(rel.slice(dot).toLowerCase());
}

const violations = [];
for (const rel of listFiles()) {
  if (!relevant(rel)) continue;
  let text;
  try {
    text = readFileSync(resolve(root, rel), 'utf8');
  } catch {
    continue;
  }
  text.split(/\r?\n/).forEach((line, index) => {
    if (pattern.test(line)) {
      violations.push(`${rel}:${index + 1}: ${line.trim().slice(0, 180)}`);
    }
  });
}

if (violations.length) {
  console.error(`FAIL: 发现 ${violations.length} 处错误品牌拼写：`);
  for (const item of violations) console.error(`  ${item}`);
  process.exit(1);
}

console.log('PASS: 项目名拼写门禁通过');
