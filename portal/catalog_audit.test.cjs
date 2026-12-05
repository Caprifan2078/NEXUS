'use strict';
const fs=require('node:fs'),path=require('node:path');
const root=path.resolve(__dirname,'..');
const manifest=[
 [
  "convert",
  "components/convert/convert_core.js",
  "components/convert/convert_test.js",
  "convert csv to json"
 ],
 [
  "rename",
  "components/rename/rename_core.js",
  "components/rename/rename_test.js",
  "rename files"
 ],
 [
  "duplicates",
  "portal/duplicate_core.js",
  "portal/duplicate_core.test.cjs",
  "find duplicate files"
 ],
 [
  "integrity",
  "portal/integrity_core.js",
  "portal/integrity_core.test.cjs",
  "SHA-256"
 ],
 [
  "inventory",
  "portal/inventory_core.js",
  "portal/inventory_core.test.cjs",
  "folder size"
 ],
 [
  "snapshotdiff",
  "portal/snapshot_diff.js",
  "portal/snapshot_diff.test.cjs",
  "compare snapshots"
 ],
 [
  "docsearch",
  "portal/document_search.js",
  "portal/document_search.test.cjs",
  "find phrase in documents"
 ],
 [
  "notes",
  "portal/notes_core.js",
  "portal/notes_core.test.cjs",
  "open notebook"
 ],
 [
  "textdiff",
  "portal/text_diff.js",
  "portal/text_diff.test.cjs",
  "compare two text versions"
 ],
 [
  "textwork",
  "portal/text_workbench.js",
  "portal/text_workbench.test.cjs",
  "count words"
 ],
 [
  "jsonwork",
  "portal/json_workbench.js",
  "portal/json_workbench.test.cjs",
  "validate JSON"
 ],
 [
  "regexwork",
  "portal/regex_workbench.js",
  "portal/regex_workbench.test.cjs",
  "test regex"
 ],
 [
  "encoding",
  "portal/encoding_workbench.js",
  "portal/encoding_workbench.test.cjs",
  "decode Base64"
 ],
 [
  "tableprofile",
  "portal/table_profile.js",
  "portal/table_profile.test.cjs",
  "missing values CSV"
 ],
 [
  "decimalcalc",
  "portal/decimal_workbench.js",
  "portal/decimal_workbench.test.cjs",
  "decimal calculator"
 ],
 [
  "tablediff",
  "portal/table_diff.js",
  "portal/table_diff.test.cjs",
  "join CSV"
 ],
 [
  "datecalc",
  "portal/date_workbench.js",
  "portal/date_workbench.test.cjs",
  "calculate days between dates"
 ],
 [
  "uuidwork",
  "portal/uuid_workbench.js",
  "portal/uuid_workbench.test.cjs",
  "validate GUID"
 ],
 [
  "colorwork",
  "portal/color_workbench.js",
  "portal/color_workbench.test.cjs",
  "HEX to RGB"
 ],
 [
  "imagework",
  "portal/image_workbench.js",
  "portal/image_workbench.test.cjs",
  "resize image"
 ]
];
function auditCatalog(read,exists,route,manifest){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const html=read('portal/index.html'),js=read('portal/portal.js'),ai=read('portal/local_ai.js'),go=read('integrations/telegram-bridge/local_route.go'),workflow=read('.github/workflows/ci.yml'),bundle=read('portal/bundle.py'),browser=read('portal/test_browser.py');
 const ids=manifest.map(x=>x[0]),same=(a,b)=>a.length===b.length&&new Set(a).size===a.length&&a.every(x=>b.includes(x));
 const sections=[...html.matchAll(/<section id="([^"]+)"/g)].map(m=>m[1]);
 const nav=html.match(/<nav aria-label="Инструменты">([\s\S]*?)<\/nav>/)[1];
 const navIds=[...nav.matchAll(/href="#([^"]+)"/g)].map(m=>m[1]);
 const cards=[...html.matchAll(/<a href="#([^"]+)" data-keywords=/g)].map(m=>m[1]);
 const jsSections=[...js.match(/const sections=\[([^\]]+)\]/)[1].matchAll(/'([^']+)'/g)].map(m=>m[1]);
 const labels=s=>[...s.match(/const (?:taskLabels|labels)=\{([^}]+)\}/)[1].matchAll(/([a-z]+):'/g)].map(m=>m[1]);
 const goIds=[...go.match(/case "convert"[^\n]+:/)[0].matchAll(/"([^"]+)"/g)].map(m=>m[1]);
 const screenshots=[...browser.match(/for name in \("home"[^\n]+:/)[0].matchAll(/"([^"]+)"/g)].map(m=>m[1]);
 const all=['home',...ids];
 for(const [name,list,want] of [['sections',sections,all],['nav',navIds,all],['cards',cards,ids],['JS sections',jsSections,all],['JS labels',labels(js),ids],['AI labels',labels(ai),ids],['Go routes',goIds,ids],['responsive matrix',screenshots,all]])check(same(list,want),'Catalog mismatch: '+name);
 const htmlIds=[...html.matchAll(/\bid="([^"]+)"/g)].map(m=>m[1]);check(new Set(htmlIds).size===htmlIds.length,'Duplicate HTML IDs');
 const scriptNames=[...html.matchAll(/<script src="([^"]+)"><\/script>/g)].map(m=>m[1]);
 const bundleNames=[...bundle.match(/SCRIPTS = \(([\s\S]*?)\)/)[1].matchAll(/'([^']+)'/g)].map(m=>m[1]);
 check(JSON.stringify(scriptNames)===JSON.stringify(bundleNames),'Bundle script mismatch');
 for(const [id,core,test,query] of manifest){
  check(exists(core)&&exists(test),'Missing source/test: '+id);
  const rel=core.startsWith('portal/')?core.slice(7):'../'+core;
  check(scriptNames.includes(rel),'Source omitted from HTML: '+id);
  check(workflow.includes('node '+test)||workflow.includes('node '+test.split('/').at(-1)),'Test omitted from CI: '+id);
  // A named browser scenario must exist outside the final responsive sweep.
  check(browser.includes("href='#"+id+"'"),'No explicit browser scenario: '+id);
  const r=route(query);
  check(r.status==='match'&&r.tools[0].id===id,'Unreachable route: '+id+' / '+JSON.stringify(r));
 }
 return {panels:ids.length,htmlIds:htmlIds.length,scripts:scriptNames.length,checks:'8 exact inventories, per-panel source/test, bundling, CI and route'};
}
console.log('PASS workspace catalog audit',auditCatalog(p=>fs.readFileSync(path.join(root,p),'utf8'),p=>fs.existsSync(path.join(root,p)),require('./task_router.js').routeNexusTask,manifest));
