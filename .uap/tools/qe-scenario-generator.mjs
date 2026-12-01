#!/usr/bin/env node
/**
 * UAP-QE scenario generator — binds the REAL requirement behavior suite to
 * executable test scenarios. Every generated scenario uses the distinct
 * `REQ_ASSERT <requirement_id> PASS` line emitted by the behavior suite after a
 * real runtime/command assertion. No scenario is marked PASS here.
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { REQUIREMENT_IDS } from './requirement-behavior-suite.mjs';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const SCENARIO_FILE = path.join(ROOT, '.uap/config/qe-scenarios.yaml');

const text = fs.readFileSync(SCENARIO_FILE, 'utf8');
const existingIds = new Set([...text.matchAll(/^\s*-\s*scenario_id:\s*(\S+)/gm)].map((m) => m[1]));
const missing = REQUIREMENT_IDS.filter((id) => !existingIds.has(`QE-SC-${id}-BEHAVIOR-001`));

const blocks = missing.map((id) => [
  `  - scenario_id: QE-SC-${id}-BEHAVIOR-001`,
  `    requirement_id: ${id}`,
  '    module: .uap/tools/requirement-behavior-suite.mjs',
  `    function: 真实行为断言 ${id}`,
  '    risk_level: High',
  '    test_type: functional',
  '    precondition: 当前工作区 + 真实 runtime/Go/Node 测试命令',
  `    input: 执行行为套件并查找 REQ_ASSERT ${id} PASS`,
  '    steps: [执行行为套件, 校验专属 PASS 行, 绑定当前 execution]',
  `    expected: stdout 包含 REQ_ASSERT ${id} PASS 且退出码为 0`,
  `    assertion: "REQ_ASSERT ${id} PASS"`,
  '    actual: 未执行',
  '    automation: "node .uap/tools/requirement-behavior-suite.mjs"',
  '    environment: isolated_local',
  '    git_head: null',
  '    execution_id: null',
  '    status: NOT_TESTED',
  '',
].join('\n'));

if (blocks.length) {
  const separator = text.endsWith('\n') ? '' : '\n';
  fs.writeFileSync(SCENARIO_FILE, `${text}${separator}${blocks.join('\n')}`);
}

console.log(JSON.stringify({
  registry: 'UAP-QE-SCENARIO-GENERATOR',
  existing_scenarios: existingIds.size,
  behavior_requirements: REQUIREMENT_IDS.length,
  added_scenarios: blocks.length,
  scenario_file: '.uap/config/qe-scenarios.yaml',
  honesty: '只生成可执行场景骨架；PASS 必须由 qe-scenario-executor 真实执行后写入',
}, null, 2));
