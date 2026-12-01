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
echo "  提交完成: $NAME（渠道总数 $FINAL）"
