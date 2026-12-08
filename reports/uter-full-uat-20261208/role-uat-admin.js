// 多角色权限浏览器实测：传入 ROLE 上下文，验证各角色可见页面与越权拦截
async page => {
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208/shots/';
  const ctx = {"role": "Admin(role=10)", "user": "qa_admin", "pass": "UatAdmin#2026!", "prefix": "role-admin", "paths": [["dashboard", "/dashboard/overview", "仪表盘-应可见"], ["users", "/users", "用户管理-管理页应可见"], ["channels", "/channels", "渠道管理-应可见"], ["system", "/system-settings/site", "系统设置-应被拒"], ["root-option", "/system-settings/operations/update-checker", "系统维护-应被拒"]]};
  const out = [];
  const snap = async (id, label) => {
    await page.screenshot({ path: base + id + '.png', timeout: 15000 }).catch(() => {});
    const body = (await page.evaluate(() => document.body.innerText || '').catch(() => '')).replace(/\s+/g, ' ');
    return { id, label, url: page.url().replace('http://127.0.0.1:3000', ''), body: body.slice(0, 200) };
  };
  // 登录
  await page.goto('http://127.0.0.1:3000/sign-in', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(900);
  await page.getByRole('textbox', { name: '用户名或电子邮件' }).fill(ctx.user);
  await page.getByRole('textbox', { name: '密码' }).fill(ctx.pass);
  const agree = page.getByRole('checkbox', { name: /我已阅读并同意/ });
  if (!(await agree.isChecked())) await agree.check();
  await page.getByRole('button', { name: '登录', exact: true }).click();
  await page.waitForTimeout(2200);
  out.push(await snap(ctx.prefix + '-01-login', ctx.role + ' 登录'));

  // 侧边栏可见项
  const nav = await page.evaluate(() => Array.from(document.querySelectorAll('a[href^="/"]')).map(a => ({
    text: (a.innerText || '').replace(/\s+/g, ' ').trim(), href: a.getAttribute('href')
  })).filter(x => x.text && x.href).slice(0, 60));
  out.push({ id: ctx.prefix + '-nav', label: ctx.role + ' 侧边栏可见项', links: nav });

  // 逐个访问代表性页面
  for (const [id, path, label] of ctx.paths) {
    try {
      const r = await page.goto('http://127.0.0.1:3000' + path, { waitUntil: 'domcontentloaded', timeout: 15000 });
      await page.waitForTimeout(900);
      const d = await page.evaluate(() => ({
        url: location.href.replace('http://127.0.0.1:3000', ''),
        body: (document.body.innerText || '').replace(/\s+/g, ' ').slice(0, 180),
        buttons: document.querySelectorAll('button').length
      }));
      await page.screenshot({ path: base + ctx.prefix + '-' + id + '.png', timeout: 12000 }).catch(() => {});
      const denied = /无权|无权限|禁止|forbidden|403|没有权限|权限不足|访问被拒/i.test(d.body) || d.url.includes('/sign-in');
      out.push({ id: ctx.prefix + '-' + id, label, http: r ? r.status() : null, ...d, denied });
    } catch (e) {
      out.push({ id: ctx.prefix + '-' + id, label, error: String(e.message).slice(0, 150) });
    }
  }
  return out;
}
