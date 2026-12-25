package subserver

const baseCSS = `
*,*::before,*::after{box-sizing:border-box}
html{-webkit-text-size-adjust:100%;scroll-behavior:smooth;scrollbar-width:thin;scrollbar-color:var(--border-strong) transparent}
html[data-mode=dark]{color-scheme:dark}
html[data-mode=light]{color-scheme:light}
html,body{margin:0;padding:0}
body{font-family:-apple-system,BlinkMacSystemFont,"SF Pro Text","Inter","Vazirmatn","Segoe UI",Tahoma,system-ui,Roboto,sans-serif;background:var(--bg);color:var(--fg);line-height:1.5;min-height:100vh;-webkit-font-smoothing:antialiased;font-variant-numeric:tabular-nums;overflow-x:hidden}
[dir=rtl] body{font-family:"Vazirmatn","Segoe UI",Tahoma,system-ui,sans-serif}
button{font:inherit;color:inherit}
a{color:inherit}
h1,h2,h3,p,ol,dl,dd{margin:0}
::selection{background:var(--accent-soft)}
::-webkit-scrollbar{width:9px;height:9px}
::-webkit-scrollbar-track{background:transparent}
::-webkit-scrollbar-thumb{background:var(--border-strong);border-radius:9px;border:2px solid transparent;background-clip:padding-box}
::-webkit-scrollbar-thumb:hover{background:var(--muted);background-clip:padding-box;border:2px solid transparent}
.hidden{display:none!important}
.btn{display:inline-flex;align-items:center;justify-content:center;gap:7px;border:1px solid var(--border);background:var(--card-2);color:var(--fg);padding:8px 14px;min-height:38px;border-radius:var(--r-btn);font-size:.85rem;font-weight:580;line-height:1.1;cursor:pointer;text-decoration:none;white-space:nowrap;-webkit-appearance:none;appearance:none;transition:background-color .16s ease,border-color .16s ease,color .16s ease,transform .22s cubic-bezier(.34,1.56,.64,1)}
.btn:hover{border-color:var(--border-strong);background:var(--card)}
.btn:active{transform:scale(.95)}
.btn:focus-visible,.tab:focus-visible,.chip:focus-visible,.pl:focus-visible,.qr:focus-visible,.acc-hd:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.btn.primary{background:var(--accent);color:var(--accent-fg);border-color:var(--accent);font-weight:650}
.btn.primary:hover{background:var(--accent);filter:brightness(1.07)}
.btn.small{padding:6px 11px;min-height:32px;font-size:.78rem}
.btn.icon{width:38px;padding:0}
.btn svg{width:15px;height:15px;flex:none}
.btn .ic-check,.chip .ic-check{display:none}
.btn.copied{border-color:var(--ok)!important;color:var(--ok)!important;background:var(--accent-soft)!important}
.btn.copied .ic-copy{display:none}
.btn.copied .ic-check{display:inline-block}
.ic-sun{display:none}
html[data-mode=dark] .ic-sun{display:block}
html[data-mode=dark] .ic-moon{display:none}
.notice{border:1px solid var(--border);border-inline-start:3px solid var(--accent);background:var(--accent-soft);padding:12px 14px;border-radius:var(--r-btn);margin-bottom:14px;font-size:.9rem}
.note{font-size:.84rem;color:var(--muted);margin-bottom:10px}
.note.warn{color:var(--warn)}
.badge{display:inline-flex;align-items:center;gap:6px;padding:3px 11px;border-radius:999px;font-size:.76rem;font-weight:650;border:1px solid var(--border);background:var(--card-2);color:var(--muted)}
.badge i{width:7px;height:7px;border-radius:50%;background:currentColor;display:inline-block}
.badge.active{color:var(--ok)}
.badge.active i{animation:breathe 2.6s ease-in-out infinite}
.badge.on_hold{color:var(--warn)}
.badge.expired,.badge.depleted{color:var(--bad)}
.unl{display:inline-flex;align-items:baseline;gap:6px}
.unl b{font-size:1.25em;line-height:1;color:var(--accent)}
.ring-box{position:relative;flex:none;display:flex;align-items:center;justify-content:center}
.ring-box svg{transform:rotate(-90deg)}
.ring-track{fill:none;stroke:var(--ring-track);stroke-width:7}
.ring-fill{fill:none;stroke:var(--accent);stroke-width:7;stroke-linecap:round;stroke-dasharray:283;stroke-dashoffset:var(--ring-offset,283);animation:ringIn 1.2s cubic-bezier(.22,1,.36,1) both .15s;transition:stroke-dashoffset .9s cubic-bezier(.22,1,.36,1)}
.ring-fill.hot{stroke:var(--bad)}
.ring-center{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center}
.ring-pct{font-size:1.05rem;font-weight:700;line-height:1.1}
.ring-sub{font-size:.62rem;color:var(--muted);text-transform:uppercase;letter-spacing:.06em;margin-top:2px}
.meter-track{height:6px;border-radius:999px;background:var(--ring-track);overflow:hidden}
.meter-bar{height:100%;border-radius:999px;background:var(--accent);width:var(--pct,0%);animation:barIn 1s cubic-bezier(.22,1,.36,1) both .15s;transition:width .9s cubic-bezier(.22,1,.36,1)}
.meter-bar.hot{background:var(--bad)}
.kpi{padding:12px 14px;min-width:0}
.kpi .l{font-size:.68rem;color:var(--muted);text-transform:uppercase;letter-spacing:.06em;font-weight:650}
.kpi .v{font-size:1.02rem;font-weight:650;margin-top:3px;word-break:break-word}
.qr{display:block;border:1px solid var(--border);background:#FFFFFF;padding:6px;border-radius:var(--r-btn);cursor:pointer;overflow:hidden;transition:transform .3s cubic-bezier(.34,1.56,.64,1)}
.qr:hover{transform:scale(1.04)}
.qr svg{width:100%;height:100%;display:block}
.mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.76rem;background:var(--card-2);border:1px solid var(--border);border-radius:var(--r-btn);padding:10px 12px;word-break:break-all;max-height:112px;overflow:auto;direction:ltr;text-align:left;scrollbar-width:thin;scrollbar-color:var(--border-strong) transparent;user-select:all}
.mono.pre{white-space:pre-wrap;word-break:break-word;max-height:220px}
.tag{display:inline-flex;font-size:.68rem;padding:2px 9px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:650;direction:ltr}
.tag.alt{background:var(--card-2);color:var(--muted);border:1px solid var(--border)}
.tabs{display:flex;gap:3px;padding:3px;margin-bottom:16px;background:var(--card-2);border:1px solid var(--border);border-radius:calc(var(--r-btn) + 3px);overflow-x:auto;scrollbar-width:none}
.tabs::-webkit-scrollbar{display:none}
.tab{position:relative;flex:1 0 auto;padding:8px 14px;border-radius:var(--r-btn);border:1px solid transparent;background:transparent;color:var(--muted);cursor:pointer;font-size:.82rem;font-weight:600;white-space:nowrap;-webkit-appearance:none;appearance:none;transition:background-color .2s,color .2s,box-shadow .2s}
.tab:hover{color:var(--fg)}
.tab[aria-selected=true]{background:var(--card);color:var(--fg);border-color:var(--border);box-shadow:0 1px 3px rgba(0,0,0,.12)}
.tab.auto::after{content:"";position:absolute;top:6px;inset-inline-end:7px;width:5px;height:5px;border-radius:50%;background:var(--ok)}
.steps{list-style:none;margin:0 0 14px;padding:0;display:flex;gap:8px}
.steps li{flex:1;display:flex;align-items:center;gap:8px;font-size:.76rem;font-weight:600;color:var(--muted);position:relative;min-width:0}
.steps li b{width:24px;height:24px;border-radius:50%;display:grid;place-items:center;flex:none;background:var(--accent-soft);color:var(--accent);font-size:.74rem}
.steps li span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.steps li:not(:last-child)::after{content:"";flex:1;height:1px;min-width:10px;background:var(--border-strong);opacity:.7}
.os-panel:not(.hidden){animation:fadeIn .3s ease both}
.app-list{display:grid;gap:8px}
.app-row{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:11px 13px;border:1px solid var(--border);border-radius:var(--r-btn);background:var(--card-2);flex-wrap:wrap}
.app-meta{display:flex;flex-direction:column;min-width:0}
.app-name{font-weight:650;font-size:.92rem}
.app-meta small{color:var(--muted);font-size:.72rem}
.app-btns{display:flex;gap:6px;flex-wrap:wrap}
.acc-list{display:flex;flex-direction:column;gap:10px}
.acc-item{border:1px solid var(--border);border-radius:var(--r-l);background:var(--card-2);overflow:hidden;transition:border-color .2s ease}
.acc-item.open{border-color:var(--border-strong)}
.acc-hd{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:12px 14px;cursor:pointer;user-select:none;transition:background-color .16s}
.acc-hd:hover{background:var(--accent-soft)}
.acc-title-wrap{display:flex;align-items:center;gap:10px;min-width:0}
.acc-ic{width:28px;height:28px;border-radius:9px;background:var(--accent-soft);color:var(--accent);display:inline-flex;align-items:center;justify-content:center;flex:none}
.acc-ic svg{width:15px;height:15px}
.acc-title{font-weight:650;font-size:.9rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.acc-count{font-size:.7rem;font-weight:700;padding:1px 8px;border-radius:999px;background:var(--card);border:1px solid var(--border);color:var(--muted);flex:none}
.acc-actions{display:flex;align-items:center;gap:6px;flex:none}
.acc-chev{display:inline-flex;width:24px;height:24px;align-items:center;justify-content:center;color:var(--muted);transition:transform .45s cubic-bezier(.34,1.56,.64,1)}
.acc-chev svg{width:16px;height:16px}
.acc-item.open .acc-chev{transform:rotate(180deg);color:var(--fg)}
.acc-body{display:grid;grid-template-rows:1fr;border-top:1px solid var(--border);transition:grid-template-rows .55s cubic-bezier(.34,1.25,.64,1),visibility 0s,border-color .3s}
.acc-body.hidden{display:grid!important;grid-template-rows:0fr;visibility:hidden;border-top-color:transparent;transition:grid-template-rows .38s cubic-bezier(.22,1,.36,1),visibility 0s .38s,border-color .2s}
.acc-inner{min-height:0;overflow:hidden}
.acc-pad{padding:10px 12px 12px}
.cfg{border:1px solid var(--border);border-radius:var(--r-btn);padding:13px;margin-bottom:10px;background:var(--card)}
.cfg:last-child{margin-bottom:0}
.cfg .hd{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;margin-bottom:10px}
.cfg .title{font-weight:650;font-size:.9rem;display:flex;align-items:center;flex-wrap:wrap;gap:6px}
.imports{display:flex;gap:6px;flex-wrap:wrap}
.foot{text-align:center;color:var(--muted);font-size:.76rem;margin-top:26px}
.foot a{color:inherit;text-decoration:underline;text-underline-offset:2px}
.toast{position:fixed;bottom:22px;inset-inline:16px;margin-inline:auto;width:fit-content;max-width:calc(100% - 32px);z-index:120;display:inline-flex;align-items:center;gap:8px;padding:10px 18px;border-radius:999px;border:1px solid var(--ok);background:var(--card);color:var(--ok);font-size:.86rem;font-weight:650;box-shadow:0 12px 30px rgba(0,0,0,.18);opacity:0;transform:translateY(14px) scale(.96);pointer-events:none;transition:opacity .2s ease,transform .4s cubic-bezier(.34,1.56,.64,1)}
.toast.show{opacity:1;transform:none}
.qr-modal{position:fixed;inset:0;z-index:110;display:flex;align-items:center;justify-content:center;padding:18px;background:rgba(10,12,20,.55);-webkit-backdrop-filter:blur(6px);backdrop-filter:blur(6px);opacity:0;visibility:hidden;transition:opacity .24s ease,visibility 0s .24s}
.qr-modal.open{opacity:1;visibility:visible;transition:opacity .24s ease}
.qr-dialog{background:var(--card);color:var(--fg);border:1px solid var(--border);border-radius:var(--r-card);padding:22px;max-width:340px;width:100%;text-align:center;transform:scale(.9) translateY(16px);opacity:0;transition:transform .5s cubic-bezier(.34,1.56,.64,1),opacity .2s ease}
.qr-modal.open .qr-dialog{transform:none;opacity:1}
.qr-dialog h3{margin:0 0 14px;font-size:1rem;font-weight:700;word-break:break-word}
.qr-big{width:240px;height:240px;max-width:100%;margin:0 auto 12px;background:#FFFFFF;padding:14px;border-radius:16px;box-shadow:0 0 0 1px rgba(0,0,0,.08)}
.qr-big svg{width:100%;height:100%;display:block}
.qr-hint{font-size:.78rem;color:var(--muted);margin:0 0 14px}
[dir=rtl] .mono,[dir=rtl] .tag{direction:ltr;text-align:left}
@keyframes cardIn{from{opacity:0;transform:translateY(14px)}to{opacity:1;transform:none}}
@keyframes ringIn{from{stroke-dashoffset:283}}
@keyframes barIn{from{width:0}}
@keyframes fadeIn{from{opacity:0;transform:translateY(5px)}to{opacity:1;transform:none}}
@keyframes breathe{0%,100%{opacity:1;transform:scale(1)}50%{opacity:.4;transform:scale(.7)}}
@media (max-width:520px){.steps li span{display:none}.steps li:not(:last-child)::after{min-width:6px}.qr-big{width:220px;height:220px}}
@media (prefers-reduced-motion:reduce){*,*::before,*::after{animation-duration:.001ms!important;animation-delay:0s!important;animation-iteration-count:1!important;transition-duration:.001ms!important;scroll-behavior:auto!important}}
`

