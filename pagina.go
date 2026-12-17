package main

// Trilingual page (EN default, PT/ES, localStorage).
const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Inventory Panel</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 85% -10%,rgba(91,140,255,.22),transparent),radial-gradient(700px 420px at -10% 110%,rgba(37,99,235,.14),transparent),#050b1d;color:#f4f6fb;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:28px 20px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
.pill{display:inline-block;padding:6px 14px;border:1px solid #5b8cff;border-radius:999px;color:#5b8cff;font-weight:700;letter-spacing:.08em;font-size:12px;background:rgba(255,255,255,.04)}
h1{font-size:clamp(28px,4.5vw,46px);margin:12px 0 6px;line-height:1.05}
.sub{color:#b9c2d4;max-width:680px;margin:0;font-size:16px;line-height:1.5}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:999px;padding:5px;backdrop-filter:blur(10px)}
.langs button{border:0;background:transparent;color:#cbd5e1;padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:linear-gradient(135deg,#5b8cff,#2563eb);color:#10131c}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px;margin:26px 0}
.card{background:linear-gradient(160deg,rgba(255,255,255,.09),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.13);border-radius:20px;padding:18px;backdrop-filter:blur(12px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
.kpis .v{font-size:clamp(26px,3.4vw,38px);font-weight:800;color:#5b8cff;overflow-wrap:anywhere}
.kpis .l{color:#aeb9cc;font-size:13px;text-transform:uppercase;letter-spacing:.07em;margin-top:4px}
h2{font-size:20px;margin:8px 0 4px}.hint{color:#aeb9cc;margin:0 0 14px;line-height:1.5}
table{width:100%;border-collapse:collapse}.tbl{overflow-x:auto}
th,td{text-align:left;padding:11px 10px;border-bottom:1px solid rgba(255,255,255,.09);white-space:nowrap}
th{color:#93a2ba;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.badge{padding:4px 11px;border-radius:999px;font-size:12px;font-weight:700;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16)}
.badge.critical,.badge.unstable,.badge.bottleneck{color:#fda4af;border-color:#f43f5e}
.badge.warn,.badge.reorder,.badge.excess,.badge.dead{color:#fde68a;border-color:#f59e0b}
.badge.ok,.badge.stable{color:#86efac;border-color:#22c55e}
.meter{height:10px;background:rgba(255,255,255,.09);border-radius:99px;overflow:hidden;min-width:110px}
.meter i{display:block;height:100%;background:linear-gradient(90deg,#2563eb,#5b8cff);border-radius:99px}
.btn{border:0;cursor:pointer;font-weight:800;padding:11px 20px;border-radius:999px;background:linear-gradient(135deg,#5b8cff,#2563eb);color:#10131c}
.note{color:#93a2ba;line-height:1.55;margin-top:20px;font-size:14px}
input[type=range]{width:100%;accent-color:#5b8cff}
.heat{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}.cell{border-radius:16px;padding:16px;border:1px solid rgba(255,255,255,.14);min-height:96px}.cell b{display:block;overflow-wrap:anywhere}.cell .pct{font-size:30px;font-weight:800}.cell span{color:#c7d6f5;font-size:13px}
@media(max-width:640px){.wrap{padding:20px 14px 36px}th,td{padding:9px 7px}}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 1212 · 12xx</span>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<p class="hint" data-i18n="demo" style="margin-top:10px"></p></div>
<nav class="langs" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
</nav></header>
<section class="kpis" id="kpis"></section>
<section class="card"><h2 data-i18n="heroTitle"></h2><p class="hint" data-i18n="heroHint"></p>
<div id="hero"></div></section>
<section class="card" style="margin-top:16px"><h2 data-i18n="rows"></h2>
<div class="tbl"><table><thead><tr><th data-i18n="colName"></th><th data-i18n="colValue"></th>
<th data-i18n="colDetail"></th><th data-i18n="colStatus"></th><th></th></tr></thead>
<tbody id="rows"></tbody></table></div>
<p style="margin:16px 0 0"><button class="btn" id="reload" data-i18n="reload"></button></p></section>
<p class="note" data-i18n="note"></p></div>
<script>
const I18N={"en": {"demo": "Offline demo · fictional data · 2026-12-17", "reload": "Reload demo", "rows": "Details", "note": "Local and private: this page talks only to 127.0.0.1. Figures come from the numbers you provide — check them before deciding.", "colName": "Name", "colValue": "Main figure", "colDetail": "Detail", "colStatus": "Status", "st_ok": "OK", "st_warn": "Watch", "st_critical": "Critical", "st_excess": "Excess", "st_reorder": "Reorder", "st_unstable": "Unstable queue", "st_stable": "Stable", "st_bottleneck": "Bottleneck", "st_dead": "Dead stock", "lang": "Language", "loading": "Loading…", "title": "Inventory Panel", "subtitle": "See inventory numbers and targets at a glance: fill rate per shelf, turns, dead stock value and goal progress.", "heroTitle": "Shelf heatmap", "heroHint": "Royal blue is on target, amber is low, red is critical, purple is overstocked. Each cell is a shelf/SKU versus its target.", "k1": "Fill rate vs target", "k2": "SKUs", "k3": "Dead stock value", "k4": "On target"}, "pt": {"demo": "Demo offline · dados fictícios · 2026-12-17", "reload": "Recarregar demo", "rows": "Detalhes", "note": "Local e privado: esta página fala só com 127.0.0.1. Os números vêm dos dados que você fornece — confira antes de decidir.", "colName": "Nome", "colValue": "Número principal", "colDetail": "Detalhe", "colStatus": "Estado", "st_ok": "OK", "st_warn": "Atenção", "st_critical": "Crítico", "st_excess": "Excesso", "st_reorder": "Repor", "st_unstable": "Fila instável", "st_stable": "Estável", "st_bottleneck": "Gargalo", "st_dead": "Estoque parado", "lang": "Idioma", "loading": "Carregando…", "title": "Painel de Estoque", "subtitle": "Veja números e metas de estoque num relance: taxa de preenchimento por prateleira, giro, valor parado e progresso das metas.", "heroTitle": "Heatmap das prateleiras", "heroHint": "Azul royal está na meta, âmbar está baixo, vermelho é crítico, roxo é excesso. Cada célula é uma prateleira/SKU contra sua meta.", "k1": "Preenchimento vs meta", "k2": "SKUs", "k3": "Valor parado", "k4": "Na meta"}, "es": {"demo": "Demo sin conexión · datos ficticios · 2026-12-17", "reload": "Recargar demo", "rows": "Detalles", "note": "Local y privado: esta página habla solo con 127.0.0.1. Las cifras vienen de los datos que aportas — revísalas antes de decidir.", "colName": "Nombre", "colValue": "Cifra principal", "colDetail": "Detalle", "colStatus": "Estado", "st_ok": "OK", "st_warn": "Atención", "st_critical": "Crítico", "st_excess": "Exceso", "st_reorder": "Reponer", "st_unstable": "Cola inestable", "st_stable": "Estable", "st_bottleneck": "Cuello de botella", "st_dead": "Stock inmovilizado", "lang": "Idioma", "loading": "Cargando…", "title": "Panel de Inventario", "subtitle": "Ve números y metas de inventario de un vistazo: tasa de llenado por estantería, rotación, valor inmovilizado y progreso de metas.", "heroTitle": "Mapa de calor de estanterías", "heroHint": "Azul royal está en meta, ámbar está bajo, rojo es crítico, morado es exceso. Cada celda es una estantería/SKU contra su meta.", "k1": "Llenado vs meta", "k2": "SKUs", "k3": "Valor inmovilizado", "k4": "En meta"}};
let lang=localStorage.getItem("ara1212-lang")||"en";
if(!I18N[lang])lang="en";
let DATA=null;
const t=k=>(I18N[lang]&&I18N[lang][k])||I18N.en[k]||k;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]))}
function apply(){
 document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.title=t("title");
 document.querySelectorAll("[data-i18n]").forEach(el=>el.textContent=t(el.dataset.i18n));
 document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(DATA)render();
}
function render(){
 document.getElementById("kpis").innerHTML=DATA.kpis.map(k=>
  '<div class="card"><div class="v">'+esc(k.v)+'</div><div class="l">'+esc(t(k.k))+'</div></div>').join("");
 document.getElementById("rows").innerHTML=DATA.rows.map(r=>
  "<tr><td><strong>"+esc(r.name)+"</strong></td><td>"+esc(r.value)+"</td><td>"+esc(r.detail)+
  '</td><td><span class="badge '+esc(r.status)+'">'+esc(t("st_"+r.status))+
  '</span></td><td><div class="meter"><i style="width:'+Math.max(0,Math.min(100,r.fill))+'%"></i></div></td></tr>').join("");
 renderHero(DATA);
}

function renderHero(data){
 document.getElementById("hero").innerHTML='<div class="heat">'+data.rows.map(function(r){
  const f=r.fill,c=f<40?"rgba(244,63,94,.30)":f<75?"rgba(245,158,11,.28)":f>130?"rgba(168,85,247,.30)":"rgba(37,99,235,.38)";
  return '<div class="cell" style="background:'+c+'"><b>'+esc(r.name)+'</b><div class="pct">'+
   esc(r.value)+"</div><span>"+esc(r.detail)+" · "+esc(t("st_"+r.status))+"</span></div>";}).join("")+"</div>";
}

async function load(){
 const r=await fetch("/api/demo"); DATA=await r.json(); render();
}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{
 lang=b.dataset.lang; localStorage.setItem("ara1212-lang",lang); apply();});
document.getElementById("reload").onclick=load;
apply(); load();
</script></body></html>
`
