#!/bin/zsh
# 渠道创建可复用脚本（Uter.api 六步向导）
# 用法: ./create-channel.sh <名称> <分组> <API密钥> <倍率值> [提供商]
#
# 安全约定：
#   - 本脚本不含任何真实密钥；密钥通过参数传入，调用方从凭据表读取。
#   - 执行前确认已用管理员账号登录 http://localhost:3000。
#   - agent-browser 的 ref 必须写 @eN，裸 eN 会点到背景页元素。
#   - 创建后自动按名称筛选并清理重复渠道（eval 点击可能触发两次提交）。
#
# 完整流程与注意事项见同目录 CREATE-CHANNEL-SOP.md。

set -e
NAME="$1"; GROUP="$2"; KEY="$3"; VAL="$4"; PROVIDER="${5:-Uter.api}"
AB="agent-browser"

run() { $AB eval "$1" >/dev/null 2>&1 || true; }

# ---- 步骤 1：连接渠道 ----
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.includes('创建渠道'));b.click();return 1;})()"
sleep 1
run "(function(){const i=document.querySelector('input[placeholder=\"搜索提供商、插件或类型编号\"]');const s=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;s.call(i,'$PROVIDER');i.dispatchEvent(new Event('input',{bubbles:true}));return 1;})()"
sleep 1
run "(function(){const o=Array.from(document.querySelectorAll('[role=option]')).find(e=>e.textContent.includes('$PROVIDER'));o.click();return 1;})()"
sleep 2
run "(function(){const d=document.querySelector('[role=dialog]');function sv(e,v){const p=e.tagName==='TEXTAREA'?HTMLTextAreaElement.prototype:HTMLInputElement.prototype;const s=Object.getOwnPropertyDescriptor(p,'value').set;s.call(e,v);e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));}sv(d.querySelector('input[name=name]'),'$NAME');sv(d.querySelector('textarea[placeholder=\"每行一个密钥\"]'),'$KEY');return 1;})()"
run "(function(){const cb=Array.from(document.querySelectorAll('[role=combobox]')).find(x=>x.getAttribute('aria-label')==='分组');cb.click();return 1;})()"
sleep 0.8
run "(function(){const o=Array.from(document.querySelectorAll('[role=option]')).find(e=>e.textContent.trim()==='$GROUP');if(!o)return 0;o.click();return 1;})()"
sleep 0.5
run "(function(){const b=document.querySelector('[data-testid=credentials-autofill-button]');if(b)b.click();return 1;})()"
sleep 1
echo "  步骤1完成: $NAME"

# ---- 步骤 2：获取模型 + 全选 ----
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.trim()==='下一步');b.click();return 1;})()"
sleep 2
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.trim()==='从上游获取');b.click();return 1;})()"
sleep 5
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.trim()==='全部选择');b.click();return 1;})()"
sleep 1.5
MODELS=$($AB eval "(function(){const m=document.querySelector('[role=dialog]').innerText.match(/已选 (\d+) 个模型/);return m?m[1]:'?';})()" 2>/dev/null | tr -d '"')
echo "  步骤2完成: 已选 $MODELS 个模型"

# ---- 步骤 3：获取价格（自动，只核对）----
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.trim()==='下一步');b.click();return 1;})()"
sleep 3

# ---- 步骤 4：配置价格 ----
run "(function(){const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent.trim()==='下一步');b.click();return 1;})()"
sleep 2
run "(function(){const d=document.querySelector('[role=dialog]');const e=d.querySelector('#batch-pricing-value');const s=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;s.call(e,'$VAL');e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));const b=Array.from(d.querySelectorAll('button')).find(x=>x.textContent.trim()==='应用');b.click();return 1;})()"
sleep 2
echo "  步骤4完成: 值 $VAL 已应用"

# ---- 步骤 5：自动更新 ----
run "(function(){const t=Array.from(document.querySelectorAll('[role=tab]')).find(x=>x.textContent.includes('自动更新'));t.click();return 1;})()"
sleep 1.5
run "(function(){const cb=Array.from(document.querySelectorAll('[role=combobox]')).find(x=>x.textContent.includes('跟手动选择保持一致'));cb.click();return 1;})()"
sleep 0.8
run "(function(){const o=Array.from(document.querySelectorAll('[role=option]')).find(e=>e.textContent.trim()==='跟上游渠道保持一致');o.click();return 1;})()"
sleep 0.5
run "(function(){const d=document.querySelector('[role=dialog]');['#schedule-official-interval','#schedule-channel-interval'].forEach(id=>{const e=d.querySelector(id);const s=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;s.call(e,'10');e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));});const b=Array.from(d.querySelectorAll('button')).find(x=>x.textContent.trim()==='保存计划');b.click();return 1;})()"
sleep 1.5
echo "  步骤5完成: 自动更新已保存"

