package main

const pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2072 — Neural Prosthetics Notebook</title>
<style>
*{box-sizing:border-box} body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:#0a0c12;color:#eef1f6;min-height:100vh}
body::before{content:'';position:fixed;inset:0;background:radial-gradient(720px 420px at 18% -5%,#2dd4bf33,transparent 65%),radial-gradient(640px 420px at 95% 110%,#2dd4bf22,transparent 65%);pointer-events:none}
.wrap{position:relative;max-width:1120px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.badge{background:#2dd4bf;color:#10131c;font-weight:800;border-radius:999px;padding:7px 14px;font-size:14px}
h1{font-size:clamp(24px,4.4vw,40px);margin:0;letter-spacing:-.5px}
.sub{color:#aab3c5;margin:4px 0 0;max-width:640px}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#c8d0df;border-radius:999px;padding:7px 15px;font-weight:700;cursor:pointer}
.langs button.on{background:#2dd4bf;color:#10131c}
.grid{display:grid;grid-template-columns:1fr 1.25fr;gap:18px;margin-top:22px}
@media(max-width:820px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.11);border-radius:24px;padding:22px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.hero-svg{width:100%;height:auto;display:block}
h2{margin:0 0 8px;font-size:21px} p{color:#aab3c5;line-height:1.55}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:13px;margin-top:14px}
label{display:flex;flex-direction:column;gap:6px;font-size:13px;color:#c8d0df;font-weight:600}
label.check{flex-direction:row;align-items:center;padding-top:22px}
input,select{background:#12151f;border:1px solid rgba(255,255,255,.16);color:#fff;border-radius:13px;padding:11px 12px;font-size:15px;width:100%}
input[type=checkbox]{width:20px;height:20px;accent-color:#2dd4bf}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:17px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;cursor:pointer;font-size:15px;background:#2dd4bf;color:#10131c}
.btn.ghost{background:transparent;color:#2dd4bf;border:1.5px solid #2dd4bf}
.score{font-size:74px;font-weight:900;line-height:1;color:#2dd4bf;letter-spacing:-2px}
.headline{font-size:19px;font-weight:750;margin:8px 0}
ul{margin:10px 0;padding-left:20px;color:#cfd7e6;line-height:1.65}
.note{border-left:4px solid #2dd4bf;padding:10px 14px;background:rgba(255,255,255,.04);border-radius:0 14px 14px 0;color:#c8d0df;font-size:14px;line-height:1.55}
footer{color:#7d8698;font-size:13px;margin-top:22px;text-align:center}
</style></head><body><div class="wrap">
<header><div class="brand"><span class="badge">ARA 2072</span><div><h1>Neural Prosthetics Notebook</h1><p class="sub" data-i18n="subtitle"></p></div></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card"><svg viewBox="0 0 640 350" class="hero-svg" role="img" aria-label="prosthetic hand sensors"><rect x="150" y="65" width="46" height="150" rx="23" fill="rgba(45,212,191,.10)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="173" cy="91" r="8" fill="#2dd4bf" fill-opacity="0.95"><animate attributeName="r" values="8;11;8" dur="1.8s" repeatCount="indefinite"/></circle><circle cx="173" cy="135" r="8" fill="#2dd4bf" fill-opacity="0.7"><animate attributeName="r" values="8;11;8" dur="2.2s" repeatCount="indefinite"/></circle><circle cx="173" cy="179" r="8" fill="#2dd4bf" fill-opacity="0.44999999999999996"><animate attributeName="r" values="8;11;8" dur="2.6s" repeatCount="indefinite"/></circle><rect x="215" y="30" width="46" height="185" rx="23" fill="rgba(45,212,191,.10)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="238" cy="56" r="8" fill="#2dd4bf" fill-opacity="0.95"><animate attributeName="r" values="8;11;8" dur="2.0s" repeatCount="indefinite"/></circle><circle cx="238" cy="100" r="8" fill="#2dd4bf" fill-opacity="0.7"><animate attributeName="r" values="8;11;8" dur="2.4000000000000004s" repeatCount="indefinite"/></circle><circle cx="238" cy="144" r="8" fill="#2dd4bf" fill-opacity="0.44999999999999996"><animate attributeName="r" values="8;11;8" dur="2.8000000000000003s" repeatCount="indefinite"/></circle><rect x="280" y="15" width="46" height="200" rx="23" fill="rgba(45,212,191,.10)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="303" cy="41" r="8" fill="#2dd4bf" fill-opacity="0.95"><animate attributeName="r" values="8;11;8" dur="2.2s" repeatCount="indefinite"/></circle><circle cx="303" cy="85" r="8" fill="#2dd4bf" fill-opacity="0.7"><animate attributeName="r" values="8;11;8" dur="2.6s" repeatCount="indefinite"/></circle><circle cx="303" cy="129" r="8" fill="#2dd4bf" fill-opacity="0.44999999999999996"><animate attributeName="r" values="8;11;8" dur="3.0s" repeatCount="indefinite"/></circle><rect x="345" y="40" width="46" height="175" rx="23" fill="rgba(45,212,191,.10)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="368" cy="66" r="8" fill="#2dd4bf" fill-opacity="0.95"><animate attributeName="r" values="8;11;8" dur="2.4000000000000004s" repeatCount="indefinite"/></circle><circle cx="368" cy="110" r="8" fill="#2dd4bf" fill-opacity="0.7"><animate attributeName="r" values="8;11;8" dur="2.8000000000000003s" repeatCount="indefinite"/></circle><circle cx="368" cy="154" r="8" fill="#2dd4bf" fill-opacity="0.44999999999999996"><animate attributeName="r" values="8;11;8" dur="3.2s" repeatCount="indefinite"/></circle><rect x="415" y="95" width="46" height="120" rx="23" fill="rgba(45,212,191,.10)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="438" cy="121" r="8" fill="#2dd4bf" fill-opacity="0.95"><animate attributeName="r" values="8;11;8" dur="2.6s" repeatCount="indefinite"/></circle><circle cx="438" cy="165" r="8" fill="#2dd4bf" fill-opacity="0.7"><animate attributeName="r" values="8;11;8" dur="3.0s" repeatCount="indefinite"/></circle><rect x="140" y="205" width="330" height="120" rx="42" fill="rgba(45,212,191,.08)" stroke="#2dd4bf" stroke-width="2.5"/><circle cx="305" cy="265" r="26" fill="none" stroke="#2dd4bf" stroke-width="3"/><circle cx="305" cy="265" r="9" fill="#2dd4bf"/></svg><h2 data-i18n="heroTitle"></h2><p data-i18n="heroText"></p></section>
<section class="card"><h2 data-i18n="run"></h2><form id="form"><label><span data-i18n="f_grip"></span><input id="grip" type="number" step="any" value="26"></label><label><span data-i18n="f_feedback"></span><input id="feedback" type="number" step="any" value="120"></label><label><span data-i18n="f_success"></span><input id="success" type="number" step="any" value="0.79"></label><label><span data-i18n="f_fatigue"></span><input id="fatigue" type="number" step="any" value="4"></label></form>
<div class="actions"><button class="btn" id="go" data-i18n="run"></button><button class="btn ghost" id="demo" data-i18n="demo"></button></div>
<div id="out" aria-live="polite"></div></section>
</div>
<p class="note" data-i18n="health" style="margin-top:18px"></p>
<footer data-i18n="footer"></footer></div>
<script>
const I18N={"en":{"subtitle":"Prosthetics, sensory feedback and rehabilitation — a notebook that shows its math.","heroTitle":"Prosthetic hand sensors","heroText":"Grip force, feedback latency, task success and fatigue tell the rehabilitation story together. Log a session and see a transparent readiness score, session by session.","run":"Score this session","demo":"Show demo notebook","limits":"Honest limits","health":"Health note: this notebook supports reflection and discussion; it is not a medical device, does not control any prosthesis, and does not replace prosthetists, physiotherapists or physicians.","footer":"ARA 2072 · local only · 127.0.0.1:20720 · EN/PT/ES","f_grip":"Grip force (N)","f_feedback":"Feedback latency (ms)","f_success":"Task success (0–1)","f_fatigue":"Fatigue (0–10)"},"pt":{"subtitle":"Próteses, feedback sensorial e reabilitação — um caderno que mostra a conta.","heroTitle":"Sensores da mão protética","heroText":"Força de preensão, latência de feedback, sucesso nas tarefas e fadiga contam juntos a história da reabilitação. Registre uma sessão e veja um escore transparente de prontidão, sessão a sessão.","run":"Pontuar esta sessão","demo":"Ver caderno demo","limits":"Limites honestos","health":"Nota de saúde: este caderno apoia reflexão e conversa; não é dispositivo médico, não controla nenhuma prótese e não substitui protesistas, fisioterapeutas ou médicos.","footer":"ARA 2072 · só local · 127.0.0.1:20720 · EN/PT/ES","f_grip":"Força de preensão (N)","f_feedback":"Latência de feedback (ms)","f_success":"Sucesso na tarefa (0–1)","f_fatigue":"Fadiga (0–10)"},"es":{"subtitle":"Prótesis, retroalimentación sensorial y rehabilitación — un cuaderno que muestra el cálculo.","heroTitle":"Sensores de la mano protésica","heroText":"Fuerza de agarre, latencia de retroalimentación, éxito en tareas y fatiga cuentan juntos la historia de la rehabilitación. Registre una sesión y vea una puntuación transparente de preparación, sesión a sesión.","run":"Puntuar esta sesión","demo":"Ver cuaderno demo","limits":"Límites honestos","health":"Nota de salud: este cuaderno apoya la reflexión y la conversación; no es un dispositivo médico, no controla ninguna prótesis y no reemplaza a protesistas, fisioterapeutas ni médicos.","footer":"ARA 2072 · solo local · 127.0.0.1:20720 · EN/PT/ES","f_grip":"Fuerza de agarre (N)","f_feedback":"Latencia de retroalimentación (ms)","f_success":"Éxito en la tarea (0–1)","f_fatigue":"Fatiga (0–10)"}};
let lang=localStorage.getItem('ara2072-lang')||'en';
if(!I18N[lang])lang='en';
function apply(){document.documentElement.lang=lang==='pt'?'pt-BR':lang;
document.querySelectorAll('[data-i18n]').forEach(el=>{el.textContent=I18N[lang][el.dataset.i18n]||el.dataset.i18n;});
document.querySelectorAll('.langs button').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));}
document.querySelectorAll('.langs button').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem('ara2072-lang',lang);apply();});
function payload(){const p={lang:lang};p.grip_n=+document.getElementById('grip').value;p.feedback_ms=+document.getElementById('feedback').value;p.success_rate=+document.getElementById('success').value;p.fatigue=+document.getElementById('fatigue').value; return p;}
function render(r){const t=I18N[lang];
document.getElementById('out').innerHTML='<div class="score">'+r.score+'</div><div class="headline">'+r.headline+'</div><ul>'+r.lines.map(x=>'<li>'+x+'</li>').join('')+'</ul><h2>'+t.limits+'</h2><ul>'+r.limits.map(x=>'<li>'+x+'</li>').join('')+'</ul>';}
async function post(){const r=await fetch('/api/notebook',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload())});render(await r.json());}
async function demo(){const r=await fetch('/api/demo?lang='+lang);render(await r.json());}
document.getElementById('go').onclick=post;
document.getElementById('demo').onclick=demo;
apply();demo();
</script></body></html>
`
