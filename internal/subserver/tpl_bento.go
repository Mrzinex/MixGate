package subserver

const bentoBody = `
<div class="bento-wrap">
<header class="bento-top">
<div class="brand">{{template "logo"}}<span class="brand-name">{{.Brand}}</span></div>
<div class="actions">
{{if .SupportURL}}<a class="btn" href="{{.SupportURL}}" rel="noopener noreferrer" target="_blank">{{template "ic-chat"}}<span data-i18n="support">Support</span></a>{{end}}
{{template "topctl"}}
</div>
</header>
{{if .Announcement}}<div class="notice">{{.Announcement}}</div>{{end}}
<main class="bento">
<section class="tile t-hero">
<div class="hero-id">
<span class="eyebrow" data-i18n="sub.eyebrow">Subscription</span>
<h1 class="hero-name">{{.ClientName}}</h1>
<div class="pills">
{{template "statusbadge" .}}
<span class="pill">{{template "expiry" .}}</span>
{{if .ExpiryUnix}}<span class="pill live" id="mg-countdown" data-expire-unix="{{.ExpiryUnix}}">{{.ExpiryLabel}}</span>{{end}}
</div>
{{template "notes" .}}
</div>
<div class="gauge" role="img" aria-label="Traffic usage">
<svg viewBox="0 0 100 100"><circle class="ring-track" cx="50" cy="50" r="45"/><circle class="ring-fill{{if .BarHot}} hot{{end}}" cx="50" cy="50" r="45"/></svg>
<div class="gauge-c"><b>{{if .Unlimited}}∞{{else}}{{.UsedPercent}}%{{end}}</b><small data-i18n="used_label">Used</small></div>
</div>
<dl class="stats">
<div><dt data-i18n="kpi.used">Used Traffic</dt><dd>{{.UsedLabel}}</dd></div>
<div><dt data-i18n="kpi.total">Total Traffic</dt><dd>{{if .Unlimited}}{{template "unl"}}{{else}}{{.TotalLabel}}{{end}}</dd></div>
<div><dt data-i18n="kpi.remaining">Remaining Traffic</dt><dd>{{if .Unlimited}}{{template "unl"}}{{else}}{{.RemainLabel}}{{end}}</dd></div>
<div><dt data-i18n="kpi.devices">Device Limit</dt><dd>{{.Devices}}</dd></div>
</dl>
</section>

<section class="tile t-link" id="sec-link">
<h2 class="tile-h"><span data-i18n="sub.title">Subscription Link</span></h2>
<div class="link-row">
{{if .HasSubQR}}<button class="qr" id="qr-master" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}" aria-label="QR">{{.SubQR}}</button>{{end}}
<div class="link-main">
<p class="note" data-i18n="sub.hint">Import this link into your VPN app or scan the QR code.</p>
<div class="mono" id="sub-url">{{.SubURL}}</div>
</div>
</div>
<div class="btn-row">
<button class="btn primary" type="button" data-copy="sub-url">{{template "ic-copy"}}<span data-i18n="copy_sub_link">Copy Subscription Link</span></button>
{{if .HasSubQR}}<button class="btn" type="button" data-qr-open="qr-master" data-qr-title="{{.Brand}}">{{template "ic-qr"}}<span data-i18n="qr">QR</span></button>{{end}}
{{if and .Serveable .AllConfigsText}}<button class="btn" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}
</div>
</section>

<section class="tile t-apps" id="download-apps">
<h2 class="tile-h"><span data-i18n="apps.title">Download Apps</span></h2>
{{template "launcher" .}}
</section>

{{if .Serveable}}{{if .ConfigGroups}}
<section class="tile t-protos" id="sec-configs">
<div class="tile-hd">
<h2 class="tile-h"><span data-i18n="configs.title">All Configs</span></h2>
{{if .AllConfigsText}}<button class="btn small primary" type="button" data-copy="all-configs-payload">{{template "ic-copy"}}<span data-i18n="copy_all_configs">Copy All Configs</span></button>{{end}}
</div>
{{template "groups" .}}
</section>
{{end}}{{end}}
</main>
{{template "foot" .}}
</div>
`

