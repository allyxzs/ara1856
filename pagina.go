package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1856 — Pet Travel Planner</title>
<style>
*{box-sizing:border-box} body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;color:#f2f4f8;
background:radial-gradient(900px 500px at 85% -10%,#f9a8d433,transparent 60%),radial-gradient(700px 420px at -10% 110%,#38bdf82b,transparent 60%),#0b0e14;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(28px,4.6vw,46px);margin:2px 0 6px;letter-spacing:-.02em}
h1 .num{color:#f9a8d4} .slogan{color:#c6cdd9;max-width:640px;margin:0;font-size:17px}
.pill{display:inline-block;padding:5px 12px;border:1px solid #f9a8d488;border-radius:999px;color:#f9a8d4;font-size:13px;font-weight:650}
.langbar{display:flex;gap:6px;flex-wrap:wrap} .langbar button{background:rgba(255,255,255,.06);color:#e8ecf3;border:1px solid rgba(255,255,255,.18);
padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700} .langbar button.on{background:#f9a8d4;color:#11131a;border-color:#f9a8d4}
.grid{display:grid;gap:18px;margin-top:20px}
body.layout-a .grid{grid-template-columns:1.05fr .95fr} body.layout-b .grid{grid-template-columns:1fr 1fr}
body.layout-b .hero-card{grid-column:1/-1} body.layout-c .grid{grid-template-columns:.95fr 1.05fr}
body.layout-c .hero-card{grid-column:1/-1;order:3} body.layout-d .wrap{max-width:980px}
body.layout-d .grid{grid-template-columns:1fr} body.layout-e .grid{grid-template-columns:.95fr 1.05fr}
body.layout-e .hero-card{order:2}
@media(max-width:820px){.grid{grid-template-columns:1fr!important}}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.12);border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.card h2{margin:0 0 12px;font-size:19px} .hero-art{width:100%;height:auto;display:block}
.node{cursor:pointer;transition:opacity .2s} .node:hover,.node.active{filter:brightness(1.35)}
.hint{color:#9aa6b8;font-size:14px;margin:8px 0 0} .sel{color:#f9a8d4;font-weight:700}
.fields{display:flex;flex-wrap:wrap;gap:12px} .field{flex:1 1 150px;display:flex;flex-direction:column;gap:6px;font-size:14px;color:#c6cdd9}
input,textarea{background:rgba(0,0,0,.35);border:1px solid rgba(255,255,255,.16);border-radius:12px;color:#fff;padding:10px 12px;font:inherit}
textarea{width:100%;min-height:190px;font-family:ui-monospace,monospace;font-size:13px;margin-top:12px}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
button.act{background:linear-gradient(135deg,#f9a8d4,#38bdf8);color:#11131a;border:0;padding:12px 22px;border-radius:999px;font-weight:800;cursor:pointer;font-size:15px}
button.ghost{background:rgba(255,255,255,.07);color:#eef1f6;border:1px solid rgba(255,255,255,.2);padding:12px 20px;border-radius:999px;font-weight:700;cursor:pointer}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.metric{background:rgba(0,0,0,.28);border:1px solid rgba(255,255,255,.1);border-radius:16px;padding:14px}
.metric b{display:block;font-size:30px;color:#f9a8d4;letter-spacing:-.02em} .metric span{color:#b9c2d1;font-size:13px}
.bar-row{display:grid;grid-template-columns:minmax(110px,1.2fr) 2fr auto;gap:10px;align-items:center;margin:9px 0;font-size:14px}
.bar{height:14px;background:rgba(255,255,255,.09);border-radius:999px;overflow:hidden}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#f9a8d4,#38bdf8);border-radius:999px}
.warn{border-left:4px solid #38bdf8;background:rgba(255,255,255,.05);padding:10px 14px;border-radius:0 12px 12px 0;margin:9px 0}
.ok{color:#8ee6a8} footer{color:#8b96a9;font-size:13px;margin-top:22px;display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}
</style></head>
<body class="layout-b"><div class="wrap">
<header><div><span class="pill">ARA 1856 · 127.0.0.1:18560</span>
<h1><span class="num">1856</span> <span data-i18n="title"></span></h1>
<p class="slogan" data-i18n="slogan"></p></div>
<nav class="langbar" aria-label="EN PT ES">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card hero-card"><svg class="hero-art" viewBox="0 0 430 260" role="img" aria-label="Pet Travel Planner"><g class="node" data-name="Milo · dog"><rect x="40" y="45" width="340" height="150" rx="34" fill="rgba(249,168,212,.10)" stroke="#f9a8d4" stroke-width="3"/><rect x="70" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="104" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="138" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="172" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="206" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="240" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="274" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><rect x="308" y="70" width="16" height="90" rx="8" fill="rgba(56,189,248,.25)"/><circle cx="330" cy="105" r="26" fill="#f9a8d4"/><circle cx="306" cy="82" r="10" fill="#f9a8d4"/><circle cx="354" cy="82" r="10" fill="#f9a8d4"/><circle cx="320" cy="100" r="4" fill="#14101c"/><circle cx="342" cy="100" r="4" fill="#14101c"/></g><g class="node" data-name="Luna · cat"><path d="M70 225 q60 -34 120 0 q60 34 120 0 q40 -22 70 -6" fill="none" stroke="#38bdf8" stroke-width="3" stroke-dasharray="2 8" stroke-linecap="round"/><text x="210" y="248" text-anchor="middle" fill="#fbe7f3" font-size="15">52 × 34 × 24 cm</text></g><rect x="150" y="22" width="120" height="18" rx="9" fill="none" stroke="#f9a8d4" stroke-width="3"/></svg>
<p class="hint"><span data-i18n="hero_hint"></span> <span class="sel" id="sel"></span></p>
<p class="hint" data-i18n="desc"></p></section>
<section class="card"><h2 data-i18n="params"></h2><div class="fields"><label class="field"><span data-i18n="p_trip_hours"></span><input type="number" step="any" data-param="trip_hours" value="6.5"></label><label class="field"><span data-i18n="p_temp_c"></span><input type="number" step="any" data-param="temp_c" value="24"></label><label class="field"><span data-i18n="p_international"></span><input type="number" step="any" data-param="international" value="1"></label></div>
<label class="hint" data-i18n="items"></label>
<textarea id="items" spellcheck="false">[
 {
  "name": "Milo",
  "species": "dog",
  "weight_kg": 6.2,
  "carrier_l_cm": 52,
  "carrier_w_cm": 34,
  "carrier_h_cm": 24,
  "vaccinated": true,
  "microchip": true
 },
 {
  "name": "Luna",
  "species": "cat",
  "weight_kg": 4.1,
  "carrier_l_cm": 45,
  "carrier_w_cm": 30,
  "carrier_h_cm": 22,
  "vaccinated": true,
  "microchip": false
 }
]</textarea>
<div class="btns"><button class="act" id="run" data-i18n="run"></button>
<button class="ghost" id="demo" data-i18n="demo"></button></div>
<p class="hint" id="err"></p></section>
<section class="card"><h2 data-i18n="summary"></h2><div class="metrics" id="metrics"></div>
<h2 style="margin-top:20px" data-i18n="breakdown"></h2><div id="bars"></div></section>
<section class="card"><h2 data-i18n="warnings"></h2><div id="warns"></div></section>
</div>
<footer><span data-i18n="local"></span><span>ARA 1856 · Go · MIT</span></footer>
</div>
<script>
const I18N = /*I18N*/{"en": {"run": "Run plan", "demo": "Load demo", "items": "Items (JSON list)", "params": "Parameters", "results": "Results", "breakdown": "Breakdown", "warnings": "Warnings", "no_warnings": "No warnings for this plan.", "local": "Local only · 127.0.0.1 · no account, no cloud, no telemetry", "hero_hint": "Tap a highlighted element to inspect it.", "selected": "Selected", "invalid": "Invalid JSON in the items box.", "summary": "Summary", "lang": "Language", "title": "Pet Travel Planner", "slogan": "Carrier fit, water, breaks and documents for travelling with your pet — locally.", "desc": "For each pet, check carrier volume and cabin-size heuristics, estimate drinking water and comfort breaks for the trip length, count the documents to prepare and get a readiness score with clear warnings.", "p_trip_hours": "Trip length (hours)", "p_temp_c": "Expected temperature (°C)", "p_international": "International trip (1=yes, 0=no)", "m_pets": "Pets", "m_cabin_ready": "Cabin-size ready", "m_total_water_ml": "Water to carry (ml)", "m_breaks_needed": "Comfort breaks", "m_avg_readiness": "Average readiness (0–100)", "m_documents_needed": "Documents to prepare", "w_not_vaccinated": "A pet is not marked vaccinated — most carriers require proof.", "w_microchip_missing": "International trip without microchip on a pet — many borders require it.", "w_carrier_tight": "A carrier gives under 4 L per kg — consider a larger carrier.", "w_temp_risk": "Temperature outside the comfortable band — plan shade, ventilation and timing."}, "pt": {"run": "Calcular plano", "demo": "Carregar demo", "items": "Itens (lista JSON)", "params": "Parâmetros", "results": "Resultados", "breakdown": "Detalhamento", "warnings": "Alertas", "no_warnings": "Nenhum alerta neste plano.", "local": "Somente local · 127.0.0.1 · sem conta, sem nuvem, sem telemetria", "hero_hint": "Toque num elemento destacado para inspecionar.", "selected": "Selecionado", "invalid": "JSON inválido na caixa de itens.", "summary": "Resumo", "lang": "Idioma", "title": "Planejador de Viagem com Pets", "slogan": "Tamanho da caixa de transporte, água, pausas e documentos para viajar com seu pet — localmente.", "desc": "Para cada pet, confira o volume da caixa de transporte e a heurística de tamanho de cabine, estime água e pausas de conforto para a duração da viagem, conte os documentos a preparar e receba uma nota de prontidão com alertas claros.", "p_trip_hours": "Duração da viagem (horas)", "p_temp_c": "Temperatura esperada (°C)", "p_international": "Viagem internacional (1=sim, 0=não)", "m_pets": "Pets", "m_cabin_ready": "Prontos para cabine", "m_total_water_ml": "Água para levar (ml)", "m_breaks_needed": "Pausas de conforto", "m_avg_readiness": "Prontidão média (0–100)", "m_documents_needed": "Documentos a preparar", "w_not_vaccinated": "Um pet não está marcado como vacinado — a maioria das transportadoras exige comprovante.", "w_microchip_missing": "Viagem internacional com pet sem microchip — muitas fronteiras exigem.", "w_carrier_tight": "Uma caixa oferece menos de 4 L por kg — considere uma maior.", "w_temp_risk": "Temperatura fora da faixa confortável — planeje sombra, ventilação e horário."}, "es": {"run": "Calcular plan", "demo": "Cargar demo", "items": "Elementos (lista JSON)", "params": "Parámetros", "results": "Resultados", "breakdown": "Desglose", "warnings": "Avisos", "no_warnings": "Sin avisos en este plan.", "local": "Solo local · 127.0.0.1 · sin cuenta, sin nube, sin telemetría", "hero_hint": "Toca un elemento destacado para inspeccionarlo.", "selected": "Seleccionado", "invalid": "JSON no válido en la caja de elementos.", "summary": "Resumen", "lang": "Idioma", "title": "Planificador de Viaje con Mascotas", "slogan": "Tamaño del transportín, agua, pausas y documentos para viajar con tu mascota — localmente.", "desc": "Para cada mascota, revisa el volumen del transportín y la heurística de tamaño de cabina, estima agua y pausas de confort según la duración, cuenta los documentos a preparar y recibe una nota de preparación con avisos claros.", "p_trip_hours": "Duración del viaje (horas)", "p_temp_c": "Temperatura esperada (°C)", "p_international": "Viaje internacional (1=sí, 0=no)", "m_pets": "Mascotas", "m_cabin_ready": "Listos para cabina", "m_total_water_ml": "Agua para llevar (ml)", "m_breaks_needed": "Pausas de confort", "m_avg_readiness": "Preparación media (0–100)", "m_documents_needed": "Documentos a preparar", "w_not_vaccinated": "Una mascota no está marcada como vacunada — la mayoría de aerolíneas exige comprobante.", "w_microchip_missing": "Viaje internacional con mascota sin microchip — muchas fronteras lo exigen.", "w_carrier_tight": "Un transportín da menos de 4 L por kg — considera uno más grande.", "w_temp_risk": "Temperatura fuera de la banda cómoda — planifica sombra, ventilación y horario."}}/*ENDI18N*/;
const KEY="ara1856-lang"; let lang=localStorage.getItem(KEY)||"en"; if(!I18N[lang]) lang="en";
let last=null;
function t(k){return I18N[lang][k]||k}
function applyLang(l){lang=l;localStorage.setItem(KEY,l);document.documentElement.lang=(l==="pt"?"pt-BR":l);
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
 document.querySelectorAll(".langbar button").forEach(b=>b.classList.toggle("on",b.dataset.lang===l));
 if(last) render(last);}
document.querySelectorAll(".langbar button").forEach(b=>b.onclick=()=>applyLang(b.dataset.lang));
document.querySelectorAll(".node").forEach(n=>n.addEventListener("click",()=>{
 document.querySelectorAll(".node").forEach(x=>x.classList.remove("active"));n.classList.add("active");
 document.getElementById("sel").textContent=t("selected")+": "+n.dataset.name;}));
function render(r){last=r;
 document.getElementById("metrics").innerHTML=Object.entries(r.summary).map(([k,v])=>
  '<div class="metric"><b>'+v+'</b><span>'+t("m_"+k)+'</span></div>').join("");
 const max=Math.max(1,...r.items.map(i=>Math.abs(i.value)));
 document.getElementById("bars").innerHTML=r.items.map(i=>
  '<div class="bar-row"><span>'+i.name+'</span><div class="bar"><i style="width:'+Math.max(3,Math.abs(i.value)/max*100)+'%"></i></div><span>'+i.detail+'</span></div>').join("");
 document.getElementById("warns").innerHTML=r.warnings.length?
  r.warnings.map(w=>'<div class="warn">'+t("w_"+w)+'</div>').join(""):
  '<p class="ok">'+t("no_warnings")+'</p>';}
async function runDemo(){const r=await fetch("/api/demo");const d=await r.json();
 document.getElementById("items").value=JSON.stringify(d.input.items,null,1);
 document.querySelectorAll("[data-param]").forEach(inp=>{if(d.input[inp.dataset.param]!==undefined)inp.value=d.input[inp.dataset.param]});
 render(d.result);}
document.getElementById("demo").onclick=runDemo;
document.getElementById("run").onclick=async()=>{
 let items; try{items=JSON.parse(document.getElementById("items").value)}catch(e){
  document.getElementById("err").textContent=t("invalid");return}
 document.getElementById("err").textContent="";
 const body={items}; document.querySelectorAll("[data-param]").forEach(inp=>body[inp.dataset.param]=parseFloat(inp.value));
 const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 render(await r.json());};
applyLang(lang); runDemo();
</script></body></html>
`
