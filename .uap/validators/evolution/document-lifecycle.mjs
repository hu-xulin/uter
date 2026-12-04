import fs from 'node:fs';
import path from 'node:path';
import { ROOT, rootPath } from '../../runtime/_lib/paths.mjs';
import { loadAllConfigs, validatorById } from '../../runtime/_lib/config.mjs';
import { validatorResult, finding } from '../../runtime/_lib/contract.mjs';

export const component = 'validators.evolution.document_lifecycle';

const ID = 'evolution.document_lifecycle_integrity';

/**
 * Root files allowed to persist long-term. Everything else at the repository
 * root is a one-off artifact and must move into its classified directory.
 * Keep this list aligned with UAP-09-003 "Uter 落地细则".
 */
const ROOT_WHITELIST = new Set([
  'AGENTS.md', 'CLAUDE.md', 'NOTICE', 'THIRD-PARTY-LICENSES.md', 'VERSION',
  'go.mod', 'go.sum', 'main.go', 'main_docs_test.go', 'makefile',
  'Dockerfile', 'Dockerfile.dev', 'docker-compose.yml', 'docker-compose.dev.yml',
  'docker-compose.multidb.yml', 'build-prod.sh', 'dev-all.sh', 'rebuild-all.sh',
  'uap', '.env.example', '.air.toml', '.golangci.yml', '.gitattributes',
  '.gitignore', '.dockerignore',
]);

const README_RE = /^README(\.[A-Za-z0-9_-]+)?\.md$/;

/** One-off artifacts that must never sit at the repository root. */
const ONEOFF_PATTERNS = [
  { id: 'root_backup', re: /\.bak(-|$)|^_reports$|\.db-rescue/ },
  { id: 'root_report', re: /(REPORT|AUDIT|ANALYSIS|VERIFY|PLAN|TEST)[-_]?.*\.(md|html)$/i },
  { id: 'root_os_junk', re: /^\.DS_Store$|^\.localized$/ },
  { id: 'root_empty_db', re: /^uter\.db$/ },
];

/** Formal assets that must stay trackable (mirrors UAP-10-001 boundary). */
const FORMAL_ASSET_PATHS = [
  '.uap/config/specification-registry.yaml',
  '.uap/evidence',
  '.uap/validators',
  'reports',
  'docs-dev',
  'docs',
  'scripts',
  '.github/workflows',
  'web',
];

/** Runtime/private artifacts that must be ignored. */
const REQUIRED_IGNORE_MARKERS = [
  '*.db.bak-*',
  'uter-bin',
  '.db-rescue',
  '.playwright-cli',
  'runtime-evidence',
];

function readIgnoreRules() {
  const lines = [];
  for (const name of ['.gitignore', 'web/.gitignore', '.dockerignore']) {
    const p = rootPath(name);
    if (!fs.existsSync(p)) continue;
    for (const raw of fs.readFileSync(p, 'utf8').split('\n')) {
      const line = raw.trim();
      if (line && !line.startsWith('#')) lines.push({ file: name, line });
    }
  }
  return lines;
}

function checkRootWhitelist() {
  const entries = fs.readdirSync(ROOT, { withFileTypes: true });
  const violations = [];
  for (const entry of entries) {
    if (entry.isDirectory()) continue;
    const name = entry.name;
    if (name === '.DS_Store' || name === '.localized') {
      violations.push({ name, category: 'root_os_junk' });
      continue;
    }
    if (ROOT_WHITELIST.has(name) || README_RE.test(name)) continue;
    const match = ONEOFF_PATTERNS.find((p) => p.re.test(name));
    if (match) violations.push({ name, category: match.id });
  }
  return {
    ok: violations.length === 0,
    detail: violations.length
      ? `根目录一次性文件 ${violations.length} 项: ${violations.map((v) => `${v.name}(${v.category})`).join(', ')}`
      : `根目录白名单通过 (${entries.filter((e) => !e.isDirectory()).length} 个文件)`,
    violations,
  };
}

