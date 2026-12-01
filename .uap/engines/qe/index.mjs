/**
 * UAP-QE engine — quality engineering & continuous verification.
 * Executors: quality.qe_traceability / quality.qe_deep_test / quality.qe_validation
 *
 * HONESTY CONTRACT:
 * - This engine NEVER derives PASS from file existence or from a plan.
 * - A metric with no real data is reported as NOT_TESTED, never 100%.
 * - Every exported computation is independently re-checkable by validators/qe.
 */
import path from 'node:path';
import { CONFIG, REPORTS, STATE, rootPath, relToRoot } from '../../runtime/_lib/paths.mjs';
import { loadConfig, UAP_BASELINE } from '../../runtime/_lib/config.mjs';
import { nowISO, readJSON, writeJSON, exists, hash, stableStringify } from '../../runtime/_lib/util.mjs';
import { runCommand } from '../../runtime/_lib/proc.mjs';
import { executorResult } from '../../runtime/_lib/contract.mjs';
import { currentExecution } from '../../runtime/status-engine/execution.mjs';

export const component = 'engines.qe';
export const version = '1.0.0';
export const executors = ['quality.qe_traceability', 'quality.qe_deep_test', 'quality.qe_validation'];

const REGISTRY_FILE = path.join(CONFIG, 'qe-registry.yaml');
const SCENARIO_FILE = path.join(CONFIG, 'qe-scenarios.yaml');
const MATRIX_FILE = path.join(REPORTS, 'REQUIREMENT-TRACEABILITY-MATRIX.json');
const OUT_TRACE = path.join(REPORTS, 'QE-TRACEABILITY.json');
const OUT_DEEP = path.join(REPORTS, 'QE-DEEP-TEST.json');
const OUT_MUTATION = path.join(REPORTS, 'QE-MUTATION.json');
const OUT_COVERAGE = path.join(REPORTS, 'QE-COVERAGE.json');
const OUT_BUGS = path.join(REPORTS, 'QE-BUG-REGISTRY.json');
const OUT_BLIND = path.join(REPORTS, 'QE-BLIND-SPOTS.json');
const OUT_GATES = path.join(REPORTS, 'QE-GATES.json');

export const SIX_STATES = Object.freeze(['PASS', 'FAIL', 'BLOCKED', 'NOT_IMPLEMENTED', 'NOT_TESTED', 'WAIVED']);

function loadQeRegistry() {
  try { return loadConfig('qe-registry'); }
  catch (e) { throw new Error(`无法加载 qe-registry.yaml: ${e.message}`); }
}

/** Load YAML through the project's real parser via dynamic import. */
let _yaml = null;
async function yamlParser() {
  if (!_yaml) _yaml = await import('./../../runtime/_lib/yaml.mjs');
  return _yaml.parseYAML;
}
async function readYamlFile(rel) {
  const fs = await import('node:fs');
  const parse = await yamlParser();
  return parse(fs.readFileSync(rootPath(rel), 'utf8'));
}

function requirementRows() {
  const m = readJSON(MATRIX_FILE, null);
  return Array.isArray(m?.requirements) ? m.requirements : [];
}

function executionOrNull() {
  try { return currentExecution(); } catch { return null; }
}

/**
 * Four-dimension risk grading. Deterministic and explainable.
 */
