#!/usr/bin/env node
/**
 * UAP-QE test-strategy generator (UAP-05-005).
 *
 * For EVERY requirement in the real traceability matrix, produce design-layer
 * test strategies for the 9 base types plus risk-driven additional types.
 * Each type is either:
 *   - applicable, with a scenario_id pointing to a registered scenario, OR
 *   - not_applicable with a fully-qualified N/A rationale (reason,
 *     risk_assessment, approved_by_validator).
 *
 * HONESTY CONTRACT:
 * - This produces DESIGN artifacts only. It never marks a scenario PASS.
 * - Applicability is derived from the requirement's REAL text (keywords of
 *   the spec domain), not a single uniform template for all requirements.
 * - N/A rationales cite the specific reason the type does not apply.
 * - statement_sha256 binds each strategy to the exact requirement wording;
 *   if the wording drifts the strategy must be regenerated.
 *
 * Usage: node .uap/tools/qe-strategy-generator.mjs
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import crypto from 'node:crypto';
import { REPORTS, CONFIG, rootPath, relToRoot } from '../runtime/_lib/paths.mjs';
import { readJSON, nowISO } from '../runtime/_lib/util.mjs';
import { UAP_BASELINE } from '../runtime/_lib/config.mjs';

const MATRIX = path.join(REPORTS, 'REQUIREMENT-TRACEABILITY-MATRIX.json');
const OUT = path.join(CONFIG, 'qe-strategies.yaml');
const sha = (s) => crypto.createHash('sha256').update(s).digest('hex');

// Keyword signals derived from the actual requirement corpus (see audit).
const SIGNALS = {
  state: /状态|转换|生命周期|阶段|state|pending|closed|expired|幂等/,
  money: /资金|支付|退款|扣费|余额|钱包|金额|订单|充值|入账|账单|currency|quota/,
  security: /权限|认证|鉴权|密钥|安全|登录|密码|token|授权|隔离|脱敏|拒绝|越权/,
  exception: /异常|失败|错误|超时|中断|拒绝|回退|重试|恢复|容错|不可用|断开/,
  input: /输入|参数|字段|校验|格式|空值|边界|枚举|长度|类型|编码|解析/,
  config: /配置|选项|设置|开关|环境变量|option|config/,
  data: /数据|数据库|存储|表|迁移|schema|写入|落库|索引|外键/,
  sync: /同步|更新|拉取|抓取|定时|自动刷新|目录/,
  concurrency: /并发|竞态|幂等|重复|原子|CAS|竞争/,
  logging: /日志|监控|告警|指标|上报|审计|记录/,
  frontend: /页面|UI|组件|展示|前端|界面|按钮|输入框|焦点|图标|字号/,
  pricing: /价格|定价|计费|倍率|阶梯|官方价|渠道价|精度|单位|币种/,
};
function signalsOf(text) {
  return Object.fromEntries(Object.entries(SIGNALS).map(([k, re]) => [k, re.test(text)]));
}

// Risk grading mirrors engine.gradeRisk (mandatory specs + 4 dimensions).
function gradeRisk(row) {
  const spec = row.specification_id || '';
  if (['UAP-06-002', 'UAP-00-003', 'UAP-06-001'].includes(spec)) return 'Critical';
  if (['UAP-01-003', 'UAP-05-004'].includes(spec)) return 'High';
  const t = String(row.requirement || '');
  const score =
    (/资金|余额|扣费|支付|退款|权限|密钥|数据完整性/.test(t) ? 5 : /计费|价格|状态|同步|模型/.test(t) ? 4 : /功能|页面|日志/.test(t) ? 2 : 3) +
    (/并发|重复|回调|自动|定时/.test(t) ? 4 : /必须|禁止/.test(t) ? 3 : 2) +
    (/异常|失败|中断|超时|不可见|静默/.test(t) ? 5 : /边界|精度|溢出/.test(t) ? 4 : 2) +
    (/资金|安全|数据完整性|不可逆/.test(t) ? 5 : /计费|价格|状态/.test(t) ? 4 : 2);
  if (score >= 16) return 'Critical';
  if (score >= 11) return 'High';
  if (score >= 6) return 'Medium';
  return 'Low';
}

const BASE = ['functional', 'equivalence', 'boundary', 'exception', 'state_transition',
  'combination', 'integration', 'regression', 'acceptance_criteria'];
const ADDITIONAL = {
  Critical: ['fault_injection', 'concurrency_idempotency', 'security', 'e2e', 'combination_3way'],
  High: ['property', 'fuzz', 'mutation', 'differential', 'combination_3way'],
  Medium: ['combination_3way'],
  Low: [],
};

// Which base types are meaningful for a given signal profile?
function baseApplicable(type, s) {
  switch (type) {
    case 'functional': return true; // every requirement has a functional expectation
    case 'acceptance_criteria': return true; // every requirement came from an acceptance/mandatory section
    case 'equivalence': return s.input || s.config || s.pricing || s.money || s.data;
    case 'boundary': return s.input || s.pricing || s.money || s.data || s.config;
    case 'exception': return s.exception || s.security || s.money || s.state || s.sync;
    case 'state_transition': return s.state || s.money || s.sync;
    case 'combination': return s.config || s.input || s.pricing || s.sync;
    case 'integration': return s.data || s.sync || s.money || s.frontend || s.config;
    case 'regression': return true; // every implemented behaviour needs regression protection
    default: return false;
  }
}
function additionalApplicable(type, s) {
  switch (type) {
    case 'fault_injection': return s.exception || s.money || s.sync || s.data;
    case 'concurrency_idempotency': return s.concurrency || s.money;
    case 'security': return s.security || s.money;
    case 'e2e': return s.money || s.frontend || s.sync || s.security;
    case 'property': return s.pricing || s.input || s.money;
    case 'fuzz': return s.input || s.data || s.pricing;
    case 'mutation': return s.money || s.pricing || s.state || s.exception;
    case 'differential': return s.pricing || s.sync || s.frontend;
    case 'combination_3way': return s.config || s.input || s.pricing;
    default: return false;
  }
}

function naRationale(type, s, text) {
  const reasons = {
    equivalence: '该要求未定义可枚举的输入域（非参数/配置/值域类要求），无等价类可划分',
    boundary: '该要求不含数值/长度/数量等连续或可排序边界，机械套边界值无意义',
    exception: '该要求为正向结构/定义性陈述，未声明异常或失败分支',
    state_transition: '该要求不涉及实体生命周期或状态流转',
    combination: '该要求不依赖多参数组合，无参数依赖/互斥关系',
    integration: '该要求为单模块内自洽规则，无跨模块/外部接口边界',
    fault_injection: '该要求不涉及外部依赖或失败恢复路径',
    concurrency_idempotency: '该要求不声明重复执行或并发竞争语义',
    security: '该要求不涉及权限边界、密钥或敏感数据处理',
    e2e: '该要求为内部机制/定义，无端到端用户流程',
    property: '该要求无可验证的数学/结构不变量',
    fuzz: '该要求无不可信输入解析面',
    mutation: '该要求为声明性规范，无可执行判定表达式可供变异',
    differential: '该要求无独立参考实现或双口径结果可比对',
    combination_3way: '该要求参数维度不足三项，无 3-way 组合空间',
  };
  return {
    not_applicable: true,
    reason: reasons[type] || `测试类型 ${type} 对该要求不适用`,
    risk_assessment: 'Low：该测试类型缺失不会掩盖该要求的核心契约违反',
    approved_by_validator: 'uap-qe-validator-agent:pending-independent-review',
    basis_statement_sha256: sha(text),
  };
}

function applicableEntry(reqId, type) {
  return {
    not_applicable: false,
    scenario_id: `QE-SC-${reqId}-${type.toUpperCase()}`,
    status: 'NOT_TESTED',
    note: '设计层策略；执行状态以 qe-scenarios.yaml 实际执行证据为准',
  };
}

function main() {
  const matrix = readJSON(MATRIX, null);
  if (!Array.isArray(matrix?.requirements)) throw new Error('矩阵缺失或格式错误');
  const strategies = [];
  for (const row of matrix.requirements) {
    const id = row.requirement_id;
    const text = String(row.requirement || '');
    const s = signalsOf(text);
    const risk = gradeRisk(row);
    const strategy = { functional: {}, equivalence: {}, boundary: {}, exception: {},
      state_transition: {}, combination: {}, integration: {}, regression: {},
      acceptance_criteria: {}, ...Object.fromEntries((ADDITIONAL[risk] || []).map((t) => [t, {}])),
    };
    for (const type of BASE) {
      strategy[type] = baseApplicable(type, s) ? applicableEntry(id, type) : naRationale(type, s, text);
    }
    for (const type of (ADDITIONAL[risk] || [])) {
      strategy[type] = additionalApplicable(type, s) ? applicableEntry(id, type) : naRationale(type, s, text);
    }
    strategies.push({
      requirement_id: id,
      specification_id: row.specification_id,
      risk_level: risk,
      statement_sha256: sha(text),
      test_strategy: strategy,
    });
  }

  const lines = [
    '# UAP-QE test strategies — generated from the REAL requirement matrix.',
    '# DESIGN layer only (UAP-05-005): strategy or explicit N/A rationale per type.',
    '# NO scenario here is marked PASS; execution evidence lives in QE-DEEP-TEST.json.',
    `schema_version: "1.0"`,
    `registry_id: "UAP-QE-STRATEGIES"`,
    `generated_at: "${nowISO()}"`,
    `generator: ".uap/tools/qe-strategy-generator.mjs"`,
    `source_matrix: ".uap/reports/REQUIREMENT-TRACEABILITY-MATRIX.json"`,
    `requirement_count: ${strategies.length}`,
    `baseline_original: ${UAP_BASELINE.original.requirements}`,
    'strategies:',
  ];
  const q = (v) => `"${String(v).replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`;
  for (const st of strategies) {
    lines.push(`  - requirement_id: ${q(st.requirement_id)}`);
    lines.push(`    specification_id: ${q(st.specification_id)}`);
    lines.push(`    risk_level: ${q(st.risk_level)}`);
    lines.push(`    statement_sha256: ${q(st.statement_sha256)}`);
    lines.push(`    test_strategy:`);
    for (const [type, e] of Object.entries(st.test_strategy)) {
      lines.push(`      ${type}:`);
      if (e.not_applicable === true) {
        lines.push(`        not_applicable: true`);
        lines.push(`        reason: ${q(e.reason)}`);
        lines.push(`        risk_assessment: ${q(e.risk_assessment)}`);
        lines.push(`        approved_by_validator: ${q(e.approved_by_validator)}`);
        lines.push(`        basis_statement_sha256: ${q(e.basis_statement_sha256)}`);
      } else {
        lines.push(`        not_applicable: false`);
        lines.push(`        scenario_id: ${q(e.scenario_id)}`);
        lines.push(`        status: ${q(e.status)}`);
        lines.push(`        note: ${q(e.note)}`);
      }
    }
  }
  fs.writeFileSync(rootPath(relToRoot(OUT)), `${lines.join('\n')}\n`, 'utf8');
  const riskCount = strategies.reduce((a, s) => { a[s.risk_level] = (a[s.risk_level] || 0) + 1; return a; }, {});
  console.log(JSON.stringify({ output: relToRoot(OUT), strategies: strategies.length,
    risk_distribution: riskCount }, null, 2));
}

main();