# ---- 回到步骤 1 恢复 API 地址并提交 ----
run "(function(){const t=Array.from(document.querySelectorAll('[role=tab]')).find(x=>x.textContent.includes('连接渠道'));t.click();return 1;})()"
sleep 1.5
run "(function(){const b=document.querySelector('[data-testid=credentials-autofill-button]');if(b)b.click();return 1;})()"
sleep 1
run "(function(){const d=document.querySelector('[role=dialog]');const b=Array.from(d.querySelectorAll('button')).find(x=>x.textContent.trim()==='创建渠道');b.click();return 1;})()"
sleep 6
for w in 1 2 3 4 5; do
  ST=$($AB eval "(function(){return document.querySelector('[role=dialog]')?'open':'closed';})()" 2>/dev/null | tr -d '"')
  [ "$ST" = "closed" ] && break
  sleep 2
done

# ---- 清理重复创建的同名渠道（保留最新 ID）----
$AB eval "(function(){const i=document.querySelector('input[placeholder=\"按名称、ID 或密钥筛选...\"]');const s=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;s.call(i,'$NAME');i.dispatchEvent(new Event('input',{bubbles:true}));return 1;})()" >/dev/null 2>&1
sleep 2
CNT=$($AB eval "(function(){return (document.body.innerText.match(/ID \d+/g)||[]).length;})()" 2>/dev/null | tr -d '"')
if [ "$CNT" -gt 1 ]; then
  echo "  检测到 $CNT 个同名渠道，清理较早的 $((CNT-1)) 个"
  for d in $(seq 1 $((CNT-1))); do
    $AB eval "(function(){const bs=Array.from(document.querySelectorAll('button')).filter(b=>b.textContent.trim()==='打开菜单');bs[bs.length-1].click();return 1;})()" >/dev/null 2>&1
    sleep 0.8
    $AB eval "(function(){const m=Array.from(document.querySelectorAll('[role=menuitem]')).find(x=>x.textContent.trim()==='删除');if(m)m.click();return 1;})()" >/dev/null 2>&1
    sleep 0.8
    $AB eval "(function(){const d=document.querySelector('[role=alertdialog]');const b=d&&Array.from(d.querySelectorAll('button')).find(x=>x.textContent.trim()==='删除');if(b)b.click();return 1;})()" >/dev/null 2>&1
    sleep 1.5
  done
fi
$AB eval "(function(){const i=document.querySelector('input[placeholder=\"按名称、ID 或密钥筛选...\"]');const s=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;s.call(i,'');i.dispatchEvent(new Event('input',{bubbles:true}));return 1;})()" >/dev/null 2>&1
sleep 1
FINAL=$($AB eval "(function(){return (document.body.innerText.match(/ID \d+/g)||[]).length;})()" 2>/dev/null | tr -d '"')

# ---- 发布校验：HTTP 200 不等于发布成功，必须读响应体并复核最终状态 ----
NAME="$NAME" python3 - <<'PY'
import json, os, subprocess, urllib.parse

name = os.environ['NAME']

def run_eval(js):
    p = subprocess.run(['agent-browser', 'eval', js], capture_output=True, text=True)
    if p.returncode != 0:
        raise SystemExit('浏览器执行失败: ' + p.stderr.strip())
    raw = p.stdout.strip()
    try:
        value = json.loads(raw)
    except Exception:
        raise SystemExit('浏览器返回无法解析: ' + raw[:200])
    if isinstance(value, str):
        try:
            return json.loads(value)
        except Exception:
            return value
    return value

def get_auth():
    p = subprocess.run(['agent-browser', 'network', 'requests', '--type', 'xhr,fetch', '--json'],
                       capture_output=True, text=True)
    data = json.loads(p.stdout)
    for item in reversed(data.get('data', {}).get('requests', [])):
        headers = item.get('headers') or {}
        auth = headers.get('Authorization') or headers.get('authorization')
        if auth:
            return auth
    raise SystemExit('未找到授权头，无法执行发布校验')

