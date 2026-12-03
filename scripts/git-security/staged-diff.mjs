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
  // git diff --name-status -z 的输出严格按 <status>\0<path>\0 排列，
  // R/C 为 <status>\0<origin>\0<path>\0。必须「顺序消费」字段：
  // 旧实现用 for + continue 跳过非状态字段，导致以 A/M/D/R/T/C/U 开头的
  // 路径（如 CLAUDE.md、README.md）被误判为状态，后续字段整体错位，
  // git show :<path> 随之中断并使验证器 BLOCKED。状态必须完整匹配，
  // 不接受「路径首字母恰好是状态字母」的伪匹配。
  const STATUS_RE = /^[AMDRTCU]\d{0,3}$/;
  let i = 0;
  while (i < parts.length) {
    const status = parts[i];
    i += 1;
    if (!STATUS_RE.test(status)) {
      throw new Error(`git diff --cached --name-status -z: field ${i - 1} is not a valid status: ${status}`);
    }
    const isRenameOrCopy = /^[RC]/.test(status);
    const originPath = isRenameOrCopy ? parts[i] : null;
    if (isRenameOrCopy) i += 1;
    const filePath = parts[i];
    i += 1;
    if (!filePath) {
      throw new Error(`git diff --cached --name-status -z: missing path for status ${status}`);
    }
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
