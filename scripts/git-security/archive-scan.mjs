import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { MAX_ARCHIVE_ENTRIES, MAX_FILE_BYTES } from './rules.mjs';

const CMD_TIMEOUT = 120000;

function run(command, args, options = {}) {
  return spawnSync(command, args, {
    cwd: options.cwd,
    encoding: Object.hasOwn(options, 'encoding') ? options.encoding : 'utf8',
    maxBuffer: MAX_FILE_BYTES * 2,
    timeout: CMD_TIMEOUT,
  });
}

function commandFailure(result, command) {
  if (result.error) return `${command}: ${result.error.message}`;
  if (result.status !== 0) return `${command}: exit ${result.status}: ${String(result.stderr ?? '').trim()}`;
  return null;
}

export function archiveKind(filePath) {
  const lower = String(filePath ?? '').toLowerCase();
  if (lower.endsWith('.zip')) return 'zip';
  if (lower.endsWith('.tar') || lower.endsWith('.tar.gz') || lower.endsWith('.tgz')) return 'tar';
  if (lower.endsWith('.gz')) return 'gzip';
  return null;
}

export function isArchive(filePath) {
  return archiveKind(filePath) !== null;
}

function listEntries(kind, archivePath) {
  if (kind === 'zip') {
    const result = run('unzip', ['-Z1', archivePath]);
    const failure = commandFailure(result, `unzip -Z1 ${archivePath}`);
    if (failure) throw new Error(failure);
    return String(result.stdout).split(/\r?\n/).filter(Boolean);
  }
  if (kind === 'tar') {
    const flag = archivePath.toLowerCase().endsWith('.gz') || archivePath.toLowerCase().endsWith('.tgz') ? '-tzf' : '-tf';
    const result = run('tar', [flag, archivePath]);
    const failure = commandFailure(result, `tar ${flag} ${archivePath}`);
    if (failure) throw new Error(failure);
    return String(result.stdout).split(/\r?\n/).filter(Boolean);
  }
  return [path.basename(archivePath).replace(/\.gz$/i, '')];
}

function extractEntry(kind, archivePath, entry) {
  if (kind === 'zip') {
    const result = run('unzip', ['-p', archivePath, entry], { encoding: null });
    const failure = commandFailure(result, `unzip -p ${archivePath} ${entry}`);
    if (failure) throw new Error(failure);
    return result.stdout;
  }
  if (kind === 'tar') {
    const flag = archivePath.toLowerCase().endsWith('.gz') || archivePath.toLowerCase().endsWith('.tgz') ? '-xOzf' : '-xOf';
    const result = run('tar', [flag, archivePath, entry], { encoding: null });
    const failure = commandFailure(result, `tar ${flag} ${archivePath} ${entry}`);
    if (failure) throw new Error(failure);
    return result.stdout;
  }
  const result = run('gzip', ['-dc', archivePath], { encoding: null });
  const failure = commandFailure(result, `gzip -dc ${archivePath}`);
  if (failure) throw new Error(failure);
  return result.stdout;
}

export function scanArchive(archivePath, virtualPath, scanBuffer, depth = 0, maxDepth = 3) {
  const kind = archiveKind(virtualPath);
  if (!kind) throw new Error(`not an archive: ${virtualPath}`);
  if (depth > maxDepth) {
    return {
      findings: [],
      blocked: [{ file: virtualPath, reason: `archive nesting exceeds maxDepth=${maxDepth}` }],
      entries: 0,
    };
  }

  const entries = listEntries(kind, archivePath);
  if (entries.length > MAX_ARCHIVE_ENTRIES) {
    return {
      findings: [],
      blocked: [{ file: virtualPath, reason: `archive entries ${entries.length} exceed limit ${MAX_ARCHIVE_ENTRIES}` }],
      entries: entries.length,
    };
  }

  const findings = [];
  const blocked = [];
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), 'uter-archive-scan-'));
  try {
    for (const entry of entries) {
      const virtualEntry = `${virtualPath}!${entry}`;
      let content;
      try {
        content = extractEntry(kind, archivePath, entry);
      } catch (error) {
        blocked.push({ file: virtualEntry, reason: String(error.message ?? error) });
        continue;
      }
      if (!Buffer.isBuffer(content) || content.length > MAX_FILE_BYTES) {
        blocked.push({ file: virtualEntry, reason: 'archive entry too large or unreadable' });
        continue;
      }
      if (isArchive(entry)) {
        const nestedPath = path.join(tempDir, `${Date.now()}-${Math.random().toString(36).slice(2)}`);
        fs.writeFileSync(nestedPath, content);
        const nested = scanArchive(nestedPath, virtualEntry, scanBuffer, depth + 1, maxDepth);
        findings.push(...nested.findings);
        blocked.push(...nested.blocked);
        fs.rmSync(nestedPath, { force: true });
        continue;
      }
      findings.push(...scanBuffer(content, virtualEntry));
    }
  } finally {
    fs.rmSync(tempDir, { recursive: true, force: true });
  }

  return { findings, blocked, entries: entries.length };
}
