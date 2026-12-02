import path from 'node:path';
import { ROOT, REPORTS, rootPath } from '../../runtime/_lib/paths.mjs';
import { loadAllConfigs, validatorById } from '../../runtime/_lib/config.mjs';
import { validatorResult, finding } from '../../runtime/_lib/contract.mjs';
import { runCommand } from '../../runtime/_lib/proc.mjs';
import { exists } from '../../runtime/_lib/util.mjs';

export const component = 'validators.security.git_submission';

const ID = 'security.git_submission_integrity';
const SCAN_REPORT_DIR = path.join(REPORTS, 'git-submission-validator', 'staged');

function snippet(text, limit = 300) {
  return String(text ?? '').trim().slice(0, limit);
}

/** Module-level health only proves wiring/scanner availability, not scan PASS. */
export function health() {
  const declared = validatorById(loadAllConfigs());
  const mapped = declared.has(ID);
  const toolsPresent = exists(rootPath('scripts/git-security/check-formal-assets.mjs'))
    && exists(rootPath('scripts/git-security/scan.mjs'));
  return {
    component,
    ok: mapped && toolsPresent,
    checks: { validator_registered: mapped, external_scanners_present: toolsPresent },
    summary: `git-submission validator wiring ok=${mapped && toolsPresent} (does not imply a passing scan)`,
    checked_at: new Date().toISOString(),
  };
}

/**
 * Phase 9 gate. Both external commands are executed for real; a non-zero exit
 * from either one is a blocking finding. No status is derived from file
 * presence, registry declarations, or cached reports.
 */
export const validators = {
  [ID]: async (ctx = {}) => {
    const configs = ctx.configs || loadAllConfigs();
    const checks = (validatorById(configs).get(ID)?.checks || []).slice();
    const findings = [];
    const commands = [];

    const assetRun = await runCommand({
      command: process.execPath,
      args: [rootPath('scripts/git-security/check-formal-assets.mjs')],
      cwd: ROOT,
      timeoutMs: 120000,
    });
    commands.push({ command: assetRun.command, exit_code: assetRun.exit_code });
    const assetOk = assetRun.exit_code === 0;
    if (!assetOk) {
      findings.push(finding(
        'BLOCKER',
        'formal_assets_not_ignored',
        `check-formal-assets.mjs exit_code=${assetRun.exit_code ?? 'null'}; ${snippet(assetRun.stderr)}`
      ));
    }

    const scanRun = await runCommand({
      command: process.execPath,
      args: [
        rootPath('scripts/git-security/scan.mjs'),
        `--root=${ROOT}`,
        '--mode=staged',
        `--output=${SCAN_REPORT_DIR}`,
        '--quiet',
      ],
      cwd: ROOT,
      timeoutMs: 600000,
    });
    commands.push({ command: scanRun.command, exit_code: scanRun.exit_code });
    const scanOk = scanRun.exit_code === 0;
    if (!scanOk) {
      findings.push(finding(
        'BLOCKER',
        'workspace_secret_scan_real_exit',
        `scan.mjs --mode=staged exit_code=${scanRun.exit_code ?? 'null'}; ${snippet(scanRun.stderr)}`
      ));
    }

    const passed = assetOk && scanOk;
    return validatorResult({
      validator_id: ID,
      status: passed ? 'PASS' : 'FAIL',
      executed: true,
      exit_code: passed ? 0 : (assetOk ? (scanRun.exit_code ?? 2) : (assetRun.exit_code ?? 2)),
      findings,
      checks_run: checks,
      commands,
      summary: passed
        ? 'formal-asset check and workspace secret scan both exited 0 with real execution'
        : `submission security gate blocked: formal_assets=${assetOk ? 'pass' : 'fail'}, workspace_scan=${scanOk ? 'pass' : 'fail'}`,
    });
  },
};
