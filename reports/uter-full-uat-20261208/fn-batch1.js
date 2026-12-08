async page => {
  const PAGES=[{"id": "34-11-sys", "path": "/system-settings/auth/admin-account", "name": "系统设置-管理员账号", "group": "系统设置"}, {"id": "34-13-sys", "path": "/system-settings/billing/currency", "name": "系统设置-货币展示", "group": "系统设置"}, {"id": "34-14-sys", "path": "/system-settings/billing/payment", "name": "系统设置-支付网关", "group": "系统设置"}, {"id": "34-15-sys", "path": "/system-settings/billing/checkin", "name": "系统设置-签到奖励", "group": "系统设置"}, {"id": "34-17-sys", "path": "/system-settings/billing/group-pricing", "name": "系统设置-分组定价", "group": "系统设置"}, {"id": "34-19-sys", "path": "/system-settings/billing/user-pricing", "name": "系统设置-用户定价", "group": "系统设置"}, {"id": "34-20-sys", "path": "/system-settings/billing/channel-model-weight", "name": "系统设置-模型权重", "group": "系统设置"}, {"id": "34-22-sys", "path": "/system-settings/channels/featured", "name": "系统设置-优特-Router", "group": "系统设置"}, {"id": "34-25-sys", "path": "/system-settings/channels/utergpt", "name": "系统设置-优特-GPT", "group": "系统设置"}];const HOST='http://127.0.0.1:3000';const shots='/Users/lincolnhu/uter/reports/uter-full-uat-20261208/shots/';
  const SEL='button:not([aria-label="切换侧边栏"]), input[type=checkbox], select';
  const dangerous=/^(删除|移除|清空|重置|立即支付|确认支付|去支付|立即充值|立即购买|同步数据|立即同步|发布|下线|封禁|注销账号|销毁|恢复默认|格式化|登出|退出登录|清空缓存|删除账户|解绑)/;
  const out=[];
  for(const P of PAGES){
    const errs=[];const onC=m=>{if(m.type()==='error')errs.push(m.text().slice(0,120))};page.on('console',onC);
    let status=200;
    try{const r=await page.goto(HOST+P.path,{waitUntil:'domcontentloaded',timeout:20000});status=r?r.status():null;await page.waitForTimeout(1500)}catch(e){out.push({...P,status:0,error:String(e.message).slice(0,100),results:[]});continue}
    const items=await page.evaluate(sel=>Array.from(document.querySelectorAll(sel)).map((e,i)=>{const b=e.getBoundingClientRect();return {i,label:(e.innerText||e.getAttribute('aria-label')||e.title||'').replace(/\s+/g,' ').trim().slice(0,60),visible:b.width>0&&b.height>0,disabled:!!e.disabled}}),SEL).catch(()=>[]);
    const results=[];let tested=0;
    for(const it of items.filter(x=>x.visible&&!x.disabled).slice(0,25)){
      if(!it.label||dangerous.test(it.label)){results.push({...it,result:'SKIP'});continue}
      errs.length=0;let result='CLICKED',detail='',shot='';
      try{
        await page.locator(SEL).nth(it.i).click({timeout:1200,force:true});
        await page.waitForTimeout(100);
        const dlg=await page.evaluate(()=>document.querySelectorAll('[role=dialog][data-state=open],[data-slot=dialog-content]').length).catch(()=>0);
        const toast=await page.evaluate(()=>Array.from(document.querySelectorAll('[role=status],[data-slot=toast]')).map(e=>(e.innerText||'').replace(/\s+/g,' ').trim().slice(0,60)).filter(Boolean).slice(0,1)).catch(()=>[]);
        detail=JSON.stringify({dialogs:dlg,toast});
        if(dlg||toast.length||errs.length){const f='fn-'+P.id.replace(/\W+/g,'_')+'-'+it.i+'.jpg';try{await page.screenshot({path:shots+f,type:'jpeg',quality:30,timeout:8000});shot=f}catch(x){}}
        await page.keyboard.press('Escape').catch(()=>{});await page.waitForTimeout(30);
        if(errs.length)result='ERROR';
      }catch(e){result='CLICK_FAILED';detail=String(e.message).slice(0,90)}
      results.push({...it,result,detail,errs:errs.slice(0,1),shot});tested++;
    }
    page.off('console',onC);
    out.push({...P,status,tested,results});
  }
  return out;
}
