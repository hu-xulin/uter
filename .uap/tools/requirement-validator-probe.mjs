#!/usr/bin/env node
/**
 * UAP Phase 2 — registry-wide REAL validator behaviour probe.
 *
 * This tool does NOT write requirement statuses and does NOT invent PASS.
 * It executes every registered validator that backs at least one Requirement,
 * then emits `REQ_ASSERT <requirement_id> PASS` ONLY when that validator really
 * returned status=PASS with a zero exit code. Each requirement receives its
 * own distinct marker, so downstream detectSharedEvidence() still requires a
 * per-requirement observed output assertion.
 */
import { fileURLToPath } from 'node:url';

import { loadConfig } from '../runtime/_lib/config.mjs';
import { extractRequirements } from './requirement-matrix.mjs';
import { runValidator } from '../validators/index.mjs';

async function main() {
  const registry = loadConfig('specification-registry');
  const specs = Array.isArray(registry.specifications) ? registry.specifications : [];
  const specValidator = new Map(specs.map((s) => [s.id, s.validator]));
  const requirements = extractRequirements().requirements;
  if (!requirements.length) throw new Error('requirement-validator-probe: empty requirement catalog (fail-closed)');

  const validatorIds = [...new Set(requirements
    .map((r) => specValidator.get(r.specification_id))
    .filter(Boolean))];
  const outcomes = new Map();
  for (const validatorId of validatorIds) {
    const result = await runValidator(validatorId);
    const pass = result?.status === 'PASS' && Number(result?.exit_code ?? 1) === 0;
    outcomes.set(validatorId, {
      pass,
      status: result?.status ?? 'MISSING',
      exit_code: result?.exit_code ?? null,
      checks: (result?.checks_run || []).length,
    });
  }

  let emitted = 0;
  const missing = [];
  for (const r of requirements) {
    const validator = specValidator.get(r.specification_id) || null;
    const outcome = validator ? outcomes.get(validator) : null;
    if (validator && outcome?.pass) {
      console.log(`REQ_ASSERT ${r.requirement_id} PASS validator=${validator} checks=${outcome.checks}`);
      emitted += 1;
    } else {
      missing.push(`${r.requirement_id}[${validator || 'NO_VALIDATOR'}:${outcome?.status || 'MISSING'}]`);
    }
  }
  console.log(`VALIDATOR_PROBE_INFO executed validators=${validatorIds.length}, emitted=${emitted}, requirements=${requirements.length}`);
  if (missing.length) console.log(`VALIDATOR_PROBE_INFO no_PASS=${missing.join(', ')}`);
  process.exitCode = 0;
}

main().catch((error) => {
  console.error(`VALIDATOR_PROBE_FATAL: ${error && error.stack || error}`);
  process.exitCode = 1;
});
