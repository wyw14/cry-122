package web

func AnodesPage() string {
	body := `
<h1>Anode replacement</h1><p>Reserve capture capacity before opening a hood and positioning an anode.</p>
<div class="toolbar"><label>Pot<select id="pot"><option>P12</option><option>P24</option><option>P31</option><option>P32</option></select></label><label>Capture branch<select id="branch"><option>north-a</option><option>north-b</option></select></label><label>Demand %<input id="demand" type="number" min="1" max="100" value="55"></label><button id="start">Prepare replacement</button><button class="secondary" id="refresh">Refresh</button></div>
<div id="notice" class="notice"></div><table><thead><tr><th>Pot</th><th>Operation</th><th>State</th><th>Capture</th><th>Target</th><th>Action</th></tr></thead><tbody id="jobs"></tbody></table>`
	script := scriptHelpers() + `
const jobs=document.querySelector('#jobs');
async function load(){const data=await request('/api/anodes');jobs.innerHTML=data.length?data.map(job=>` + "`" + `<tr><td>${job.pot_id}</td><td>${job.operation.id}</td><td><span class="status">${job.state}</span></td><td>${job.capture.lease.demand||0}%</td><td>${fixed(job.target)} mm</td><td><button class="danger" data-id="${job.operation.id}" ${job.state==='aborted'||job.state==='hood_closed'?'disabled':''}>Abort</button></td></tr>` + "`" + `).join(''):` + "`" + `<tr><td colspan="6" class="empty">No replacement jobs</td></tr>` + "`" + `;jobs.querySelectorAll('button[data-id]').forEach(button=>button.onclick=()=>cancel(button.dataset.id))}
async function cancel(id){try{await request('/api/anodes/'+encodeURIComponent(id),{method:'DELETE',headers:{'content-type':'application/json'},body:JSON.stringify({safe_height:18,reason:'operator safe takeover'})});show('Operation converged and manual safe height applied');await load()}catch(error){show(error.message,true)}}
document.querySelector('#start').onclick=async()=>{try{await request('/api/anodes',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({pot_id:document.querySelector('#pot').value,branch:document.querySelector('#branch').value,demand:Number(document.querySelector('#demand').value)})});show('Capture lease committed before hood opening');await load()}catch(error){show(error.message,true)}};
document.querySelector('#refresh').onclick=()=>load().catch(error=>show(error.message,true));load().catch(error=>show(error.message,true));`
	return layout("Anodes", "/anodes", body, script)
}
