#!/usr/bin/env python3
"""生成自包含的视觉/E2E 失败决策报告（图片 base64 内嵌）。"""
import base64
import html
import os

ROOT = "/Users/lincolnhu/uter"
RESULTS = os.path.join(ROOT, "web/.visual-e2e/results")

CASES = [
    ("dashboard-desktop", "authed-鉴权页面基线---desktop-chromium", "登录态", "桌面 1440x900",
     "预期为真实 dashboard；实际为登录页", "登录失败 → 鉴权守卫未放行"),
    ("dashboard-mobile", "authed-鉴权页面基线---mobile-chromium", "登录态", "移动 390x844",
     "预期为真实 dashboard；实际为登录页", "登录失败 → 鉴权守卫未放行"),
    ("pricing-desktop", "public-pricing---desktop-chromium", "公开页", "桌面 1440x900",
     "预期/实际均为登录页（新旧两版）", "requireAuth=true 重定向 + 登录页改版"),
    ("pricing-mobile", "public-pricing---mobile-chromium", "公开页", "移动 390x844",
     "预期/实际均为登录页（新旧两版）", "requireAuth=true 重定向 + 登录页改版"),
    ("rankings-desktop", "public-rankings---desktop-chromium", "公开页", "桌面 1440x900",
     "预期/实际均为登录页（新旧两版）", "requireAuth=true 重定向 + 登录页改版"),
    ("rankings-mobile", "public-rankings---mobile-chromium", "公开页", "移动 390x844",
     "预期/实际均为登录页（新旧两版）", "requireAuth=true 重定向 + 登录页改版"),
    ("sign-in-desktop", "public-sign-in---desktop-chromium", "公开页", "桌面 1440x900",
     "旧版验证码登录 vs 新版密码登录", "登录表单 UI 已改版，基线未更新"),
    ("sign-in-mobile", "public-sign-in---mobile-chromium", "公开页", "移动 390x844",
     "旧版验证码登录 vs 新版密码登录", "登录表单 UI 已改版，基线未更新"),
]

E2E_FAILS = [
    ("biz_23", "浏览器真实登录（表单）后 dashboard 渲染",
     "TimeoutError: page.waitForURL 超时 30000ms（lib/login.ts:118）",
     "表单提交后未跳转到非 sign-in 页面"),
    ("biz_24", "R1 隔离栈管理员可读取渠道列表，三类渠道详情字段完整",
     "Error: 隔离副本中的 Uter Route(65) 渠道 不应为空",
     "隔离栈 DB 种子缺失该渠道数据"),
    ("biz_26", "U1 Uter.api 分组列表与价格预览返回官方价/渠道价",
     "Error: 至少一个带官方价的模型 不应为空",
     "隔离栈 DB 种子缺失带官方价的模型"),
    ("biz_32", "UI1 真实浏览器登录并渲染渠道管理页（管理员态）",
     "UI 登录失败：page.waitForURL 超时 30000ms",
     "登录页 BODY 返回「优特智能 / 登录」，跳转未发生"),
]


def b64(path):
    try:
        with open(path, "rb") as f:
            return "data:image/png;base64," + base64.b64encode(f.read()).decode()
    except Exception:
        return ""


def esc(s):
    return html.escape(str(s))


