package subserver

import "html/template"

const sharedDefs = `
{{define "ic-copy"}}<svg class="ic-copy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg><svg class="ic-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6L9 17l-5-5"/></svg>{{end}}
{{define "ic-qr"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><path d="M14 14h3v3h-3zM20 14v3M14 20h3M20 20h1"/></svg>{{end}}
{{define "ic-download"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3"/></svg>{{end}}
{{define "ic-globe"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>{{end}}
{{define "ic-sun"}}<svg class="ic-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>{{end}}
{{define "ic-moon"}}<svg class="ic-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>{{end}}
{{define "ic-chat"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>{{end}}
{{define "ic-bolt"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13 2L3 14h8l-1 8 10-12h-8z"/></svg>{{end}}
{{define "ic-link"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/></svg>{{end}}
{{define "ic-grid"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>{{end}}
{{define "ic-chev"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg>{{end}}
{{define "ic-tg"}}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 2L11 13"/><path d="M22 2l-7 20-4-9-9-4z"/></svg>{{end}}
{{define "logo"}}<span class="logo"><svg viewBox="0 0 64 64" fill="none" aria-hidden="true"><path d="M 24 19 L 24 14.5 L 8 9 L 8 55 L 24 49.5 L 24 45" stroke="currentColor" stroke-width="4.2" stroke-linecap="round" stroke-linejoin="round"/><path d="M 40 19 L 40 14.5 L 56 9 L 56 55 L 40 49.5 L 40 45" stroke="currentColor" stroke-width="4.2" stroke-linecap="round" stroke-linejoin="round"/><path d="M 32 19 L 43.3 25.5 L 43.3 38.5 L 32 45 L 20.7 38.5 L 20.7 25.5 Z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M 32 19 L 32 45 M 20.7 25.5 L 43.3 38.5 M 43.3 25.5 L 20.7 38.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><circle cx="32" cy="19" r="2.4" fill="currentColor"/><circle cx="43.3" cy="25.5" r="2.4" fill="currentColor"/><circle cx="43.3" cy="38.5" r="2.4" fill="currentColor"/><circle cx="32" cy="45" r="2.4" fill="currentColor"/><circle cx="20.7" cy="38.5" r="2.4" fill="currentColor"/><circle cx="20.7" cy="25.5" r="2.4" fill="currentColor"/><circle cx="32" cy="32" r="2.8" fill="currentColor"/></svg></span>{{end}}

{{define "topctl"}}<button class="btn icon" id="mode-toggle" type="button" aria-label="Toggle dark or light mode" data-i18n-aria="mode">{{template "ic-sun"}}{{template "ic-moon"}}</button><button class="btn" id="lang-toggle" type="button">{{template "ic-globe"}}<span data-i18n="lang">فارسی</span></button>{{end}}

{{define "statusbadge"}}<span class="badge {{.Status}}"><i></i><span data-i18n="status.{{.Status}}">{{.StatusLabel}}</span></span>{{end}}

{{define "expiry"}}<span class="expiry-txt" data-i18n="{{.ExpiryI18N}}"{{if .DaysN}} data-n="{{.DaysN}}"{{end}}>{{.ExpiryText}}</span>{{end}}

{{define "notes"}}{{if .OnHold}}<p class="note" data-i18n="onhold.note">Subscription time starts on your first connection.</p>{{end}}{{if not .Serveable}}<p class="note warn" data-i18n="inactive">This subscription is not active, so configs are hidden.</p>{{end}}{{end}}

{{define "unl"}}<span class="unl"><b>∞</b><span data-i18n="unlimited">Unlimited</span></span>{{end}}

{{define "launcher"}}
<div class="tabs os-tabs" role="tablist">{{range .Launch}}<button class="tab" type="button" role="tab" aria-selected="false" data-os-tab="{{.Key}}">{{.Label}}</button>{{end}}</div>
{{range .Launch}}
<div class="os-panel hidden" data-os-panel="{{.Key}}" role="tabpanel">
<ol class="steps"><li><b>1</b><span data-i18n="step.install">Install an app</span></li><li><b>2</b><span data-i18n="step.import">Import link</span></li><li><b>3</b><span data-i18n="step.connect">Connect</span></li></ol>
<div class="app-list">
{{range .Apps}}
<div class="app-row"><div class="app-meta"><span class="app-name">{{.Name}}</span><small>{{.Note}}</small></div><div class="app-btns">{{if .Download}}<a class="btn small" href="{{.Download}}" rel="noopener noreferrer" target="_blank">{{template "ic-download"}}<span data-i18n="get_app">Get app</span></a>{{end}}{{if .Import}}<a class="btn small primary" href="{{.Import}}">{{template "ic-bolt"}}<span data-i18n="import_1click">1-click import</span></a>{{end}}</div></div>
{{end}}
</div>
</div>
{{end}}
{{end}}

{{define "groups"}}
<div class="acc-list">
{{range .ConfigGroups}}
<section class="acc-item{{if .Expanded}} open{{end}}" data-acc-group="{{.Key}}">
<div class="acc-hd" role="button" tabindex="0" aria-expanded="{{if .Expanded}}true{{else}}false{{end}}" aria-controls="acc-panel-{{.Key}}" data-acc-toggle="{{.Key}}">
<div class="acc-title-wrap">
<span class="acc-ic">{{.Icon}}</span>
<span class="acc-title" data-i18n="{{.I18nKey}}">{{.Title}}</span>
<span class="acc-count">{{.Count}}</span>
</div>
<div class="acc-actions">
{{if .CopyText}}
<button class="btn small acc-copy" type="button" data-copy="group-copy-{{.Key}}" data-stop-toggle="1">{{template "ic-copy"}}<span data-i18n="copy">Copy</span></button>
<pre class="hidden" id="group-copy-{{.Key}}">{{.CopyText}}</pre>
{{end}}
<span class="acc-chev" aria-hidden="true">{{template "ic-chev"}}</span>
</div>
</div>
<div class="acc-body{{if not .Expanded}} hidden{{end}}" id="acc-panel-{{.Key}}"><div class="acc-inner"><div class="acc-pad">
{{range .Cards}}
<div class="cfg">
<div class="hd"><div class="title"><span class="cfg-name">{{.Label}}</span><span class="tag">{{if .Badge}}{{.Badge}}{{else}}{{.KindLabel}}{{end}}</span>{{if .IsRemote}}<span class="tag alt">{{.RemoteName}}</span>{{end}}{{if .Endpoint}}<span class="tag alt" dir="ltr">{{.Endpoint}}</span>{{end}}</div>
<div class="imports">
{{if .DownloadURL}}<a class="btn small" href="{{.DownloadURL}}">{{template "ic-download"}}<span data-i18n="{{.DownloadI18n}}">{{.DownloadLabel}}</span></a>{{end}}
{{if .OpenURL}}<a class="btn small primary" href="{{.OpenURL}}" rel="noopener noreferrer" target="_blank">{{template "ic-tg"}}<span data-i18n="open">Open in Telegram</span></a>{{end}}
{{if .Content}}<button class="btn small" type="button" data-copy="cfg-{{.Index}}">{{template "ic-copy"}}<span data-i18n="copy">Copy</span></button>{{end}}
{{if .HasQR}}<button class="btn small" type="button" data-qr-open="qr-{{.Index}}" data-qr-title="{{.Label}}">{{template "ic-qr"}}<span data-i18n="qr">QR</span></button>{{end}}
</div></div>
<div class="mono{{if .IsMultiline}} pre{{end}}" id="cfg-{{.Index}}">{{.Content}}</div>
{{if .HasQR}}<div class="hidden" id="qr-{{.Index}}">{{.QR}}</div>{{end}}
</div>
{{end}}
</div></div></div>
</section>
{{end}}
</div>
{{if .AllConfigsText}}<pre class="hidden" id="all-configs-payload">{{.AllConfigsText}}</pre>{{end}}
{{end}}

{{define "overlay"}}
<div class="qr-modal" id="mg-qr-modal" role="dialog" aria-modal="true" aria-labelledby="mg-qr-title">
<div class="qr-dialog">
<h3 id="mg-qr-title">QR Code</h3>
<div class="qr-big" id="mg-qr-body"></div>
<p class="qr-hint" data-i18n="qr.hint">Point your phone camera at the code</p>
<button class="btn" id="mg-qr-close" type="button"><span data-i18n="close">Close</span></button>
</div>
</div>
<div class="toast" id="mg-toast" role="status" aria-live="polite"></div>
{{end}}

{{define "foot"}}<div class="foot">{{.Brand}} · <a href="https://github.com/Mrzinex/MixGate" target="_blank" rel="noopener noreferrer">Powered by MixGate</a></div>{{end}}

{{define "doc"}}<!doctype html>
<html lang="en" dir="ltr"{{if .ForceLang}} data-force-lang="{{.ForceLang}}"{{end}}>
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="robots" content="noindex,nofollow">
<meta name="color-scheme" content="light dark">
<title>{{.Brand}} · {{.ClientName}}</title>
<script nonce="{{.Nonce}}">{{.BootScript}}</script>
<style nonce="{{.Nonce}}">{{.BaseCSS}}{{.ThemeCSS}}
:root{--ring-offset:{{.RingOffset}};--arc-offset:{{.ArcOffset}};--pct:{{.UsedPercent}}%}
</style>
</head>
<body data-theme="{{.Theme}}">
{{template "body" .}}
{{template "overlay" .}}
<script nonce="{{.Nonce}}">{{.Script}}</script>
</body>
</html>{{end}}
`

var templateBodies = map[string]string{
	ThemeBento:     bentoBody,
	ThemeGlass:     glassBody,
	ThemeMinimal:   minimalBody,
	ThemeMobileApp: mobileBody,
}

var pageTemplates = func() map[string]*template.Template {
	out := make(map[string]*template.Template, len(templateBodies))
	for key, body := range templateBodies {
		t := template.Must(template.New(key).Parse(sharedDefs))
		out[key] = template.Must(t.Parse(`{{define "body"}}` + body + `{{end}}`))
	}
	return out
}()

func templateFor(theme string) *template.Template {
	return pageTemplates[NormalizeTheme(theme)]
}