function checkIgnoreCoverage() {
  const rules = readIgnoreRules();
  const missing = [];
  const bypassed = [];
  for (const marker of REQUIRED_IGNORE_MARKERS) {
    if (!rules.some((r) => r.line.includes(marker))) missing.push(marker);
  }
  for (const asset of FORMAL_ASSET_PATHS) {
    const exact = new RegExp(`^/?${asset.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}/?$`);
    const hit = rules.find((r) => r.file === '.gitignore' && (exact.test(r.line) || r.line === asset));
    if (hit) bypassed.push(`${asset} <- ${hit.file}:${hit.line}`);
  }
  const ok = missing.length === 0 && bypassed.length === 0;
  return {
    ok,
    detail: ok
      ? `忽略规则覆盖 ${REQUIRED_IGNORE_MARKERS.length}/${REQUIRED_IGNORE_MARKERS.length} 项; 正式资产目录未被整体忽略`
      : `缺失规则 [${missing.join(', ')}]; 正式资产被忽略 [${bypassed.join(', ')}]`,
    missing,
    bypassed,
    rules_checked: rules.length,
  };
}

function checkOfficialDirectories() {
  const missing = FORMAL_ASSET_PATHS.filter((p) => !fs.existsSync(rootPath(p)));
  return {
    ok: missing.length === 0,
    detail: missing.length
      ? `正式目录缺失 ${missing.length} 项: ${missing.join(', ')}`
      : `正式目录 ${FORMAL_ASSET_PATHS.length}/${FORMAL_ASSET_PATHS.length} 项存在`,
    missing,
  };
}

export function health() {
  const declared = validatorById(loadAllConfigs());
  const mapped = declared.has(ID);
  const spec = declared.get(ID);
  const impl = spec?.implementation || '.uap/validators/evolution/document-lifecycle.mjs';
  const implementationPresent = fs.existsSync(path.join(ROOT, impl));
  return {
    component,
    ok: mapped && implementationPresent,
    checks: { validator_registered: mapped, implementation_present: implementationPresent },
    summary: `document-lifecycle validator wiring ok=${mapped && implementationPresent} (does not imply a passing scan)`,
    checked_at: new Date().toISOString(),
  };
}

export const validators = {
  [ID]: async (ctx = {}) => {
    const started = Date.now();
    const configs = ctx.configs || loadAllConfigs();
    const checks = (validatorById(configs).get(ID)?.checks || []).slice();
    const results = [];
    let blocked = false;
    const blockReasons = [];

    try {
      results.push({ name: 'root_directory_whitelist', ...checkRootWhitelist() });
    } catch (err) {
      blocked = true;
      blockReasons.push(`root_directory_whitelist 不可读: ${err.message}`);
    }
    try {
      results.push({ name: 'ignore_rules_coverage', ...checkIgnoreCoverage() });
    } catch (err) {
      blocked = true;
      blockReasons.push(`ignore_rules_coverage 不可读: ${err.message}`);
    }
    try {
      results.push({ name: 'official_directories_present', ...checkOfficialDirectories() });
    } catch (err) {
      blocked = true;
      blockReasons.push(`official_directories_present 不可读: ${err.message}`);
    }

    const findings = [];
    for (const r of results) {
      if (!r.ok) findings.push(finding('BLOCKER', `check.${r.name}`, `${r.name}: ${r.detail}`));
    }
    for (const reason of blockReasons) {
      findings.push(finding('BLOCKER', 'check.not_readable', reason));
    }

    const executed = !blocked;
    const allOk = executed && results.length === 3 && results.every((r) => r.ok);
    const status = blocked ? 'BLOCKED' : (allOk ? 'PASS' : 'FAIL');
    const parts = results.map((r) => `${r.name}=${r.ok ? 'PASS' : 'FAIL'}(${r.detail})`);
    const evidenceRefs = Array.isArray(ctx.evidenceIds) ? ctx.evidenceIds : [];

    return validatorResult({
      validator_id: ID,
      status,
      executed,
      exit_code: blocked ? null : (allOk ? 0 : 1),
      checked_at: new Date().toISOString(),
      evidence_refs: evidenceRefs,
      findings,
      checks_run: checks,
      commands: [],
      summary: [
        `${ID} 真实扫描: ${parts.join('; ')}`,
        blockReasons.length ? `不可执行: ${blockReasons.join('; ')}` : '',
        evidenceRefs.length ? `evidence_refs ${evidenceRefs.length} 个` : 'evidence_refs=[] (ctx.evidenceIds 为空)',
      ].filter(Boolean).join(' | '),
      duration_ms: Date.now() - started,
      block_category: blocked ? 'ENVIRONMENT_UNAVAILABLE' : null,
    });
  },
};
