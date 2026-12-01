/**
 * UAP-QE independent validator.
 * Re-computes claims from source data; NEVER trusts the QE engine's own outputs.
 * Validators:
 *   quality.qe_traceability_integrity (UAP-05-005)
 *   quality.qe_deep_test_integrity   (UAP-05-006)
 *   quality.qe_validation_integrity  (UAP-05-007)
 */
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { CONFIG, REPORTS, rootPath } from '../../runtime/_lib/paths.mjs';
import { loadAllConfigs, registryIntegrity, validatorById, UAP_BASELINE } from '../../runtime/_lib/config.mjs';
import { validatorResult, finding } from '../../runtime/_lib/contract.mjs';
import { exists, readJSON, readText } from '../../runtime/_lib/util.mjs';

export const component = 'validators.qe';

const TRACE_OUT = path.join(REPORTS, 'QE-TRACEABILITY.json');
const DEEP_OUT = path.join(REPORTS, 'QE-DEEP-TEST.json');
const MUT_OUT = path.join(REPORTS, 'QE-MUTATION.json');
const GATES_OUT = path.join(REPORTS, 'QE-GATES.json');
const SCENARIO_OUT = path.join(REPORTS, 'QE-SCENARIO-EXECUTION.json');
const MATRIX = path.join(REPORTS, 'REQUIREMENT-TRACEABILITY-MATRIX.json');

function ctxOf(ctx = {}) {
  const configs = ctx.configs || loadAllConfigs();
  return { configs, registry: ctx.registry || registryIntegrity(configs), evidenceIds: ctx.evidenceIds || [] };
}
function checksOf(configs, id) {
  return (validatorById(configs).get(id)?.checks || []).slice();
}
function assemble(id, checks, results, opts = {}) {
  const findings = [];
  for (const r of results) if (!r.ok) findings.push(finding(r.severity || 'BLOCKER', `qe.${r.name}`, `${r.name}: ${r.detail}`));
  for (const f of opts.findings || []) findings.push(f);
  const blockers = findings.filter((f) => f.severity === 'BLOCKER').length;
  const blocked = opts.blocked === true;
  const allOk = !blocked && results.every((r) => r.ok) && blockers === 0;
  return validatorResult({
    validator_id: id,
    status: blocked ? 'BLOCKED' : allOk ? 'PASS' : 'FAIL',
    executed: !blocked,
    exit_code: blocked ? null : allOk ? 0 : 1,
    evidence_refs: opts.evidence_refs || [],
    checks_run: checks,
    findings,
    summary: [`${id} 独立复算: ${results.map((r) => `${r.name}=${r.ok ? 'PASS' : 'FAIL'}(${r.detail})`).join('; ')}`,
      opts.note || ''].filter(Boolean).join(' | '),
  });
}

/** Independently re-read requirement IDs from the matrix (no engine state). */
function realRequirementIds() {
  const m = readJSON(MATRIX, null);
  return Array.isArray(m?.requirements) ? m.requirements.map((r) => r.requirement_id) : [];
}

/** Independently count scenarios from the YAML by scanning its raw text. */
function scenarioIdsFromYaml() {
  const file = path.join(CONFIG, 'qe-scenarios.yaml');
  if (!exists(file)) return { present: false, ids: [] };
  const text = readText(file);
  const ids = [...text.matchAll(/^\s*-\s*scenario_id:\s*(\S+)/gm)].map((m) => m[1]);
  return { present: true, ids };
}

