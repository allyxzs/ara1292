package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1292 — Local Marketing Panel</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(950px 520px at 12% -10%,#0b4a5a,transparent),radial-gradient(820px 520px at 112% 112%,#06303e,transparent),#03202b;color:#e6fffb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(45,212,191,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#b9f2ec;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2dd4bf,#0ea5b7);color:#03202b}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9fd8dc;max-width:760px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:14px;margin-top:22px}
.kpi{background:linear-gradient(150deg,rgba(45,212,191,.20),rgba(255,255,255,.05));border:1px solid rgba(45,212,191,.35);border-radius:24px;padding:20px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.kpi b{font-size:clamp(34px,5vw,54px);display:block;line-height:1.05;color:#5eead4}
.kpi span{color:#9fd8dc;font-size:13px;text-transform:uppercase;letter-spacing:.09em}
.grid{display:grid;grid-template-columns:minmax(300px,460px) 1fr;gap:18px;margin-top:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(45,212,191,.25);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.stage{margin:10px auto;text-align:center;border-radius:16px;padding:12px 10px;background:linear-gradient(90deg,rgba(45,212,191,.85),rgba(14,165,183,.85));color:#03202b;font-weight:800;transition:width .6s;min-width:min(240px,100%)}
.stage small{display:block;font-weight:700;opacity:.85}
.rate{text-align:center;color:#5eead4;font-weight:800;margin:2px 0}
.goal{margin:16px 0}.goalhead{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center}
.bar{position:relative;height:22px;border-radius:999px;background:#0a3442;overflow:visible;margin-top:8px}
.fill{height:100%;border-radius:999px;background:linear-gradient(90deg,#0ea5b7,#2dd4bf);transition:width .6s}
.pace{position:absolute;top:-5px;bottom:-5px;width:3px;background:#f0fdfa;border-radius:2px}
.tag{border-radius:999px;padding:4px 12px;font-size:13px;font-weight:800;background:rgba(45,212,191,.18);color:#5eead4}
.tag.watch{background:rgba(250,204,21,.18);color:#fde68a}.tag.behind{background:rgba(251,113,133,.18);color:#fda4af}
.meta{color:#9fd8dc;font-size:14px;margin-top:6px;line-height:1.5}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(45,212,191,.35);background:#02161f;color:#e6fffb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#2dd4bf,#0ea5b7);color:#03202b;cursor:pointer;margin-top:12px}
.note{color:#8fc3c9;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1292</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<p class="note" id="bizline"></p>
<section class="kpis">
<div class="kpi"><span data-i18n="kpiScore"></span><b id="k-score">–</b></div>
<div class="kpi"><span data-i18n="kpiReach"></span><b id="k-reach">–</b></div>
<div class="kpi"><span data-i18n="kpiVisits"></span><b id="k-visits">–</b></div>
<div class="kpi"><span data-i18n="kpiConversions"></span><b id="k-conv">–</b></div>
</section>
<div class="grid">
<section class="card"><h2 data-i18n="funnel"></h2><p class="note" data-i18n="funnelHint"></p><div id="funnel"></div></section>
<section class="card"><h2 data-i18n="goals"></h2><p class="note" data-i18n="goalsHint"></p><div id="goals"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Local Marketing Panel",subtitle:"Reach and visits at a glance: local marketing numbers and goals, funnel conversion and end-of-period projection — private and offline.",kpiScore:"Overall score",kpiReach:"Reach",kpiVisits:"Profile visits",kpiConversions:"Conversions",funnel:"Conversion funnel",funnelHint:"Each stage shows its value and the conversion rate from the previous stage.",goals:"Goals by metric",goalsHint:"Bar = attainment of the goal. White tick = elapsed pace of the period.",ofGoal:"of goal",change:"vs previous",projection:"projection",pace:"elapsed",try:"Build your panel",tryhint:"Paste JSON with business, period, elapsed (0 to 1) and metrics (reach, visits, clicks, calls, directions, conversions), then analyze locally.",analyze:"Analyze panel",limits:"Honest limits: a local panel for numbers you type in. It does not connect to any ad or maps platform and projections assume the current pace continues.",reach:"Reach",visits:"Profile visits",clicks:"Clicks",calls:"Calls",directions:"Directions",conversions:"Conversions",on_track:"on track",watch:"watch",behind:"behind",ok:"Panel updated.",err:"Invalid JSON or panel data.",best:"best",worst:"worst"},
pt:{title:"Painel de Marketing Local",subtitle:"Alcance e visitas num relance: números e metas de marketing local, conversão do funil e projeção de fim de período — privado e offline.",kpiScore:"Score geral",kpiReach:"Alcance",kpiVisits:"Visitas ao perfil",kpiConversions:"Conversões",funnel:"Funil de conversão",funnelHint:"Cada etapa mostra o valor e a taxa de conversão vinda da etapa anterior.",goals:"Metas por métrica",goalsHint:"Barra = atingimento da meta. Traço branco = ritmo decorrido do período.",ofGoal:"da meta",change:"vs anterior",projection:"projeção",pace:"decorrido",try:"Monte seu painel",tryhint:"Cole JSON com business, period, elapsed (0 a 1) e metrics (reach, visits, clicks, calls, directions, conversions) e analise localmente.",analyze:"Analisar painel",limits:"Limites honestos: painel local para números que você digita. Não conecta a nenhuma plataforma de anúncios ou mapas e as projeções supõem que o ritmo atual continua.",reach:"Alcance",visits:"Visitas ao perfil",clicks:"Cliques",calls:"Ligações",directions:"Rotas",conversions:"Conversões",on_track:"no ritmo",watch:"atenção",behind:"atrasado",ok:"Painel atualizado.",err:"JSON ou dados do painel inválidos.",best:"melhor",worst:"pior"},
es:{title:"Panel de Marketing Local",subtitle:"Alcance y visitas de un vistazo: números y metas de marketing local, conversión del embudo y proyección de fin de período — privado y sin conexión.",kpiScore:"Puntuación general",kpiReach:"Alcance",kpiVisits:"Visitas al perfil",kpiConversions:"Conversiones",funnel:"Embudo de conversión",funnelHint:"Cada etapa muestra su valor y la tasa de conversión desde la etapa anterior.",goals:"Metas por métrica",goalsHint:"Barra = cumplimiento de la meta. Marca blanca = ritmo transcurrido del período.",ofGoal:"de la meta",change:"vs anterior",projection:"proyección",pace:"transcurrido",try:"Arma tu panel",tryhint:"Pega JSON con business, period, elapsed (0 a 1) y metrics (reach, visits, clicks, calls, directions, conversions) y analiza localmente.",analyze:"Analizar panel",limits:"Límites honestos: panel local para números que escribes. No se conecta a ninguna plataforma de anuncios o mapas y las proyecciones suponen que el ritmo actual continúa.",reach:"Alcance",visits:"Visitas al perfil",clicks:"Clics",calls:"Llamadas",directions:"Cómo llegar",conversions:"Conversiones",on_track:"en ritmo",watch:"atención",behind:"atrasado",ok:"Panel actualizado.",err:"JSON o datos del panel no válidos.",best:"mejor",worst:"peor"}};
let lang=localStorage.getItem("ara1292-lang")||"en"; if(!I18N[lang])lang="en";
let last=null;
const fmt=n=>Math.round(n).toLocaleString(lang==="en"?"en-US":lang==="pt"?"pt-BR":"es-ES");
function render(d){last=d;const t=I18N[lang];const by={};d.metrics.forEach(m=>by[m.key]=m);
document.getElementById("bizline").textContent=d.business+" · "+d.period+" · "+t.pace+" "+Math.round(d.elapsed*100)+"% · "+t.best+": "+t[d.best_key]+" · "+t.worst+": "+t[d.worst_key];
document.getElementById("k-score").textContent=d.score.toFixed(2);
document.getElementById("k-reach").textContent=by.reach?fmt(by.reach.value):"–";
document.getElementById("k-visits").textContent=by.visits?fmt(by.visits.value):"–";
document.getElementById("k-conv").textContent=by.conversions?fmt(by.conversions.value):"–";
const max=Math.max.apply(null,d.metrics.map(m=>m.value).concat([1]));
let fh="";d.metrics.forEach((m,i)=>{if(i>0){const step=d.funnel[i-1];fh+="<div class=\"rate\">↓ "+(step?step.rate_pct.toFixed(2):"0")+"%</div>";}
const w=38+62*Math.sqrt(m.value/max);
fh+="<div class=\"stage\" style=\"width:"+w+"%\">"+t[m.key]+" · "+fmt(m.value)+"<small>"+m.attainment_pct.toFixed(2)+"% "+t.ofGoal+"</small></div>";});
document.getElementById("funnel").innerHTML=fh;
let gh="";d.metrics.forEach(m=>{const w=Math.min(m.attainment_pct,100);
gh+="<div class=\"goal\"><div class=\"goalhead\"><strong>"+t[m.key]+"</strong><span class=\"tag "+m.status+"\">"+t[m.status]+"</span></div>"
+"<div class=\"bar\"><div class=\"fill\" style=\"width:"+w+"%\"></div><div class=\"pace\" style=\"left:"+Math.min(d.elapsed*100,100)+"%\"></div></div>"
+"<div class=\"meta\">"+fmt(m.value)+" / "+fmt(m.goal)+" · "+m.attainment_pct.toFixed(2)+"% "+t.ofGoal+" · "+(m.change_pct>=0?"+":"")+m.change_pct.toFixed(2)+"% "+t.change+" · "+t.projection+" "+fmt(m.projection)+" ("+m.projected_attainment_pct.toFixed(2)+"%)</div></div>";});
document.getElementById("goals").innerHTML=gh;}
function applyLang(l){lang=l;localStorage.setItem("ara1292-lang",l);
document.documentElement.lang=l==="pt"?"pt-BR":l;
document.querySelectorAll("[data-i18n]").forEach(el=>{el.textContent=I18N[l][el.dataset.i18n]||el.dataset.i18n;});
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===l));
if(last)render(last);}
document.querySelectorAll("[data-lang]").forEach(b=>b.addEventListener("click",()=>applyLang(b.dataset.lang)));
const example={business:"Padaria Horizonte (fictional)",period:"2026-12",elapsed:0.55,metrics:[{key:"reach",value:18400,goal:25000,previous:15200},{key:"visits",value:3200,goal:5000,previous:2900},{key:"clicks",value:1450,goal:2000,previous:1180},{key:"calls",value:210,goal:300,previous:185},{key:"directions",value:640,goal:900,previous:520},{key:"conversions",value:128,goal:200,previous:96}]};
document.getElementById("input").value=JSON.stringify(example,null,2);
document.getElementById("run").addEventListener("click",async()=>{const msg=document.getElementById("msg");
try{const r=await fetch("/api/panel",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
if(!r.ok)throw new Error("bad");render(await r.json());msg.textContent=I18N[lang].ok;}
catch(e){msg.textContent=I18N[lang].err;}});
applyLang(lang);
fetch("/api/demo").then(r=>r.json()).then(render);
</script></body></html>`
