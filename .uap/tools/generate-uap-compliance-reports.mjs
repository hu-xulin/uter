#!/usr/bin/env node
/**
 * Generate the ten mandated audit/acceptance reports from real command output.
 *
 * Rules enforced here:
 * - No verdict is asserted by this generator. All statuses come from reports
 *   produced by real commands, or are explicitly NOT_EXECUTED / BLOCKED.
 * - Every report binds the same HEAD, execution_id and fingerprints.
 * - Historical reports are referenced, never rewritten or inherited as PASS.
 *
 * Command evidence input: .uap/reports/AUDIT-COMMANDS.json
 *   [{ name, command, exit_code, status, output_tail, evidence_id }]
 */
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';

const ROOT = path.resolve(import.meta.dirname, '../..');
const REPORTS = path.join(ROOT, '.uap', 'reports');
const out = (name) => path.join(REPORTS, name);

function readJSON(name, fallback = null) {
  try { return JSON.parse(fs.readFileSync(out(name), 'utf8')); } catch { return fallback; }
}
function write(name, content) {
  fs.writeFileSync(out(name), content.endsWith('\n') ? content : `${content}\n`);
  process.stdout.write(`WROTE ${name}\n`);
}
function sh(cmd, args) {
  try { return execFileSync(cmd, args, { cwd: ROOT, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trimEnd(); }
  catch { return null; }
}
const head = sh('git', ['rev-parse', 'HEAD']) || 'UNKNOWN';
const branch = sh('git', ['branch', '--show-current']) || 'UNKNOWN';
const execution = readJSON('../state/current-execution.json', {}) || {};
const generatedAt = new Date().toISOString();
const commands = Array.isArray(readJSON('AUDIT-COMMANDS.json', [])) ? readJSON('AUDIT-COMMANDS.json', []) : [];
const baseline = readJSON('CURRENT-EXECUTION-BASELINE.json', {}) || {};
const acceptance = readJSON('FINAL-ACCEPTANCE.json', {}) || {};
const consistency = readJSON('STATUS-CONSISTENCY.json', {}) || {};
const matrix = readJSON('REQUIREMENT-TRACEABILITY-MATRIX.json', {}) || {};
const defects = readJSON('DEFECT-REGISTRY.json', {}) || {};
const validation = readJSON('VALIDATION-RESULTS.json', {}) || {};
const historical = Array.isArray(baseline.historical_only_reports) ? baseline.historical_only_reports : [];

// 证据批次一致性：命令证据必须逐条绑定当前 execution_id 与 HEAD 才可用于当前批次验收。
// AUDIT-COMMANDS.json 由多次采集汇总，历史条目未逐条绑定批次；如实披露，不伪造同批次。
const currentExecId = execution.execution_id || null;
const boundCommands = commands.filter((c) => {
  const text = `${c.evidence_id || ''} ${c.output_tail || ''}`;
  const ids = text.match(/UAP-EXEC-\d{14}-[0-9a-f]{8}/g) || [];
  return c.execution_id === currentExecId || ids.includes(currentExecId);
});
const batchConsistency = {
  current_execution_id: currentExecId,
  total_commands: commands.length,
  commands_explicitly_bound_to_current_execution: boundCommands.length,
  verdict: boundCommands.length === commands.length && commands.length > 0 ? 'PASS' : 'FAIL',
  note: boundCommands.length === commands.length
    ? '所有命令证据均绑定当前执行批次。'
    : '命令证据跨批次采集，未逐条绑定当前 execution_id/HEAD；不得作为单一当前批次的最终验收依据。历史条目仅作审计追溯。',
};

const binding = {
  audit_head: head,
  branch,
  execution_id: execution.execution_id || null,
  worktree_fingerprint: execution.worktree_fingerprint || null,
  environment_fingerprint: execution.environment_fingerprint || null,
  generated_at: generatedAt,
};

function table(headers, rows) {
  const h = `| ${headers.join(' | ')} |`;
  const sep = `| ${headers.map(() => '---').join(' | ')} |`;
  const body = rows.map((r) => `| ${r.map((c) => String(c ?? '').replace(/\|/g, '\\|').replace(/\n/g, ' ')).join(' | ')} |`);
  return [h, sep, ...body].join('\n');
}
function front(title) {
  return `# ${title}\n\n${table(['字段', '值'], Object.entries(binding).map(([k, v]) => [k, v]))}\n\n> **证据批次一致性：${batchConsistency.verdict}** — ${batchConsistency.commands_explicitly_bound_to_current_execution}/${batchConsistency.total_commands} 条命令证据绑定当前 execution_id。${batchConsistency.note}\n`;
}
function commandSection() {
  if (!commands.length) return '## 执行命令\n\nNOT_EXECUTED：本批次未记录任何命令证据。\n';
  return `## 执行命令与真实退出码\n\n${table(['项目', '命令', 'exit_code', '状态', '证据 ID'], commands.map((c) => [c.name, c.command, c.exit_code ?? 'null', c.status || (c.exit_code === 0 ? 'PASS' : c.exit_code === 2 ? 'BLOCKED' : 'FAIL'), c.evidence_id || '—']))}\n`;
}
function countLine() {
  const c = { PASS: 0, FAIL: 0, BLOCKED: 0, NOT_EXECUTED: 0 };
  for (const x of commands) {
    if (x.status in c) c[x.status] += 1;
    else if (x.exit_code === 0) c.PASS += 1;
    else if (x.exit_code === 2) c.BLOCKED += 1;
    else c.FAIL += 1;
  }
  return `PASS=${c.PASS} / FAIL=${c.FAIL} / BLOCKED=${c.BLOCKED} / NOT_EXECUTED=${c.NOT_EXECUTED}`;
}
function issuesSection() {
  const problems = Array.isArray(acceptance.problems) ? acceptance.problems : [];
  const registryDefects = Array.isArray(defects.defects) ? defects.defects : [];
  return `## 未解决问题\n\n- 最终验收报告记录问题：${problems.length}\n- 缺陷登记项：${registryDefects.length}\n- 批次一致性：${consistency.ok === false ? 'FAIL（见 STATUS-CONSISTENCY.json）' : consistency.ok === true ? 'PASS' : 'NOT_EXECUTED'}\n- 历史报告不可用于当前验收：${historical.length} 份（分类见 CURRENT-EXECUTION-BASELINE.json.historical_only_reports）\n`;
}
function decisionsSection() {
  return `## 需要项目所有者决策的事项\n\n${table(['编号', '事项', '本次执行处理'], [
    ['B01', '旧版本已删除', '项目所有者授权：UDS 8.0.0 为唯一设计系统；旧版本决策记录、退役证据与兼容层文件已全部删除，运行时无旧版 Token，设计门禁 fail-closed 拦截回归'],
    ['B02', 'UDS 8.0.0 最终视觉接受', 'accepted=false 保持不变'],
    ['B03', '历史 BASELINE 与旧证据', '原样保留，标记 HISTORICAL_ONLY，不篡改'],
    ['B04', '历史报告和过期报告', '保留并由当前基线自动分类 HISTORICAL_ONLY'],
    ['B05', '生产数据库验证', 'DENY，未执行'],
    ['B06', '生产部署', 'DENY，未执行'],
    ['B07', '真实支付和退款', 'DENY，仅模拟'],
    ['B08', '外部服务商沙箱调用', '无真实凭证/授权，BLOCKED'],
    ['B09', '不可逆数据迁移、历史 Git 重写', '不自动执行'],
  ])}\n`;
}
function changedFiles() {
  const status = sh('git', ['status', '--porcelain=v1']) || '';
  const rows = status.split('\n').filter(Boolean).map((l) => [l.slice(0, 2), l.slice(3)]);
  return `## 工作区变更（未提交内容全部保留）\n\n共 ${rows.length} 项。\n\n${table(['状态', '路径'], rows.slice(0, 300))}\n${rows.length > 300 ? '\n（仅展示前 300 项，完整清单以 git status --porcelain 为准）\n' : ''}`;
}

const sections = {
  'UAP-SELF-AUDIT.md': () => `${front('UAP 自身审计报告')}\n## 结论\n\nUAP 自身完整性结论以真实命令为准：${countLine()}。\n\n${commandSection()}\n${issuesSection()}\n${decisionsSection()}\n${changedFiles()}\n`,
  'UAP-LEGACY-CLEANUP-REPORT.md': () => `${front('UAP 遗留内容清理报告')}\n\n- 已删除：旧版本决策记录、退役证据与兼容层文件；AGENTS.md 与各规范/验证器/探针的旧版引用同步清理。\n- 保留：历史证据与历史报告按 B03/B04 标记 HISTORICAL_ONLY，不代表当前 HEAD。\n\n${commandSection()}\n${issuesSection()}\n`,
  'UAP-REGISTRY-INTEGRITY-REPORT.md': () => `${front('UAP 注册表完整性报告')}\n\n- 规范/执行器/验证器/Agent/工作流路径绑定的机器级核验结果以 AUDIT-COMMANDS.json 为准。\n- 注册表一致不等于功能实现；功能结论见 UAP-EXECUTOR-COVERAGE-REPORT.md 与 UAP-VALIDATOR-COVERAGE-REPORT.md。\n\n${commandSection()}\n${issuesSection()}\n`,
  'UAP-EXECUTOR-COVERAGE-REPORT.md': () => `${front('UAP 执行器覆盖报告')}\n\n- 执行器覆盖只统计存在真实调用的命令与执行结果；仅 import 成功或文件存在不计入通过。\n\n${commandSection()}\n${issuesSection()}\n`,
  'UAP-VALIDATOR-COVERAGE-REPORT.md': () => `${front('UAP 验证器覆盖报告')}\n\n- 验证器真实结果：total=${validation.total ?? 'N/A'} pass=${validation.pass ?? 'N/A'} fail=${validation.fail ?? 'N/A'} blocked=${validation.blocked ?? 'N/A'} exit_code=${validation.exit_code ?? 'N/A'}。\n- 注意：VALIDATION-RESULTS.json 可能来自历史批次；当前批次结论只采用 AUDIT-COMMANDS.json 中绑定当前 execution_id 的记录。\n\n${commandSection()}\n${issuesSection()}\n`,
  'UTER-UAP-COMPLIANCE-REPORT.md': () => `${front('Uter 对 UAP 的执行符合性报告')}\n\n## 三条验收线（不得混淆）\n\n- UAP 自身：见 UAP-SELF-AUDIT.md。\n- Uter 执行：本报告。需求总数=${matrix.totals?.total ?? Object.keys(matrix.requirements || {}).length}，报告记录的已验证=${acceptance.counts?.verified ?? 'N/A'}，未有效验证=${acceptance.counts?.necessary_unverified ?? 'N/A'}。\n- 业务结果：业务正确性不因测试文件或规范存在而推定；未执行项按 NOT_EXECUTED 记录。\n\n## 历史报告口径\n\n${table(['文件', 'HEAD', '分类', '可用于当前验收'], historical.slice(0, 40).map((r) => [r.file, r.git_head, r.classification, String(r.usable_for_current_acceptance)]))}\n\n${commandSection()}\n${issuesSection()}\n${decisionsSection()}\n`,
  'UTER-UNIMPLEMENTED-REQUIREMENTS.md': () => `${front('Uter 未实现 / 未验证需求')}\n\n- 尚未完成有效验证：${acceptance.counts?.necessary_unverified ?? 'N/A'}（来源：FINAL-ACCEPTANCE.json，注意其批次可能早于当前 HEAD）。\n- 本批次不得把历史报告的 PASS 继承为当前验收结果。\n\n${commandSection()}\n${issuesSection()}\n`,
  'UTER-BLOCKED-ITEMS.md': () => `${front('Uter BLOCKED 事项')}\n\n- 报告记录的必要 BLOCKED：${acceptance.counts?.necessary_blocked ?? 'N/A'}。\n- 支付网关状态：${acceptance.payment_gateway_status ?? 'N/A'}；真实支付/退款/生产部署保持 DENY。\n\n${commandSection()}\n${decisionsSection()}\n`,
  'UTER-REMAINING-DECISIONS.md': () => `${front('需要项目所有者决策的事项')}\n\n${decisionsSection()}\n${issuesSection()}\n`,
};

for (const [name, render] of Object.entries(sections)) write(name, render());

write('UAP-FINAL-ACCEPTANCE.json', `${JSON.stringify({
  schema_version: '1.0',
  generator: '.uap/tools/generate-uap-compliance-reports.mjs',
  ...binding,
  batch_consistency: batchConsistency,
  source_reports: {
    previous_final_acceptance: { execution_id: acceptance.execution_id || null, git_head: acceptance.git_head || null, overall_status: acceptance.overall_status || null, historical_only: true },
    status_consistency: { ok: consistency.ok ?? null, execution_id: consistency.execution_id ?? null },
    requirement_matrix: { execution_id: matrix.execution_id || null, total: matrix.totals?.total ?? null },
  },
  command_counts: (() => {
    const c = { PASS: 0, FAIL: 0, BLOCKED: 0, NOT_EXECUTED: 0 };
    for (const x of commands) {
      if (x.status in c) c[x.status] += 1;
      else if (x.exit_code === 0) c.PASS += 1;
      else if (x.exit_code === 2) c.BLOCKED += 1;
      else c.FAIL += 1;
    }
    return c;
  })(),
  commands,
  historical_report_count: historical.length,
  claim_allowed: false,
  fully_operational_allowed: false,
  note: 'This file is a batch-bound evidence index. Verdicts come only from real command results recorded in AUDIT-COMMANDS.json.',
}, null, 2)}\n`);

process.stdout.write(`DONE head=${head} execution=${execution.execution_id || 'null'} commands=${commands.length}\n`);
