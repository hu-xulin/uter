async page => {
  const P={"id": "34-20-sys", "path": "/system-settings/billing/channel-model-weight", "name": "系统设置-模型权重", "group": "系统设置"};const HOST='http://127.0.0.1:3000';const shots='/Users/lincolnhu/uter/reports/uter-full-uat-20261208/shots/';
  await page.goto(HOST+P.path,{waitUntil:'domcontentloaded',timeout:20000});
  await page.waitForTimeout(2000);
  const info=await page.evaluate(()=>({url:location.href,btn:document.querySelectorAll('button').length,links:document.querySelectorAll('a').length,bodyLen:(document.body.innerText||'').length}));
  await page.screenshot({path:shots+'view-'+P.id.replace(/\W+/g,'_')+'.png',timeout:12000}).catch(()=>{});
  return {...P,info};
}