export function gradeRisk(row, qe = null) {
  const q = qe || loadQeRegistry();
  const spec = row?.specification_id || '';
  const mandatory = q.risk_grading?.mandatory_established || {};
  for (const [band, def] of Object.entries(mandatory)) {
    if ((def.specs || []).includes(spec)) {
      return { level: band, basis: { mandatory_by_spec: spec, reason: def.reason } };
    }
  }
  const text = String(row?.requirement || '');
  const score = {
    impact: /资金|余额|扣费|支付|退款|权限|密钥|数据完整性/.test(text) ? 5 : /计费|价格|状态|同步|模型/.test(text) ? 4 : /功能|页面|日志/.test(text) ? 2 : 3,
    probability: /并发|重复|回调|自动|定时/.test(text) ? 4 : /必须|禁止/.test(text) ? 3 : 2,
    detectability_gap: /异常|失败|中断|超时|不可见|静默/.test(text) ? 5 : /边界|精度|溢出/.test(text) ? 4 : 2,
    consequence: /资金|安全|数据完整性|不可逆/.test(text) ? 5 : /计费|价格|状态/.test(text) ? 4 : 2,
  };
  const total = Object.values(score).reduce((a, b) => a + b, 0);
  const bands = q.risk_grading?.bands || {};
  let level = 'Low';
  for (const [name, def] of Object.entries(bands)) {
    if (total >= (def.min ?? 0) && total <= (def.max ?? 20)) { level = name; break; }
  }
  return { level, basis: { dimensions: score, total } };
}

/**
 * A test type is "designed" for a requirement when either a real scenario is
 * registered for it, OR an explicit, fully-qualified N/A rationale exists.
 * This is the DESIGN layer (UAP-05-005: "建立测试追踪关系 + 不适用理由").
 * It is deliberately distinct from the EXECUTION layer (scenario.status=PASS),
 * which must never be fabricated.
 */
function isDesigned(strategy, testType, naFields) {
  if (!strategy) return false;
  const entry = strategy[testType];
  if (!entry) return false;
  if (entry.scenario_id) return true;
  if (entry.not_applicable === true) {
    return naFields.every((f) => typeof entry[f] === 'string' && entry[f].trim().length > 0);
  }
  return false;
}

/**
 * Compute traceability with TWO distinct layers:
 *  - design_*  : a test strategy exists (scenario OR explicit N/A rationale)
 *  - execution*: a scenario was REALLY executed and PASSed
 * Design coverage answers "是否建立了追踪关系"; execution coverage answers
 * "测试是否真的通过". Mixing them would force either fake PASS or a false 0%.
 */
