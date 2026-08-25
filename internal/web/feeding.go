package web

func FeedingPage() string {
	body := `
<h1>Feeding cycles</h1><p>Coordinate shell breaking, hole ownership and alumina dosing.</p>
<div class="toolbar"><label>Pot<select id="pot"><option>P12</option><option>P24</option><option>P31</option><option>P32</option></select></label><label>Hole<input id="hole" type="number" min="1" max="8" value="3"></label><button id="start">Start cycle</button><button class="secondary" id="refresh">Refresh</button></div>
<div id="notice" class="notice"></div><table><thead><tr><th>Pot</th><th>Cycle</th><th>Hole</th><th>State</th><th>Breaker token</th><th>Updated</th></tr></thead><tbody id="cycles"></tbody></table>`
	script := scriptHelpers() + `
const cycles=document.querySelector('#cycles');
async function load(){const data=await request('/api/feed');cycles.innerHTML=data.length?data.map(cycle=>` + "`" + `<tr><td>${cycle.pot_id}</td><td>${cycle.revision.generation}</td><td>${cycle.hole}</td><td><span class="status">${cycle.state}</span></td><td>${cycle.breaker_token.id||'—'}</td><td>${new Date(cycle.updated_at).toLocaleTimeString()}</td></tr>` + "`" + `).join(''):` + "`" + `<tr><td colspan="6" class="empty">No active feeding cycles</td></tr>` + "`" + `}
document.querySelector('#start').onclick=async()=>{try{await request('/api/feed',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({pot_id:document.querySelector('#pot').value,hole:Number(document.querySelector('#hole').value)})});show('Cycle started and breaker command fenced');await load()}catch(error){show(error.message,true)}};
document.querySelector('#refresh').onclick=()=>load().catch(error=>show(error.message,true));load().catch(error=>show(error.message,true));`
	return layout("Feeding", "/feeding", body, script)
}
