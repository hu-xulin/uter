import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

import { verifyAuditEvidenceIdentity } from '../workflows/index.mjs'

const root = fileURLToPath(new URL('../..', import.meta.url))
const workflow = readFileSync(join(root, '.github/workflows/ci.yml'), 'utf8')

function stepBlock(name) {
  const marker = `- name: ${name}`
  const start = workflow.indexOf(marker)
  assert.notEqual(start, -1, `workflow step not found: ${name}`)
  const next = workflow.indexOf('\n      - name:', start + marker.length)
  return workflow.slice(start, next === -1 ? workflow.length : next)
}

test('UAP evidence-producing steps run even when an earlier gate fails', () => {
  const names = [
    'Build isolated Uter backend release binary',
    'Start isolated Uter server with disposable SQLite',
    'Open single UAP evidence batch',
    'UAP full audit and current architecture/knowledge index refresh',
    'Generate current UAP build evidence',
    'UAP runtime health',
    'UAP registry and validator execution',
    'UAP complete self-test suite',
    'UAP real code repair and independent regression',
    'UAP isolated database integration and migrations',
    'UAP local payment simulation (no provider calls)',
    'UAP browser E2E and accessibility verification',
    'UAP visual regression verification',
    'UAP security negative tests and secret scan',
    'UAP full requirement traceability verification',
    'Regenerate final UAP reports from current execution',
    'UAP post-audit independent verification',
    'Run authoritative UAP final acceptance closure',
    'Publish authoritative UAP final acceptance status',
    'Enforce UAP governance gate',
  ]

  for (const name of names) {
    assert.match(stepBlock(name), /if: always\(\)/, name)
  }
})

test('visual snapshots run on the Intel macOS platform for which committed baselines exist', () => {
  const start = workflow.indexOf('  uap-governance:')
  const end = workflow.indexOf('\n  ueqe-review:', start)
  assert.notEqual(start, -1)
  assert.notEqual(end, -1)
  const job = workflow.slice(start, end)
  assert.ok(job.includes('runs-on: macos-15-intel'))
  assert.ok(job.includes('test "$arch" = "x86_64"'))
  assert.ok(job.includes('bunx playwright install chromium'))
  assert.ok(!job.includes('playwright install --with-deps'))
  const snapshots = join(root, 'web/e2e/visual/public.spec.ts-snapshots')
  assert.ok(readFileSync(join(snapshots, 'home-desktop-chromium-darwin.png')).length > 0)
})

test('post-audit independent verification runs after current reports and is required by acceptance', () => {
  const reportIndex = workflow.indexOf('- name: Regenerate final UAP reports from current execution')
  const postAuditIndex = workflow.indexOf('- name: UAP post-audit independent verification')
  const acceptIndex = workflow.indexOf('- name: Run authoritative UAP final acceptance closure')
  assert.ok(reportIndex >= 0 && postAuditIndex > reportIndex && acceptIndex > postAuditIndex)
  const postAudit = stepBlock('UAP post-audit independent verification')
  assert.match(postAudit, /continue-on-error: true/)
  assert.ok(postAudit.includes('node --test .uap/tests/independent-verification.test.mjs'))
  const accept = stepBlock('Run authoritative UAP final acceptance closure')
  assert.ok(accept.includes('UAP_POST_AUDIT_VERIFY_OUTCOME:'))
  const gate = stepBlock('Enforce UAP governance gate')
  assert.ok(gate.includes('UAP_POST_AUDIT_VERIFY_OUTCOME:'))
  assert.ok(gate.includes('test "$UAP_POST_AUDIT_VERIFY_OUTCOME" = success'))
})

test('isolated server startup is conditional on a successful release binary build', () => {
  assert.match(
    stepBlock('Start isolated Uter server with disposable SQLite'),
    /if: always\(\) && steps\.uap_backend_build\.outcome == 'success'/
  )
})

test('the final gate fails closed when required UAP prerequisites are skipped', () => {
  const gate = stepBlock('Enforce UAP governance gate')
  for (const name of [
    'UAP_BACKEND_BUILD_OUTCOME',
    'UAP_SERVER_OUTCOME',
    'UAP_BATCH_OUTCOME',
  ]) {
    assert.ok(gate.includes(`${name}:`), `${name} must be reported`)
    assert.ok(
      gate.includes(`test "$${name}" = success`),
      `${name} must be required for a passing gate`
    )
  }
})

