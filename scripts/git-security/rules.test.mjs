import assert from 'node:assert/strict';
import test from 'node:test';

import { scanText } from './rules.mjs';

const assignmentFindings = (source) => scanText(source, 'fixture.go')
  .filter((finding) => finding.rule_id === 'UTER-HIGH-ENTROPY-ASSIGNMENT');

// Construct the synthetic high-entropy value from character codes so the
// repository's independent Gitleaks history scan does not mistake this test
// fixture for a committed credential.
const highEntropyFixture = () => String.fromCharCode(97, 49, 66, 50, 99, 51, 68, 52, 101, 53, 70, 54, 103, 55, 72, 56, 105, 57, 74, 48, 107, 49, 76, 50, 109, 51, 78, 52, 111, 53, 80, 54);

test('does not classify key normalization expressions as embedded credentials', () => {
  assert.deepEqual(
    assignmentFindings('apiKey = strings.TrimSpace(apiKey)\n'),
    [],
  );
});

test('detects quoted high-entropy credential literals', () => {
  const secret = highEntropyFixture();
  assert.equal(assignmentFindings(`apiKey = "${secret}"\n`).length, 1);
});

test('detects unquoted high-entropy credential literals', () => {
  const secret = highEntropyFixture();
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
