package web

import "strings"

func layout(title, active, body, script string) string {
	links := []struct {
		path  string
		label string
	}{
		{path: "/line", label: "Potline"},
		{path: "/feeding", label: "Feeding"},
		{path: "/anodes", label: "Anodes"},
		{path: "/effects", label: "Effects"},
	}
	var navigation strings.Builder
	for _, link := range links {
		className := ""
		if link.path == active {
			className = " class=\"active\""
		}
		navigation.WriteString("<a href=\"")
		navigation.WriteString(link.path)
		navigation.WriteString("\"")
		navigation.WriteString(className)
		navigation.WriteString(">")
		navigation.WriteString(link.label)
		navigation.WriteString("</a>")
	}
	return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + title + ` · PotLine</title>
<style>
:root{color-scheme:dark;--bg:#101416;--panel:#171d20;--line:#2a3438;--text:#edf3f4;--muted:#9eabad;--accent:#e6b84d;--ok:#55bd88;--bad:#eb6a5f}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--text);font:14px/1.5 Inter,Segoe UI,sans-serif;letter-spacing:0}
header{height:58px;border-bottom:1px solid var(--line);display:flex;align-items:center;padding:0 22px;gap:32px;background:#121719;position:sticky;top:0;z-index:4}
.brand{font-weight:700;font-size:18px;color:var(--accent)}nav{display:flex;height:100%;align-items:center;gap:4px}nav a{color:var(--muted);text-decoration:none;padding:18px 14px;border-bottom:2px solid transparent}nav a.active{color:var(--text);border-color:var(--accent)}
main{max-width:1180px;margin:0 auto;padding:24px}h1{font-size:24px;margin:0 0 5px}h2{font-size:15px;margin:0 0 14px}p{margin:0;color:var(--muted)}
.toolbar{display:flex;align-items:end;gap:12px;margin:22px 0;padding:14px 0;border-top:1px solid var(--line);border-bottom:1px solid var(--line)}
label{display:grid;gap:6px;color:var(--muted);font-size:12px}input,select,button{height:36px;border:1px solid #3a474c;background:#121719;color:var(--text);padding:0 10px;border-radius:4px;font:inherit}button{background:var(--accent);border-color:var(--accent);color:#17140b;font-weight:650;cursor:pointer}button.secondary{background:#20292d;border-color:#3a474c;color:var(--text)}button.danger{background:var(--bad);border-color:var(--bad);color:white}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(245px,1fr));gap:12px}.card{border:1px solid var(--line);border-radius:6px;background:var(--panel);padding:15px;min-height:130px}.card header{position:static;height:auto;padding:0 0 10px;background:none;border:0;justify-content:space-between}.metric{font-size:26px;font-weight:700}.muted{color:var(--muted)}.status{font-size:11px;text-transform:uppercase;color:var(--ok);border:1px solid #346c52;padding:2px 6px;border-radius:3px}
table{width:100%;border-collapse:collapse;background:var(--panel);border:1px solid var(--line)}th,td{text-align:left;padding:10px 12px;border-bottom:1px solid var(--line)}th{font-size:11px;color:var(--muted);text-transform:uppercase}.notice{min-height:22px;margin:12px 0;color:var(--accent);white-space:pre-wrap}.empty{padding:30px;color:var(--muted);text-align:center;border:1px dashed var(--line)}
@media(max-width:680px){header{height:auto;align-items:flex-start;padding:14px;display:block}.brand{display:block;margin-bottom:8px}nav{overflow:auto}nav a{padding:8px 10px}main{padding:16px}.toolbar{align-items:stretch;flex-direction:column}.toolbar button{width:100%}}
</style>
</head>
<body><header><span class="brand">POTLINE CONTROL</span><nav>` + navigation.String() + `</nav></header><main>` + body + `</main><script>` + script + `</script></body></html>`
}

func scriptHelpers() string {
	return `
const out=document.querySelector('#notice');
async function request(path,options){
 const response=await fetch(path,options);
 const text=await response.text();
 let value={};
 if(text){try{value=JSON.parse(text)}catch{value={message:text}}}
 if(!response.ok){throw new Error(value.error||value.message||response.statusText)}
 return value;
}
function show(message,bad=false){if(!out)return;out.textContent=message;out.style.color=bad?'var(--bad)':'var(--accent)'}
function fixed(value,digits=1){const number=Number(value);return Number.isFinite(number)?number.toFixed(digits):'—'}
`
}
