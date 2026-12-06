import fs from 'node:fs';
import path from 'node:path';
import { RULE_VERSION } from './rules.mjs';

export function computeStatus({ findings = [], blocked = [], unverified = [] }) {
  if (blocked.length > 0 || unverified.some((item) => item.blocking !== false)) return 'BLOCKED';
  if (findings.some((item) => item.severity === 'BLOCKER' || item.severity === 'MAJOR')) return 'FAIL';
  if (unverified.length > 0) return 'NOT_VERIFIED';
  return 'PASS';
}

export function exitCodeForStatus(status) {
  if (status === 'PASS') return 0;
  if (status === 'FAIL') return 1;
  return 2;
}

export function buildReport(input) {
  const status = computeStatus(input);
  return {
    schema_version: '1.0',
    scanner: 'uter-git-security',
    rule_version: RULE_VERSION,
    status,
    mode: input.mode ?? 'unknown',
    started_at: input.started_at,
    ended_at: input.ended_at ?? new Date().toISOString(),
    git_head: input.git_head ?? null,
    deterministic: input.deterministic ?? false,
    branch: input.branch ?? null,
    scanned_files: input.scanned_files ?? 0,
    scanned_commits: input.scanned_commits ?? null,
    commands: input.commands ?? [],
    findings: input.findings ?? [],
    blocked: input.blocked ?? [],
    unverified: input.unverified ?? [],
    stats: input.stats ?? {},
  };
}

function markdownValue(value) {
  return String(value ?? '').replaceAll('|', '\\|').replaceAll('\n', ' ');
}

export function renderMarkdown(report) {
  const lines = [
    '# 敏感信息扫描报告',
    '',
    `- 状态：${report.status}`,
    `- 扫描模式：${report.mode}`,
    `- 规则版本：${report.rule_version}`,
    `- 确定性报告：${report.deterministic ? '是' : '否'}`,
    `- HEAD：${report.git_head ?? '未知'}`,
    `- 分支：${report.branch ?? '未知'}`,
    `- 扫描文件数：${report.scanned_files}`,
    `- 扫描提交数：${report.scanned_commits ?? '不适用'}`,
    '',
    '## 执行命令',
    '',
    '| 命令 | 退出码 | 结果 |',
    '| --- | ---: | --- |',
  ];

  if (report.commands.length === 0) lines.push('| （无） | - | - |');
  for (const command of report.commands) {
    lines.push(`| ${markdownValue(command.command)} | ${command.exit_code} | ${markdownValue(command.result ?? '-')} |`);
  }

  lines.push('', '## 发现', '', '| 规则 | 严重度 | 文件 | 行号 | 脱敏摘要 |', '| --- | --- | --- | ---: | --- |');
  if (report.findings.length === 0) lines.push('| （无） | - | - | - | - |');
  for (const finding of report.findings) {
    lines.push(`| ${markdownValue(finding.rule_id)} | ${markdownValue(finding.severity)} | ${markdownValue(finding.file)} | ${finding.line ?? '-'} | ${markdownValue(finding.redacted ?? finding.reason ?? '')} |`);
  }

  lines.push('', '## 阻断与未验证项', '');
  if (report.blocked.length === 0 && report.unverified.length === 0) {
    lines.push('无。');
  } else {
    for (const item of [...report.blocked, ...report.unverified]) {
      lines.push(`- ${item.file ?? item.scope ?? 'unknown'}：${item.reason ?? item.detail ?? '未知原因'}`);
    }
  }

  lines.push('', '## 统计', '', '```json', JSON.stringify(report.stats, null, 2), '```', '');
  return lines.join('\n');
}

export function writeReports(report, outputDir) {
  fs.mkdirSync(outputDir, { recursive: true });
  const jsonPath = path.join(outputDir, 'scan-results.json');
  const mdPath = path.join(outputDir, 'secret-scan-report.md');
  fs.writeFileSync(jsonPath, `${JSON.stringify(report, null, 2)}\n`);
  // renderMarkdown() already ends with a trailing empty segment joined by '\n',
  // so the rendered text already terminates with exactly one newline. Appending
  // another '\n' produces a blank line at EOF, which `git diff --check` (and the
  // pre-commit scanner's staged-diff gate) rejects. Keep a single trailing \n.
  const rendered = renderMarkdown(report);
  fs.writeFileSync(mdPath, rendered.endsWith('\n') ? rendered : `${rendered}\n`);
  return { jsonPath, mdPath };
}
