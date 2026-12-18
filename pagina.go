package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Vinegar Making Notebook · ara1972</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 8% 90%,#4ade8033,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#4ade80}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#4ade80;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#4ade80;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#4ade80;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#4ade80;border:1.5px solid #4ade80;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#4ade8014;border:1px solid #4ade8055;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:#4ade80;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:minmax(300px,7fr) minmax(260px,5fr);gap:22px}.hero{order:2}.form{grid-template-columns:1fr 1fr}.stat{border-radius:4px 4px 18px 18px}
@media(max-width:760px){.wrap{grid-template-columns:1fr!important}.form{grid-template-columns:1fr}}
</style></head><body>
<header><div><h1><span class="num">ara1972</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="320" height="200" role="img" aria-label="vinegar crock with spigot"><rect x="74" y="26" width="172" height="22" rx="10" fill="#4ade80"/><path d="M86 48 h148 l-12 118 a14 14 0 0 1 -14 12 h-96 a14 14 0 0 1 -14 -12 z" fill="#16202f" stroke="#3a4a63" stroke-width="3"/><ellipse cx="160" cy="78" rx="56" ry="13" fill="#4ade80" opacity="0.85"/><g stroke="#4ade80" stroke-width="4" stroke-linecap="round"><path d="M118 102 v26"/><path d="M160 102 v26"/><path d="M202 102 v26"/></g><rect x="142" y="138" width="36" height="24" rx="7" fill="#4ade80"/><path d="M160 162 q11 15 0 26 q-11-11 0-26" fill="#4ade80"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Vinegar Making Notebook", "subtitle": "Vinegar mother, acidity and flavored vinegars notebook", "hero": "The crock and its spigot, dripping slowly", "run": "Check the crock", "demo": "Load demo", "result": "Vinegar plan", "note": "Below ~4% acidity is not safe for pickling.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_base": "Base", "f_volume_l": "Volume (L)", "f_alcohol_pct": "Starting alcohol (%)", "f_temp_c": "Temp (°C)", "f_weeks": "Weeks aging", "f_flavor": "Flavoring", "opt_apple_cider": "Apple cider", "opt_red_wine": "Red wine", "opt_white_wine": "White wine", "opt_rice": "Rice", "opt_malt": "Malt", "opt_none": "None", "opt_tarragon": "Tarragon", "opt_raspberry": "Raspberry", "opt_garlic": "Garlic", "opt_chili": "Chili", "r_base": "Base", "r_volume_l": "Volume (L)", "r_potential_acidity_pct": "Potential acidity (%)", "r_mother_ml": "Mother (ml)", "r_dilution_water_ml": "Dilution to 5% (ml)", "r_ready_weeks": "Ready in (weeks)", "r_progress_pct": "Progress (%)", "r_flavor_dose_g": "Flavor dose (g)", "r_status": "Status", "r_warnings": "Warnings", "w_low_acidity": "Estimated acidity under 4%: not for pickling/preserving.", "w_dilute": "Strong base: dilute toward 5% after conversion.", "w_temp_range": "Acetobacter likes 20–30 °C.", "w_cloth_cover": "Cover with cloth: oxygen in, fruit flies out.", "w_no_metal": "Avoid reactive metal contact.", "w_flavor_late": "Add flavoring only after acidity is ready."}, "pt": {"title": "Vinegar Making Notebook", "subtitle": "Caderno da mãe do vinagre, acidez e vinagres aromatizados", "hero": "O pote e sua torneirinha, pingando devagar", "run": "Conferir o pote", "demo": "Carregar demo", "result": "Plano do vinagre", "note": "Abaixo de ~4% de acidez não é seguro para conservas.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_base": "Base", "f_volume_l": "Volume (L)", "f_alcohol_pct": "Álcool inicial (%)", "f_temp_c": "Temperatura (°C)", "f_weeks": "Semanas maturando", "f_flavor": "Aromatização", "opt_apple_cider": "Cidra de maçã", "opt_red_wine": "Vinho tinto", "opt_white_wine": "Vinho branco", "opt_rice": "Arroz", "opt_malt": "Malte", "opt_none": "Nenhuma", "opt_tarragon": "Estragão", "opt_raspberry": "Framboesa", "opt_garlic": "Alho", "opt_chili": "Pimenta", "r_base": "Base", "r_volume_l": "Volume (L)", "r_potential_acidity_pct": "Acidez potencial (%)", "r_mother_ml": "Mãe (ml)", "r_dilution_water_ml": "Diluição até 5% (ml)", "r_ready_weeks": "Pronto em (semanas)", "r_progress_pct": "Progresso (%)", "r_flavor_dose_g": "Dose de aroma (g)", "r_status": "Estado", "r_warnings": "Alertas", "w_low_acidity": "Acidez estimada abaixo de 4%: não use para conservas.", "w_dilute": "Base forte: dilua rumo a 5% após a conversão.", "w_temp_range": "A Acetobacter gosta de 20–30 °C.", "w_cloth_cover": "Cubra com pano: oxigênio entra, mosquinhas não.", "w_no_metal": "Evite contato com metal reativo.", "w_flavor_late": "Aromatize só depois que a acidez estiver pronta."}, "es": {"title": "Vinegar Making Notebook", "subtitle": "Cuaderno de la madre del vinagre, acidez y vinagres aromatizados", "hero": "La vasija y su grifo, goteando despacio", "run": "Revisar la vasija", "demo": "Cargar demo", "result": "Plan del vinagre", "note": "Por debajo de ~4% de acidez no es seguro para encurtidos.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_base": "Base", "f_volume_l": "Volumen (L)", "f_alcohol_pct": "Alcohol inicial (%)", "f_temp_c": "Temperatura (°C)", "f_weeks": "Semanas madurando", "f_flavor": "Aromatización", "opt_apple_cider": "Sidra de manzana", "opt_red_wine": "Vino tinto", "opt_white_wine": "Vino blanco", "opt_rice": "Arroz", "opt_malt": "Malta", "opt_none": "Ninguna", "opt_tarragon": "Estragón", "opt_raspberry": "Frambuesa", "opt_garlic": "Ajo", "opt_chili": "Chile", "r_base": "Base", "r_volume_l": "Volumen (L)", "r_potential_acidity_pct": "Acidez potencial (%)", "r_mother_ml": "Madre (ml)", "r_dilution_water_ml": "Dilución al 5% (ml)", "r_ready_weeks": "Listo en (semanas)", "r_progress_pct": "Progreso (%)", "r_flavor_dose_g": "Dosis de aroma (g)", "r_status": "Estado", "r_warnings": "Avisos", "w_low_acidity": "Acidez estimada menor al 4%: no usar para encurtidos/conservas.", "w_dilute": "Base fuerte: diluye hacia el 5% tras la conversión.", "w_temp_range": "La Acetobacter prefiere 20–30 °C.", "w_cloth_cover": "Cubre con tela: entra oxígeno, no moscas.", "w_no_metal": "Evita contacto con metal reactivo.", "w_flavor_late": "Aromatiza solo cuando la acidez esté lista."}};
var FIELDS=[{"id": "base", "type": "select", "options": ["apple_cider", "red_wine", "white_wine", "rice", "malt"], "default": "apple_cider"}, {"id": "volume_l", "type": "number", "options": null, "default": 4}, {"id": "alcohol_pct", "type": "number", "options": null, "default": 5}, {"id": "temp_c", "type": "number", "options": null, "default": 24}, {"id": "weeks", "type": "number", "options": null, "default": 6}, {"id": "flavor", "type": "select", "options": ["none", "tarragon", "raspberry", "garlic", "chili"], "default": "tarragon"}];

var lang=localStorage.getItem("ara1972-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/vinegar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1972-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
