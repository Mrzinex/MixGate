package subserver

const mobileBody = `
<div class="m-stage">
<div class="m-shell">
<header class="m-head">
<div class="m-bar">
<div class="brand">{{template "logo"}}<span class="brand-name">{{.Brand}}</span></div>
<div class="actions">{{template "topctl"}}</div>
</div>
{{if .Announcement}}<div class="notice">{{.Announcement}}</div>{{end}}
<div class="m-status">
<div class="m-status-l">
<span class="eyebrow" data-i18n="sub.eyebrow">Subscription</span>
<h1 class="hero-name">{{.ClientName}}</h1>
<div class="pills">{{template "statusbadge" .}}<span class="pill">{{template "expiry" .}}</span></div>
{{if .ExpiryUnix}}<div class="pill live" id="mg-countdown" data-expire-unix="{{.ExpiryUnix}}">{{.ExpiryLabel}}</div>{{end}}
</div>
<div class="ring-box" role="img" aria-label="Traffic usage">
<svg viewBox="0 0 100 100"><circle class="ring-track" cx="50" cy="50" r="45"/><circle class="ring-fill{{if .BarHot}} hot{{end}}" cx="50" cy="50" r="45"/></svg>
<div class="ring-center"><span class="ring-pct">{{if .Unlimited}}âˆ‍{{else}}{{.UsedPercent}}%{{end}}</span><span class="ring-sub" data-i18n="used_label">Used</span></div>
</div>
</div>
{{template "notes" .}}
<div class="m-nums">
<div><span class="l" data-i18n="kpi.used">Used Traffic</span><b>{{.UsedLabel}}</b></div>
<div><span class="l" data-i18n="kpi.remaining">Remaining Traffic</span><b>{{if .Unlimited}}{{template "unl"}}{{else}}{{.RemainLabel}}{{end}}</b></div>
<div><span class="l" data-i18n="kpi.devices">Device Limit</span><b>{{.Devices}}</b></div>
</div>
</header>

<div class="chips" role="toolbar">
<button class="chip" type="button" data-copy="sub-url">{{template "ic-copy"}}<span data-i18n="copy">Copy</span></button>
{{if .HasSubQR}}<button class="chip" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}">{{template "ic-qr"}}<span data-i18n="qr">QR</span></button>{{end}}
<button class="chip" type="button" data-scroll="download-apps">{{template "ic-grid"}}<span data-i18n="nav.apps">Apps</span></button>
{{if .ConfigGroups}}<button class="chip" type="button" data-scroll="sec-configs">{{template "ic-bolt"}}<span data-i18n="nav.configs">Configs</span></button>{{end}}
{{if and .Serveable .AllConfigsText}}<button class="chip" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}
</div>

<main class="m-main">
<section class="m-card" id="sec-link">
<h2 class="m-h" data-i18n="sub.title">Subscription Link</h2>
<div class="link-row">
{{if .HasSubQR}}<button class="qr" id="qr-master" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}" aria-label="QR">{{.SubQR}}</button>{{end}}
<div class="link-main"><p class="note" data-i18n="sub.hint">Import this link into your VPN app or scan the QR code.</p><div class="mono" id="sub-url">{{.SubURL}}</div></div>
</div>
</section>

<section class="m-card" id="download-apps">
<h2 class="m-h" data-i18n="apps.title">Download Apps</h2>
{{template "launcher" .}}
</section>

{{if .Serveable}}{{if .ConfigGroups}}
<section class="m-card" id="sec-configs">
<div class="m-hd"><h2 class="m-h" data-i18n="configs.title">All Configs</h2></div>
{{template "groups" .}}
</section>
{{end}}{{end}}
{{template "foot" .}}
</main>

<nav class="m-dock" aria-label="Actions">
<button class="btn primary" type="button" data-copy="sub-url">{{template "ic-copy"}}<span data-i18n="copy_sub">Copy Sub</span></button>
{{if .HasSubQR}}<button class="btn" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}">{{template "ic-qr"}}<span data-i18n="show_qr">Show QR</span></button>{{end}}
{{if .SupportURL}}<a class="btn" href="{{.SupportURL}}" rel="noopener noreferrer" target="_blank">{{template "ic-chat"}}<span data-i18n="support">Support</span></a>{{else}}<button class="btn" type="button" data-scroll="download-apps">{{template "ic-grid"}}<span data-i18n="nav.apps">Apps</span></button>{{end}}
</nav>
</div>
</div>
`

