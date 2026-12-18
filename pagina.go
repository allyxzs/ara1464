package main

const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1464 — Mega-Constellations Lab</title>
<style>
:root{--accent:#e879f9;--bg:#0b0614;--card:rgba(255,255,255,.055);--line:rgba(232,121,249,.28);--text:#fdf4ff;--muted:#d8b4e8}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);
background:radial-gradient(900px 520px at 85% -10%,rgba(232,121,249,.28),transparent 60%),
radial-gradient(700px 500px at -10% 110%,rgba(124,58,237,.30),transparent 60%),var(--bg);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:0}
.orb{width:52px;height:52px;flex:0 0 auto;border-radius:50%;border:2px solid var(--accent);
background:radial-gradient(circle at 35% 35%,#f5d0fe,#a21caf 55%,#3b0764);box-shadow:0 0 26px rgba(232,121,249,.55)}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:.2px}
.sub{margin:2px 0 0;color:var(--muted);font-size:15px}
.langs{display:flex;gap:6px;flex-wrap:wrap}
.langs button{border:1px solid var(--line);background:var(--card);color:var(--text);border-radius:999px;
padding:7px 16px;cursor:pointer;font-weight:600;backdrop-filter:blur(8px)}
.langs button.on{background:var(--accent);color:#2a0633;border-color:var(--accent)}
.hero{display:grid;grid-template-columns:minmax(280px,400px) 1fr;gap:18px;margin-top:20px}
@media(max-width:820px){.hero{grid-template-columns:1fr}}
.card{background:var(--card);border:1px solid var(--line);border-radius:22px;padding:20px;
backdrop-filter:blur(12px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.ctl{margin:0 0 18px}
.ctl label{display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;font-size:14px;color:var(--muted);margin-bottom:6px}
.ctl label b{color:var(--text);font-size:16px}
input[type=range]{width:100%;accent-color:var(--accent);height:26px}
.webbox{display:flex;align-items:center;justify-content:center;min-height:320px}
.webbox svg{width:min(100%,560px);height:auto}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:14px;margin-top:18px}
.stat{background:var(--card);border:1px solid var(--line);border-radius:18px;padding:16px;backdrop-filter:blur(10px)}
.stat .v{font-size:clamp(24px,3.4vw,34px);font-weight:800;line-height:1.05;overflow-wrap:anywhere}
.stat .v small{font-size:14px;color:var(--accent);font-weight:700}
.stat .k{color:var(--muted);font-size:13px;margin-top:5px}
.bar{height:12px;border-radius:999px;background:rgba(255,255,255,.10);overflow:hidden;margin-top:10px}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#7c3aed,var(--accent),#fda4af);transition:width .35s}
.notes{margin-top:18px}
.notes h2{margin:0 0 10px;font-size:19px}
.notes li{margin:7px 0;color:#f3e8ff;line-height:1.45}
.disclaimer{margin-top:18px;color:var(--muted);font-size:14px;line-height:1.55;border-left:3px solid var(--accent);padding-left:12px}
footer{margin-top:22px;color:var(--muted);font-size:13px;display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="orb" aria-hidden="true"></div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>

<section class="hero">
  <div class="card" id="controls">
    <div class="ctl"><label><span data-i18n="planes"></span><b id="v-planes"></b></label>
      <input type="range" id="in-planes" min="1" max="72" step="1" value="24"></div>
    <div class="ctl"><label><span data-i18n="sats"></span><b id="v-sats"></b></label>
      <input type="range" id="in-sats" min="1" max="60" step="1" value="22"></div>
    <div class="ctl"><label><span data-i18n="altitude"></span><b id="v-altitude"></b></label>
      <input type="range" id="in-altitude" min="300" max="2000" step="10" value="550"></div>
    <div class="ctl"><label><span data-i18n="inclination"></span><b id="v-inclination"></b></label>
      <input type="range" id="in-inclination" min="0" max="98" step="1" value="53"></div>
    <div class="ctl"><label><span data-i18n="elevation"></span><b id="v-elevation"></b></label>
      <input type="range" id="in-elevation" min="5" max="60" step="1" value="25"></div>
    <p class="sub" data-i18n="hint"></p>
  </div>
  <div class="card webbox" id="web" aria-label="Constellation shell web"></div>
</section>

<section class="stats" id="stats"></section>

<section class="card notes"><h2 data-i18n="notes_title"></h2><ul id="notes"></ul></section>
<p class="disclaimer" data-i18n="disclaimer"></p>
<footer><span>ARA 1464 · 127.0.0.1:14640</span><span data-i18n="footer"></span></footer>
</div>

<script>
var I18N = {
en: {
"title":"Mega-Constellations Lab",
"subtitle":"Plan a satellite shell and read its footprint on the sky",
"planes":"Orbital planes","sats":"Satellites per plane","altitude":"Altitude (km)",
"inclination":"Inclination (deg)","elevation":"Minimum elevation (deg)",
"hint":"Drag the sliders: the shell web and every number recalculate through the local API.",
"total":"satellites in the shell","period":"orbital period","velocity":"orbital velocity",
"footprint":"footprint radius","area":"of Earth's surface per footprint",
"inview":"mean satellites in view","coverage":"coverage estimate",
"revisit":"revisit gap (heuristic)","latency":"light round trip at min elevation",
"impact":"sky impact score","band":"ground tracks reach latitude",
"notes_title":"Sky impact notes",
"disclaimer":"Simplified educational estimates (spherical Earth, circular orbits, uniform spread). They do not replace professional orbital, spectrum or regulatory analysis.",
"footer":"Local and private — nothing leaves this machine.",
"low":"low","moderate":"moderate","high":"high","severe":"severe",
"note_educational":"Educational model: real shells need station-keeping, phasing and conjunction screening.",
"note_bright_trails":"Low shell: satellites reflect more sunlight and draw bright trails at twilight.",
"note_many_trails":"1000+ satellites: expect frequent crossings in wide-field astronomical images.",
"note_long_visibility":"High shell: each satellite stays sunlit and visible for longer stretches of the night.",
"note_sparse_coverage":"Sparse shell: mean satellites in view below 1 — coverage has gaps.",
"note_continuous_coverage":"Mean satellites in view at or above 1 — near-continuous coverage in this idealised model.",
"note_polar_gap":"Inclination below 60 deg: polar regions stay outside the ground-track band.",
"note_debris_mitigation":"Plan end-of-life deorbit and collision avoidance from day one; check current debris-mitigation rules."
},
pt: {
"title":"Laboratório de Megaconstelações",
"subtitle":"Planeje uma casca de satélites e leia sua pegada no céu",
"planes":"Planos orbitais","sats":"Satélites por plano","altitude":"Altitude (km)",
"inclination":"Inclinação (graus)","elevation":"Elevação mínima (graus)",
"hint":"Arraste os controles: a teia da casca e todos os números recalculam pela API local.",
"total":"satélites na casca","period":"período orbital","velocity":"velocidade orbital",
"footprint":"raio da pegada","area":"da superfície da Terra por pegada",
"inview":"média de satélites em vista","coverage":"estimativa de cobertura",
"revisit":"intervalo de revisita (heurística)","latency":"ida e volta da luz na elevação mínima",
"impact":"score de impacto no céu","band":"trilhas no solo alcançam a latitude",
"notes_title":"Notas de impacto no céu",
"disclaimer":"Estimativas educacionais simplificadas (Terra esférica, órbitas circulares, distribuição uniforme). Não substituem análise orbital, de espectro ou regulatória profissional.",
"footer":"Local e privado — nada sai desta máquina.",
"low":"baixo","moderate":"moderado","high":"alto","severe":"severo",
"note_educational":"Modelo educacional: cascas reais exigem manutenção de posição, faseamento e triagem de conjunções.",
"note_bright_trails":"Casca baixa: satélites refletem mais luz solar e desenham trilhas brilhantes no crepúsculo.",
"note_many_trails":"Mais de 1000 satélites: espere cruzamentos frequentes em imagens astronômicas de campo amplo.",
"note_long_visibility":"Casca alta: cada satélite fica iluminado e visível por trechos mais longos da noite.",
"note_sparse_coverage":"Casca esparsa: média de satélites em vista abaixo de 1 — a cobertura tem buracos.",
"note_continuous_coverage":"Média de satélites em vista igual ou acima de 1 — cobertura quase contínua neste modelo idealizado.",
"note_polar_gap":"Inclinação abaixo de 60 graus: as regiões polares ficam fora da faixa das trilhas no solo.",
"note_debris_mitigation":"Planeje desorbitagem de fim de vida e prevenção de colisões desde o início; confira as regras atuais de mitigação de detritos."
},
es: {
"title":"Laboratorio de Megaconstelaciones",
"subtitle":"Planifica una capa de satélites y lee su huella en el cielo",
"planes":"Planos orbitales","sats":"Satélites por plano","altitude":"Altitud (km)",
"inclination":"Inclinación (grados)","elevation":"Elevación mínima (grados)",
"hint":"Arrastra los controles: la red de la capa y cada número se recalculan mediante la API local.",
"total":"satélites en la capa","period":"período orbital","velocity":"velocidad orbital",
"footprint":"radio de la huella","area":"de la superficie terrestre por huella",
"inview":"media de satélites a la vista","coverage":"estimación de cobertura",
"revisit":"intervalo de revisita (heurística)","latency":"ida y vuelta de la luz a la elevación mínima",
"impact":"puntuación de impacto en el cielo","band":"las trazas terrestres llegan a la latitud",
"notes_title":"Notas de impacto en el cielo",
"disclaimer":"Estimaciones educativas simplificadas (Tierra esférica, órbitas circulares, distribución uniforme). No sustituyen un análisis orbital, de espectro o regulatorio profesional.",
"footer":"Local y privado: nada sale de esta máquina.",
"low":"bajo","moderate":"moderado","high":"alto","severe":"severo",
"note_educational":"Modelo educativo: las capas reales necesitan mantenimiento de posición, faseo y cribado de conjunciones.",
"note_bright_trails":"Capa baja: los satélites reflejan más luz solar y dibujan estelas brillantes en el crepúsculo.",
"note_many_trails":"Más de 1000 satélites: espera cruces frecuentes en imágenes astronómicas de campo amplio.",
"note_long_visibility":"Capa alta: cada satélite permanece iluminado y visible durante tramos más largos de la noche.",
"note_sparse_coverage":"Capa dispersa: media de satélites a la vista por debajo de 1; la cobertura tiene huecos.",
"note_continuous_coverage":"Media de satélites a la vista igual o superior a 1: cobertura casi continua en este modelo idealizado.",
"note_polar_gap":"Inclinación inferior a 60 grados: las regiones polares quedan fuera de la banda de trazas terrestres.",
"note_debris_mitigation":"Planifica la desorbitación al final de la vida útil y la prevención de colisiones desde el inicio; consulta las normas actuales de mitigación de desechos."
}
};
var lang = localStorage.getItem("ara1464-lang") || "en";
if (!I18N[lang]) lang = "en";
var last = null, timer = null;
function t(k){ return I18N[lang][k] || k; }
function val(id){ return parseFloat(document.getElementById(id).value); }
function fmt(n,d){ return n.toLocaleString(lang==="pt"?"pt-BR":lang, {minimumFractionDigits:d, maximumFractionDigits:d}); }

function drawWeb(planes, sats, alt){
  var cx=280, cy=280;
  function radius(a){ var x=(Math.log(a)-Math.log(160))/(Math.log(36000)-Math.log(160)); return 92+x*168; }
  var s='<svg viewBox="0 0 560 560" role="img">';
  var i,p,k,ang,r;
  for(i=0;i<70;i++){ s+='<circle cx="'+((i*137)%540+10)+'" cy="'+((i*251)%540+10)+'" r="1.2" fill="#f5d0fe" opacity="0.35"/>'; }
  [350,550,1200].forEach(function(a){ r=radius(a);
    s+='<circle cx="'+cx+'" cy="'+cy+'" r="'+r.toFixed(1)+'" fill="none" stroke="#e879f9" stroke-opacity="0.20" stroke-dasharray="3 7"/>';
    s+='<text x="'+(cx+r*0.7071+5).toFixed(1)+'" y="'+(cy-r*0.7071).toFixed(1)+'" fill="#f0abfc" font-family="monospace" font-size="12">'+a+' km</text>'; });
  r=radius(alt);
  var spokes=Math.min(planes,72);
  for(p=0;p<spokes;p++){ ang=p*Math.PI/spokes;
    s+='<line x1="'+(cx+r*Math.cos(ang)).toFixed(1)+'" y1="'+(cy+r*Math.sin(ang)).toFixed(1)+
       '" x2="'+(cx-r*Math.cos(ang)).toFixed(1)+'" y2="'+(cy-r*Math.sin(ang)).toFixed(1)+
       '" stroke="#e879f9" stroke-opacity="0.30"/>'; }
  s+='<circle cx="'+cx+'" cy="'+cy+'" r="'+r.toFixed(1)+'" fill="none" stroke="#e879f9" stroke-width="2.5"/>';
  var drawn=0;
  for(p=0;p<planes && drawn<360;p++){ var base=p*Math.PI/planes;
    for(k=0;k<sats && drawn<360;k++){ ang=base+k*2*Math.PI/sats;
      s+='<circle cx="'+(cx+r*Math.cos(ang)).toFixed(1)+'" cy="'+(cy+r*Math.sin(ang)).toFixed(1)+'" r="2.6" fill="#fdf4ff"/>';
      drawn++; } }
  s+='<circle cx="'+cx+'" cy="'+cy+'" r="74" fill="#1e1033" stroke="#e879f9" stroke-width="2"/>';
  s+='<circle cx="'+cx+'" cy="'+cy+'" r="52" fill="none" stroke="#a21caf" stroke-opacity="0.6"/>';
  s+='<text x="'+cx+'" y="'+(cy-2)+'" fill="#fdf4ff" font-size="17" font-weight="bold" text-anchor="middle">ARA 1464</text>';
  s+='<text x="'+cx+'" y="'+(cy+20)+'" fill="#f0abfc" font-size="12" text-anchor="middle">'+planes+' x '+sats+' = '+(planes*sats)+'</text>';
  s+='</svg>';
  document.getElementById("web").innerHTML=s;
}

function stat(v, unit, k){
  return '<div class="stat"><div class="v">'+v+' <small>'+unit+'</small></div><div class="k">'+t(k)+'</div></div>';
}
function render(r){
  last=r;
  document.getElementById("v-planes").textContent=r.input.planes;
  document.getElementById("v-sats").textContent=r.input.sats_per_plane;
  document.getElementById("v-altitude").textContent=fmt(r.input.altitude_km,0)+" km";
  document.getElementById("v-inclination").textContent=fmt(r.input.inclination_deg,0)+"°";
  document.getElementById("v-elevation").textContent=fmt(r.input.min_elevation_deg,0)+"°";
  drawWeb(r.input.planes, r.input.sats_per_plane, r.input.altitude_km);
  var html="";
  html+=stat(fmt(r.total_satellites,0),"", "total");
  html+=stat(fmt(r.period_min,1),"min","period");
  html+=stat(fmt(r.velocity_km_s,2),"km/s","velocity");
  html+=stat(fmt(r.footprint_radius_km,0),"km","footprint");
  html+=stat(fmt(r.footprint_area_pct,2),"%","area");
  html+=stat(fmt(r.mean_in_view,2),"","inview");
  html+=stat(fmt(r.coverage_estimate_pct,1),"%","coverage");
  html+=stat(fmt(r.revisit_gap_min,1),"min","revisit");
  html+=stat(fmt(r.latency_rtt_ms,1),"ms","latency");
  html+=stat("±"+fmt(r.latitude_band_deg,0),"°","band");
  html+='<div class="stat"><div class="v">'+fmt(r.sky_impact_score,1)+' <small>/ 100 · '+t(r.sky_impact_grade)+'</small></div>'+
        '<div class="bar"><i style="width:'+Math.min(100,r.sky_impact_score)+'%"></i></div>'+
        '<div class="k">'+t("impact")+'</div></div>';
  document.getElementById("stats").innerHTML=html;
  document.getElementById("notes").innerHTML=r.notes.map(function(n){return "<li>"+t(n)+"</li>";}).join("");
}
function recalc(){
  var body={name:"shell",planes:val("in-planes"),sats_per_plane:val("in-sats"),
    altitude_km:val("in-altitude"),inclination_deg:val("in-inclination"),min_elevation_deg:val("in-elevation")};
  fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)})
    .then(function(res){return res.json();}).then(render);
}
function applyLang(){
  document.documentElement.lang = lang==="pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent=t(el.getAttribute("data-i18n")); });
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on", b.getAttribute("data-lang")===lang); });
  if (last) render(last);
}
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){ lang=b.getAttribute("data-lang");
    localStorage.setItem("ara1464-lang",lang); applyLang(); });
});
["in-planes","in-sats","in-altitude","in-inclination","in-elevation"].forEach(function(id){
  document.getElementById(id).addEventListener("input",function(){
    clearTimeout(timer); timer=setTimeout(recalc,120); });
});
applyLang();
recalc();
</script>
</body>
</html>
`
