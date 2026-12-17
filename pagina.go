// Trilingual calm-wave page (EN default, PT, ES). Every UI string
// comes from the embedded i18n JSON; all three languages share the
// exact same key set (enforced by web_test.go). Preference is saved
// in localStorage; English is the default with no saved choice.
package main

const dicionariosJSON = `{"en":{"title":"Anxiety Companion","subtitle":"A calm wave for anxious days: daily check-ins, triggers, coping that helped, and a 4-4-6 breathing circle — only on this machine.","badge":"Calm wave · 4-4-6 breathing · local only","crisis":"If you are in crisis, feel unsafe, or think about harming yourself, please seek professional help or your local emergency services right now. This companion is not therapy, diagnosis or treatment, and breathing exercises cannot help in an emergency.","demoTitle":"Breathe with the wave (fictional demo below)","demoHint":"Press start and follow the circle: breathe in 4, hold 4, out 6. Stop anytime if it feels uncomfortable — breathing slowly should never hurt.","loadDemo":"Reload demo check-ins","listTitle":"Triggers noted & gentle suggestions","formTitle":"Check in today","formHint":"Rate today's anxiety and what helped; it joins the demo days only in this page. Nothing is saved or sent anywhere.","fAnxiety":"Anxiety today (0–10)","fSleep":"Sleep last night (hours)","fTrigger":"Main trigger","fCoping":"What helped","submit":"Add today","result":"Check-in added","error":"Could not analyze. Check the values and try again.","avgAnxiety":"Average anxiety","calmDays":"Calm days (≤ 3)","highDays":"High days (≥ 7)","trend":"Trend","trend_up":"rising","trend_down":"easing","trend_stable":"stable","cycles":"Suggested cycles","breathe_ready":"Ready when you are","breathe_in":"Breathe in…","breathe_hold":"Hold…","breathe_out":"Breathe out…","startBreathing":"Start 4-4-6 breathing","stopBreathing":"Stop","cycle":"Cycle","trig_work":"Work","trig_health":"Health worries","trig_money":"Money","trig_social":"Social situations","trig_news":"News","trig_poor_sleep":"Poor sleep","trig_none":"None noted","cope_breathing":"Breathing","cope_walk":"Walk","cope_talk":"Talking","cope_journal":"Writing","cope_rest":"Rest","cope_none":"Nothing yet","suggestions":"Gentle suggestions","sug_sleep":"Sleep and anxiety feed each other: protect a regular wind-down.","sug_support":"Several high days: consider telling a trusted person or a health professional.","sug_breathing":"A few 4-4-6 cycles at the same time daily builds the habit before you need it.","sug_routine":"Small anchors help: daylight, meals, one thing at a time.","sug_keep":"Keep checking in — noticing patterns is already a skill.","limits":"Honest limits: this companion summarizes your own check-ins and offers a breathing rhythm — it is not therapy, diagnosis, treatment or a risk assessment, and it cannot tell how anxious you really are. If anxiety persists, worsens, or stops you living your life, please talk to a qualified health professional. Demo check-ins are fictional (reference date 2026-12-17).","footer":"ARA 1120 · runs only on 127.0.0.1:11200 · no account, no telemetry, no external network."},"pt":{"title":"Companheiro de Ansiedade","subtitle":"Uma onda calma para dias ansiosos: registros diários, gatilhos, o que ajudou e um círculo de respiração 4-4-6 — só nesta máquina.","badge":"Onda calma · respiração 4-4-6 · só local","crisis":"Se você está em crise, se sente inseguro ou pensa em se machucar, procure ajuda profissional ou o serviço de emergência local agora mesmo. Este companheiro não é terapia, diagnóstico nem tratamento, e exercícios de respiração não podem ajudar numa emergência.","demoTitle":"Respire com a onda (demo fictícia abaixo)","demoHint":"Aperte começar e siga o círculo: inspire 4, segure 4, expire 6. Pare quando quiser se incomodar — respirar devagar nunca deve doer.","loadDemo":"Recarregar registros da demo","listTitle":"Gatilhos anotados e sugestões gentis","formTitle":"Registrar hoje","formHint":"Avalie a ansiedade de hoje e o que ajudou; entra junto aos dias da demo só nesta página. Nada é salvo nem enviado.","fAnxiety":"Ansiedade de hoje (0–10)","fSleep":"Sono da noite passada (horas)","fTrigger":"Gatilho principal","fCoping":"O que ajudou","submit":"Adicionar hoje","result":"Registro adicionado","error":"Não foi possível analisar. Confira os valores e tente de novo.","avgAnxiety":"Ansiedade média","calmDays":"Dias calmos (≤ 3)","highDays":"Dias altos (≥ 7)","trend":"Tendência","trend_up":"subindo","trend_down":"aliviando","trend_stable":"estável","cycles":"Ciclos sugeridos","breathe_ready":"Pronto quando você estiver","breathe_in":"Inspire…","breathe_hold":"Segure…","breathe_out":"Expire…","startBreathing":"Começar respiração 4-4-6","stopBreathing":"Parar","cycle":"Ciclo","trig_work":"Trabalho","trig_health":"Preocupação com saúde","trig_money":"Dinheiro","trig_social":"Situações sociais","trig_news":"Notícias","trig_poor_sleep":"Sono ruim","trig_none":"Nenhum anotado","cope_breathing":"Respiração","cope_walk":"Caminhada","cope_talk":"Conversar","cope_journal":"Escrever","cope_rest":"Descanso","cope_none":"Nada ainda","suggestions":"Sugestões gentis","sug_sleep":"Sono e ansiedade se alimentam: proteja um desacelerar regular.","sug_support":"Vários dias altos: considere contar a uma pessoa de confiança ou a um profissional de saúde.","sug_breathing":"Alguns ciclos 4-4-6 no mesmo horário todo dia criam o hábito antes de precisar.","sug_routine":"Âncoras pequenas ajudam: luz do dia, refeições, uma coisa de cada vez.","sug_keep":"Continue registrando — perceber padrões já é uma habilidade.","limits":"Limites honestos: este companheiro resume seus registros e oferece um ritmo de respiração — não é terapia, diagnóstico, tratamento nem avaliação de risco, e não sabe o quão ansioso você realmente está. Se a ansiedade persistir, piorar ou impedir sua vida, fale com um profissional de saúde qualificado. Os registros da demo são fictícios (data de referência 2026-12-17).","footer":"ARA 1120 · roda só em 127.0.0.1:11200 · sem conta, sem telemetria, sem rede externa."},"es":{"title":"Compañero de Ansiedad","subtitle":"Una ola calma para días ansiosos: registros diarios, desencadenantes, lo que ayudó y un círculo de respiración 4-4-6: solo en esta máquina.","badge":"Ola calma · respiración 4-4-6 · solo local","crisis":"Si estás en crisis, te sientes inseguro o piensas en hacerte daño, busca ayuda profesional o los servicios de emergencia locales ahora mismo. Este compañero no es terapia, diagnóstico ni tratamiento, y los ejercicios de respiración no pueden ayudar en una emergencia.","demoTitle":"Respira con la ola (demo ficticia abajo)","demoHint":"Pulsa empezar y sigue el círculo: inhala 4, retén 4, exhala 6. Detente cuando quieras si incomoda: respirar despacio nunca debe doler.","loadDemo":"Recargar registros de la demo","listTitle":"Desencadenantes anotados y sugerencias amables","formTitle":"Registrar hoy","formHint":"Valora la ansiedad de hoy y lo que ayudó; se suma a los días de la demo solo en esta página. Nada se guarda ni se envía.","fAnxiety":"Ansiedad de hoy (0–10)","fSleep":"Sueño de anoche (horas)","fTrigger":"Desencadenante principal","fCoping":"Lo que ayudó","submit":"Añadir hoy","result":"Registro añadido","error":"No se pudo analizar. Revisa los valores e inténtalo de nuevo.","avgAnxiety":"Ansiedad media","calmDays":"Días calmos (≤ 3)","highDays":"Días altos (≥ 7)","trend":"Tendencia","trend_up":"subiendo","trend_down":"aliviando","trend_stable":"estable","cycles":"Ciclos sugeridos","breathe_ready":"Listo cuando tú estés","breathe_in":"Inhala…","breathe_hold":"Retén…","breathe_out":"Exhala…","startBreathing":"Empezar respiración 4-4-6","stopBreathing":"Detener","cycle":"Ciclo","trig_work":"Trabajo","trig_health":"Preocupación por la salud","trig_money":"Dinero","trig_social":"Situaciones sociales","trig_news":"Noticias","trig_poor_sleep":"Mal sueño","trig_none":"Ninguno anotado","cope_breathing":"Respiración","cope_walk":"Caminata","cope_talk":"Hablar","cope_journal":"Escribir","cope_rest":"Descanso","cope_none":"Nada todavía","suggestions":"Sugerencias amables","sug_sleep":"El sueño y la ansiedad se alimentan: protege un desacelerar regular.","sug_support":"Varios días altos: considera contarle a una persona de confianza o a un profesional de salud.","sug_breathing":"Algunos ciclos 4-4-6 a la misma hora cada día crean el hábito antes de necesitarlo.","sug_routine":"Las anclas pequeñas ayudan: luz del día, comidas, una cosa a la vez.","sug_keep":"Sigue registrando: notar patrones ya es una habilidad.","limits":"Límites honestos: este compañero resume tus registros y ofrece un ritmo de respiración: no es terapia, diagnóstico, tratamiento ni evaluación de riesgo, y no sabe cuán ansioso estás realmente. Si la ansiedad persiste, empeora o te impide vivir tu vida, habla con un profesional de salud calificado. Los registros de la demo son ficticios (fecha de referencia 2026-12-17).","footer":"ARA 1120 · funciona solo en 127.0.0.1:11200 · sin cuenta, sin telemetría, sin red externa."}}`

func PaginaHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Anxiety Companion · ARA 1120</title>
<style>
:root{--bg:#06161d;--accent:#22d3ee;--accent2:#0e7490;--text:#e8fbff;--muted:#93b8c4;--border:rgba(34,211,238,.28);--glow1:rgba(14,116,144,.45);--glow2:rgba(34,211,238,.22)}

*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 15% -10%,var(--glow1),transparent 60%),radial-gradient(800px 500px at 95% 0%,var(--glow2),transparent 55%),var(--bg);color:var(--text);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:18px;align-items:flex-start;justify-content:space-between}
.brand{display:flex;gap:16px;align-items:center;min-width:260px;flex:1}
.mark{width:64px;height:64px;border-radius:20px;background:linear-gradient(140deg,var(--accent),var(--accent2));display:flex;align-items:center;justify-content:center;font-weight:800;font-size:1.05rem;color:#0b0f14;box-shadow:0 12px 32px var(--glow1);flex:none}
h1{margin:0;font-size:clamp(1.7rem,4vw,2.6rem);letter-spacing:-.02em}
.sub{color:var(--muted);margin:6px 0 0;max-width:640px;line-height:1.5}
.pill{display:inline-block;margin-top:10px;padding:5px 12px;border:1px solid var(--border);border-radius:999px;color:var(--accent);font-size:.82rem;background:rgba(255,255,255,.04)}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.05);border:1px solid var(--border);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:var(--muted);padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.active{background:linear-gradient(120deg,var(--accent),var(--accent2));color:#0b0f14}
.crisis{margin:22px 0 0;padding:16px 20px;border-radius:18px;border:1px solid rgba(251,113,133,.55);background:linear-gradient(120deg,rgba(251,113,133,.16),rgba(251,113,133,.05));line-height:1.55;font-weight:600}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(340px,100%),1fr));gap:18px;margin-top:20px}
.card{background:linear-gradient(160deg,rgba(255,255,255,.07),rgba(255,255,255,.02));border:1px solid var(--border);border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
.card.wide{grid-column:1/-1}
.card h2{margin:0 0 6px;font-size:1.15rem}
.hint{color:var(--muted);line-height:1.5;margin:0 0 14px}
.stats{display:flex;flex-wrap:wrap;gap:12px;margin-top:16px}
.stat{flex:1 1 120px;background:rgba(0,0,0,.25);border:1px solid var(--border);border-radius:16px;padding:12px 14px}
.stat b{display:block;font-size:1.9rem;line-height:1.1;background:linear-gradient(120deg,var(--accent),var(--accent2));-webkit-background-clip:text;background-clip:text;color:transparent}
.stat span{color:var(--muted);font-size:.85rem}
button.action{margin-top:16px;border:0;cursor:pointer;padding:12px 22px;border-radius:999px;font-weight:800;color:#0b0f14;background:linear-gradient(120deg,var(--accent),var(--accent2))}
button.ghost{background:transparent;color:var(--accent);border:1px solid var(--border)}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:10px 0;border-bottom:1px dashed var(--border)}
.row:last-child{border-bottom:0}
.chip{display:inline-block;padding:3px 10px;border-radius:999px;border:1px solid var(--border);font-size:.8rem;color:var(--muted);margin:2px}
.meter{height:8px;border-radius:99px;background:rgba(255,255,255,.09);overflow:hidden;flex:1 1 120px}
.meter i{display:block;height:100%;background:linear-gradient(90deg,var(--accent),var(--accent2))}
label{display:block;color:var(--muted);font-size:.88rem;margin:12px 0 5px}
input,select{width:100%;padding:11px 13px;border-radius:12px;border:1px solid var(--border);background:rgba(0,0,0,.3);color:var(--text);font-size:1rem}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(150px,100%),1fr));gap:6px 14px}
#result{margin-top:16px;line-height:1.6;white-space:pre-wrap}
.limits{margin-top:20px;color:var(--muted);line-height:1.6;border:1px solid var(--border);border-radius:18px;padding:16px 20px;background:rgba(255,255,255,.03)}
footer{color:var(--muted);margin-top:18px;font-size:.88rem}


