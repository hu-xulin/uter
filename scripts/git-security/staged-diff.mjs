import { spawnSync } from 'node:child_process';

const MAX_BUFFER = 128 * 1024 * 1024;

function runGit(root, args, options = {}) {
  return spawnSync('git', args, {
    cwd: root,
    encoding: Object.hasOwn(options, 'encoding') ? options.encoding : 'utf8',
    maxBuffer: MAX_BUFFER,
    timeout: options.timeout ?? 120000,
  });
}

function commandError(result, command) {
  if (result.error) return `${command}: ${result.error.message}`;
  if (result.status !== 0) return `${command}: exit ${result.status}: ${String(result.stderr ?? '').trim()}`;
  return null;
}

export function getStagedEntries(root) {
  const result = runGit(root, ['diff', '--cached', '--name-status', '-z']);
  const error = commandError(result, 'git diff --cached --name-status -z');
  if (error) throw new Error(error);

  const parts = result.stdout.split('\0').filter(Boolean);
  const entries = [];
  for (let i = 0; i < parts.length; i += 1) {
    const status = parts[i];
    if (!/^[AMDRTCU]/.test(status)) continue;
    // git diff --name-status -z 对 R/C 的字段顺序为：状态\0旧路径\0新路径\0。
    // 必须先把 parts[i+1] 当 originPath、parts[i+2] 当新路径，方向不能颠倒。
    const originPath = /^[RC]/.test(status) ? parts[i + 1] : null;
    const filePath = /^[RC]/.test(status) ? parts[i + 2] : parts[i + 1];
    if (!filePath) break;
    if (originPath) i += 2;
    entries.push({ status, path: filePath, originPath });
  }
  return entries;
}

export function readStagedFile(root, filePath) {
  const result = runGit(root, ['show', `:${filePath}`], { encoding: null });
  const error = commandError(result, `git show :${filePath}`);
  if (error) throw new Error(error);
  return result.stdout;
}

export function stagedDiffCheck(root) {
  const result = runGit(root, ['diff', '--cached', '--check']);
  return {
    command: 'git diff --cached --check',
    exit_code: result.status ?? -1,
    stdout: String(result.stdout ?? ''),
    stderr: String(result.stderr ?? ''),
    passed: result.status === 0,
  };
}
