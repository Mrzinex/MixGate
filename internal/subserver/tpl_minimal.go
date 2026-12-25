package subserver

const minimalBody = `
<div class="sw-wrap">
<header class="sw-top">
<div class="brand">{{template "logo"}}<span class="brand-name">{{.Brand}}</span></div>
<div class="actions">
{{if .SupportURL}}<a class="btn" href="{{.SupportURL}}" rel="noopener noreferrer" target="_blank">{{template "ic-chat"}}<span data-i18n="support">Support</span></a>{{end}}
{{template "topctl"}}
</div>
</header>
{{if .Announcement}}<div class="notice">{{.Announcement}}</div>{{end}}
<section class="sw-hero">
<div class="sw-idx">01 <span data-i18n="sub.eyebrow">Subscription</span></div>
<h1 class="hero-name">{{.ClientName}}</h1>
<div class="sw-meta">
{{template "statusbadge" .}}
<span class="sw-dot"></span>
{{template "expiry" .}}
{{if .ExpiryUnix}}<span class="sw-dot"></span><span class="live" id="mg-countdown" data-expire-unix="{{.ExpiryUnix}}">{{.ExpiryLabel}}</span>{{end}}
</div>
{{template "notes" .}}
<div class="sw-fig">
<div class="sw-big"><span class="num">{{.UsedLabel}}</span><span class="of">/ {{if .Unlimited}}<span class="inf">∞</span>{{else}}{{.TotalLabel}}{{end}}</span></div>
<div class="meter"><div class="meter-track"><div class="meter-bar{{if .BarHot}} hot{{end}}"></div></div></div>
<dl class="sw-dl">
<div><dt data-i18n="kpi.remaining">Remaining Traffic</dt><dd>{{if .Unlimited}}{{template "unl"}}{{else}}{{.RemainLabel}}{{end}}</dd></div>
<div><dt data-i18n="kpi.days">Remaining Days</dt><dd>{{.DaysLabel}}</dd></div>
<div><dt data-i18n="kpi.devices">Device Limit</dt><dd>{{.Devices}}</dd></div>
<div><dt data-i18n="kpi.used">Used Traffic</dt><dd>{{if .Unlimited}}-{{else}}{{.UsedPercent}}%{{end}}</dd></div>
</dl>
</div>
</section>

<section class="sw-sec" id="sec-link">
<div class="sw-idx">02 <span data-i18n="sub.title">Subscription Link</span></div>
<div class="sw-cols">
<div class="sw-col-main">
<p class="note" data-i18n="sub.hint">Import this link into your VPN app or scan the QR code.</p>
<div class="mono" id="sub-url">{{.SubURL}}</div>
<div class="btn-row">
<button class="btn primary" type="button" data-copy="sub-url">{{template "ic-copy"}}<span data-i18n="copy_sub_link">Copy Subscription Link</span></button>
{{if .HasSubQR}}<button class="btn" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}">{{template "ic-qr"}}<span data-i18n="qr">QR</span></button>{{end}}
{{if and .Serveable .AllConfigsText}}<button class="btn" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}
</div>
</div>
{{if .HasSubQR}}<button class="qr" id="qr-master" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}" aria-label="QR">{{.SubQR}}</button>{{end}}
</div>
</section>

<section class="sw-sec" id="download-apps">
<div class="sw-idx">03 <span data-i18n="apps.title">Download Apps</span></div>
{{template "launcher" .}}
</section>

{{if .Serveable}}{{if .ConfigGroups}}
<section class="sw-sec" id="sec-configs">
<div class="sw-hd"><div class="sw-idx">04 <span data-i18n="configs.title">All Configs</span></div>
{{if .AllConfigsText}}<button class="btn small primary" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}</div>
{{template "groups" .}}
</section>
{{end}}{{end}}
{{template "foot" .}}
</div>
`