.wavebox{position:relative;text-align:center;padding:10px 0 0}
.wavebox svg{width:100%;height:90px;display:block}
.circle{width:130px;height:130px;margin:6px auto;border-radius:50%;border:5px solid var(--accent);background:radial-gradient(circle,rgba(34,211,238,.25),transparent 70%);transition:transform 4s ease-in-out;display:flex;align-items:center;justify-content:center;font-weight:800}
.phase{font-size:1.15rem;font-weight:700;min-height:1.5em}

</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="mark">1120</div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
    <span class="pill" data-i18n="badge"></span></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>
<div class="crisis" data-i18n="crisis"></div>
<main class="grid">
  <section class="card wide"><h2 data-i18n="demoTitle"></h2><p class="hint" data-i18n="demoHint"></p>
    <div id="hero"><div class="wavebox"><div class="circle" id="breathCircle">4-4-6</div>
<div class="phase" id="breathPhase"></div>
<button type="button" class="action" id="breathBtn"></button>
<svg viewBox="0 0 800 90" preserveAspectRatio="none" aria-hidden="true">
<path d="M0 45 Q 100 5, 200 45 T 400 45 T 600 45 T 800 45" fill="none" stroke="#22d3ee" stroke-width="4"/>
<path d="M0 65 Q 100 30, 200 65 T 400 65 T 600 65 T 800 65" fill="none" stroke="#0e7490" stroke-width="4"/>
</svg></div></div><div class="stats" id="stats"></div>
    <button type="button" class="action ghost" id="loadDemo" data-i18n="loadDemo"></button>
    <p class="hint" id="status"></p></section>
  <section class="card"><h2 data-i18n="listTitle"></h2><div id="list"></div></section>
  <section class="card"><h2 data-i18n="formTitle"></h2><p class="hint" data-i18n="formHint"></p>
    <div class="fields">
