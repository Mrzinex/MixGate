package subserver

const glassBody = `
<div class="aurora" aria-hidden="true"><i></i><i></i><i></i></div>
<div class="g-wrap">
<nav class="pillnav" aria-label="Sections">
<div class="brand">{{template "logo"}}<span class="brand-name">{{.Brand}}</span></div>
<div class="pill-links">
<button class="pl" type="button" data-scroll="g-overview"><span data-i18n="nav.overview">Overview</span></button>
<button class="pl" type="button" data-scroll="sec-link"><span data-i18n="nav.link">Link</span></button>
<button class="pl" type="button" data-scroll="download-apps"><span data-i18n="nav.apps">Apps</span></button>
{{if .ConfigGroups}}<button class="pl" type="button" data-scroll="sec-configs"><span data-i18n="nav.configs">Configs</span></button>{{end}}
</div>
<div class="actions">
{{if .SupportURL}}<a class="btn icon" href="{{.SupportURL}}" rel="noopener noreferrer" target="_blank" aria-label="Support">{{template "ic-chat"}}</a>{{end}}
{{template "topctl"}}
</div>
</nav>
{{if .Announcement}}<div class="notice">{{.Announcement}}</div>{{end}}
<section class="g-card g-hero" id="g-overview">
<div class="g-hero-l">
<span class="eyebrow" data-i18n="sub.eyebrow">Subscription</span>
<h1 class="hero-name">{{.ClientName}}</h1>
<div class="pills">
{{template "statusbadge" .}}
<span class="pill">{{template "expiry" .}}</span>
{{if .ExpiryUnix}}<span class="pill live" id="mg-countdown" data-expire-unix="{{.ExpiryUnix}}">{{.ExpiryLabel}}</span>{{end}}
</div>
{{template "notes" .}}
<div class="meter"><div class="meter-track"><div class="meter-bar{{if .BarHot}} hot{{end}}"></div></div>
<div class="meter-lab"><span>{{.UsedLabel}}</span><span>{{if .Unlimited}}{{template "unl"}}{{else}}{{.TotalLabel}}{{end}}</span></div></div>
</div>
<div class="ring-box" role="img" aria-label="Traffic usage">
<svg viewBox="0 0 100 100"><circle class="ring-track" cx="50" cy="50" r="45"/><circle class="ring-fill{{if .BarHot}} hot{{end}}" cx="50" cy="50" r="45"/></svg>
<div class="ring-center"><span class="ring-pct">{{if .Unlimited}}âˆ‍{{else}}{{.UsedPercent}}%{{end}}</span><span class="ring-sub" data-i18n="used_label">Used</span></div>
</div>
<div class="g-kpis">
<div class="kpi"><div class="l" data-i18n="kpi.remaining">Remaining Traffic</div><div class="v">{{if .Unlimited}}{{template "unl"}}{{else}}{{.RemainLabel}}{{end}}</div></div>
<div class="kpi"><div class="l" data-i18n="kpi.days">Remaining Days</div><div class="v">{{.DaysLabel}}</div></div>
<div class="kpi"><div class="l" data-i18n="kpi.devices">Device Limit</div><div class="v">{{.Devices}}</div></div>
</div>
</section>

<section class="g-card" id="sec-link">
<h2 class="g-h" data-i18n="sub.title">Subscription Link</h2>
<div class="link-row">
{{if .HasSubQR}}<button class="qr" id="qr-master" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}" aria-label="QR">{{.SubQR}}</button>{{end}}
<div class="link-main">
<p class="note" data-i18n="sub.hint">Import this link into your VPN app or scan the QR code.</p>
<div class="mono" id="sub-url">{{.SubURL}}</div>
<div class="btn-row">
<button class="btn primary" type="button" data-copy="sub-url">{{template "ic-copy"}}<span data-i18n="copy_sub_link">Copy Subscription Link</span></button>
{{if .HasSubQR}}<button class="btn" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}">{{template "ic-qr"}}<span data-i18n="qr">QR</span></button>{{end}}
{{if and .Serveable .AllConfigsText}}<button class="btn" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}
</div>
</div>
</div>
</section>

<section class="g-card" id="download-apps">
<h2 class="g-h" data-i18n="apps.title">Download Apps</h2>
{{template "launcher" .}}
</section>

{{if .Serveable}}{{if .ConfigGroups}}
<section class="g-card" id="sec-configs">
<div class="g-hd"><h2 class="g-h" data-i18n="configs.title">All Configs</h2>
{{if .AllConfigsText}}<button class="btn small primary" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}</div>
{{template "groups" .}}
</section>
{{end}}{{end}}
{{template "foot" .}}
</div>
`