parts = []
parts.append("""<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Uter 视觉回归与 E2E 失败决策报告</title>
<style>
:root{--bg:#f7f8fa;--card:#fff;--ink:#1f2330;--sub:#5b6472;--line:#e3e7ee;--brand:#5b5bd6;--red:#c8374b;--amber:#b7791f;--green:#2f855a}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.65 -apple-system,"PingFang SC","Microsoft YaHei",sans-serif}
.wrap{max-width:1280px;margin:0 auto;padding:32px 24px 80px}
h1{font-size:28px;margin:0 0 6px;letter-spacing:-.4px}
h2{font-size:20px;margin:38px 0 14px;padding-bottom:8px;border-bottom:2px solid var(--line)}
h3{font-size:16px;margin:0 0 8px}
.meta{color:var(--sub);font-size:13px;margin-bottom:24px}
.banner{background:#fff5f5;border:1px solid #f5c2c7;border-left:4px solid var(--red);border-radius:10px;padding:18px 20px;margin:20px 0}
.banner b{color:var(--red)}
.note{background:#fffaf0;border:1px solid #f0d9a8;border-left:4px solid var(--amber);border-radius:10px;padding:16px 20px;margin:16px 0}
.ok{background:#f0fff4;border:1px solid #b7e4c7;border-left:4px solid var(--green);border-radius:10px;padding:16px 20px;margin:16px 0}
table{width:100%;border-collapse:collapse;background:var(--card);border-radius:10px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,.04)}
th,td{padding:10px 13px;border-bottom:1px solid var(--line);text-align:left;vertical-align:top}
th{background:#f0f2f7;font-size:13px;color:var(--sub);font-weight:600}
tr:last-child td{border-bottom:none}
code{background:#eef0f5;padding:1px 6px;border-radius:4px;font-size:12px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;word-break:break-all}
.grid{display:grid;grid-template-columns:repeat(2,1fr);gap:18px}
@media(max-width:900px){.grid{grid-template-columns:1fr}}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:18px;margin-bottom:18px}
.card .tag{display:inline-block;font-size:12px;padding:2px 9px;border-radius:20px;margin-right:6px}
.tag-red{background:#ffe8ec;color:var(--red)}.tag-amber{background:#fff3d9;color:var(--amber)}.tag-blue{background:#e8e9ff;color:var(--brand)}
.shots{display:grid;grid-template-columns:repeat(3,1fr);gap:8px;margin-top:12px}
@media(max-width:900px){.shots{grid-template-columns:1fr}}
.shot{border:1px solid var(--line);border-radius:8px;overflow:hidden;background:#fafbfc}
.shot .lbl{font-size:12px;color:var(--sub);padding:6px 9px;background:#f0f2f7;display:flex;justify-content:space-between}
.shot img{width:100%;height:auto;display:block;cursor:zoom-in;background:#fff}
.opt{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:20px;margin-bottom:16px}
.opt.rec{border-color:var(--brand);box-shadow:0 0 0 2px rgba(91,91,214,.12)}
.opt .hd{display:flex;align-items:center;gap:10px;margin-bottom:10px}
.opt .letter{width:30px;height:30px;border-radius:50%;background:var(--brand);color:#fff;display:flex;align-items:center;justify-content:center;font-weight:700}
.rel{color:var(--sub);font-size:13px}
ul{margin:8px 0 0;padding-left:20px}li{margin:4px 0}
.pros{color:var(--green)}.cons{color:var(--red)}
.lightbox{display:none;position:fixed;inset:0;background:rgba(15,18,30,.88);z-index:99;align-items:center;justify-content:center;padding:30px;cursor:zoom-out}
.lightbox img{max-width:96%;max-height:94%;border-radius:6px;background:#fff}
.step{display:inline-block;width:22px;height:22px;line-height:22px;text-align:center;background:var(--brand);color:#fff;border-radius:50%;font-size:12px;margin-right:6px}
</style></head><body><div class="wrap">
<h1>Uter 视觉回归（8 diff）与 E2E（4 FAIL）根因与决策报告</h1>
<div class="meta">生成时间：2026-11-30 · HEAD <code>27d5d676a</code> · 批次 <code>UAP-EXEC-20261130110959-8a051b76</code> · 截图来源 <code>web/.visual-e2e/results/</code>（2026-11-30 18:41 实跑）</div>

<div class="banner">
<b>核心结论：这不是「历史 UI 漂移」，而是两类可修复问题叠加。</b><br>
① <b>测试认证链路失效</b>：8 张失败截图的 <code>actual</code> 全部是同一张登录页（MD5 <code>d30d14c5…</code>，4 张桌面完全一致；移动端 4 张 MD5 <code>cbbe99d4…</code> 完全一致）——dashboard、pricing、rankings、sign-in 渲染出的都是登录页，而非各自页面。<br>
② <b>运营配置把公开页改为需登录</b>：DB <code>options.HeaderNavModules</code> = <code>{"pricing":{"enabled":true,"requireAuth":true},"rankings":{"enabled":true,"requireAuth":true}}</code>，使两个"公开页"在 <code>beforeLoad</code> 中重定向到 <code>/sign-in</code>——基线本身也就是登录页（旧版）。
</div>

<div class="note">
<b>为什么历史被误判为「3–10% 基线漂移 / HISTORICAL_ONLY」：</b>旧版登录页（"电子邮件地址 + 验证码"）与新版登录页（"用户名或电子邮件 + 密码"）之间的像素差恰好落在 3–10%。分类模型把它归入 <code>REAL_UI_REGRESSION: 8</code>，但未识别到根因是"所有页面都被重定向到登录页"。因此历史决策 B03/B04 的"保留基线不放宽断言"方向正确，但"无需修复"的结论不成立。
</div>

<h2>一、证据链（可核验）</h2>
<table>
<tr><th style="width:26%">证据</th><th>事实</th><th style="width:30%">推论</th></tr>
<tr><td>8 张 actual 截图哈希</td><td>桌面 4 张 = <code>d30d14c5e2fb1a95ec2270289b005bc1</code>；移动 4 张 = <code>cbbe99d4ab5478ae81e9dd54f0657a8b</code></td><td>4 个不同页面渲染出同一张图 = 都被重定向到登录页</td></tr>
<tr><td>pricing/rankings/sign-in 基线哈希</td><td>桌面 3 张 <code>85c9db96…</code>、移动 3 张 <code>0061eb8f…</code> 各自相同；肉眼看均为<b>旧版登录页</b></td><td>基线录制时这三个页面就已是登录页，非真实定价/排行内容</td></tr>
<tr><td>DB options 配置</td><td><code>pricing.requireAuth=true</code>、<code>rankings.requireAuth=true</code></td><td>路由守卫 <code>getModuleAccessForGuard</code> 主动重定向，非随机故障</td></tr>
<tr><td>路由源码</td><td><code>web/src/routes/_public/pricing/index.tsx:47</code> / <code>rankings/index.tsx:47</code> 命中 <code>requireAuth</code> 时 <code>throw redirect({to:'/sign-in'})</code></td><td>配置驱动的预期行为，改配置即可恢复公开访问</td></tr>
<tr><td>E2E biz_23 / biz_32</td><td>真实浏览器登录后 <code>waitForURL</code> 超时，响应 BODY 仍是登录页</td><td>与视觉轨同源：登录未成功 → 停留 sign-in</td></tr>
<tr><td>E2E biz_24 / biz_26</td><td>隔离栈种子缺 Uter Route(65) 渠道 / 带官方价模型</td><td>独立的 DB 种子问题，与认证无关</td></tr>
<tr><td>前端凭据</td><td><code>web/.env.local</code> 已配置 <code>VISUAL_TEST_EMAIL / PASSWORD</code> 两项</td><td>凭据存在，失败更可能来自账号状态/限流/法律同意勾选</td></tr>
</table>

<h2>二、8 组截图对比（点击任意图片放大）</h2>
<div class="grid">
""")