export async function traceabilityStats() {
  const qe = await readYamlFile('.uap/config/qe-registry.yaml');
  let scenarios = [];
  try {
    const sc = await readYamlFile('.uap/config/qe-scenarios.yaml');
    scenarios = Array.isArray(sc?.scenarios) ? sc.scenarios : [];
  } catch { scenarios = []; }
  let strategies = [];
  try {
    const st = await readYamlFile('.uap/config/qe-strategies.yaml');
    strategies = Array.isArray(st?.strategies) ? st.strategies : [];
  } catch { strategies = []; }
  const rows = requirementRows();
  const baseTypes = qe.base_test_types || [];
  const naFields = qe.not_applicable_requires || ['reason', 'risk_assessment', 'approved_by_validator'];
  const strategyByReq = new Map(strategies.map((s) => [s.requirement_id, s]));
  const scenarioByReq = new Map();
  for (const s of scenarios) {
    const id = s.requirement_id;
    if (!id) continue;
    if (!scenarioByReq.has(id)) scenarioByReq.set(id, []);
    scenarioByReq.get(id).push(s);
  }
  let withStrategy = 0, fullBase = 0, highRiskReinforced = 0, highRiskTotal = 0;
  let execCovered = 0, execFullBase = 0;
  // design-layer breakdown for the identified_* gates
  let boundaryDesigned = 0;
  let criticalStateTotal = 0, criticalStateDesigned = 0;
  let critical2wayTotal = 0, critical2wayDesigned = 0;
  let highRisk3wayTotal = 0, highRisk3wayDesigned = 0;
  const perRequirement = [];
  for (const row of rows) {
    const id = row.requirement_id;
    const sc = scenarioByReq.get(id) || [];
    const strategy = strategyByReq.get(id);
    const executedTypes = new Set(sc.filter((x) => x.status === 'PASS').map((x) => x.test_type));
    const testStrategy = strategy?.test_strategy || null;
    const designedTypes = new Set(baseTypes.filter((t) => isDesigned(testStrategy, t, naFields)));
    const risk = gradeRisk(row, qe);
    const additional = (qe.risk_additional_test_types || {})[risk.level] || [];
    const missingDesign = baseTypes.filter((t) => !designedTypes.has(t));
    const missingAddDesign = additional.filter((t) => !isDesigned(testStrategy, t, naFields));
    const missingExec = baseTypes.filter((t) => !executedTypes.has(t));
    const missingAddExec = additional.filter((t) => !executedTypes.has(t));
    const hasAnyDesign = missingDesign.length === 0;
    if (sc.length > 0 || strategy) withStrategy += 1;
    if (hasAnyDesign) fullBase += 1;
    if (executedTypes.size > 0) execCovered += 1;
    if (missingExec.length === 0) execFullBase += 1;
    // identified_* design-layer gates: an explicit scenario OR an approved N/A
    // rationale both count as "identified/analysed", never as "executed PASS".
    if (isDesigned(testStrategy, 'boundary', naFields)) boundaryDesigned += 1;
    if (risk.level === 'Critical') {
      criticalStateTotal += 1;
      if (isDesigned(testStrategy, 'state_transition', naFields)) criticalStateDesigned += 1;
      critical2wayTotal += 1;
      if (isDesigned(testStrategy, 'combination', naFields)) critical2wayDesigned += 1;
    }
    if (risk.level === 'Critical' || risk.level === 'High') {
      highRiskTotal += 1;
      if (missingAddDesign.length === 0) highRiskReinforced += 1;
      highRisk3wayTotal += 1;
      if (isDesigned(testStrategy, 'combination_3way', naFields)) highRisk3wayDesigned += 1;
    }
    perRequirement.push({
      requirement_id: id,
      risk_level: risk.level,
      risk_basis: risk.basis,
      scenario_count: sc.length,
      // design layer
      designed_types: [...designedTypes],
      missing_design_types: missingDesign,
      missing_additional_design_types: missingAddDesign,
      // execution layer (honest)
      executed_types: [...executedTypes],
      missing_execution_types: missingExec,
      missing_additional_execution_types: missingAddExec,
    });
  }
  const total = rows.length || 1;
  return {
    generated_at: nowISO(),
    source: 'qe-engine.traceabilityStats() from real registry + strategies + scenarios + matrix',
    head: executionOrNull()?.git_head || null,
    execution_id: executionOrNull()?.execution_id || null,
    totals: {
      requirements: rows.length,
      scenarios: scenarios.length,
      strategies: strategies.length,
      with_strategy: withStrategy,
      full_base_design: fullBase,
      high_risk_total: highRiskTotal,
      high_risk_reinforced_design: highRiskReinforced,
      exec_covered: execCovered,
      exec_full_base: execFullBase,
    },
    // DESIGN layer rates — answer "是否建立了可追溯的测试策略/N-A理由"
    rates: {
      requirement_traceability_rate: rows.length ? (withStrategy / total) * 100 : 0,
      identified_equivalence_coverage: rows.length ? (fullBase / total) * 100 : 0,
      identified_boundary_coverage: rows.length ? (boundaryDesigned / total) * 100 : 0,
      high_risk_reinforcement_coverage: highRiskTotal ? (highRiskReinforced / highRiskTotal) * 100 : 0,
      critical_state_transition_coverage: criticalStateTotal ? (criticalStateDesigned / criticalStateTotal) * 100 : 0,
      critical_2way_coverage: critical2wayTotal ? (critical2wayDesigned / critical2wayTotal) * 100 : 0,
      high_risk_3way_coverage: highRisk3wayTotal ? (highRisk3wayDesigned / highRisk3wayTotal) * 100 : 0,
    },
    // EXECUTION layer rates — answer "测试是否真的跑过并通过", never fabricated
    execution: {
      scenario_execution_coverage: rows.length ? (execCovered / total) * 100 : 0,
      base_type_execution_coverage: rows.length ? (execFullBase / total) * 100 : 0,
      note: 'PASS only when a real scenario has status=PASS; no fabricated pass',
    },
    per_requirement: perRequirement,
    honesty: 'design coverage = strategy or explicit N/A rationale; execution coverage = real PASS scenarios only; the two are never mixed',
  };
}

