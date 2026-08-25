package web

func EffectsPage() string {
	body := `
<h1>Anode effects</h1><p>Inspect incident generations and require fresh post-intervention voltage evidence.</p>
<div class="toolbar"><label>Pot<select id="pot"><option>P12</option><option>P24</option><option>P31</option><option>P32</option></select></label><label>Sequence<input id="sequence" type="number" min="1" value="1"></label><button id="begin">Open incident</button><button class="secondary" id="refresh">Refresh</button></div>
<div id="notice" class="notice"></div><div id="incidents" class="grid"></div>`
	script := scriptHelpers() + `
const incidents=document.querySelector('#incidents');
async function load(){const data=await request('/api/effects');incidents.innerHTML=data.length?data.map(item=>` + "`" + `<article class="card"><header><strong>${item.pot_id}</strong><span class="status">${item.state}</span></header><div class="metric">generation ${item.revision.generation}</div><div class="muted">starts after sample ${item.start_sequence}</div><div>${item.intervention.id?'intervention '+item.intervention.id:'awaiting intervention'}</div></article>` + "`" + `).join(''):` + "`" + `<div class="empty">No active effect incidents</div>` + "`" + `}
document.querySelector('#begin').onclick=async()=>{try{await request('/api/effects',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({pot_id:document.querySelector('#pot').value,sequence:Number(document.querySelector('#sequence').value)})});show('Incident generation opened');await load()}catch(error){show(error.message,true)}};
document.querySelector('#refresh').onclick=()=>load().catch(error=>show(error.message,true));load().catch(error=>show(error.message,true));`
	return layout("Effects", "/effects", body, script)
}