<div><label data-i18n="fAnxiety"></label><input id="f-anxiety" type="number" min="0" max="10" value="5"></div>
<div><label data-i18n="fSleep"></label><input id="f-sleep" type="number" min="0" max="24" step="0.5" value="7"></div>
<div><label data-i18n="fTrigger"></label><select id="f-trigger">
<option value="none" data-i18n="trig_none"></option><option value="work" data-i18n="trig_work"></option>
<option value="health" data-i18n="trig_health"></option><option value="money" data-i18n="trig_money"></option>
<option value="social" data-i18n="trig_social"></option><option value="news" data-i18n="trig_news"></option>
<option value="poor_sleep" data-i18n="trig_poor_sleep"></option></select></div>
<div><label data-i18n="fCoping"></label><select id="f-coping">
<option value="breathing" data-i18n="cope_breathing"></option><option value="walk" data-i18n="cope_walk"></option>
<option value="talk" data-i18n="cope_talk"></option><option value="journal" data-i18n="cope_journal"></option>
<option value="rest" data-i18n="cope_rest"></option><option value="none" data-i18n="cope_none"></option>
</select></div></div>
    <button type="button" class="action" id="submitBtn" data-i18n="submit"></button>
    <div id="result"></div></section>
</main>
<div class="limits" data-i18n="limits"></div>
<footer data-i18n="footer"></footer>
</div>
<script id="i18n-data" type="application/json">{"en":{"title":"Anxiety Companion","subtitle":"A calm wave for anxious days: daily check-ins, triggers, coping that helped, and a 4-4-6 breathing circle — only on this machine.","badge":"Calm wave · 4-4-6 breathing · local only","crisis":"If you are in crisis, feel unsafe, or think about harming yourself, please seek professional help or your local emergency services right now. This companion is not therapy, diagnosis or treatment, and breathing exercises cannot help in an emergency.","demoTitle":"Breathe with the wave (fictional demo below)","demoHint":"Press start and follow the circle: breathe in 4, hold 4, out 6. Stop anytime if it feels uncomfortable — breathing slowly should never hurt.","loadDemo":"Reload demo check-ins","listTitle":"Triggers noted & gentle suggestions","formTitle":"Check in today","formHint":"Rate today's anxiety and what helped; it joins the demo days only in this page. Nothing is saved or sent anywhere.","fAnxiety":"Anxiety today (0–10)","fSleep":"Sleep last night (hours)","fTrigger":"Main trigger","fCoping":"What helped","submit":"Add today","result":"Check-in added","error":"Could not analyze. Check the values and try again.","avgAnxiety":"Average anxiety","calmDays":"Calm days (≤ 3)","highDays":"High days (≥ 7)","trend":"Trend","trend_up":"rising","trend_down":"easing","trend_stable":"stable","cycles":"Suggested cycles","breathe_ready":"Ready when you are","breathe_in":"Breathe in…","breathe_hold":"Hold…","breathe_out":"Breathe out…","startBreathing":"Start 4-4-6 breathing","stopBreathing":"Stop","cycle":"Cycle","trig_work":"Work","trig_health":"Health worries","trig_money":"Money","trig_social":"Social situations","trig_news":"News","trig_poor_sleep":"Poor sleep","trig_none":"None noted","cope_breathing":"Breathing","cope_walk":"Walk","cope_talk":"Talking","cope_journal":"Writing","cope_rest":"Rest","cope_none":"Nothing yet","suggestions":"Gentle suggestions","sug_sleep":"Sleep and anxiety feed each other: protect a regular wind-down.","sug_support":"Several high days: consider telling a trusted person or a health professional.","sug_breathing":"A few 4-4-6 cycles at the same time daily builds the habit before you need it.","sug_routine":"Small anchors help: daylight, meals, one thing at a time.","sug_keep":"Keep checking in — noticing patterns is already a skill.","limits":"Honest limits: this companion summarizes your own check-ins and offers a breathing rhythm — it is not therapy, diagnosis, treatment or a risk assessment, and it cannot tell how anxious you really are. If anxiety persists, worsens, or stops you living your life, please talk to a qualified health professional. Demo check-ins are fictional (reference date 2026-12-17).","footer":"ARA 1120 · runs only on 127.0.0.1:11200 · no account, no telemetry, no external network."},"pt":{"title":"Companheiro de Ansiedade","subtitle":"Uma onda calma para dias ansiosos: registros diários, gatilhos, o que ajudou e um círculo de respiração 4-4-6 — só nesta máquina.","badge":"Onda calma · respiração 4-4-6 · só local","crisis":"Se você está em crise, se sente inseguro ou pensa em se machucar, procure ajuda profissional ou o serviço de emergência local agora mesmo. Este companheiro não é terapia, diagnóstico nem tratamento, e exercícios de respiração não podem ajudar numa emergência.","demoTitle":"Respire com a onda (demo fictícia abaixo)","demoHint":"Aperte começar e siga o círculo: inspire 4, segure 4, expire 6. Pare quando quiser se incomodar — respirar devagar nunca deve doer.","loadDemo":"Recarregar registros da demo","listTitle":"Gatilhos anotados e sugestões gentis","formTitle":"Registrar hoje","formHint":"Avalie a ansiedade de hoje e o que ajudou; entra junto aos dias da demo só nesta página. Nada é salvo nem enviado.","fAnxiety":"Ansiedade de hoje (0–10)","fSleep":"Sono da noite passada (horas)","fTrigger":"Gatilho principal","fCoping":"O que ajudou","submit":"Adicionar hoje","result":"Registro adicionado","error":"Não foi possível analisar. Confira os valores e tente de novo.","avgAnxiety":"Ansiedade média","calmDays":"Dias calmos (≤ 3)","highDays":"Dias altos (≥ 7)","trend":"Tendência","trend_up":"subindo","trend_down":"aliviando","trend_stable":"estável","cycles":"Ciclos sugeridos","breathe_ready":"Pronto quando você estiver","breathe_in":"Inspire…","breathe_hold":"Segure…","breathe_out":"Expire…","startBreathing":"Começar respiração 4-4-6","stopBreathing":"Parar","cycle":"Ciclo","trig_work":"Trabalho","trig_health":"Preocupação com saúde","trig_money":"Dinheiro","trig_social":"Situações sociais","trig_news":"Notícias","trig_poor_sleep":"Sono ruim","trig_none":"Nenhum anotado","cope_breathing":"Respiração","cope_walk":"Caminhada","cope_talk":"Conversar","cope_journal":"Escrever","cope_rest":"Descanso","cope_none":"Nada ainda","suggestions":"Sugestões gentis","sug_sleep":"Sono e ansiedade se alimentam: proteja um desacelerar regular.","sug_support":"Vários dias altos: considere contar a uma pessoa de confiança ou a um profissional de saúde.","sug_breathing":"Alguns ciclos 4-4-6 no mesmo horário todo dia criam o hábito antes de precisar.","sug_routine":"Âncoras pequenas ajudam: luz do dia, refeições, uma coisa de cada vez.","sug_keep":"Continue registrando — perceber padrões já é uma habilidade.","limits":"Limites honestos: este companheiro resume seus registros e oferece um ritmo de respiração — não é terapia, diagnóstico, tratamento nem avaliação de risco, e não sabe o quão ansioso você realmente está. Se a ansiedade persistir, piorar ou impedir sua vida, fale com um profissional de saúde qualificado. Os registros da demo são fictícios (data de referência 2026-12-17).","footer":"ARA 1120 · roda só em 127.0.0.1:11200 · sem conta, sem telemetria, sem rede externa."},"es":{"title":"Compañero de Ansiedad","subtitle":"Una ola calma para días ansiosos: registros diarios, desencadenantes, lo que ayudó y un círculo de respiración 4-4-6: solo en esta máquina.","badge":"Ola calma · respiración 4-4-6 · solo local","crisis":"Si estás en crisis, te sientes inseguro o piensas en hacerte daño, busca ayuda profesional o los servicios de emergencia locales ahora mismo. Este compañero no es terapia, diagnóstico ni tratamiento, y los ejercicios de respiración no pueden ayudar en una emergencia.","demoTitle":"Respira con la ola (demo ficticia abajo)","demoHint":"Pulsa empezar y sigue el círculo: inhala 4, retén 4, exhala 6. Detente cuando quieras si incomoda: respirar despacio nunca debe doler.","loadDemo":"Recargar registros de la demo","listTitle":"Desencadenantes anotados y sugerencias amables","formTitle":"Registrar hoy","formHint":"Valora la ansiedad de hoy y lo que ayudó; se suma a los días de la demo solo en esta página. Nada se guarda ni se envía.","fAnxiety":"Ansiedad de hoy (0–10)","fSleep":"Sueño de anoche (horas)","fTrigger":"Desencadenante principal","fCoping":"Lo que ayudó","submit":"Añadir hoy","result":"Registro añadido","error":"No se pudo analizar. Revisa los valores e inténtalo de nuevo.","avgAnxiety":"Ansiedad media","calmDays":"Días calmos (≤ 3)","highDays":"Días altos (≥ 7)","trend":"Tendencia","trend_up":"subiendo","trend_down":"aliviando","trend_stable":"estable","cycles":"Ciclos sugeridos","breathe_ready":"Listo cuando tú estés","breathe_in":"Inhala…","breathe_hold":"Retén…","breathe_out":"Exhala…","startBreathing":"Empezar respiración 4-4-6","stopBreathing":"Detener","cycle":"Ciclo","trig_work":"Trabajo","trig_health":"Preocupación por la salud","trig_money":"Dinero","trig_social":"Situaciones sociales","trig_news":"Noticias","trig_poor_sleep":"Mal sueño","trig_none":"Ninguno anotado","cope_breathing":"Respiración","cope_walk":"Caminata","cope_talk":"Hablar","cope_journal":"Escribir","cope_rest":"Descanso","cope_none":"Nada todavía","suggestions":"Sugerencias amables","sug_sleep":"El sueño y la ansiedad se alimentan: protege un desacelerar regular.","sug_support":"Varios días altos: considera contarle a una persona de confianza o a un profesional de salud.","sug_breathing":"Algunos ciclos 4-4-6 a la misma hora cada día crean el hábito antes de necesitarlo.","sug_routine":"Las anclas pequeñas ayudan: luz del día, comidas, una cosa a la vez.","sug_keep":"Sigue registrando: notar patrones ya es una habilidad.","limits":"Límites honestos: este compañero resume tus registros y ofrece un ritmo de respiración: no es terapia, diagnóstico, tratamiento ni evaluación de riesgo, y no sabe cuán ansioso estás realmente. Si la ansiedad persiste, empeora o te impide vivir tu vida, habla con un profesional de salud calificado. Los registros de la demo son ficticios (fecha de referencia 2026-12-17).","footer":"ARA 1120 · funciona solo en 127.0.0.1:11200 · sin cuenta, sin telemetría, sin red externa."}}</script>
<script>
const I18N = JSON.parse(document.getElementById("i18n-data").textContent);
let lang = localStorage.getItem("ara1120-lang") || "en";
if (!I18N[lang]) lang = "en";
let demoData = null, lastResult = null;
function t(k) { return I18N[lang][k] || k; }
function fmt(n) { return (Math.round(n * 100) / 100).toString(); }
function stat(v, label) { return '<div class="stat"><b>' + v + '</b><span>' + label + '</span></div>'; }
function applyLang() {
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = t("title") + " · ARA 1120";
  document.querySelectorAll("[data-i18n]").forEach(e => e.textContent = t(e.dataset.i18n));
  document.querySelectorAll("[data-lang]").forEach(b => b.classList.toggle("active", b.dataset.lang === lang));
  if (demoData) renderDemo(demoData);
  if (lastResult) renderResult(lastResult);
  if (typeof onLang === "function") onLang();
}
document.querySelectorAll("[data-lang]").forEach(b => b.onclick = () => {
  lang = b.dataset.lang;
  localStorage.setItem("ara1120-lang", lang);
  applyLang();
});
async function loadDemo() {
  try { const r = await fetch("/api/demo"); demoData = await r.json(); renderDemo(demoData); }
  catch (e) { document.getElementById("status").textContent = t("error"); }
}
document.getElementById("loadDemo").onclick = loadDemo;
document.getElementById("submitBtn").onclick = async () => {
  try {
    const r = await fetch("/api/analyze", { method: "POST", headers: {"content-type": "application/json"}, body: JSON.stringify(buildPayload()) });
    const d = await r.json();
    if (!r.ok) throw new Error(d.error || "error");
    lastResult = d; renderResult(d);
  } catch (e) { document.getElementById("result").textContent = t("error") + " " + e.message; }
};