test('CI publishes the canonical UDS gate evidence and TAP failure identities', () => {
  assert.ok(workflow.includes("read('docs/design-system/GATE-EVIDENCE.json')"))
  assert.match(workflow, /^\s+docs\/design-system\/GATE-EVIDENCE\.json$/m)
  assert.ok(workflow.includes('report.failed_tests ?? []'))
})


test('full audit rebuilds execution-bound reports instead of reusing the prior defect registry', () => {
  const workflowSource = readFileSync(join(root, '.uap/workflows/index.mjs'), 'utf8')
  const cliSource = readFileSync(join(root, '.uap/bin/uap.mjs'), 'utf8')
  const knip = readFileSync(join(root, 'web/knip.jsonc'), 'utf8')
  assert.match(workflowSource, /args:\s*\['\.uap\/bin\/uap\.mjs',\s*'audit'\]/)
  assert.match(workflowSource, /verifyAuditEvidenceIdentity\(reports, expectedExecution, auditStartedAt\)/)
  assert.match(cliSource, /writeJSON\(reportPath\('AUDIT-REPORT\.json'\), bindExecution\(/)
  assert.match(cliSource, /writeJSON\(reportPath\('FINANCIAL-INTEGRITY\.json'\), bindExecution\(/)
  assert.match(cliSource, /writeJSON\(FILES\.defects, bindExecution\(/)
  assert.ok(knip.includes('"check_legal_pages.mjs"'))
})

test('audit report set must be fresh and bound to one current execution', () => {
  const expected = {
    execution_id: 'UAP-EXEC-CURRENT',
    git_head: 'a'.repeat(40),
    worktree_fingerprint: 'b'.repeat(64),
    environment_fingerprint: 'c'.repeat(64),
  }
  const generatedAt = '2026-11-29T01:00:00.000Z'
  const makeReport = () => ({ ...expected, generated_at: generatedAt })
  const reports = {
    audit: makeReport(),
    financial: { ...makeReport(), simulated_only: true },
    validation: makeReport(),
    defects: makeReport(),
  }
  assert.equal(verifyAuditEvidenceIdentity(reports, expected, '2026-11-29T00:59:59.000Z').ok, true)

  const stale = structuredClone(reports)
  stale.audit.execution_id = 'UAP-EXEC-OLD'
  assert.equal(verifyAuditEvidenceIdentity(stale, expected, '2026-11-29T00:59:59.000Z').ok, false)

  const oldTimestamp = structuredClone(reports)
  oldTimestamp.defects.generated_at = '2026-11-28T23:59:00.000Z'
  assert.equal(verifyAuditEvidenceIdentity(oldTimestamp, expected, '2026-11-29T00:59:59.000Z').ok, false)

  const realPayment = structuredClone(reports)
  realPayment.financial.simulated_only = false
  assert.equal(verifyAuditEvidenceIdentity(realPayment, expected, '2026-11-29T00:59:59.000Z').ok, false)
})

test('build and self-test evidence precede the full audit and validator execution', () => {
  const positions = [
    'Open single UAP evidence batch',
    'Generate current UAP build evidence',
    'UAP complete self-test suite',
    'UAP full audit and current architecture/knowledge index refresh',
    'UAP registry and validator execution',
  ].map((name) => workflow.indexOf(`- name: ${name}`))

  assert.ok(positions.every((position) => position >= 0), 'all evidence steps must exist')
  assert.ok(
    positions.every((position, index) => index === 0 || positions[index - 1] < position),
    `expected batch < build < self-test < full audit < validate, got ${positions.join(' < ')}`
  )

  const audit = stepBlock('UAP full audit and current architecture/knowledge index refresh')
  assert.ok(audit.includes('H5_BASE_URL: http://127.0.0.1:3000'))
  assert.ok(audit.includes('UTER_RELEASE_BINARY: ${{ runner.temp }}/uter-bin'))
  assert.match(audit, /run: node \.uap\/bin\/uap\.mjs workflow run uap-full-audit/)
})

test('CI packages raw Playwright JSON reports with the UAP evidence artifact', () => {
  const upload = stepBlock('Upload UAP evidence reports')
  for (const report of [
    'web/.visual-e2e/report.json',
    'web/.axe-e2e/report.json',
    'web/.business-e2e/report.json',
  ]) {
    assert.ok(upload.includes(report), `missing raw browser evidence: ${report}`)
  }
})