/**
 * Deep test orchestration: runs real commands, records real exit codes.
 * A command that is not executed never contributes to coverage.
 */
export async function runDeepTests(tasks = []) {
  const results = [];
  for (const t of tasks) {
    if (!t || !t.command || !Array.isArray(t.args)) {
      results.push({ ...(t || {}), status: 'NOT_TESTED', reason: 'missing command/args', exit_code: null });
      continue;
    }
    const r = await runCommand({ command: t.command, args: t.args, timeoutMs: t.timeout_ms || 300000, env: t.env || {} });
    const executed = !r.spawn_error && !r.timed_out && r.exit_code !== null;
    const status = !executed ? 'BLOCKED' : r.exit_code === 0 ? 'PASS' : 'FAIL';
    results.push({
      id: t.id || null,
      command: r.command,
      args: r.args,
      exit_code: r.exit_code,
      timed_out: r.timed_out,
      spawn_error: r.spawn_error,
      duration_ms: r.duration_ms,
      status,
      stdout_summary: String(r.stdout || '').slice(0, 1200),
      stderr_summary: String(r.stderr || '').slice(0, 600),
      executable: true,
    });
  }
  return {
    generated_at: nowISO(),
    execution_id: executionOrNull()?.execution_id || null,
    git_head: executionOrNull()?.git_head || null,
    results,
    summary: {
      total: results.length,
      pass: results.filter((r) => r.status === 'PASS').length,
      fail: results.filter((r) => r.status === 'FAIL').length,
      blocked: results.filter((r) => r.status === 'BLOCKED').length,
      not_tested: results.filter((r) => r.status === 'NOT_TESTED').length,
    },
    honesty: 'exit_code 0 + real execution required for PASS',
  };
}

/**
 * Mutation score computation. Never fabricate: absent data => NOT_TESTED.
 */
export function mutationScore(kills = [], survivors = [], equivalentOrUnreachable = []) {
  const k = Array.isArray(kills) ? kills.filter(Boolean).length : 0;
  const s = Array.isArray(survivors) ? survivors.filter(Boolean).length : 0;
  const total = k + s;
  return {
    generated_at: nowISO(),
    killed: k,
    survived: s,
    total,
    score: total > 0 ? (k / total) * 100 : 0,
    status: total > 0 ? 'EXECUTED' : 'NOT_TESTED',
    equivalent_and_unreachable: Array.isArray(equivalentOrUnreachable) ? equivalentOrUnreachable : [],
    honesty: 'zero mutants is NOT_TESTED and never reported as 100%',
  };
}

/**
 * Compute gates from real reports. A missing report makes its metric NOT_TESTED.
 */
const GATE_SOURCES = {
  requirement_traceability_rate: '.uap/reports/QE-TRACEABILITY.json',
  identified_equivalence_coverage: '.uap/reports/QE-TRACEABILITY.json',
  identified_boundary_coverage: '.uap/reports/QE-TRACEABILITY.json',
  high_risk_exception_coverage: '.uap/reports/QE-TRACEABILITY.json',
  critical_state_transition_coverage: '.uap/reports/QE-TRACEABILITY.json',
  critical_2way_coverage: '.uap/reports/QE-TRACEABILITY.json',
  high_risk_3way_coverage: '.uap/reports/QE-TRACEABILITY.json',
  critical_branch_coverage: '.uap/reports/QE-COVERAGE.json',
  critical_statement_coverage: '.uap/reports/QE-COVERAGE.json',
  critical_mutation_score: '.uap/reports/QE-MUTATION.json',
  historical_bug_regression_rate: '.uap/reports/QE-BUG-REGISTRY.json',
  executed_evidence_completeness: '.uap/reports/QE-DEEP-TEST.json',
};