for name, d, scope, vp, desc, cause in CASES:
    a = b64(os.path.join(ROOT, RESULTS, d, f"{name}-actual.png"))
    e = b64(os.path.join(ROOT, RESULTS, d, f"{name}-expected.png"))
    f = b64(os.path.join(ROOT, RESULTS, d, f"{name}-diff.png"))
    tagcls = "tag-blue" if scope == "公开页" else "tag-amber"
    parts.append(f"""<div class="card">
<h3><span class="tag {tagcls}">{esc(scope)}</span><span class="tag tag-red">FAIL</span>{esc(name)}</h3>
<div class="rel">{esc(vp)} · {esc(desc)}</div>
<div class="rel"><b>根因：</b>{esc(cause)}</div>
<div class="shots">
  <div class="shot"><div class="lbl"><span>Expected 基线</span><span>旧</span></div><img src="{e}" onclick="zoom(this.src)"></div>
  <div class="shot"><div class="lbl"><span>Actual 实测</span><span>新</span></div><img src="{a}" onclick="zoom(this.src)"></div>
  <div class="shot"><div class="lbl"><span>Diff 差异</span><span>3–10%</span></div><img src="{f}" onclick="zoom(this.src)"></div>
</div></div>
""")

parts.append("""</div>

<h2>三、4 个 E2E 失败场景</h2>
<table>
<tr><th style="width:10%">ID</th><th style="width:28%">场景</th><th style="width:37%">失败信息</th><th>归因</th></tr>
""")
for eid, title, reason, cause in E2E_FAILS:
    parts.append(f"<tr><td><code>{esc(eid)}</code></td><td>{esc(title)}</td><td><code>{esc(reason)}</code></td><td>{esc(cause)}</td></tr>")