let breathing = false, breathTimer = null, breathCycle = 0;
function breathLabel() {
  document.getElementById("breathBtn").textContent = t(breathing ? "stopBreathing" : "startBreathing");
  if (!breathing) document.getElementById("breathPhase").textContent = t("breathe_ready");
}
function onLang() { breathLabel(); }
function stopBreathing() {
  breathing = false; clearTimeout(breathTimer);
  const c = document.getElementById("breathCircle");
  c.style.transitionDuration = "1s"; c.style.transform = "scale(1)";
  breathLabel();
}
function breathPhase(name, seconds, scale, next) {
  if (!breathing) return;
  const c = document.getElementById("breathCircle");
  document.getElementById("breathPhase").textContent =
    t("cycle") + " " + breathCycle + " · " + t("breathe_" + name);
  c.style.transitionDuration = seconds + "s";
  c.style.transform = "scale(" + scale + ")";
  breathTimer = setTimeout(next, seconds * 1000);
}
function breathRound() {
  const target = demoData ? demoData.breathing.cycles : 6;
  breathCycle += 1;
  if (breathCycle > target) { stopBreathing(); return; }
  breathPhase("in", 4, 1.35, () => breathPhase("hold", 4, 1.35, () =>
    breathPhase("out", 6, 1, breathRound)));
}
document.getElementById("breathBtn").onclick = () => {
  if (breathing) { stopBreathing(); return; }
  breathing = true; breathCycle = 0; breathLabel(); breathRound();
};
function renderDemo(d) {
  document.getElementById("stats").innerHTML =
    stat(fmt(d.summary.avgAnxiety), t("avgAnxiety")) + stat(d.summary.calmDays, t("calmDays")) +
    stat(d.summary.highDays, t("highDays")) + stat(t("trend_" + d.summary.trend), t("trend")) +
    stat(d.breathing.cycles, t("cycles"));
  const max = Math.max(1, ...d.triggers.map(s => s.count));
  document.getElementById("list").innerHTML = d.triggers.map(s =>
    '<div class="row"><span>' + t("trig_" + s.code) + '</span><div class="meter"><i style="width:' +
    (s.count / max * 100) + '%"></i></div><b>' + s.count + "</b></div>").join("") +
    d.coping.map(s => '<span class="chip">' + t("cope_" + s.code) + " ×" + s.count + "</span>").join("") +
    '<p class="hint" style="margin-top:14px">' + t("suggestions") + "</p>" +
    d.suggestions.map(c => '<span class="chip">' + t("sug_" + c) + "</span>").join("");
}
function buildPayload() {
  const today = new Date().toISOString().slice(0, 10);
  const entry = { date: today, anxiety: Number(document.getElementById("f-anxiety").value),
    sleepHours: Number(document.getElementById("f-sleep").value),
    triggers: [document.getElementById("f-trigger").value],
    coping: [document.getElementById("f-coping").value] };
  const baseEntries = demoData ? demoData.checkins.filter(e => e.date !== today) : [];
  return { checkins: baseEntries.concat([entry]) };
}
function renderResult(d) {
  renderDemo(d);
  document.getElementById("result").textContent = t("result") + ": " + t("avgAnxiety") + " " +
    fmt(d.summary.avgAnxiety) + " · " + t("cycles") + " " + d.breathing.cycles;
}
breathLabel();

applyLang(); loadDemo();
</script>
</body>
</html>
`
}
