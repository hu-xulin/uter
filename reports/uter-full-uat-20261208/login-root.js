async page => {
  await page.goto('http://127.0.0.1:3000/sign-in', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(1000);
  const user = page.getByRole('textbox', { name: '用户名或电子邮件' });
  if (await user.count()) {
    await user.fill('Uter.ai');
    await page.getByRole('textbox', { name: '密码' }).fill('Uter$AI@888!.');
    const a = page.getByRole('checkbox', { name: /我已阅读并同意/ });
    if (!(await a.isChecked())) await a.check();
    await page.getByRole('button', { name: '登录', exact: true }).click();
    await page.waitForTimeout(2200);
  }
  // 验证登录结果，未登录则重试
  for (let k = 0; k < 3; k++) {
    const u = page.url();
    if (u.includes('/sign-in')) {
      await page.waitForTimeout(3000);
      const user2 = page.getByRole('textbox', { name: '用户名或电子邮件' });
      if (await user2.count()) {
        await user2.fill('Uter.ai');
        await page.getByRole('textbox', { name: '密码' }).fill('Uter$AI@888!.');
        const a2 = page.getByRole('checkbox', { name: /我已阅读并同意/ });
        if (!(await a2.isChecked())) await a2.check();
        await page.getByRole('button', { name: '登录', exact: true }).click();
        await page.waitForTimeout(2500);
      }
    }
  }
  return { url: page.url(), loggedIn: !page.url().includes('/sign-in') };
}