parts.append("""</table>

<h2>四、修复方案（请决策）</h2>

<div class="opt rec">
<div class="hd"><span class="letter">A</span><h3>彻底修复：恢复公开页 + 修认证链路 + 重采基线 <span class="tag tag-blue">推荐</span></h3></div>
<ol>
<li><span class="step">1</span><b>改运营配置</b>：将 <code>HeaderNavModules</code> 中 <code>pricing.requireAuth</code> 与 <code>rankings.requireAuth</code> 恢复为 <code>false</code>（默认语义即公开）。这是产品预期——两者被列为 PUBLIC_ROUTES。</li>
<li><span class="step">2</span><b>修登录链路</b>：用隔离栈管理员账号复现 <code>loginViaUi</code>，定位 <code>waitForURL</code> 超时（疑似法律同意勾选 / 限流 / 密码登录开关），修复后确认 biz_23 / biz_32 通过。</li>
<li><span class="step">3</span><b>补隔离栈种子</b>：为 biz_24 / biz_26 补 Uter Route(65) 渠道与带官方价模型的种子数据。</li>
<li><span class="step">4</span><b>重采基线</b>：认证与配置修复后，重新采集 pricing/rankings/dashboard 共 6 张真实页面基线（sign-in 2 张按新版登录 UI 更新），逐张 review diff。</li>
<li><span class="step">5</span><b>全链重跑</b>：FULL 模式编排器 + 前端门禁，重绑单一批次证据。</li>
</ol>
<p class="rel pros">✓ 从根因消除 8 diff + 4 E2E；恢复公开页产品语义；baz 与视觉同时归零。</p>
<p class="rel cons">✗ 需改动运营配置（影响线上定价页可见性）与 DB 种子；需一次完整重建与基线审核。</p>
</div>

<div class="opt">
<div class="hd"><span class="letter">B</span><h3>最小改动：仅更新基线，承认当前设计</h3></div>
<ul>
<li>保持 <code>requireAuth=true</code>，接受 pricing/rankings 需登录访问。</li>
<li>用 <code>--update-snapshots</code> 重录 8 张基线（新版登录页 + dashboard 真身）。</li>
<li>E2E 4 项维持已知失败，标记为业务限制。</li>
</ul>
<p class="rel pros">✓ 改动小，视觉红灯立即消除。</p>
<p class="rel cons">✗ 把"公开页实际是登录页"固化进基线，掩盖产品问题；E2E 仍红；与 PUBLIC_ROUTES 声明矛盾。</p>
</div>

<div class="opt">
<div class="hd"><span class="letter">C</span><h3>仅修配置：恢复公开页，旧基线暂时保留</h3></div>
<ul>
<li>只改 <code>HeaderNavModules.requireAuth=false</code>，让 pricing/rankings 真正公开。</li>
<li>暂不重采基线，观察实际渲染后差异。</li>
</ul>
<p class="rel pros">✓ 恢复产品语义，改动最小。</p>
<p class="rel cons">✗ 基线是旧登录页，必然仍 FAIL；需二次决策，非终态。</p>
</div>

<div class="opt">
<div class="hd"><span class="letter">D</span><h3>维持现状：标记 HISTORICAL_ONLY，不修复</h3></div>
<ul>
<li>保留 8 diff + 4 E2E 失败，维持 <code>claim_allowed=false</code>。</li>
</ul>
<p class="rel pros">✓ 零改动。</p>
<p class="rel cons">✗ 门禁永久红灯；与用户"彻底修复"目标冲突。</p>
</div>

<div class="ok">
<b>补充：批次一致性问题（独立于上述决策）。</b>当前 3 份浏览器报告（E2E / Visual / Accessibility）仍绑定上一批次 <code>UAP-EXEC-...104956</code>，而编排器第二批为 <code>...110959</code>，导致 <code>manifest_ok/bindings_ok/integrity_ok=false</code>。根因是编排器 <code>--no-stack</code> 模式跳过三套浏览器测试、未重绑其报告。方案 A 的 FULL 重跑会自动修复；若选 B/C/D，需在最终验收前单独处理该绑定。
</div>

<div class="lightbox" id="lb" onclick="this.style.display='none'"><img id="lbi" src=""></div>
<script>
function zoom(src){document.getElementById('lbi').src=src;document.getElementById('lb').style.display='flex'}
</script>
</div></body></html>""")

out = os.path.join(ROOT, "reports/visual-e2e-decision.html")
with open(out, "w", encoding="utf-8") as f:
    f.write("".join(parts))
print(f"WROTE {out} size={os.path.getsize(out)} bytes")