const mobileCSS = `
body[data-theme=mobile_app]{--bg:#E9EBF1;--shell:#F4F5F9;--fg:#14161B;--muted:#6A7080;--card:#FFFFFF;--card-2:#F4F5F9;--border:#E5E7EE;--border-strong:#D2D6E0;--accent:#2F6BF0;--accent-fg:#FFFFFF;--accent-soft:rgba(47,107,240,.1);--ok:#16874F;--warn:#A5600A;--bad:#C93A32;--ring-track:rgba(255,255,255,.28);--r-card:20px;--r-btn:13px;--r-l:14px}
html[data-mode=dark] body[data-theme=mobile_app]{--bg:#050608;--shell:#0D0F14;--fg:#ECEEF4;--muted:#8B91A2;--card:#161920;--card-2:#1D212A;--border:#262B36;--border-strong:#353B49;--accent:#6E9BFF;--accent-fg:#071230;--accent-soft:rgba(110,155,255,.14);--ok:#5BD39A;--warn:#E8B04A;--bad:#F27D75;--ring-track:rgba(255,255,255,.2)}
body[data-theme=mobile_app] .m-stage{min-height:100vh;display:flex;justify-content:center;align-items:flex-start;padding:0}
body[data-theme=mobile_app] .m-shell{position:relative;width:100%;max-width:440px;min-height:100vh;background:var(--shell);padding-bottom:96px;overflow-x:clip}
body[data-theme=mobile_app] .m-head{padding:16px 16px 20px;background:linear-gradient(160deg,var(--accent),#5B3FD1 120%);color:#FFFFFF;border-radius:0 0 32px 32px;box-shadow:0 12px 28px rgba(47,80,200,.22)}
html[data-mode=dark] body[data-theme=mobile_app] .m-head{background:linear-gradient(160deg,#1E2A55,#2A1F5C 120%);color:#ECEEF4;box-shadow:0 12px 28px rgba(0,0,0,.4)}
body[data-theme=mobile_app] .m-bar{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-bottom:18px}
body[data-theme=mobile_app] .brand{display:flex;align-items:center;gap:9px;font-weight:650;min-width:0}
body[data-theme=mobile_app] .brand-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
body[data-theme=mobile_app] .logo{width:30px;height:30px;border-radius:10px;background:rgba(255,255,255,.2);display:grid;place-items:center;flex:none}
body[data-theme=mobile_app] .logo svg{width:17px;height:17px}
body[data-theme=mobile_app] .actions{display:flex;gap:6px}
body[data-theme=mobile_app] .m-head .btn{background:rgba(255,255,255,.16);border-color:rgba(255,255,255,.2);color:inherit;min-height:34px;padding:6px 11px;border-radius:999px}
body[data-theme=mobile_app] .m-head .btn.icon{width:34px;padding:0}
body[data-theme=mobile_app] .m-head .notice{background:rgba(255,255,255,.14);border-color:rgba(255,255,255,.2);color:inherit}
body[data-theme=mobile_app] .m-status{display:flex;align-items:center;justify-content:space-between;gap:14px}
body[data-theme=mobile_app] .m-status-l{min-width:0;display:flex;flex-direction:column;gap:8px;align-items:flex-start}
body[data-theme=mobile_app] .eyebrow{font-size:.68rem;font-weight:650;letter-spacing:.1em;text-transform:uppercase;opacity:.75}
body[data-theme=mobile_app] .hero-name{margin:0;font-size:1.55rem;line-height:1.1;letter-spacing:-.03em;font-weight:700;word-break:break-word}
body[data-theme=mobile_app] .pills{display:flex;flex-wrap:wrap;gap:6px}
body[data-theme=mobile_app] .pill{display:inline-flex;padding:3px 10px;border-radius:999px;background:rgba(255,255,255,.2);font-size:.75rem;font-weight:650}
body[data-theme=mobile_app] .pill.live{font-weight:550;opacity:.9}
body[data-theme=mobile_app] .m-head .badge{background:rgba(255,255,255,.92);border-color:transparent}
body[data-theme=mobile_app] .m-head .note{color:inherit;opacity:.85}
body[data-theme=mobile_app] .ring-box{width:104px;height:104px}
body[data-theme=mobile_app] .ring-box svg{width:104px;height:104px}
body[data-theme=mobile_app] .ring-fill{stroke:#FFFFFF}
body[data-theme=mobile_app] .ring-fill.hot{stroke:#FFB4AE}
body[data-theme=mobile_app] .ring-sub{color:inherit;opacity:.8}
body[data-theme=mobile_app] .m-nums{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px;margin-top:18px}
body[data-theme=mobile_app] .m-nums>div{background:rgba(255,255,255,.14);border-radius:14px;padding:9px 10px;min-width:0}
body[data-theme=mobile_app] .m-nums .l{display:block;font-size:.62rem;text-transform:uppercase;letter-spacing:.05em;opacity:.78;font-weight:650}
body[data-theme=mobile_app] .m-nums b{display:block;margin-top:2px;font-size:.92rem;font-weight:650;word-break:break-word}
body[data-theme=mobile_app] .chips{display:flex;gap:8px;overflow-x:auto;padding:16px 16px 4px;scrollbar-width:none;scroll-snap-type:x proximity}
body[data-theme=mobile_app] .chips::-webkit-scrollbar{display:none}
body[data-theme=mobile_app] .chip{flex:none;display:inline-flex;align-items:center;gap:7px;padding:9px 15px;border-radius:999px;border:1px solid var(--border);background:var(--card);color:var(--fg);font-size:.82rem;font-weight:600;cursor:pointer;scroll-snap-align:start;-webkit-appearance:none;appearance:none;transition:transform .16s cubic-bezier(.34,1.56,.64,1),border-color .16s}
body[data-theme=mobile_app] .chip:active{transform:scale(.94)}
body[data-theme=mobile_app] .chip svg{width:15px;height:15px;color:var(--accent)}
body[data-theme=mobile_app] .chip.copied{border-color:var(--ok);color:var(--ok)}
body[data-theme=mobile_app] .chip .ic-check{display:none}
body[data-theme=mobile_app] .chip.copied .ic-copy{display:none}
body[data-theme=mobile_app] .chip.copied .ic-check{display:inline-block}
body[data-theme=mobile_app] .m-main{padding:12px 16px 0}
body[data-theme=mobile_app] .m-card{background:var(--card);border:1px solid var(--border);border-radius:var(--r-card);padding:16px;margin-bottom:12px;scroll-margin-top:12px;animation:cardIn .5s cubic-bezier(.22,1,.36,1) both}
body[data-theme=mobile_app] .m-h{margin:0 0 12px;font-size:.74rem;font-weight:650;letter-spacing:.08em;text-transform:uppercase;color:var(--muted)}
body[data-theme=mobile_app] .m-hd .m-h{margin-bottom:12px}
body[data-theme=mobile_app] .link-row{display:flex;gap:12px;align-items:center}
body[data-theme=mobile_app] .link-main{flex:1;min-width:0}
body[data-theme=mobile_app] .qr{width:92px;height:92px;flex:none}
body[data-theme=mobile_app] .app-list{display:flex;gap:10px;overflow-x:auto;scroll-snap-type:x mandatory;margin:0 -16px;padding:2px 16px 10px;scroll-padding-inline:16px}
body[data-theme=mobile_app] .app-row{flex:0 0 74%;scroll-snap-align:start;flex-direction:column;align-items:stretch;gap:14px;padding:16px;border-radius:18px;background:var(--card-2)}
body[data-theme=mobile_app] .app-name{font-size:1.02rem}
body[data-theme=mobile_app] .app-btns{flex-direction:column;align-items:stretch}
body[data-theme=mobile_app] .app-btns .btn{width:100%}
body[data-theme=mobile_app] .tabs{border-radius:999px}
body[data-theme=mobile_app] .tab{border-radius:999px}
body[data-theme=mobile_app] .m-dock{position:fixed;bottom:0;inset-inline:0;margin-inline:auto;width:100%;max-width:440px;z-index:40;display:flex;gap:8px;padding:10px 14px calc(10px + env(safe-area-inset-bottom));background:var(--card);border-top:1px solid var(--border);box-shadow:0 -10px 28px rgba(15,20,40,.1);-webkit-backdrop-filter:blur(16px);backdrop-filter:blur(16px)}
body[data-theme=mobile_app] .m-dock .btn{flex:1;min-height:46px;border-radius:15px;padding:8px 10px;font-size:.82rem}
body[data-theme=mobile_app] .foot{margin:18px 0 8px}
@media (min-width:480px){body[data-theme=mobile_app] .m-stage{padding:28px 0}body[data-theme=mobile_app] .m-shell{min-height:0;border-radius:42px;border:1px solid var(--border-strong);box-shadow:0 30px 70px rgba(20,24,50,.2);overflow:clip}body[data-theme=mobile_app] .m-dock{position:sticky;max-width:none;border-radius:0 0 42px 42px}body[data-theme=mobile_app] .m-shell{padding-bottom:0}}
`
