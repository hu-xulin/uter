async page => {
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208';
  const pages = [{"id": "01-home", "path": "/", "name": "首页", "group": "公开"}, {"id": "02-pricing", "path": "/pricing", "name": "定价", "group": "公开"}, {"id": "03-rankings", "path": "/rankings", "name": "排行", "group": "公开"}, {"id": "04-docs", "path": "/docs", "name": "文档", "group": "公开"}, {"id": "05-about", "path": "/about", "name": "关于", "group": "公开"}, {"id": "06-dashboard-overview", "path": "/dashboard/overview", "name": "管理-概览", "group": "控制台"}, {"id": "07-dashboard-models", "path": "/dashboard/models", "name": "管理-数据看板", "group": "控制台"}, {"id": "08-playground", "path": "/playground", "name": "游乐场", "group": "控制台"}, {"id": "09-keys", "path": "/keys", "name": "API 密钥", "group": "控制台"}, {"id": "10-usage-common", "path": "/usage-logs/common", "name": "使用日志", "group": "控制台"}, {"id": "11-usage-audit", "path": "/usage-logs/audit", "name": "审计日志", "group": "控制台"}, {"id": "12-usage-task", "path": "/usage-logs/task", "name": "任务日志", "group": "控制台"}, {"id": "13-wallet", "path": "/wallet", "name": "钱包", "group": "控制台"}, {"id": "14-redeem", "path": "/redeem", "name": "兑换码", "group": "控制台"}, {"id": "15-referral", "path": "/referral", "name": "推荐计划", "group": "控制台"}, {"id": "16-checkin", "path": "/checkin", "name": "每日签到", "group": "控制台"}, {"id": "17-profile", "path": "/profile", "name": "设置", "group": "控制台"}, {"id": "18-security", "path": "/security", "name": "安全与访问", "group": "控制台"}, {"id": "19-organization", "path": "/organization", "name": "组织", "group": "控制台"}, {"id": "20-channels", "path": "/channels", "name": "渠道", "group": "管理"}, {"id": "21-models-metadata", "path": "/models/metadata", "name": "模型", "group": "管理"}, {"id": "22-upstream-monitor", "path": "/upstream-monitor", "name": "监测", "group": "管理"}, {"id": "23-users", "path": "/users", "name": "用户", "group": "管理"}, {"id": "24-subscriptions", "path": "/subscriptions", "name": "订阅", "group": "管理"}, {"id": "25-redemption-codes", "path": "/redemption-codes", "name": "兑换码管理", "group": "管理"}, {"id": "26-task-plugins", "path": "/task-plugins", "name": "渠道插件", "group": "管理"}, {"id": "27-request-processing", "path": "/request-processing", "name": "请求处理", "group": "管理"}, {"id": "28-system-info", "path": "/system-info", "name": "系统信息", "group": "管理"}, {"id": "29-system-settings", "path": "/system-settings/site", "name": "系统设置", "group": "管理"}, {"id": "30-billing", "path": "/billing", "name": "计费", "group": "管理"}, {"id": "31-content", "path": "/content", "name": "内容", "group": "管理"}, {"id": "32-operations", "path": "/operations", "name": "运营", "group": "管理"}, {"id": "33-site", "path": "/site", "name": "站点", "group": "管理"}];
  const from = 12, to = 24;
  const results = [];
  for (const p of pages.slice(from, to)) {
    const errors = [], badResponses = [];
    const onConsole = m => { if (m.type() === 'error') errors.push('console: ' + m.text().slice(0, 400)); };
    const onPageError = e => errors.push('pageerror: ' + String(e.message).slice(0, 400));
    const onResponse = r => { if (r.status() >= 400 && r.url().includes('127.0.0.1:3000')) badResponses.push(r.status() + ' ' + r.url().replace('http://127.0.0.1:3000','').slice(0,180)); };
    page.on('console', onConsole); page.on('pageerror', onPageError); page.on('response', onResponse);
    let httpStatus = null, info = {}, fail = null;
    try {
      const resp = await page.goto('http://127.0.0.1:3000' + p.path, { waitUntil: 'domcontentloaded', timeout: 30000 });
      httpStatus = resp ? resp.status() : null;
      await page.waitForTimeout(1600);
      await page.screenshot({ path: base + '/shots/' + p.id + '.png', fullPage: false, timeout: 20000 });
      info = await page.evaluate(() => ({
        title: document.title,
        url: location.href,
        h1: Array.from(document.querySelectorAll('h1')).map(x => (x.innerText || '').trim()).slice(0, 3),
        buttons: document.querySelectorAll('button').length,
        links: document.querySelectorAll('a').length,
        inputs: document.querySelectorAll('input,select,textarea').length,
        bodyLen: (document.body.innerText || '').length,
        bodyHead: (document.body.innerText || '').replace(/\s+/g, ' ').slice(0, 300)
      }));
    } catch (e) { fail = String(e.message).slice(0, 400); }
    page.off('console', onConsole); page.off('pageerror', onPageError); page.off('response', onResponse);
    results.push({ ...p, httpStatus, errors, badResponses: Array.from(new Set(badResponses)).slice(0, 10), info, fail });
  }
  return results;
}
