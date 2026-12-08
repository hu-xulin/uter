async page => {
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208';
  const shots = base + '/shots/';
  const origin = page.url();
  const SEL = 'button, a[href], [role="button"], input[type=checkbox], select';
  const dangerous = /^(删除|移除|清空|重置|立即支付|确认支付|去支付|立即充值|立即购买|同步数据|立即同步|发布|下线|封禁|注销账号|销毁|恢复默认|格式化|登出|退出登录|清空缓存|删除账户|解绑)/;
  const results = [];
  const errs = [];
  const onConsole = m => { if (m.type() === 'error') errs.push('console: ' + m.text().slice(0, 220)); };
  const onPageError = e => errs.push('pageerror: ' + String(e.message).slice(0, 220));
  page.on('console', onConsole); page.on('pageerror', onPageError);

  const collect = () => page.evaluate(sel => {
    const els = Array.from(document.querySelectorAll(sel));
    const seen = {};
    return els.map((e, i) => {
      const r = e.getBoundingClientRect();
      const label = (e.innerText || e.getAttribute('aria-label') || e.title || e.getAttribute('placeholder') || '').replace(/\s+/g, ' ').trim().slice(0, 80);
      const href = e.getAttribute('href') || '';
      const sig = e.tagName + '|' + label + '|' + href;
      const occ = seen[sig] || 0; seen[sig] = occ + 1;
      return { i, sig, occ, tag: e.tagName, label, href, disabled: !!(e.disabled || e.getAttribute('aria-disabled') === 'true'), visible: r.width > 0 && r.height > 0 };
    });
  }, SEL);

  const done = new Set();
  const cap = 80;
  let tested = 0;
  let stall = 0;
  const slug = origin.replace('http://127.0.0.1:3000', '').replace(/\W+/g, '_') || 'home';
  while (tested < cap) {
    const items = await collect();
    const next = items.find(it => it.visible && !it.disabled && !done.has(it.sig + '#' + it.occ));
    if (!next) break;
    done.add(next.sig + '#' + next.occ);
    if (next.tag === 'BUTTON' && dangerous.test(next.label)) { results.push({ ...next, result: 'SKIP_DESTRUCTIVE' }); continue; }
    if (!next.label && !next.href) { results.push({ ...next, result: 'SKIP_UNLABELED' }); continue; }
    if (next.tag === 'A' && next.href && !next.href.startsWith('/') && !next.href.startsWith('#')) { results.push({ ...next, result: 'SKIP_EXTERNAL' }); continue; }
    errs.length = 0;
    const beforeUrl = page.url();
    let result = 'CLICKED', detail = '', shot = '';
    try {
      const loc = page.locator(SEL).nth(next.i);
      await loc.click({ timeout: 2000, force: true });
      await page.waitForTimeout(230);
      const after = await page.evaluate(() => ({
        url: location.href,
        dialogs: document.querySelectorAll('[role=dialog],[data-slot=dialog-content],[role=menu]').length,
        toast: Array.from(document.querySelectorAll('[role=status],[data-slot=toast],[role=alert]')).map(e => (e.innerText || '').replace(/\s+/g, ' ').trim().slice(0, 100)).filter(Boolean).slice(0, 3)
      }));
      const navigated = after.url !== beforeUrl;
      const changed = navigated || after.dialogs > 0 || after.toast.length > 0 || errs.length > 0;
      detail = JSON.stringify({ url: after.url.replace('http://127.0.0.1:3000', ''), dialogs: after.dialogs, toast: after.toast });
      if (changed) {
        const fname = 'iat-' + slug + '-' + next.i + '.jpg';
        try { await page.screenshot({ path: shots + fname, type: 'jpeg', quality: 35, timeout: 10000 }); shot = fname; } catch (x) {}
      }
      if (navigated) {
        await page.goto(origin, { waitUntil: 'domcontentloaded', timeout: 18000 });
        await page.waitForTimeout(650);
        detail += ' NAV_BACK';
      } else {
        await page.keyboard.press('Escape');
        await page.waitForTimeout(80);
      }
      if (errs.length) result = 'ERROR';
    } catch (e) {
      result = 'CLICK_FAILED'; detail = String(e.message).slice(0, 160);
      try { await page.keyboard.press('Escape'); } catch (x) {}
      if (page.url() !== origin) { await page.goto(origin, { waitUntil: 'domcontentloaded' }).catch(() => {}); await page.waitForTimeout(350); }
    }
    results.push({ ...next, result, detail, errs: errs.slice(0, 3), shot });
    tested++;
  }
  page.off('console', onConsole); page.off('pageerror', onPageError);
  return { page: origin.replace('http://127.0.0.1:3000', ''), totalClicked: tested, seen: done.size, results };
}