auth = get_auth()
auth_literal = json.dumps(auth)

def fetch(path, method='GET', body=None):
    options = "{method:'" + method + "',headers:{Authorization:" + auth_literal + \
              ",'Content-Type':'application/json'}"
    if body is not None:
        options += ",body:" + json.dumps(json.dumps(body, ensure_ascii=False))
    options += "}"
    js = "(async()=>{const r=await fetch(" + json.dumps(path) + "," + options + \
         ");let j;try{j=await r.json()}catch(e){return JSON.stringify({http:r.status,ok:false,message:'invalid JSON'})}" + \
         "return JSON.stringify(Object.assign({http:r.status},j));})()"
    return run_eval(js)

search = fetch('/api/channel/search?keyword=' + urllib.parse.quote(name))
items = (search.get('data') or {}).get('items') or []
matches = [item for item in items if item.get('name') == name]
if not matches:
    raise SystemExit('未找到待校验渠道: ' + name)
channel_id = max(int(item['id']) for item in matches)

def as_obj(value):
    if isinstance(value, dict):
        return value
    if isinstance(value, str):
        try:
            return json.loads(value)
        except Exception:
            return {}
    return {}

def is_active(channel):
    settings = as_obj(channel.get('settings'))
    return (channel.get('status') == 1 and not settings.get('draft') and
            settings.get('pricing_mode') == 'CHANNEL_SCOPED_ACTIVE')

channel = fetch('/api/channel/%d' % channel_id).get('data') or {}
if not is_active(channel):
    publish = fetch('/api/channel/draft/%d/publish' % channel_id, 'POST')
    if not publish.get('success'):
        code = publish.get('code')
        blockers = (publish.get('data') or {}).get('models') or []
        missing = [b.split(' (')[0].strip() for b in blockers
                   if isinstance(b, str) and 'PRICE_MISSING' in b]
        if code != 'CHANNEL_DRAFT_PRICING_NOT_BILLABLE' or not missing:
            raise SystemExit('发布失败: ' + json.dumps(publish, ensure_ascii=False))
        print('  发布拦截 PRICE_MISSING，移除未授权模型: ' + ', '.join(missing))
        detail = fetch('/api/channel/%d' % channel_id).get('data') or {}
        raw_models = detail.get('models') or ''
        try:
            models = json.loads(raw_models)
        except Exception:
            models = [x.strip() for x in raw_models.split(',') if x.strip()]
        models = [m for m in models if m not in set(missing)]
        payload = {k: v for k, v in detail.items() if k not in ('status', 'key', 'masked_key')}
        payload['id'] = channel_id
        payload['models'] = ','.join(models)
        updated = fetch('/api/channel/', 'PUT', payload)
        if not updated.get('success'):
            raise SystemExit('移除未授权模型失败: ' + json.dumps(updated, ensure_ascii=False))
        publish = fetch('/api/channel/draft/%d/publish' % channel_id, 'POST')
    if not publish.get('success'):
        raise SystemExit('发布最终失败: ' + json.dumps(publish, ensure_ascii=False))

channel = fetch('/api/channel/%d' % channel_id).get('data') or {}
settings = as_obj(channel.get('settings'))
raw_models = channel.get('models') or ''
try:
    models = json.loads(raw_models)
except Exception:
    models = [x.strip() for x in raw_models.split(',') if x.strip()]
pricing = fetch('/api/channel/%d/model_pricing' % channel_id)
price_items = (pricing.get('data') or {}).get('items') or []
billable = {item.get('model_name') for item in price_items
            if item.get('pricing_status') == 'configured' and
            item.get('pricing_version') and item.get('internal')}
missing = [m for m in models if m not in billable]
if not is_active(channel) or missing:
    raise SystemExit('发布后校验失败: ' + json.dumps({
        'id': channel_id, 'status': channel.get('status'),
        'draft': settings.get('draft'), 'pricing_mode': settings.get('pricing_mode'),
        'models': len(models), 'billable': len(billable), 'missing': missing,
    }, ensure_ascii=False))
print('  发布校验通过: id=%d status=%d 模型=%d 可计费价格行=%d' %
      (channel_id, channel.get('status'), len(models), len(billable)))
PY
echo "  提交完成并已发布: $NAME（渠道总数 $FINAL）"