const glassCSS = `
body[data-theme=glass]{--bg:#E9EDF6;--fg:#1B2233;--muted:#5E6A80;--card:rgba(255,255,255,.58);--card-2:rgba(255,255,255,.55);--border:rgba(255,255,255,.75);--border-strong:rgba(120,134,165,.35);--hl:rgba(255,255,255,.95);--accent:#5B6EE1;--accent-fg:#FFFFFF;--accent-soft:rgba(91,110,225,.12);--ok:#1E8A5C;--warn:#A9680E;--bad:#C4443C;--ring-track:rgba(120,134,165,.22);--r-card:24px;--r-btn:14px;--r-l:16px;--sh:0 10px 34px rgba(60,72,110,.12);--m1:rgba(140,160,255,.55);--m2:rgba(120,210,200,.45);--m3:rgba(240,170,200,.40)}
html[data-mode=dark] body[data-theme=glass]{--bg:#0C1020;--fg:#E6E9F5;--muted:#9AA3BE;--card:rgba(30,36,62,.52);--card-2:rgba(255,255,255,.05);--border:rgba(255,255,255,.09);--border-strong:rgba(255,255,255,.16);--hl:rgba(255,255,255,.16);--accent:#A3B1FF;--accent-fg:#0C1230;--accent-soft:rgba(163,177,255,.14);--ok:#6EDBA8;--warn:#EDBC63;--bad:#F58A82;--ring-track:rgba(255,255,255,.1);--sh:0 14px 40px rgba(0,0,0,.35);--m1:rgba(90,110,220,.32);--m2:rgba(50,150,150,.22);--m3:rgba(160,90,160,.2)}
body[data-theme=glass]{background:var(--bg)}
body[data-theme=glass] .aurora{position:fixed;inset:0;z-index:0;overflow:hidden;pointer-events:none}
body[data-theme=glass] .aurora i{position:absolute;width:62vmax;height:62vmax;border-radius:50%;animation:drift 38s ease-in-out infinite alternate}
body[data-theme=glass] .aurora i:nth-child(1){top:-26vmax;inset-inline-start:-14vmax;background:radial-gradient(circle,var(--m1),transparent 62%)}
body[data-theme=glass] .aurora i:nth-child(2){bottom:-30vmax;inset-inline-end:-18vmax;background:radial-gradient(circle,var(--m2),transparent 62%);animation-duration:46s}
body[data-theme=glass] .aurora i:nth-child(3){top:28vh;inset-inline-start:34vw;width:44vmax;height:44vmax;background:radial-gradient(circle,var(--m3),transparent 64%);animation-duration:54s}
body[data-theme=glass] .g-wrap{position:relative;z-index:1;max-width:760px;margin:0 auto;padding:16px 16px 64px}
body[data-theme=glass] .pillnav{position:sticky;top:12px;z-index:30;display:flex;align-items:center;justify-content:space-between;gap:10px;padding:8px 10px;margin-bottom:18px;border-radius:999px;background:var(--card);border:1px solid var(--border);box-shadow:var(--sh),inset 0 1px 0 var(--hl);-webkit-backdrop-filter:blur(22px) saturate(1.3);backdrop-filter:blur(22px) saturate(1.3)}
body[data-theme=glass] .brand{display:flex;align-items:center;gap:9px;font-weight:650;min-width:0}
body[data-theme=glass] .brand-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:120px}
body[data-theme=glass] .logo{width:30px;height:30px;border-radius:50%;background:var(--accent);color:var(--accent-fg);display:grid;place-items:center;flex:none}
body[data-theme=glass] .logo svg{width:16px;height:16px}
body[data-theme=glass] .pill-links{display:flex;gap:2px;padding:3px;border-radius:999px;background:var(--card-2);border:1px solid var(--border);overflow-x:auto;scrollbar-width:none}
body[data-theme=glass] .pill-links::-webkit-scrollbar{display:none}
body[data-theme=glass] .pl{border:0;background:transparent;color:var(--muted);padding:6px 13px;border-radius:999px;font-size:.8rem;font-weight:600;cursor:pointer;white-space:nowrap;transition:background-color .2s,color .2s}
body[data-theme=glass] .pl:hover,body[data-theme=glass] .pl.on{background:var(--accent-soft);color:var(--accent)}
body[data-theme=glass] .actions{display:flex;gap:6px;align-items:center}
body[data-theme=glass] .actions .btn{min-height:34px;border-radius:999px;padding:6px 12px}
body[data-theme=glass] .actions .btn.icon{width:34px;padding:0}
body[data-theme=glass] .g-card{position:relative;margin-bottom:16px;padding:24px;border-radius:var(--r-card);background:var(--card);border:1px solid var(--border);box-shadow:var(--sh),inset 0 1px 0 var(--hl);-webkit-backdrop-filter:blur(20px) saturate(1.25);backdrop-filter:blur(20px) saturate(1.25);animation:cardIn .7s cubic-bezier(.22,1,.36,1) both;scroll-margin-top:84px}
body[data-theme=glass] .g-hero{display:grid;grid-template-columns:1fr auto;gap:18px 22px;align-items:center}
body[data-theme=glass] .g-hero .g-kpis{grid-column:1/-1}
body[data-theme=glass] .eyebrow{font-size:.7rem;font-weight:650;letter-spacing:.1em;text-transform:uppercase;color:var(--muted)}
body[data-theme=glass] .hero-name{margin:6px 0 12px;font-size:1.8rem;line-height:1.1;font-weight:700;letter-spacing:-.03em;word-break:break-word}
body[data-theme=glass] .pills{display:flex;flex-wrap:wrap;gap:8px}
body[data-theme=glass] .pill{display:inline-flex;padding:4px 12px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-size:.78rem;font-weight:650}
body[data-theme=glass] .pill.live{background:var(--card-2);border:1px solid var(--border);color:var(--muted);font-weight:550}
body[data-theme=glass] .meter-lab{display:flex;justify-content:space-between;margin-top:8px;font-size:.8rem;color:var(--muted);font-weight:550}
body[data-theme=glass] .meter-track{height:8px}
body[data-theme=glass] .meter-bar{background:linear-gradient(90deg,var(--accent),#7FD6D0)}
body[data-theme=glass] .ring-box{width:132px;height:132px}
body[data-theme=glass] .ring-box svg{width:132px;height:132px}
body[data-theme=glass] .ring-pct{font-size:1.35rem;letter-spacing:-.03em}
body[data-theme=glass] .g-kpis{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px}
body[data-theme=glass] .kpi{border-radius:var(--r-l);background:var(--card-2);border:1px solid var(--border);box-shadow:inset 0 1px 0 var(--hl)}
body[data-theme=glass] .g-h{margin:0 0 14px;font-size:.74rem;font-weight:650;letter-spacing:.09em;text-transform:uppercase;color:var(--muted)}
body[data-theme=glass] .g-hd{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;margin-bottom:14px}
body[data-theme=glass] .g-hd .g-h{margin:0}
body[data-theme=glass] .link-row{display:flex;gap:18px;align-items:center}
body[data-theme=glass] .link-main{flex:1;min-width:0}
body[data-theme=glass] .qr{width:128px;height:128px;flex:none}
body[data-theme=glass] .btn-row{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}
body[data-theme=glass] .btn,body[data-theme=glass] .tab{border-radius:999px}
body[data-theme=glass] .btn.small{padding:6px 13px}
body[data-theme=glass] .tabs{border-radius:999px;background:var(--card-2)}
body[data-theme=glass] .acc-item{background:var(--card-2);border-color:var(--border);box-shadow:inset 0 1px 0 var(--hl);border-radius:18px}
body[data-theme=glass] .cfg{background:rgba(255,255,255,.04)}
@keyframes drift{from{transform:translate3d(0,0,0) scale(1)}to{transform:translate3d(6vmax,4vmax,0) scale(1.12)}}
@media (max-width:640px){body[data-theme=glass] .pillnav{border-radius:26px;flex-wrap:wrap;justify-content:center}body[data-theme=glass] .pill-links{order:3;width:100%;justify-content:center}body[data-theme=glass] .g-hero{grid-template-columns:1fr}body[data-theme=glass] .ring-box{order:-1;justify-self:center}body[data-theme=glass] .g-card{padding:18px}body[data-theme=glass] .link-row{flex-direction:column;align-items:stretch}body[data-theme=glass] .qr{align-self:center}body[data-theme=glass] .g-kpis{grid-template-columns:1fr 1fr}body[data-theme=glass] .hero-name{font-size:1.5rem}}
@media (prefers-reduced-motion:reduce){body[data-theme=glass] .aurora i{animation:none}}
`