const bentoCSS = `
body[data-theme=bento]{--bg:#F3F4F7;--fg:#15171C;--muted:#667085;--card:#FFFFFF;--card-2:#F7F8FA;--border:#E3E6EC;--border-strong:#CDD2DC;--accent:#3B5BDB;--accent-fg:#FFFFFF;--accent-soft:rgba(59,91,219,.09);--ok:#177A4B;--warn:#A15C07;--bad:#C2362F;--ring-track:#E6E9EF;--r-card:20px;--r-btn:11px;--r-l:14px;--tile-shadow:0 1px 0 rgba(255,255,255,.9) inset,0 1px 2px rgba(16,24,40,.04)}
html[data-mode=dark] body[data-theme=bento]{--bg:#0E1116;--fg:#E7EAF0;--muted:#8A93A3;--card:#151921;--card-2:#1A1F29;--border:#242A35;--border-strong:#323A48;--accent:#8EA2FF;--accent-fg:#0B1020;--accent-soft:rgba(142,162,255,.12);--ok:#5BD39A;--warn:#E8B04A;--bad:#F27D75;--ring-track:#232936;--tile-shadow:0 1px 0 rgba(255,255,255,.03) inset}
body[data-theme=bento] .bento-wrap{max-width:1120px;margin:0 auto;padding:22px 18px 60px}
body[data-theme=bento] .bento-top{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:18px}
body[data-theme=bento] .brand{display:flex;align-items:center;gap:10px;font-weight:650;letter-spacing:-.01em;min-width:0}
body[data-theme=bento] .brand-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
body[data-theme=bento] .logo{width:34px;height:34px;border-radius:11px;background:var(--fg);color:var(--bg);display:grid;place-items:center;flex:none}
body[data-theme=bento] .logo svg{width:18px;height:18px}
body[data-theme=bento] .actions{display:flex;gap:8px;align-items:center}
body[data-theme=bento] .bento{display:grid;grid-template-columns:repeat(12,minmax(0,1fr));gap:14px;align-items:start}
body[data-theme=bento] .tile{background:var(--card);border:1px solid var(--border);border-radius:var(--r-card);padding:22px;box-shadow:var(--tile-shadow);min-width:0;animation:tileIn .6s cubic-bezier(.22,1,.36,1) both;transition:border-color .2s}
body[data-theme=bento] .tile:hover{border-color:var(--border-strong)}
body[data-theme=bento] .t-hero{grid-column:span 7;display:grid;grid-template-columns:1fr 190px;gap:18px 22px;align-items:center}
body[data-theme=bento] .t-link{grid-column:span 5;animation-delay:.05s}
body[data-theme=bento] .t-apps{grid-column:span 5;animation-delay:.1s}
body[data-theme=bento] .t-protos{grid-column:span 7;animation-delay:.15s}
body[data-theme=bento] .t-hero .stats{grid-column:1/-1}
body[data-theme=bento] .eyebrow{font-size:.7rem;font-weight:650;letter-spacing:.09em;text-transform:uppercase;color:var(--muted)}
body[data-theme=bento] .hero-name{margin:6px 0 12px;font-size:1.9rem;line-height:1.1;letter-spacing:-.035em;font-weight:700;word-break:break-word}
body[data-theme=bento] .pills{display:flex;flex-wrap:wrap;gap:8px}
body[data-theme=bento] .pill{display:inline-flex;align-items:center;padding:4px 11px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-size:.78rem;font-weight:650}
body[data-theme=bento] .pill.live{background:var(--card-2);color:var(--muted);border:1px solid var(--border);font-weight:550}
body[data-theme=bento] .gauge{position:relative;width:190px;height:190px;justify-self:end}
body[data-theme=bento] .gauge svg{width:100%;height:100%;transform:rotate(135deg)}
body[data-theme=bento] .ring-track,body[data-theme=bento] .ring-fill{stroke-width:7;stroke-dasharray:212 283}
body[data-theme=bento] .ring-fill{stroke-dashoffset:var(--arc-offset);animation:arcIn 1.3s cubic-bezier(.22,1,.36,1) both .2s;transition:stroke-dashoffset .9s cubic-bezier(.22,1,.36,1)}
body[data-theme=bento] .gauge-c{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center}
body[data-theme=bento] .gauge-c b{font-size:2.15rem;letter-spacing:-.04em;line-height:1}
body[data-theme=bento] .gauge-c small{margin-top:5px;font-size:.68rem;letter-spacing:.08em;text-transform:uppercase;color:var(--muted)}
body[data-theme=bento] .stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin:0}
body[data-theme=bento] .stats>div{background:var(--card-2);border:1px solid var(--border);border-radius:var(--r-l);padding:12px 14px;min-width:0}
body[data-theme=bento] .stats dt{font-size:.68rem;color:var(--muted);font-weight:650;letter-spacing:.05em;text-transform:uppercase}
body[data-theme=bento] .stats dd{margin:4px 0 0;font-size:1.02rem;font-weight:650;word-break:break-word}
body[data-theme=bento] .tile-h{margin:0 0 14px;font-size:.74rem;font-weight:650;letter-spacing:.08em;text-transform:uppercase;color:var(--muted)}
body[data-theme=bento] .tile-hd{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;margin-bottom:14px}
body[data-theme=bento] .tile-hd .tile-h{margin:0}
body[data-theme=bento] .link-row{display:flex;gap:14px;align-items:center}
body[data-theme=bento] .link-main{flex:1;min-width:0}
body[data-theme=bento] .qr{width:104px;height:104px;flex:none}
body[data-theme=bento] .btn-row{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px}
@keyframes tileIn{from{opacity:0;transform:translateY(14px) scale(.985)}to{opacity:1;transform:none}}
@keyframes arcIn{from{stroke-dashoffset:212}}
@media (max-width:900px){body[data-theme=bento] .t-hero,body[data-theme=bento] .t-link,body[data-theme=bento] .t-apps,body[data-theme=bento] .t-protos{grid-column:1/-1}}
@media (max-width:560px){body[data-theme=bento] .t-hero{grid-template-columns:1fr}body[data-theme=bento] .gauge{order:-1;justify-self:center;width:170px;height:170px}body[data-theme=bento] .stats{grid-template-columns:repeat(2,minmax(0,1fr))}body[data-theme=bento] .hero-name{font-size:1.55rem}body[data-theme=bento] .tile{padding:18px}body[data-theme=bento] .link-row{flex-direction:column;align-items:stretch}body[data-theme=bento] .qr{width:132px;height:132px;align-self:center}}
`