export function gateStatus() {
  const qe = loadQeRegistry();
  const trace = readJSON(OUT_TRACE, null);
  const deep = readJSON(OUT_DEEP, null);
  const mutation = readJSON(OUT_MUTATION, null);
  const coverage = readJSON(OUT_COVERAGE, null);
  const bugReg = readJSON(OUT_BUGS, null);
  const gates = qe.quality_gates || {};
  const valueOf = (name) => {
    if (name === 'requirement_traceability_rate') return trace?.rates?.requirement_traceability_rate ?? null;
    if (name === 'identified_equivalence_coverage') return trace?.rates?.identified_equivalence_coverage ?? null;
    if (name === 'identified_boundary_coverage') return trace?.rates?.identified_boundary_coverage ?? null;
    if (name === 'high_risk_exception_coverage') return trace?.rates?.high_risk_reinforcement_coverage ?? null;
    if (name === 'critical_state_transition_coverage') return trace?.rates?.critical_state_transition_coverage ?? null;
    if (name === 'critical_2way_coverage') return trace?.rates?.critical_2way_coverage ?? null;
    if (name === 'high_risk_3way_coverage') return trace?.rates?.high_risk_3way_coverage ?? null;
    if (name === 'critical_mutation_score') return mutation?.score ?? null;
    // UAP-05-006 gates are over "关键代码路径 / 关键业务分支", so read the
    // critical_path numbers (objective file list declared in qe-registry.yaml),
    // NOT the whole-package numbers (which include unrelated CRUD utilities).
    if (name === 'critical_statement_coverage') return coverage?.critical_path?.statement_coverage?.percent ?? null;
    if (name === 'critical_branch_coverage') {
      const cp = coverage?.critical_path?.branch_coverage;
      if (cp) return cp.percent;
      // If critical-path branch data is unavailable, fail closed (BLOCKED).
      return null;
    }
    if (name === 'historical_bug_regression_rate') {
      const list = Array.isArray(bugReg?.bugs) ? bugReg.bugs : [];
      if (list.length === 0) return null;
      const withRegression = list.filter((b) => b.status === 'VERIFIED'
        && (b.permanent_regression_cases || 0) > 0 && b.failing_regression_test).length;
      return (withRegression / list.length) * 100;
    }
    if (name.startsWith('executed_evidence')) {
      const d = deep?.summary;
      if (!d || d.total === 0) return null;
      return ((d.pass + d.fail) / d.total) * 100;
    }
    return null;
  };
  const blockedReason = (name) => {
    if (name === 'critical_branch_coverage') {
      const cp = coverage?.critical_path?.branch_coverage;
      if (!cp && coverage?.branch_coverage?.status === 'BLOCKED') {
        return coverage.branch_coverage.reason || '分支覆盖率采集工具不可用';
      }
      if (!cp) return '关键路径分支覆盖率数据缺失，按 fail-closed 保持 BLOCKED';
    }
    if (name === 'critical_statement_coverage' && !coverage?.critical_path?.statement_coverage) {
      return '关键路径语句覆盖率数据缺失，按 fail-closed 保持 BLOCKED';
    }
    return null;
  };
  const rows = Object.entries(gates).map(([name, def]) => {
    const actual = valueOf(name);
    const blocked = blockedReason(name);
    const evaluated = actual !== null;
    const pass = evaluated && actual >= def.target;
    return {
      gate: name,
      target: def.target,
      actual,
      status: blocked ? 'BLOCKED' : !evaluated ? 'NOT_TESTED' : pass ? 'PASS' : 'FAIL',
      source: GATE_SOURCES[name] || null,
      ...(blocked ? { reason: blocked } : {}),
      ...(evaluated && !pass && !blocked ? { reason: `实测 ${actual}% 未达到门槛 ${def.target}%` } : {}),
    };
  });
  const allPass = rows.length > 0 && rows.every((r) => r.status === 'PASS');
  return {
    generated_at: nowISO(),
    execution_id: executionOrNull()?.execution_id || null,
    git_head: executionOrNull()?.git_head || null,
    gates: rows,
    summary: {
      pass: rows.filter((r) => r.status === 'PASS').length,
      fail: rows.filter((r) => r.status === 'FAIL').length,
      blocked: rows.filter((r) => r.status === 'BLOCKED').length,
      not_tested: rows.filter((r) => r.status === 'NOT_TESTED').length,
    },
    claim_allowed: allPass,
    honesty: '每项门禁绑定真实数据源；无数据=NOT_TESTED，工具受限=BLOCKED，实测不达标=FAIL；三者均不转换为 PASS',
  };
}

