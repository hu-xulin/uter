import { createHash } from 'node:crypto';

export const RULE_VERSION = '1.0.0';
export const MAX_FILE_BYTES = 64 * 1024 * 1024;
export const MAX_ARCHIVE_ENTRIES = 2000;

const PLACEHOLDER = /(your[_-]?api|your-api-key|your_api_key|changeme|change_me|placeholder|dummy|redacted|xxxx+|example|sample|sk-test|sk-placeholder|test[-_]?key|test[-_]?token)/i;

export const RULES = [
  {
    id: 'UTER-AWS-ACCESS-KEY',
    severity: 'BLOCKER',
    kind: 'aws_access_key',
    pattern: /\b(?:AKIA|ASIA)[A-Z0-9]{16}\b/g,
  },
  {
    id: 'UTER-GITHUB-PAT',
    severity: 'BLOCKER',
    kind: 'github_pat',
    pattern: /\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{36,}\b/g,
  },
  {
    id: 'UTER-GITHUB-FINE-PAT',
    severity: 'BLOCKER',
    kind: 'github_pat',
    pattern: /\bgithub_pat_[A-Za-z0-9_]{60,}\b/g,
  },
  {
    id: 'UTER-OPENAI-KEY',
    severity: 'BLOCKER',
    kind: 'openai_api_key',
    pattern: /\bsk-(?:proj-)?[A-Za-z0-9_-]{20,}\b/g,
  },
  {
    id: 'UTER-ANTHROPIC-KEY',
    severity: 'BLOCKER',
    kind: 'anthropic_api_key',
    pattern: /\bsk-ant-[A-Za-z0-9_-]{20,}\b/g,
  },
  {
    id: 'UTER-GOOGLE-API-KEY',
    severity: 'BLOCKER',
    kind: 'google_api_key',
    pattern: /\bAIza[0-9A-Za-z_-]{35}\b/g,
  },
  {
    id: 'UTER-ALIYUN-AKID',
    severity: 'BLOCKER',
    kind: 'aliyun_access_key',
    pattern: /\bLTAI[A-Za-z0-9]{12,}\b/g,
  },
  {
    id: 'UTER-TENCENT-SECRET-ID',
    severity: 'BLOCKER',
    kind: 'tencent_cloud_key',
    pattern: /\bAKID[A-Za-z0-9]{16,}\b/g,
  },
  {
    id: 'UTER-PRIVATE-KEY-BLOCK',
    severity: 'BLOCKER',
    kind: 'private_key',
    pattern: /-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----/g,
  },
  {
    id: 'UTER-JWT',
    severity: 'MAJOR',
    kind: 'jwt',
    pattern: /\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b/g,
  },
  {
    id: 'UTER-BEARER-TOKEN',
    severity: 'MAJOR',
    kind: 'bearer_token',
    pattern: /\bBearer\s+[A-Za-z0-9._~+/=-]{24,}\b/gi,
  },
  {
    id: 'UTER-DB-DSN',
    severity: 'BLOCKER',
    kind: 'database_dsn',
    pattern: /\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis):\/\/[^\s:'"<>]+:[^\s@'"<>]+@[^\s'"]+/gi,
  },
];

// Only inspect literal assignment values. The old optional-quote capture also
// matched expressions such as strings.TrimSpace(apiKey), creating a high-
// entropy false positive from source code rather than a credential value.
const ASSIGNMENT = /\b(?:api[_-]?key|api[_-]?token|access[_-]?token|refresh[_-]?token|auth[_-]?token|bearer[_-]?token|session[_-]?token|id[_-]?token|oauth[_-]?token|csrf[_-]?token|access[_-]?key[_-]?secret|secret|password|passwd|authorization|private[_-]?key|client[_-]?secret|webhook[_-]?secret)\b\s*[:=]\s*(?:"([^"\r\n]{24,})"|'([^'\r\n]{24,})'|`([^`\r\n]{24,})`|((?=[A-Za-z0-9_+/=-]{24,})(?=[A-Za-z0-9_+/=-]*[0-9_+/=-])[A-Za-z0-9_+/=-]{24,}))/i;

