package web

func LinePage() string {
	body := `
<h1>Potline live control</h1><p>Electrical and process state for the active line generation.</p>
<div class="toolbar">
<label>Pot<select id="pot"><option>P12</option><option>P24</option><option>P31</option><option>P32</option></select></label>
<label>Voltage<input id="voltage" type="number" step="0.1" value="4.2"></label>
<label>Current kA<input id="current" type="number" step="1" value="320"></label>
<label>Temperature °C<input id="temperature" type="number" step="1" value="955"></label>
<button id="sample">Publish sample</button><button class="secondary" id="refresh">Refresh</button>
</div><div id="notice" class="notice"></div><div id="lines" class="grid"></div><h2 style="margin-top:24px">Pots</h2><div id="pots" class="grid"></div>`
	script := scriptHelpers() + `
const lines=document.querySelector('#lines');const pots=document.querySelector('#pots');
async function load(){
 const [lineData,potData]=await Promise.all([request('/api/lines'),request('/api/pots')]);
 lines.innerHTML=lineData.map(line=>` + "`" + `<article class="card"><header><strong>${line.name}</strong><span class="status">generation ${line.generation.generation}</span></header><div class="metric">${line.pot_ids.length} pots</div><div class="muted">${line.pot_ids.join(' · ')}</div></article>` + "`" + `).join('');
 pots.innerHTML=potData.map(pot=>` + "`" + `<article class="card"><header><strong>${pot.id}</strong><span class="status">${pot.phase}</span></header><div class="metric">${fixed(pot.current)} kA</div><div>${fixed(pot.voltage,2)} V · ${fixed(pot.temperature,0)} °C</div><div class="muted">cycle ${pot.cycle.generation} · anode ${fixed(pot.anode_height)} mm</div></article>` + "`" + `).join('');
}
document.querySelector('#sample').onclick=async()=>{try{const body={pot_id:document.querySelector('#pot').value,segment:'north',voltage:Number(document.querySelector('#voltage').value),current:Number(document.querySelector('#current').value),temperature:Number(document.querySelector('#temperature').value)};await request('/api/samples',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(body)});show('Sample accepted into the active pot cycle');await load()}catch(error){show(error.message,true)}};
document.querySelector('#refresh').onclick=()=>load().catch(error=>show(error.message,true));load().catch(error=>show(error.message,true));`
	return layout("Line", "/line", body, script)
}