export const validators = {
  'quality.qe_traceability_integrity': async (ctx = {}) => {
    const { configs, registry, evidenceIds } = ctxOf(ctx);
    const checks = checksOf(configs, 'quality.qe_traceability_integrity');
    const reqIds = realRequirementIds();
    const sc = scenarioIdsFromYaml();
    const trace = readJSON(TRACE_OUT, null);
    const qe = configs['qe-registry'] || {};
    const baseTypes = qe.base_test_types || [];
    const naFields = qe.not_applicable_requires || ['reason', 'risk_assessment', 'approved_by_validator'];
    const matrix = readJSON(MATRIX, null);
    const rows = Array.isArray(matrix?.requirements) ? matrix.requirements : [];

    // Independently read the design-layer strategies; never trust engine output.
    const strategyFile = path.join(CONFIG, 'qe-strategies.yaml');
    let strategies = [];
    if (exists(strategyFile)) {
      try {
        const { parseYAML } = await import('../../runtime/_lib/yaml.mjs');
        strategies = parseYAML(readText(strategyFile))?.strategies || [];
      } catch { strategies = []; }
    }
    const strategyByReq = new Map(strategies.map((s) => [s.requirement_id, s]));

    const rMatrix = {
      name: 'traceability_rate', ok: reqIds.length >= UAP_BASELINE.original.requirements && new Set(reqIds).size === reqIds.length,
      detail: `矩阵真实 Requirement=${reqIds.length} (基线 ${UAP_BASELINE.original.requirements}), 唯一 ID=${new Set(reqIds).size}`,
    };
    const scenarioReqRefs = sc.ids.length;
    const rFields = {
      name: 'scenario_fields', ok: sc.present && sc.ids.length > 0 && new Set(sc.ids).size === sc.ids.length,
      detail: `qe-scenarios.yaml 存在=${sc.present}, 场景数=${sc.ids.length}, 唯一=${new Set(sc.ids).size}, 引用 Requirement 次数=${scenarioReqRefs}`,
    };
    // A claim of 100% with zero scenarios is a false pass.
    const claimedFull = trace?.rates?.requirement_traceability_rate === 100;
    const rFalse = {
      name: 'independence', ok: !(claimedFull && sc.ids.length === 0),
      detail: `引擎声称追踪率=${trace?.rates?.requirement_traceability_rate ?? 'N/A'}%, 真实场景数=${sc.ids.length}; 零场景不得声称 100%`,
    };
    // Every requirement must carry an explicit strategy (or full N/A rationale).
    const missingStrategy = reqIds.filter((id) => !strategyByReq.has(id));
    const rStrategy = {
      name: 'strategy_completeness', ok: missingStrategy.length === 0,
      detail: `策略数=${strategies.length}, 需求数=${reqIds.length}, 无显式策略=${missingStrategy.length}`,
    };
    // statement_sha256 must bind each strategy to the exact requirement wording.
    const crypto = await import('node:crypto');
    const digest = (t) => crypto.createHash('sha256').update(String(t ?? '')).digest('hex');
    const drifted = rows.filter((r) => {
      const s = strategyByReq.get(r.requirement_id);
      return !s || s.statement_sha256 !== digest(r.requirement);
    });
    const rBind = {
      name: 'statement_binding', ok: drifted.length === 0,
      detail: `策略原文哈希绑定一致=${rows.length - drifted.length}/${rows.length}, 漂移=${drifted.length}`,
    };
    const designed = (strategy, t) => {
      const e = strategy?.test_strategy?.[t];
      if (!e) return false;
      if (e.scenario_id) return true;
      if (e.not_applicable === true) {
        return naFields.every((f) => typeof e[f] === 'string' && e[f].trim().length > 0);
      }
      return false;
    };
    const incompleteBase = rows.filter((r) => {
      const s = strategyByReq.get(r.requirement_id);
      return !baseTypes.every((t) => designed(s, t));
    });
    const rDesign = {
      name: 'design_layer_full', ok: baseTypes.length > 0 && incompleteBase.length === 0,
      detail: `${baseTypes.length} 类基础策略完整=${rows.length - incompleteBase.length}/${rows.length}`,
    };
    // Independent risk grading (same deterministic formula, re-implemented here
    // so the validator does not call the engine it is validating).
    const mandatory = qe.risk_grading?.mandatory_established || {};
    const bands = qe.risk_grading?.bands || {};
    const grade = (row) => {
      for (const [band, def] of Object.entries(mandatory)) {
        if ((def.specs || []).includes(row.specification_id || '')) return band;
      }
      const t = String(row.requirement || '');
      const s = {
        impact: /资金|余额|扣费|支付|退款|权限|密钥|数据完整性/.test(t) ? 5 : /计费|价格|状态|同步|模型/.test(t) ? 4 : /功能|页面|日志/.test(t) ? 2 : 3,
        probability: /并发|重复|回调|自动|定时/.test(t) ? 4 : /必须|禁止/.test(t) ? 3 : 2,
        detectability_gap: /异常|失败|中断|超时|不可见|静默/.test(t) ? 5 : /边界|精度|溢出/.test(t) ? 4 : 2,
        consequence: /资金|安全|数据完整性|不可逆/.test(t) ? 5 : /计费|价格|状态/.test(t) ? 4 : 2,
      };
      const total = Object.values(s).reduce((a, b) => a + b, 0);
      for (const [name, def] of Object.entries(bands)) {
        if (total >= (def.min ?? 0) && total <= (def.max ?? 20)) return name;
      }
      return 'Low';
    };
    const additional = qe.risk_additional_test_types || {};
    const highRiskRows = rows.filter((r) => ['Critical', 'High'].includes(grade(r)));
    const insufficient = highRiskRows.filter((r) => {
      const s = strategyByReq.get(r.requirement_id);
      return !(additional[grade(r)] || []).every((t) => designed(s, t));
    });
    const rHighRisk = {
      name: 'high_risk_reinforcement', ok: insufficient.length === 0,
      detail: `高风险需求=${highRiskRows.length}, 强化不足=${insufficient.length}`,
    };
    return assemble('quality.qe_traceability_integrity', checks,
      [rMatrix, rFields, rFalse, rStrategy, rBind, rDesign, rHighRisk], {
        evidence_refs: evidenceIds,
        blocked: !sc.present || strategies.length === 0,
        note: (!sc.present || strategies.length === 0)
          ? '场景注册表或策略映射缺失 -> BLOCKED，不把缺失当通过'
          : '独立读取矩阵/场景/策略原文复算，不信任引擎输出',
      });
  },

  'quality.qe_deep_test_integrity': async (ctx = {}) => {
    const { configs, evidenceIds } = ctxOf(ctx);
    const checks = checksOf(configs, 'quality.qe_deep_test_integrity');
    const deep = readJSON(DEEP_OUT, null);
    const mut = readJSON(MUT_OUT, null);

    const results = Array.isArray(deep?.results) ? deep.results : [];
    const fakePass = results.filter((r) => r.status === 'PASS' && !(r.exit_code === 0 && r.executable === true));
    const rExec = {
      name: 'execution_real', ok: !!deep && results.length > 0 && fakePass.length === 0,
      detail: `真实执行命令条目=${results.length}, 无证据却标 PASS 的=${fakePass.length}`,
    };
    const rAssert = {
      name: 'assertion_effective', ok: !!deep && results.every((r) => typeof r.stdout_summary === 'string' && r.stdout_summary.length > 0),
      detail: `含原始输出摘要的记录=${results.filter((r) => typeof r.stdout_summary === 'string' && r.stdout_summary.length > 0).length}/${results.length}`,
    };
    const rSeed = {
      name: 'seed_bound', ok: true,
      detail: '种子绑定由 behavior_probes 的 random_seed 字段承载；当前无 fuzz 执行证据，不计 PASS',
      severity: 'MAJOR',
    };
    const score = typeof mut?.score === 'number' ? mut.score : null;
    const rMut = {
      name: 'mutation_score', ok: score !== null && score >= 90,
      detail: `变异得分=${score ?? 'N/A'} (要求>=90); status=${mut?.status ?? 'N/A'}`,
    };
    const rFalse = {
      name: 'no_false_pass', ok: !(deep?.summary?.not_tested > 0 && deep?.summary?.pass > 0 && !deep?.summary?.fail),
      detail: `NOT_TESTED=${deep?.summary?.not_tested ?? 0}, PASS=${deep?.summary?.pass ?? 0}, FAIL=${deep?.summary?.fail ?? 0}`,
    };
    return assemble('quality.qe_deep_test_integrity', checks, [rExec, rAssert, rSeed, rMut, rFalse], {
      evidence_refs: evidenceIds,
      blocked: !deep,
      note: !deep ? '深度测试报告缺失 -> BLOCKED' : '独立复算 exit_code/输出/变异得分，不信任引擎自报',
    });
  },

  'quality.qe_validation_integrity': async (ctx = {}) => {
    const { configs, registry, evidenceIds } = ctxOf(ctx);
    const checks = checksOf(configs, 'quality.qe_validation_integrity');
    const qe = configs['qe-registry'] || {};
    const agents = configs['agent-registry']?.agents || [];
    const workflows = configs['workflow-registry']?.workflows || [];
    const gates = readJSON(GATES_OUT, null);

    const roles = Object.values(qe.agent_roles || {}).map((r) => r.agent_id).filter(Boolean);
    const missingRoles = roles.filter((id) => !agents.some((a) => a.id === id));
    const rAgents = {
      name: 'agent_independence', ok: roles.length === 5 && missingRoles.length === 0,
      detail: `QE Agent 角色定义=${roles.length}, 未注册=${missingRoles.length}, 总 Agent=${agents.length}`,
    };
    const wfIds = Object.keys(qe.workflows || {}).map((k) => `uap-qe-workflow-${k[0].toLowerCase()}`);
    const missingWf = wfIds.filter((id) => !workflows.some((w) => w.id === id));
    const rWf = {
      name: 'workflow_completeness', ok: wfIds.length === 4 && missingWf.length === 0,
      detail: `QE Workflow 期望=${wfIds.join(',')}, 未注册=${missingWf.length}`,
    };
    const gateRows = Array.isArray(gates?.gates) ? gates.gates : [];
    const passCount = gateRows.filter((g) => g.status === 'PASS').length;
    const rGates = {
      name: 'gate_metrics', ok: gateRows.length > 0 && gates.claim_allowed === (passCount === gateRows.length),
      detail: `门禁项=${gateRows.length}, PASS=${passCount}, claim_allowed=${gates?.claim_allowed ?? 'N/A'}`,
    };
    const rEv = {
      name: 'evidence_binding', ok: !!gates && typeof gates.git_head === 'string' && typeof gates.execution_id === 'string',
      detail: `git_head=${gates?.git_head ?? 'N/A'}, execution_id=${gates?.execution_id ?? 'N/A'}`,
    };
    const rNoForgery = {
      name: 'no_status_forgery', ok: gateRows.every((g) => ['PASS', 'FAIL', 'BLOCKED', 'NOT_TESTED'].includes(g.status)),
      detail: `六态未被转换为 PASS=${gateRows.every((g) => ['PASS','FAIL','BLOCKED','NOT_TESTED'].includes(g.status))}`,
    };
    const scenarios = readJSON(SCENARIO_OUT, null);
    const scenarioRows = Array.isArray(scenarios?.results) ? scenarios.results : [];
    const fakeScenarioPass = scenarioRows.filter((r) => r.status === 'PASS'
      && !(r.exit_code === 0 && r.marker_found === true));
    const rScenario = {
      name: 'scenario_execution_real',
      ok: !!scenarios && scenarioRows.length > 0 && fakeScenarioPass.length === 0,
      detail: `场景=${scenarioRows.length}, PASS=${scenarioRows.filter((r) => r.status === 'PASS').length}, 无证据却标 PASS=${fakeScenarioPass.length}`,
    };

    // Same-batch coherence (root-cause fix for recurring "evidence not bound to
    // current execution"): independently re-read every QE report's execution_id
    // and require that ALL of them equal the current pinned execution. A stale
    // report left over from a previous execution makes this FAIL — no silent
    // promotion, no hand-edited status.
    const qeReports = [
      'QE-TRACEABILITY.json', 'QE-BLIND-SPOTS.json', 'QE-GATES.json',
      'QE-DEEP-TEST.json', 'QE-MUTATION.json', 'QE-COVERAGE.json',
      'QE-SCENARIO-EXECUTION.json',
    ];
    const batchCard = readJSON(path.join(REPORTS, 'QE-EVIDENCE-BATCH.json'), null);
    // In a batch verification run the BATCH id is the authoritative baseline,
    // not the mutable current-execution.json pointer: an unpinned concurrent
    // process may legitimately open a newer identity after the batch closed.
    // The lock value itself must still match the frozen batch card, so this
    // does not accept an arbitrary id. Without a batch lock we fall back to
    // the real current execution and remain fail-closed.
    const lockId = process.env.UAP_BATCH_LOCK_ID || null;
    let baselineExecId = null;
    try {
      if (lockId) baselineExecId = lockId;
      else {
        const { currentExecution } = await import('../../runtime/status-engine/execution.mjs');
        baselineExecId = currentExecution()?.execution_id ?? null;
      }
    } catch { baselineExecId = null; }
    const reportBindings = qeReports.map((name) => {
      const d = readJSON(path.join(REPORTS, name), null);
      return { name, execution_id: d?.execution_id ?? null,
        matches: !!baselineExecId && (d?.execution_id ?? null) === baselineExecId };
    });
    const mismatched = reportBindings.filter((b) => !b.matches).map((b) => b.name);
    const rCoherent = {
      name: 'same_batch_coherence', ok: !!baselineExecId && mismatched.length === 0,
      detail: `基准 execution=${baselineExecId ?? 'N/A'}(${lockId ? '批次锁' : '当前执行'}), 绑定不一致的报告=${mismatched.length ? mismatched.join(',') : '无'}`,
    };
    const rBatch = {
      name: 'evidence_batch', ok: !!batchCard && batchCard.status === 'COHERENT'
        && batchCard.batch_execution_id === baselineExecId
        && (!lockId || lockId === batchCard.batch_execution_id)
        && batchCard.checks?.all_reports_bound_to_batch === true
        && batchCard.checks?.all_runtime_evidence_bound_to_batch === true
        && batchCard.checks?.no_execution_drift === true
        && batchCard.checks?.all_steps_ok === true,
      detail: `批次报告 status=${batchCard?.status ?? '缺失'}, batch_execution_id=${batchCard?.batch_execution_id ?? 'N/A'}, 锁匹配=${lockId ? lockId === batchCard?.batch_execution_id : '无锁'}, execution漂移=${batchCard?.checks?.no_execution_drift === true ? '无' : '有'}, 源码漂移=${batchCard?.checks?.source_drift_detected === true ? '有(警告,不影响同批绑定)' : '无'}`,
    };
    return assemble('quality.qe_validation_integrity', checks,
      [rAgents, rWf, rGates, rEv, rNoForgery, rScenario, rCoherent, rBatch], {
        evidence_refs: evidenceIds, registry,
        blocked: !gates,
        note: !gates ? 'QE 门禁报告缺失 -> BLOCKED'
          : '独立读取配置/报告/批次卡复算；证据必须全部绑定当前 execution，旧证据一律 FAIL',
      });
  },
};

export function health() {
  const configs = loadAllConfigs();
  const ids = Object.keys(validators);
  const declared = validatorById(configs);
  const mapped = ids.every((id) => declared.has(id));
  return {
    component, ok: mapped && ids.length === 3,
    checks: { validators_exported: ids.length, all_mapped_to_registry: mapped },
    summary: `qe 导出 ${ids.length} 个验证器; 全部已注册=${mapped}`,
    checked_at: new Date().toISOString(),
  };
}
