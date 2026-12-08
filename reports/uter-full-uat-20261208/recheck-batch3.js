async page => {
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208';
  const shots = base + '/shots/';
  const PAGES = [{"id": "34-16-sys", "path": "/system-settings/billing/model-pricing", "name": "系统设置-模型定价", "group": "系统设置"}, {"id": "34-17-sys", "path": "/system-settings/billing/group-pricing", "name": "系统设置-分组定价", "group": "系统设置"}, {"id": "34-18-sys", "path": "/system-settings/billing/channel-pricing", "name": "系统设置-渠道定价", "group": "系统设置"}, {"id": "34-19-sys", "path": "/system-settings/billing/user-pricing", "name": "系统设置-用户定价", "group": "系统设置"}, {"id": "34-20-sys", "path": "/system-settings/billing/channel-model-weight", "name": "系统设置-模型权重", "group": "系统设置"}, {"id": "34-21-sys", "path": "/system-settings/billing/pricing-source", "name": "系统设置-定价来源", "group": "系统设置"}, {"id": "34-22-sys", "path": "/system-settings/channels/featured", "name": "系统设置-优特-Router", "group": "系统设置"}, {"id": "34-25-sys", "path": "/system-settings/channels/utergpt", "name": "系统设置-优特-GPT", "group": "系统设置"}];
  const HOST = 'http://127.0.0.1:3000';
  const SEL = 'button, a[href], [role="button"], input[type=checkbox], select';
  const dangerous = /^(删除|移除|清空|重置|立即支付|确认支付|去支付|立即充值|立即购买|同步数据|立即同步|发布|下线|封禁|注销账号|销毁|恢复默认|格式化|登出|退出登录|清空缓存|删除账户|解绑|切换侧边栏)/;
  const errs = [];
  const onConsole = m => { if (m.type() === 'error') errs.push('console: ' + m.text().slice(0, 160)); };
  const onPageError = e => errs.push('pageerror: ' + String(e.message).slice(0, 160));
  page.on('console', onConsole); page.on('pageerror', onPageError);
  const safeEval = async (fn, arg) => { try { return await page.evaluate(fn, arg); } catch (e) { return { __failed: String(e.message).slice(0, 80) }; } };
  const collect = async () => {
    const r = await safeEval(sel => {
      const els = Array.from(document.querySelectorAll(sel)); const seen = {};
      return els.map((e, i) => {
        const box = e.getBoundingClientRect();
        const label = (e.innerText || e.getAttribute('aria-label') || e.title || e.getAttribute('placeholder') || '').replace(/\s+/g, ' ').trim().slice(0, 80);
        const href = e.getAttribute('href') || '';
        const sig = e.tagName + '|' + label + '|' + href; const occ = seen[sig] || 0; seen[sig] = occ + 1;
        return { i, sig, occ, tag: e.tagName, label, href, disabled: !!(e.disabled || e.getAttribute('aria-disabled') === 'true'), visible: box.width > 0 && box.height > 0 };
      });
    }, SEL);
    return Array.isArray(r) ? r : [];
  };
  const out = [];
  for (const P of PAGES) {
    const slug = P.id.replace(/\W+/g, '_');
    let status = 200, pageErr = '';
    try {
      const r = await page.goto(HOST + P.path, { waitUntil: 'domcontentloaded', timeout: 20000 });
      status = r ? r.status() : null;
      await page.waitForTimeout(1600);
      // 强制展开侧边栏：若主导航链接不可见，点击切换按钮
      const navState = await safeEval(() => {
        const links = Array.from(document.querySelectorAll('a[href^="/"]'));
        const visible = links.filter(a => { const b = a.getBoundingClientRect(); return b.width > 0 && b.height > 0; });
        return { total: links.length, visible: visible.length };
      }, null);
      if (!navState.__failed && navState.visible < 5) {
        const toggle = page.getByRole('button', { name: '切换侧边栏' }).first();
        if (await toggle.count()) { await toggle.click().catch(() => {}); await page.waitForTimeout(500); }
      }
    } catch (e) { out.push({ ...P, status: 0, pageErr: String(e.message).slice(0, 120), results: [], tested: 0 }); continue; }
    const done = new Set(); const results = []; let tested = 0;
    while (tested < 50) {
      const items = (await collect()).filter(x => x.visible && !x.disabled);
      const next = items.find(it => !done.has(it.sig + '#' + it.occ));
      if (!next) break;
      done.add(next.sig + '#' + next.occ);
      if (next.tag === 'BUTTON' && dangerous.test(next.label)) { results.push({ ...next, result: 'SKIP_DESTRUCTIVE' }); continue; }
      if (!next.label && !next.href) { results.push({ ...next, result: 'SKIP_UNLABELED' }); continue; }
      if (next.tag === 'A' && next.href && !next.href.startsWith('/') && !next.href.startsWith('#')) { results.push({ ...next, result: 'SKIP_EXTERNAL' }); continue; }
      errs.length = 0;
      let result = 'CLICKED', detail = '', shot = '';
      try {
        const before = page.url();
        const loc = page.locator(SEL).nth(next.i);
        await loc.click({ timeout: 1500, force: true });
        await page.waitForTimeout(100);
        const navigated = page.url() !== before;
        const after = await safeEval(() => ({
          url: location.href,
          dialogs: document.querySelectorAll('[role=dialog][data-state=open],[data-slot=dialog-content]').length,
          toast: Array.from(document.querySelectorAll('[role=status],[data-slot=toast]')).map(e => (e.innerText || '').replace(/\s+/g, ' ').trim().slice(0, 80)).filter(Boolean).slice(0, 2)
        }), null);
        const ok = !after.__failed;
        detail = JSON.stringify({ url: ok ? after.url.replace(HOST, '') : 'evalFailed', dialogs: ok ? after.dialogs : 0, toast: ok ? after.toast : [] });
        if (navigated || (ok && after.dialogs > 0) || errs.length) {
          const fname = 'recheck-' + slug + '-' + next.i + '.jpg';
          try { await page.screenshot({ path: shots + fname, type: 'jpeg', quality: 30, timeout: 8000 }); shot = fname; } catch (x) {}
        }
        if (navigated) { await page.goto(HOST + P.path, { waitUntil: 'domcontentloaded', timeout: 15000 }).catch(() => {}); await page.waitForTimeout(600).catch(() => {}); detail += ' RELOADED'; }
        else { await page.keyboard.press('Escape').catch(() => {}); await page.waitForTimeout(40).catch(() => {}); }
        if (errs.length) result = 'ERROR';
      } catch (e) {
        result = 'CLICK_FAILED'; detail = String(e.message).slice(0, 120);
        await page.goto(HOST + P.path, { waitUntil: 'domcontentloaded', timeout: 15000 }).catch(() => {});
        await page.waitForTimeout(500).catch(() => {});
      }
      results.push({ ...next, result, detail, errs: errs.slice(0, 2), shot }); tested++;
    }
    out.push({ ...P, status, pageErr, tested, results });
  }
  page.off('console', onConsole); page.off('pageerror', onPageError);
  return out;
}