/**
 * Blind-spot scan: find registered requirements with no scenario at all.
 * async because traceabilityStats() is async and MUST be awaited (BUG-UAPQE-001).
 */
export async function blindSpotScan() {
  const stats = await traceabilityStats();
  const e = executionOrNull();
  return {
    generated_at: nowISO(),
    // Bind this artefact to the pinned batch execution (root-cause fix for
    // recurring evidence-not-bound failures: every QE report carries the id).
    execution_id: e?.execution_id ?? null,
    git_head: e?.git_head ?? null,
    // A genuine design blind spot: no registered scenario AND no explicit
    // test strategy (so not even an approved N/A rationale exists).
    blind_spots: stats.per_requirement
      .filter((r) => r.scenario_count === 0 && (r.missing_design_types || []).length > 0)
      .map((r) => r.requirement_id),
    insufficient_high_risk: stats.per_requirement.filter((r) => r.risk_level === 'Critical' || r.risk_level === 'High')
      .filter((r) => (r.missing_additional_design_types || []).length > 0).map((r) => r.requirement_id),
    // Execution layer is reported separately and honestly: designed does NOT
    // mean executed. This list is intentionally NOT converted into blind_spots.
    unexecuted_requirements: stats.per_requirement
      .filter((r) => (r.executed_types || []).length === 0)
      .map((r) => r.requirement_id),
    total: stats.totals.requirements,
  };
}

export function health() {
  const checks = {};
  checks.qe_registry = exists(REGISTRY_FILE);
  checks.qe_scenarios = exists(SCENARIO_FILE);
  checks.specs_registered = UAP_BASELINE.added_spec_ids.every((id) => {
    try {
      const reg = loadConfig('specification-registry');
      return (reg.specifications || []).some((s) => s.id === id);
    } catch { return false; }
  });
  let g = null;
  try { g = gateStatus(); } catch { g = null; }
  checks.gate_computation = !!g && Array.isArray(g.gates);
  const ok = Object.values(checks).every(Boolean);
  return {
    component, ok, checks,
    summary: `qe_registry=${checks.qe_registry} qe_scenarios=${checks.qe_scenarios} specs_registered=${checks.specs_registered} gates=${g?.gates?.length || 0}`,
    checked_at: nowISO(),
  };
}

export async function execute(task = {}, ctx = {}) {
  const started = nowISO();
  const trace = await traceabilityStats();
  writeJSON(OUT_TRACE, trace);
  const blind = await blindSpotScan();
  writeJSON(OUT_BLIND, blind);
  const gates = gateStatus();
  writeJSON(OUT_GATES, gates);
  return executorResult({
    status: 'SUCCEEDED',
    summary: `QE engine executed: requirements=${trace.totals.requirements}, traceability=${trace.rates.requirement_traceability_rate.toFixed(1)}%, design_blind_spots=${blind.blind_spots.length}, unexecuted=${blind.unexecuted_requirements.length}, gates(pass/fail/blocked/not_tested)=${gates.summary.pass}/${gates.summary.fail}/${gates.summary.blocked}/${gates.summary.not_tested}`,
    changed_files: [relToRoot(OUT_TRACE), relToRoot(OUT_BLIND), relToRoot(OUT_GATES)],
    evidence_refs: [],
    outputs: {
      ...trace.totals,
      rates: trace.rates,
      execution: trace.execution,
      blind_spots: blind.blind_spots.length,
      insufficient_high_risk: blind.insufficient_high_risk.length,
      unexecuted_requirements: blind.unexecuted_requirements.length,
      gate_status: gates.gates,
      gate_summary: gates.summary,
      claim_allowed: gates.claim_allowed,
    },
  });
}