func themeCSS(theme string) string {
	switch NormalizeTheme(theme) {
	case ThemeGlass:
		return glassCSS
	case ThemeMinimal:
		return minimalCSS
	case ThemeMobileApp:
		return mobileCSS
	default:
		return bentoCSS
	}
}

func themeBackdropHTML(theme string) string {
	return ""
}

const bootJS = `(function(){var m=null;try{m=localStorage.getItem("mg_sub_mode");}catch(e){}if(m!=="dark"&&m!=="light"){m=(window.matchMedia&&window.matchMedia("(prefers-color-scheme: dark)").matches)?"dark":"light";}document.documentElement.setAttribute("data-mode",m);})();`

const pageJS = `
(function(){
var FA={
"status.active":"فعال","status.on_hold":"در انتظار (از اولین اتصال شروع می‌شود)","status.expired":"منقضی شده","status.depleted":"ترافیک تمام شده","status.disabled":"غیرفعال",
"kpi.total":"ترافیک کل","kpi.used":"مصرف شده","kpi.remaining":"باقی‌مانده","kpi.days":"روز باقی‌مانده","kpi.devices":"محدودیت دستگاه",
"sub.title":"لینک اشتراک","sub.eyebrow":"اشتراک","sub.hint":"این لینک را در برنامه‌ی VPN خود وارد کنید یا کد QR را اسکن کنید.","copy":"کپی","copied":"کپی شد","copy_sub_link":"کپی لینک اشتراک","copy_sub":"کپی اشتراک","show_qr":"نمایش QR","copy_all_configs":"کپی همه کانفیگ‌ها","download":"دانلود","download_conf":"دانلود .conf","qr":"کد QR","open":"باز کردن در تلگرام","close":"بستن",
"cat.v2ray":"V2Ray / Xray","cat.wireguard":"وایرگارد (WireGuard)","cat.mtproto":"پروکسی تلگرام (MTProto)","cat.classic":"پروتکل‌های کلاسیک / سایر",
"configs.title":"همه‌ی کانفیگ‌ها","apps.title":"دانلود برنامه‌ها","support":"پشتیبانی","unlimited":"نامحدود","inactive":"این اشتراک فعال نیست و کانفیگ‌ها نمایش داده نمی‌شوند.","onhold.note":"زمان اشتراک با اولین اتصال شروع می‌شود.","onhold.short":"شروع از اولین اتصال","lang":"English","used_label":"مصرف","expires_in":"باقی‌مانده:","expired_now":"منقضی شده","never":"بدون انقضا","days_left":"{n} روز مانده","day_left":"{n} روز مانده","sub_qr":"کد QR اشتراک",
"step.install":"نصب برنامه","step.import":"ورود لینک","step.connect":"اتصال","get_app":"دریافت برنامه","import_1click":"ورود با یک کلیک","qr.hint":"دوربین گوشی را روی کد بگیرید","nav.overview":"نمای کلی","nav.link":"لینک","nav.apps":"برنامه‌ها","nav.configs":"کانفیگ‌ها","mode":"تغییر حالت تاریک و روشن"
};
var root=document.documentElement;
var forced=root.getAttribute("data-force-lang");
var savedLang=null;
try{savedLang=localStorage.getItem("mg_sub_lang");}catch(e){}
var lang=forced||savedLang||((navigator.language||"").toLowerCase().indexOf("fa")===0?"fa":"en");
function tr(k,fb){return (lang==="fa"&&FA[k])?FA[k]:fb;}
function applyLang(){
var rtl=lang==="fa";
root.lang=lang;
root.dir=rtl?"rtl":"ltr";
document.querySelectorAll("[data-i18n]").forEach(function(el){
if(!el.hasAttribute("data-en")){el.setAttribute("data-en",el.textContent);}
var k=el.getAttribute("data-i18n");
var n=el.getAttribute("data-n");
var s=el.getAttribute("data-en");
if(rtl&&FA[k]){s=FA[k];}
if(rtl&&FA[k]&&n!==null){s=s.replace("{n}",n);}
el.textContent=s;
});
document.querySelectorAll("[data-i18n-aria]").forEach(function(el){
if(!el.hasAttribute("data-aria-en")){el.setAttribute("data-aria-en",el.getAttribute("aria-label")||"");}
var k=el.getAttribute("data-i18n-aria");
el.setAttribute("aria-label",(rtl&&FA[k])?FA[k]:el.getAttribute("data-aria-en"));
});
updateCountdown();
}
var langBtn=document.getElementById("lang-toggle");
if(langBtn){langBtn.addEventListener("click",function(){lang=lang==="fa"?"en":"fa";if(!forced){try{localStorage.setItem("mg_sub_lang",lang);}catch(e){}}applyLang();});}
var modeBtn=document.getElementById("mode-toggle");
if(modeBtn){modeBtn.addEventListener("click",function(){
var next=root.getAttribute("data-mode")==="dark"?"light":"dark";
root.setAttribute("data-mode",next);
try{localStorage.setItem("mg_sub_mode",next);}catch(e){}
});}
var toastEl=document.getElementById("mg-toast");
var toastTimer=null;
function showToast(msg){
if(!toastEl){return;}
toastEl.textContent=msg;
toastEl.classList.add("show");
if(toastTimer){clearTimeout(toastTimer);}
toastTimer=setTimeout(function(){toastEl.classList.remove("show");},2100);
}
function fallbackCopy(text){
var ta=document.createElement("textarea");
ta.value=text;
ta.setAttribute("readonly","");
ta.style.position="fixed";
ta.style.left="-9999px";
ta.style.top="0";
ta.style.opacity="0";
document.body.appendChild(ta);
var ok=false;
try{ta.focus();ta.select();ta.setSelectionRange(0,text.length);ok=document.execCommand("copy");}catch(e){ok=false;}
document.body.removeChild(ta);
return ok;
}
function copyText(text,btn){
function done(){
var msg=tr("copied","Copied");
btn.classList.add("copied");
var l=btn.querySelector("[data-i18n]");
if(l){var oldKey=l.getAttribute("data-i18n");var oldEn=l.getAttribute("data-en")||l.textContent;l.textContent=msg;setTimeout(function(){btn.classList.remove("copied");l.textContent=tr(oldKey,oldEn);},2000);}
else{setTimeout(function(){btn.classList.remove("copied");},2000);}
showToast("✓ "+msg);
}
if(window.isSecureContext&&navigator.clipboard&&navigator.clipboard.writeText){
navigator.clipboard.writeText(text).then(done).catch(function(){if(fallbackCopy(text)){done();}});
return;
}
if(fallbackCopy(text)){done();}
}
document.querySelectorAll("[data-copy]").forEach(function(btn){btn.addEventListener("click",function(ev){
if(btn.hasAttribute("data-stop-toggle")){ev.stopPropagation();}
var src=document.getElementById(btn.getAttribute("data-copy"));copyText(src?src.textContent.trim():"",btn);});});
document.querySelectorAll("[data-acc-toggle]").forEach(function(hd){
function toggle(){
var key=hd.getAttribute("data-acc-toggle");
var sec=hd.closest("[data-acc-group]");
var panel=document.getElementById("acc-panel-"+key);
if(!sec||!panel){return;}
var isOpen=sec.classList.toggle("open");
hd.setAttribute("aria-expanded",isOpen?"true":"false");
panel.classList.toggle("hidden",!isOpen);
}
hd.addEventListener("click",function(ev){
if(ev.target&&ev.target.closest&&ev.target.closest("[data-stop-toggle]")){return;}
toggle();
});
hd.addEventListener("keydown",function(ev){
if(ev.key==="Enter"||ev.key===" "){
if(ev.target&&ev.target.closest&&ev.target.closest("[data-stop-toggle]")){return;}
ev.preventDefault();
toggle();
}
});
});
var modal=document.getElementById("mg-qr-modal");
var modalTitle=document.getElementById("mg-qr-title");
var modalBody=document.getElementById("mg-qr-body");
var closeBtn=document.getElementById("mg-qr-close");
var lastFocus=null;
function openQR(title,srcId){
var src=document.getElementById(srcId);
if(!modal||!modalBody||!src){return;}
if(modalTitle){modalTitle.textContent=title||tr("sub_qr","QR Code");}
modalBody.innerHTML=src.innerHTML;
lastFocus=document.activeElement;
modal.classList.add("open");
if(closeBtn){closeBtn.focus();}
}
function closeQR(){if(modal){modal.classList.remove("open");}if(lastFocus&&lastFocus.focus){lastFocus.focus();}}
document.querySelectorAll("[data-qr-open]").forEach(function(btn){
btn.addEventListener("click",function(){openQR(btn.getAttribute("data-qr-title"),btn.getAttribute("data-qr-open"));});
});
if(closeBtn){closeBtn.addEventListener("click",closeQR);}
if(modal){modal.addEventListener("click",function(ev){if(ev.target===modal){closeQR();}});}
document.addEventListener("keydown",function(ev){if(ev.key==="Escape"){closeQR();}});
document.querySelectorAll("[data-scroll]").forEach(function(b){
b.addEventListener("click",function(){
var t=document.getElementById(b.getAttribute("data-scroll"));
if(t){t.scrollIntoView({behavior:"smooth",block:"start"});}
});
});
var cdEl=document.getElementById("mg-countdown");
function updateCountdown(){
if(!cdEl){return;}
var exp=parseInt(cdEl.getAttribute("data-expire-unix")||"0",10);
if(!exp||exp<=0){return;}
var diff=exp-Math.floor(Date.now()/1000);
if(diff<=0){cdEl.textContent=tr("expired_now","Expired");return;}
var d=Math.floor(diff/86400);
var h=Math.floor((diff%86400)/3600);
var m=Math.floor((diff%3600)/60);
var s=diff%60;
function pad(n){return n<10?"0"+n:""+n;}
cdEl.textContent=tr("expires_in","Expires in:")+" "+d+"d "+pad(h)+"h "+pad(m)+"m "+pad(s)+"s";
}
if(cdEl&&parseInt(cdEl.getAttribute("data-expire-unix")||"0",10)>0){setInterval(updateCountdown,1000);}
var tabs=document.querySelectorAll("[data-os-tab]");
function selectOS(key){
tabs.forEach(function(t){t.setAttribute("aria-selected",t.getAttribute("data-os-tab")===key?"true":"false");});
document.querySelectorAll("[data-os-panel]").forEach(function(p){p.classList.toggle("hidden",p.getAttribute("data-os-panel")!==key);});
}
tabs.forEach(function(t){t.addEventListener("click",function(){selectOS(t.getAttribute("data-os-tab"));});});
function detectOS(){
var ua=(navigator.userAgent||"").toLowerCase();
var touch=(navigator.maxTouchPoints||0)>1;
if(/iphone|ipad|ipod/.test(ua)){return "ios";}
if(/android/.test(ua)){return "android";}
if(/windows/.test(ua)){return "windows";}
if(/macintosh|mac os/.test(ua)){return touch?"ios":"macos";}
if(/linux|x11|cros/.test(ua)){return "linux";}
return "";
}
if(tabs.length){
var guess=detectOS();
var found=false;
tabs.forEach(function(t){if(t.getAttribute("data-os-tab")===guess){found=true;t.classList.add("auto");}});
selectOS(found?guess:tabs[0].getAttribute("data-os-tab"));
}
applyLang();
})();
`