export function sha256(value) {
  return createHash('sha256').update(value).digest('hex');
}

export function redact(value) {
  const raw = String(value ?? '');
  if (!raw) return '<empty>';
  if (/PRIVATE KEY/i.test(raw)) return '<private-key-block-redacted>';
  const prefix = raw.slice(0, Math.min(4, raw.length));
  return `${prefix}…<sha256:${sha256(raw).slice(0, 12)}>`;
}

export function isPlaceholder(value) {
  return PLACEHOLDER.test(String(value ?? ''));
}

export function shannonEntropy(value) {
  const text = String(value ?? '');
  if (!text) return 0;
  const counts = new Map();
  for (const char of text) counts.set(char, (counts.get(char) ?? 0) + 1);
  let entropy = 0;
  for (const count of counts.values()) {
    const p = count / text.length;
    entropy -= p * Math.log2(p);
  }
  return entropy;
}

function lineAt(text, index) {
  let line = 1;
  for (let i = 0; i < index; i += 1) {
    if (text.charCodeAt(i) === 10) line += 1;
  }
  return line;
}

function inlineAllowlist(line) {
  const match = line.match(/git-sec-allow:\s*([^,]+)(?:,\s*owner=([^\s,]+))?(?:,\s*expires=(\d{4}-\d{2}-\d{2}))?/i);
  if (!match) return false;
  const reason = match[1]?.trim();
  const owner = match[2]?.trim();
  const expires = match[3]?.trim();
  if (!reason || !owner || !expires) return false;
  const today = new Date().toISOString().slice(0, 10);
  return expires >= today;
}

function makeFinding({ rule, file, line, value, column }) {
  return {
    rule_id: rule.id,
    severity: rule.severity,
    kind: rule.kind,
    file,
    line,
    column,
    redacted: redact(value),
    fingerprint: sha256(`${file}:${line}:${value}`).slice(0, 24),
  };
}

export function scanText(text, file, startLine = 1) {
  const findings = [];
  const source = String(text ?? '');
  const lines = source.split(/\r?\n/);

  for (const rule of RULES) {
    rule.pattern.lastIndex = 0;
    let match;
    while ((match = rule.pattern.exec(source)) !== null) {
      const value = match[0];
      const line = startLine + lineAt(source, match.index) - 1;
      const lineText = lines[line - startLine] ?? '';
      if (!isPlaceholder(value) && !inlineAllowlist(lineText)) {
        findings.push(makeFinding({
          rule,
          file,
          line,
          value,
          column: match.index - source.lastIndexOf('\n', match.index - 1),
        }));
      }
      if (value.length === 0) rule.pattern.lastIndex += 1;
    }
  }

  for (let i = 0; i < lines.length; i += 1) {
    const lineText = lines[i];
    const match = ASSIGNMENT.exec(lineText);
    const assignedValue = match?.[1] ?? match?.[2] ?? match?.[3] ?? match?.[4];
    if (!assignedValue || isPlaceholder(assignedValue) || inlineAllowlist(lineText)) continue;
    if (shannonEntropy(assignedValue) < 3.6) continue;
    findings.push(makeFinding({
      rule: { id: 'UTER-HIGH-ENTROPY-ASSIGNMENT', severity: 'MAJOR', kind: 'high_entropy' },
      file,
      line: startLine + i,
      value: assignedValue,
      column: lineText.indexOf(assignedValue) + 1,
    }));
  }

  return findings;
}

export function dedupeFindings(findings) {
  const seen = new Set();
  const out = [];
  for (const finding of findings) {
    const key = `${finding.file}:${finding.line}:${finding.rule_id}:${finding.fingerprint}`;
    if (seen.has(key)) continue;
    seen.add(key);
    out.push(finding);
  }
  return out;
}