const minimalCSS = `
body[data-theme=minimal]{--bg:#FAFAF7;--fg:#111111;--muted:#74726E;--card:#FFFFFF;--card-2:#F4F3EF;--border:#E4E2DC;--border-strong:#BDBAB2;--accent:#0F766E;--accent-fg:#FFFFFF;--accent-soft:rgba(15,118,110,.08);--ok:#0F766E;--warn:#9A5B0B;--bad:#B3261E;--ring-track:#E4E2DC;--r-card:0px;--r-btn:6px;--r-l:6px}
html[data-mode=dark] body[data-theme=minimal]{--bg:#0F0F0E;--fg:#ECEBE6;--muted:#8D8B85;--card:#151514;--card-2:#1B1B19;--border:#2A2A27;--border-strong:#4A4A45;--accent:#5CC4B6;--accent-fg:#06201C;--accent-soft:rgba(92,196,182,.1);--ok:#5CC4B6;--warn:#E0B061;--bad:#F08A82;--ring-track:#2A2A27}
body[data-theme=minimal]{font-family:"Helvetica Neue",Helvetica,Arial,"Vazirmatn","Segoe UI",system-ui,sans-serif;letter-spacing:-.005em}
body[data-theme=minimal] .sw-wrap{max-width:860px;margin:0 auto;padding:26px 22px 72px}
body[data-theme=minimal] .sw-top{display:flex;align-items:center;justify-content:space-between;gap:12px;padding-bottom:16px;border-bottom:2px solid var(--fg);margin-bottom:44px}
body[data-theme=minimal] .brand{display:flex;align-items:center;gap:10px;font-weight:700;font-size:.82rem;letter-spacing:.14em;text-transform:uppercase;min-width:0}
body[data-theme=minimal] .brand-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
body[data-theme=minimal] .logo{width:22px;height:22px;color:var(--accent);display:grid;place-items:center;flex:none}
body[data-theme=minimal] .logo svg{width:22px;height:22px}
body[data-theme=minimal] .actions{display:flex;gap:6px;align-items:center}
body[data-theme=minimal] .btn{background:transparent;border-color:var(--border-strong)}
body[data-theme=minimal] .btn:hover{background:var(--card-2);border-color:var(--fg)}
body[data-theme=minimal] .btn.primary{background:var(--fg);color:var(--bg);border-color:var(--fg)}
body[data-theme=minimal] .btn.primary:hover{background:var(--fg)}
body[data-theme=minimal] .sw-idx{font-size:.72rem;font-weight:700;letter-spacing:.14em;text-transform:uppercase;color:var(--muted);margin-bottom:16px}
body[data-theme=minimal] .sw-idx::first-letter{color:var(--accent)}
body[data-theme=minimal] .sw-hero{padding-bottom:40px}
body[data-theme=minimal] .hero-name{margin:0 0 18px;font-size:clamp(2.4rem,7vw,4.4rem);line-height:1;font-weight:700;letter-spacing:-.045em;word-break:break-word}
body[data-theme=minimal] .sw-meta{display:flex;flex-wrap:wrap;align-items:center;gap:8px 12px;font-size:.92rem;font-weight:550}
body[data-theme=minimal] .sw-dot{width:3px;height:3px;border-radius:50%;background:var(--muted)}
body[data-theme=minimal] .badge{background:none;border:0;padding:0;font-size:.92rem}
body[data-theme=minimal] .live{color:var(--muted);font-weight:450}
body[data-theme=minimal] .sw-fig{margin-top:38px}
body[data-theme=minimal] .sw-big{display:flex;align-items:baseline;flex-wrap:wrap;gap:6px 14px;font-variant-numeric:tabular-nums}
body[data-theme=minimal] .sw-big .num{font-size:clamp(2.2rem,6vw,3.6rem);font-weight:300;letter-spacing:-.04em;line-height:1}
body[data-theme=minimal] .sw-big .of{font-size:1.2rem;color:var(--muted);font-weight:400}
body[data-theme=minimal] .meter{margin:18px 0 26px}
body[data-theme=minimal] .meter-track{height:3px;border-radius:0;background:var(--ring-track)}
body[data-theme=minimal] .meter-bar{border-radius:0}
body[data-theme=minimal] .sw-dl{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0;margin:0;border-top:1px solid var(--border-strong)}
body[data-theme=minimal] .sw-dl>div{padding:14px 14px 0 0;min-width:0}
body[data-theme=minimal] .sw-dl dt{font-size:.68rem;text-transform:uppercase;letter-spacing:.1em;color:var(--muted);font-weight:650}
body[data-theme=minimal] .sw-dl dd{margin:6px 0 0;font-size:1.3rem;font-weight:500;letter-spacing:-.02em}
body[data-theme=minimal] .sw-sec{padding:30px 0 38px;border-top:1px solid var(--border-strong);scroll-margin-top:12px}
body[data-theme=minimal] .sw-hd{display:flex;align-items:flex-start;justify-content:space-between;gap:10px;flex-wrap:wrap}
body[data-theme=minimal] .sw-cols{display:flex;gap:28px;align-items:flex-start;justify-content:space-between}
body[data-theme=minimal] .sw-col-main{flex:1;min-width:0}
body[data-theme=minimal] .qr{width:132px;height:132px;flex:none;border-radius:2px;padding:4px}
body[data-theme=minimal] .btn-row{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px}
body[data-theme=minimal] .mono{border-radius:2px;background:var(--card-2)}
body[data-theme=minimal] .tabs{background:none;border:0;border-bottom:1px solid var(--border-strong);border-radius:0;padding:0;gap:18px}
body[data-theme=minimal] .tab{border-radius:0;padding:9px 0;border:0;border-bottom:2px solid transparent;margin-bottom:-1px;background:none}
body[data-theme=minimal] .tab[aria-selected=true]{background:none;box-shadow:none;color:var(--fg);border-bottom-color:var(--accent);border-color:transparent transparent var(--accent)}
body[data-theme=minimal] .acc-item,body[data-theme=minimal] .cfg,body[data-theme=minimal] .app-row,body[data-theme=minimal] .kpi{border-radius:2px}
body[data-theme=minimal] .acc-item{background:none}
body[data-theme=minimal] .app-row{background:none;border:0;border-bottom:1px solid var(--border);padding:12px 0}
body[data-theme=minimal] .tag{border-radius:2px;background:none;border:1px solid var(--border-strong);color:var(--muted)}
body[data-theme=minimal] .steps li b{border-radius:2px;background:var(--fg);color:var(--bg)}
@media (max-width:640px){body[data-theme=minimal] .sw-dl{grid-template-columns:repeat(2,minmax(0,1fr))}body[data-theme=minimal] .sw-cols{flex-direction:column-reverse}body[data-theme=minimal] .sw-wrap{padding:18px 16px 56px}body[data-theme=minimal] .sw-top{margin-bottom:30px}}
`
