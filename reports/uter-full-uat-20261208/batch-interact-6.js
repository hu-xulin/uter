async page => {
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208';
  const shots = base + '/shots/';
  const PAGES = [{"id": "34-12-sys", "path": "/system-settings/billing/quota", "name": "系统设置-额度设置", "group": "系统设置"}, {"id": "34-13-sys", "path": "/system-settings/billing/currency", "name": "系统设置-货币展示", "group": "系统设置"}, {"id": "34-14-sys", "path": "/system-settings/billing/payment", "name": "系统设置-支付网关", "group": "系统设置"}, {"id": "34-15-sys", "path": "/system-settings/billing/checkin", "name": "系统设置-签到奖励", "group": "系统设置"}, {"id": "34-16-sys", "path": "/system-settings/billing/model-pricing", "name": "系统设置-模型定价", "group": "系统设置"}, {"id": "34-17-sys", "path": "/system-settings/billing/group-pricing", "name": "系统设置-分组定价", "group": "系统设置"}, {"id": "34-18-sys", "path": "/system-settings/billing/channel-pricing", "name": "系统设置-渠道定价", "group": "系统设置"}, {"id": "34-19-sys", "path": "/system-settings/billing/user-pricing", "name": "系统设置-用户定价", "group": "系统设置"}, {"id": "34-20-sys", "path": "/system-settings/billing/channel-model-weight", "name": "系统设置-模型权重", "group": "系统设置"}, {"id": "34-21-sys", "path": "/system-settings/billing/pricing-source", "name": "系统设置-定价来源", "group": "系统设置"}, {"id": "34-22-sys", "path": "/system-settings/channels/featured", "name": "系统设置-优特-Router", "group": "系统设置"}];
  const HOST = 'http://127.0.0.1:3000';
  const SEL = 'button, a[href], [role="button"], input[type=checkbox], select';
  const dangerous = /^(删除|移除|清空|重置|立即支付|确认支付|去支付|立即充值|立即购买|同步数据|立即同步|发布|下线|封禁|注销账号|销毁|恢复默认|格式化|登出|退出登录|清空缓存|删除账户|解绑)/;
  const errs = [];
  const onConsole = m => { if (m.type() === 'error') errs.push('console: ' + m.text().slice(0, 200)); };
  const onPageError = e => errs.push('pageerror: ' + String(e.message).slice(0, 200));
  page.on('console', onConsole); page.on('pageerror', onPageError);
  const safeEval = async (fn, arg) => {
    try { return await page.evaluate(fn, arg); } catch (e) { return { __evalFailed: String(e.message).slice(0, 100) }; }
  };
  const collect = async () => {
    const r = await safeEval(sel => {
      const els = Array.from(document.querySelectorAll(sel)); const seen = {};
      return els.map((e, i) => {
        const box = e.getBoundingClientRect();
        const label = (e.innerText || e.getAttribute('aria-label') || e.title || e.getAttribute('placeholder') || '').replace(/\s+/g, ' ').trim().slice(0, 80);
        const href = e.getAttribute('href') || '';
        const sig = e.tagName + '|' + label + '|' + href; const occ = seen[sig] || 0; seen[sig] = occ + 1;
        return { i, sig, occ, tag: e.tagName, label, href, disabled: !!(e.disabled || e.getAttribute('aria-disabled') === 'true'), visible: box.width > 0 && box.height > 0, top: box.top };
      });
    }, SEL);
    return Array.isArray(r) ? r : [];
  };
  const out = [];
  for (const P of PAGES) {
    let status = 200, pageErr = '';
    try {
      const r = await page.goto(HOST + P.path, { waitUntil: 'domcontentloaded', timeout: 20000 });
      status = r ? r.status() : null;
      await page.waitForTimeout(800);
    } catch (e) {
      out.push({ ...P, status: 0, pageErr: String(e.message).slice(0, 150), results: [] });
      continue;
    }
    const targetUrl = HOST + P.path;
    const slug = P.id.replace(/\W+/g, '_');
    const done = new Set(); const results = []; let tested = 0;
    let baseCount = (await collect()).filter(x => x.visible).length;
    const reload = async () => {
      try { await page.goto(targetUrl, { waitUntil: 'domcontentloaded', timeout: 15000 }); } catch (e) {}
      await page.waitForTimeout(700).catch(() => {});
      baseCount = (await collect()).filter(x => x.visible).length;
    };
    let consecutiveEmpty = 0;
    while (tested < 45) {
      let items = await collect();
      let visible = items.filter(x => x.visible);
      if (!visible.length || (baseCount > 5 && visible.length < baseCount * 0.6)) {
        await reload(); items = await collect(); visible = items.filter(x => x.visible);
      }
      const next = visible.find(it => !it.disabled && !done.has(it.sig + '#' + it.occ));
      if (!next) {
        if (++consecutiveEmpty >= 2) break;
        await reload(); items = await collect();
        if (items.filter(x => x.visible).some(it => !done.has(it.sig + '#' + it.occ))) continue;
        break;
      }
      consecutiveEmpty = 0;
      done.add(next.sig + '#' + next.occ);
      if (next.tag === 'BUTTON' && dangerous.test(next.label)) { results.push({ ...next, result: 'SKIP_DESTRUCTIVE' }); continue; }
      if (!next.label && !next.href) { results.push({ ...next, result: 'SKIP_UNLABELED' }); continue; }
      if (next.tag === 'A' && next.href && !next.href.startsWith('/') && !next.href.startsWith('#')) { results.push({ ...next, result: 'SKIP_EXTERNAL' }); continue; }
      errs.length = 0;
      let result = 'CLICKED', detail = '', shot = '', navigated = false;
      try {
        const before = page.url();
        const loc = page.locator(SEL).nth(next.i);
        try { await loc.scrollIntoViewIfNeeded({ timeout: 1000 }); } catch (x) {}
        try { await loc.click({ timeout: 1800, force: true }); }
        catch (e) {
          if (/outside of the viewport|not visible/i.test(e.message)) {
            await page.evaluate(({i, sel}) => { const el = document.querySelectorAll(sel)[i]; if (el) el.scrollIntoView({ block: 'center' }); }, {i: next.i, sel: SEL}).catch(() => {});
            await loc.click({ timeout: 1200, force: true });
          } else throw e;
        }
        await page.waitForTimeout(140).catch(() => {});
        try { navigated = page.url() !== before; } catch (e) { navigated = true; }
        const after = await safeEval(() => ({
          url: location.href,
          dialogs: document.querySelectorAll('[role=dialog][data-state=open],[data-slot=dialog-content]').length,
          toast: Array.from(document.querySelectorAll('[role=status],[data-slot=toast],[role=alert]')).map(e => (e.innerText || '').replace(/\s+/g, ' ').trim().slice(0, 90)).filter(Boolean).slice(0, 2)
        }), null);
        const ok = !after.__evalFailed;
        const dialogs = ok ? after.dialogs : 0;
        const toast = ok ? after.toast : [];
        detail = JSON.stringify({ url: ok ? after.url.replace(HOST, '') : 'evalDestroyed', dialogs, toast });
        if (navigated || dialogs > 0 || toast.length > 0 || errs.length) {
          const fname = 'iat-' + slug + '-' + next.i + '.jpg';
          try { await page.screenshot({ path: shots + fname, type: 'jpeg', quality: 30, timeout: 8000 }); shot = fname; } catch (x) {}
        }
        if (navigated || dialogs > 0) { await reload(); detail += ' RELOADED'; }
        else {
          try { await page.keyboard.press('Escape'); } catch (x) {}
          await page.waitForTimeout(50).catch(() => {});
        }
        if (errs.length) result = 'ERROR';
      } catch (e) {
        result = 'CLICK_FAILED'; detail = String(e.message).slice(0, 140);
        try { await page.keyboard.press('Escape'); } catch (x) {}
        await reload();
      }
      results.push({ ...next, result, detail, errs: errs.slice(0, 2), shot }); tested++;
    }
    out.push({ ...P, status, pageErr, tested, results });
  }
  page.off('console', onConsole); page.off('pageerror', onPageError);
  return out;
}
