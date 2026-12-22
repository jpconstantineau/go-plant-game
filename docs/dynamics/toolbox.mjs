// Generate the standalone guide from actual WebView2 palette captures.
import { readFileSync, writeFileSync } from "node:fs";
const groups = JSON.parse(readFileSync("test-results/toolbox.json", "utf8"));
const routes = readFileSync("docs/dynamics/routes.md", "utf8")
  .split(/^## /m)
  .slice(1);
const escape = (s) =>
  s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll('"', "&quot;");
const support = {
  "Transfer belt": "Overhead transport between machine ports",
  "Maintenance bay": "Faster repairs with a qualified technician",
  "Dispatch rack": "Six extra spaces for staged goods",
};
const tiles = groups
  .map(
    ({
      title,
      tools,
    }) => `<section><h2>${escape(title)} <span> / ${tools.length}</span></h2>
<div class="tiles">${tools
      .map(([name, url]) => {
        if (!url.startsWith("data:image/png;base64,")) throw Error(name);
        const uses =
          support[name] ||
          routes
            .filter((row) => row.includes("| " + name + " |"))
            .map((row) => row.split("\n")[0])
            .join(" · ");
        if (!uses) throw Error("No route for " + name);
        return `<button aria-pressed="false" data-uses="${escape(uses)}"><img alt="" src="${url}"><strong>${escape(name)}</strong></button>`;
      })
      .join("\n")}</div></section>`,
  )
  .join("\n");
writeFileSync(
  "docs/dynamics/toolbox.html",
  `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Plant Floor · Equipment guide</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#101e23;color:#f2f6f6;font:15px/1.5 "Segoe UI",sans-serif}main{max-width:1350px;padding:24px 4%;margin:auto}
small,h2{font:700 13px/1.4 system-ui;color:#ffc367;letter-spacing:.12em;text-transform:uppercase}h2{margin:22px 0 7px}h1{font-size:clamp(24px,4vw,38px);margin:2px 0}p{margin:3px 0 10px;color:#c1d3d4}span{color:#87a7ac}
header{display:flex;gap:10px;align-items:center;flex-wrap:wrap;background:#101e23f9;padding:12px 0;position:sticky;top:0;border-bottom:1px solid #375056}
button,input{background:#24393f;border:1px solid #435b60;border-radius:7px;color:white;font:inherit;padding:8px;max-width:100%}
button{cursor:pointer}button:hover,button:focus-visible,button[aria-pressed=true]{border-color:#ffbd59;background:#43504d}
output{flex:1;min-width:210px;font-size:14px;color:#9ce1d4;max-height:90px;overflow:auto}
.tiles{display:grid;grid-template-columns:repeat(auto-fill,minmax(125px,1fr));gap:8px}
.tiles button{background:linear-gradient(#39535b,#1d333a);padding:6px 3px;font-size:13px}
.tiles button[aria-pressed=true]{box-shadow:inset 0 0 0 2px #ffbd59}
img{display:block;width:112px;max-width:100%;margin:auto}
.blind button[aria-pressed=false] strong{visibility:hidden}
@media print{header{display:none}section{break-inside:avoid}body{print-color-adjust:exact}}
</style>
<main><small>Plant Floor &nbsp; / &nbsp; 51 tools</small><h1>Equipment guide</h1>
<p>Select a machine to see which families use it. Hide the names to practise recognizing each shape. The images come from the in-game toolbox.</p>
<header><input type="search" placeholder="Find a machine or family" aria-label="Filter machines"><button id="labels">Hide names</button><output aria-live="polite">48 production stations and three support tools</output></header>
${tiles}
</main>
<script>
const cards=[...document.querySelectorAll('.tiles button')], out=document.querySelector('output'), names=document.querySelector('#labels')
function clear(){for(const b of cards)b.setAttribute('aria-pressed',false);out.textContent='Choose a shape to inspect it.'}
for(const card of cards)card.onclick=()=>{clear();card.setAttribute('aria-pressed',true);out.textContent=card.textContent+' · '+card.dataset.uses}
names.onclick=()=>{clear();names.textContent=document.body.classList.toggle('blind')?'Show names':'Hide names'}
document.querySelector('input').oninput=e=>{
 clear();const q=e.target.value.trim().toLowerCase()
 for(const card of cards)card.hidden=!(card.textContent+' '+card.dataset.uses).toLowerCase().includes(q)
 for(const group of document.querySelectorAll('section'))group.hidden=!group.querySelector('button:not([hidden])')
 out.textContent=cards.filter(b=>!b.hidden).length+' matches'
}
</script></html>
`,
);
