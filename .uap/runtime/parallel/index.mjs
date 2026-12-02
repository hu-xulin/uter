/**
 * 并行开发隔离与测试调度：统一入口。
 *
 * 能力清单（对应 UAP 治理项）：
 *   AI Session Registry / Workspace Isolation / File Conflict Detection /
 *   Test Environment Isolation / Test Scheduler / Resource Monitoring /
 *   Test Deduplication / Test Impact Analysis / Integration Gate / Regression Gate
 */
import path from 'node:path';

import { nowISO } from '../_lib/util.mjs';
import * as session from './session.mjs';
import * as testenv from './testenv.mjs';
import * as impact from './impact.mjs';

export const component = 'parallel';
export const version = '1.0.0';

export { session, testenv, impact };

export const capabilities = [
  'AI Session Registry',
  'Workspace Isolation',
  'File Conflict Detection',
  'Test Environment Isolation',
  'Test Scheduler',
  'Resource Monitoring',
  'Test Deduplication',
  'Test Impact Analysis',
  'Integration Gate',
  'Regression Test Gate',
];

/** 真实自检：全部是纯函数与真实文件读取，不创建 worktree、不写共享状态。 */
export function health() {
  const checks = {};
  try {
    const policy = testenv.loadPolicy();
    checks.policy_loaded = Boolean(policy.version);
    checks.port_range_valid = Boolean(policy.port_range && policy.port_range.start < policy.port_range.end);
    checks.protected_ports_declared = Array.isArray(policy.protected_ports) && policy.protected_ports.includes(3000);
    checks.impact_map_present = Array.isArray(policy.impact_map) && policy.impact_map.length > 0;
    checks.shared_surfaces_present = Array.isArray(policy.shared_surfaces) && policy.shared_surfaces.length > 0;
  } catch {
    checks.policy_loaded = false;
  }

  // glob 语义：** 跨目录、* 不跨目录。
  checks.glob_double_star = session.globToRegExp('service/**').test('service/a/b.go');
  checks.glob_single_star_scoped = !session.globToRegExp('service/*').test('service/a/b.go');
  checks.glob_exact = session.globToRegExp('model/pricing.go').test('model/pricing.go');

  // 共享面命中必须真实生效。
  try {
    const policy = testenv.loadPolicy();
    checks.shared_surface_match = Boolean(session.matchAny('model/pricing.go', policy.shared_surfaces || []));
    checks.shared_surface_no_false_positive = !session.matchAny('web/src/features/channels/foo.tsx', policy.shared_surfaces || []);
  } catch {
    checks.shared_surface_match = false;
  }

  // 生产库保护必须 fail-closed。
  try {
    const root = session.mainRepoRoot();
    let rejected = false;
    try {
      testenv.assertDisposableDb(path.join(root, 'one-api.db'));
    } catch {
      rejected = true;
    }
    checks.disposable_db_guard = rejected;
    checks.disposable_db_allows_temp = (() => {
      try {
        testenv.assertDisposableDb(path.join(root, '.ai-test-runs', 'x', 'test.db'));
        return true;
      } catch {
        return false;
      }
    })();
  } catch {
    checks.disposable_db_guard = false;
  }

  // 资源感知并发必须落在 [1, max]。
  try {
    const policy = testenv.loadPolicy();
    const out = testenv.computeConcurrency({ policy, resources: { cpu_cores: 16, load1: 1, load_ratio: 0.06, free_mem_mb: 8192, free_disk_mb: 102400 } });
    checks.concurrency_bounded = out.concurrency >= 1 && out.concurrency <= (policy.resource_limits?.max_test_concurrency ?? 4);
    const low = testenv.computeConcurrency({ policy, resources: { cpu_cores: 16, load1: 15, load_ratio: 0.94, free_mem_mb: 8192, free_disk_mb: 102400 } });
    checks.concurrency_backs_off_on_load = low.concurrency === 1 && low.reasons.length > 0;
  } catch {
    checks.concurrency_bounded = false;
  }

  // 影响分析：未知文件必须回退而非跳过。
  try {
    const out = impact.analyzeImpact({ files: ['unknown/dir/thing.xyz'] });
    checks.impact_falls_back = out.level === 'L3' && out.unmapped.length === 1;
    const shared = impact.analyzeImpact({ files: ['model/pricing.go'] });
    checks.impact_widens_on_shared_surface = shared.level === 'L2' || shared.level === 'L3';
  } catch {
    checks.impact_falls_back = false;
  }

  const ok = Object.values(checks).every(Boolean);
  return { component, version, ok, checks, checked_at: nowISO() };
}

export async function execute(task) {
  const action = task?.inputs?.action || 'health';
  if (action === 'health') return { status: 'SUCCEEDED', summary: 'parallel health', outputs: health() };
  return { status: 'FAILED', summary: `unsupported action: ${action}` };
}
