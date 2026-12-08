async page => {
  const fs = require('fs');
  const base = '/Users/lincolnhu/uter/reports/uter-full-uat-20261208';
  const pages = JSON.parse(fs.readFileSync(base + '/pages.json', 'utf8'));
  const from = Number(process.env.UAT_FROM || 0);
  const to = Number(process.env.UAT_TO || pages.length);
  const results = [];
  for (const p of pages.slice(from, to)) {
    const errors = [];
    const badResponses = [];
    const onConsole = m => { if (m.type() === 'error') errors.push('console: ' + m.text().slice(0, 400)); };
    const onPageError = e => errors.push('pageerror: ' + String(e.message).slice(0, 400));
    const onResponse = r => { if (r.status() >= 400 && r.url().includes('127.0.0.1:3000')) badResponses.push(r.status() + ' ' + r.url().replace('http://127.0.0.1:3000','').slice(0,180)); };
    page.on('console', onConsole);
    page.on('pageerror', onPageError);
    page.on('response', onResponse);
    let httpStatus = null;
    let info = {};
    let fail = null;
    try {
      const resp = await page.goto('http://127.0.0.1:3000' + p.path, { waitUntil: 'domcontentloaded', timeout: 30000 });
      httpStatus = resp ? resp.status() : null;
      await page.waitForTimeout(1800);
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
    } catch (e) {
      fail = String(e.message).slice(0, 400);
    }
    page.off('console', onConsole);
    page.off('pageerror', onPageError);
    page.off('response', onResponse);
    results.push({ ...p, httpStatus, errors, badResponses: Array.from(new Set(badResponses)).slice(0, 10), info, fail });
  }
  fs.writeFileSync(base + '/scan-result-' + from + '-' + to + '.json', JSON.stringify(results, null, 2));
  return results.map(r => r.id + ' | HTTP ' + r.httpStatus + ' | err ' + r.errors.length + ' | bad ' + r.badResponses.length + ' | ' + (r.fail || 'OK') + ' | ' + (r.info.bodyHead || '').slice(0, 60)).join('\n');
}
