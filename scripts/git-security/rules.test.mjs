import assert from 'node:assert/strict';
import test from 'node:test';

import { scanText } from './rules.mjs';

const assignmentFindings = (source) => scanText(source, 'fixture.go')
  .filter((finding) => finding.rule_id === 'UTER-HIGH-ENTROPY-ASSIGNMENT');

test('does not classify key normalization expressions as embedded credentials', () => {
  assert.deepEqual(
    assignmentFindings('apiKey = strings.TrimSpace(apiKey)\n'),
    [],
  );
});

test('detects quoted high-entropy credential literals', () => {
  const secret = ['a1B2c3D4e5F6g7H8', 'i9J0k1L2m3N4o5P6'].join('');
  assert.equal(assignmentFindings(`apiKey = "${secret}"\n`).length, 1);
});

test('detects unquoted high-entropy credential literals', () => {
  const secret = ['a1B2c3D4e5F6g7H8', 'i9J0k1L2m3N4o5P6'].join('');
  assert.equal(assignmentFindings(`client_secret: ${secret}\n`).length, 1);
});

test('does not flag a low-entropy placeholder literal', () => {
  assert.deepEqual(assignmentFindings('password = "changeme-changeme-changeme"\n'), []);
});

test('does not treat design tokens, translation keys or function calls as credentials', () => {
  const source = [
    'data-token="--ds-color-chart-1"',
    'common.invalid_token: "Ce jeton n\'est pas valide."',
    'credentials.AccessKeySecret = decryptStoredChannelProviderSecret(option)',
  ].join('\n');
  assert.deepEqual(assignmentFindings(source), []);
});
