import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import { buildReport, renderMarkdown, writeReports } from '../report.mjs';

function sampleReport() {
  return buildReport({
    mode: 'staged',
    started_at: '2026-01-01T00:00:00.000Z',
    findings: [],
    blocked: [],
    unverified: [],
    commands: [],
    stats: { categories: { A: 1 } },
  });
}

test('renderMarkdown ends with exactly one newline, not a blank line at EOF', () => {
  const md = renderMarkdown(sampleReport());
  assert.ok(md.endsWith('\n'), 'report must end with a newline');
  assert.ok(!md.endsWith('\n\n'), 'report must NOT end with a blank line at EOF');
});

test('writeReports writes a report that passes the no-blank-line-at-EOF invariant', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'git-sec-report-'));
  try {
    const { mdPath } = writeReports(sampleReport(), dir);
    const content = fs.readFileSync(mdPath, 'utf8');
    assert.ok(content.endsWith('\n'), 'file ends with newline');
    assert.ok(!content.endsWith('\n\n'), 'no blank line at EOF (git diff --check gate)');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
