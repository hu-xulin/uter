async page => {
  const P = {"id": "34-20-sys", "path": "/system-settings/billing/channel-model-weight", "name": "系统设置-模型权重", "group": "系统设置"};
  const HOST='http://127.0.0.1:3000';
  const shots='/Users/lincolnhu/uter/reports/uter-full-uat-20261208/shots/';
  const SEL='button, a[href], [role="button"], input[type=checkbox], select';
  const dangerous=/^(删除|移除|清空|重置|立即支付|确认支付|去支付|立即充值|立即购买|同步数据|立即同步|发布|下线|封禁|注销账号|销毁|恢复默认|格式化|登出|退出登录|清空缓存|删除账户|解绑|切换侧边栏)/;
  const errs=[];
  const onC=m=>{if(m.type()==='error')errs.push('console: '+m.text().slice(0,160))};
  const onE=e=>errs.push('pageerror: '+String(e.message).slice(0,160));
  page.on('console',onC);page.on('pageerror',onE);
  const status=(await page.goto(HOST+P.path,{waitUntil:'domcontentloaded',timeout:20000})).status();
  await page.waitForTimeout(2200);
  // 确保侧边栏展开
  const navVisible=await page.evaluate(()=>Array.from(document.querySelectorAll('a[href^="/"]')).filter(a=>{const b=a.getBoundingClientRect();return b.width>0&&b.height>0}).length).catch(()=>0);
  if(navVisible<5){const t=page.getByRole('button',{name:'切换侧边栏'}).first();if(await t.count()){await t.click().catch(()=>{});await page.waitForTimeout(500)}}
  const collect=async()=>page.evaluate(sel=>{
    const els=Array.from(document.querySelectorAll(sel));const seen={};
    return els.map((e,i)=>{const b=e.getBoundingClientRect();const label=(e.innerText||e.getAttribute('aria-label')||e.title||e.getAttribute('placeholder')||'').replace(/\s+/g,' ').trim().slice(0,80);const href=e.getAttribute('href')||'';const sig=e.tagName+'|'+label+'|'+href;const occ=seen[sig]||0;seen[sig]=occ+1;return {i,sig,occ,tag:e.tagName,label,href,disabled:!!(e.disabled||e.getAttribute('aria-disabled')==='true'),visible:b.width>0&&b.height>0}})
  },SEL).catch(()=>[]);
  const slug=P.id.replace(/\W+/g,'_');
  const done=new Set();const results=[];let tested=0;
  while(tested<50){
    const items=(await collect()).filter(x=>x.visible&&!x.disabled);
    const next=items.find(it=>!done.has(it.sig+'#'+it.occ));
    if(!next)break;
    done.add(next.sig+'#'+next.occ);
    if(next.tag==='BUTTON'&&dangerous.test(next.label)){results.push({...next,result:'SKIP_DESTRUCTIVE'});continue}
    if(!next.label&&!next.href){results.push({...next,result:'SKIP_UNLABELED'});continue}
    if(next.tag==='A'&&next.href&&!next.href.startsWith('/')&&!next.href.startsWith('#')){results.push({...next,result:'SKIP_EXTERNAL'});continue}
    errs.length=0;
    let result='CLICKED',detail='',shot='';
    try{
      const before=page.url();
      await page.locator(SEL).nth(next.i).click({timeout:1500,force:true});
      await page.waitForTimeout(100);
      const navigated=page.url()!==before;
      const after=await page.evaluate(()=>({url:location.href,dialogs:document.querySelectorAll('[role=dialog][data-state=open],[data-slot=dialog-content]').length,toast:Array.from(document.querySelectorAll('[role=status],[data-slot=toast]')).map(e=>(e.innerText||'').replace(/\s+/g,' ').trim().slice(0,80)).filter(Boolean).slice(0,2)})).catch(()=>({url:before,dialogs:0,toast:[]}));
      detail=JSON.stringify({url:after.url.replace(HOST,''),dialogs:after.dialogs,toast:after.toast});
      if(navigated||after.dialogs>0||errs.length){const f='final-'+slug+'-'+next.i+'.jpg';try{await page.screenshot({path:shots+f,type:'jpeg',quality:30,timeout:8000});shot=f}catch(x){}}
      if(navigated){await page.goto(HOST+P.path,{waitUntil:'domcontentloaded',timeout:15000}).catch(()=>{});await page.waitForTimeout(1000).catch(()=>{});detail+=' RELOADED'}
      else{await page.keyboard.press('Escape').catch(()=>{});await page.waitForTimeout(40).catch(()=>{})}
      if(errs.length)result='ERROR';
    }catch(e){result='CLICK_FAILED';detail=String(e.message).slice(0,120);await page.goto(HOST+P.path,{waitUntil:'domcontentloaded',timeout:15000}).catch(()=>{});await page.waitForTimeout(800).catch(()=>{})}
    results.push({...next,result,detail,errs:errs.slice(0,2),shot});tested++;
  }
  page.off('console',onC);page.off('pageerror',onE);
  return {...P,status,tested,results};
}
