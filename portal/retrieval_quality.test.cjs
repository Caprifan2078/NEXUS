// Synthetic held-out cases for an end-to-end retrieval experiment.
// Use the actual index, ranker and draft builder, not a second implementation.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {performance}=require('node:perf_hooks');
const portal=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
const chat=fs.readFileSync(path.join(__dirname,'local_planner.js'),'utf8');
function cut(s,a,b){
 const i=s.indexOf(a),j=s.indexOf(b,i);assert.ok(i>=0&&j>i,a);return s.slice(i,j);
}
const build=cut(portal,' function kbTokens(','\n function kbClearResults');
const rank=cut(portal,' function rankKBLexical(','\n kbSearch.onclick');
const source=cut(portal,' function kbSource(','\n function renderKBHits');
const draft=cut(chat,' function knowledgeDraft(','\n function insertKnowledgeDraft');
const generate=new Function('kbDocs','performance','setTimeout',
 'return (async()=>{const KB_PARTS=12000;'+build+rank+source+draft+
 'const kbIndex=await kbBuild(kbDocs,{});return {rank:query=>rankKBLexical([...new Set(kbTokens(query))]).map(hit=>kbSource(hit.part)),draft:knowledgeDraft};})()');
const cases=[
 {id:'en-single',question:'What is the Orion final delivery code?',expected:['ZX-741'],forbidden:['AC-129','RP-625','LM-380'],records:[
  'Atlas final delivery code AC-129.',
  'Orion initial dispatch code RP-625.',
  'Orion final delivery code ZX-741.',
  'Vega delivery code LM-380.'
 ]},
 {id:'ru-single',question:'Назови код оплаты проекта Север.',expected:['NP-482'],forbidden:['KR-157','SV-230','VM-619'],records:[
  'Проект Восток. Код оплаты KR-157.',
  'Проект Север. Код поставки SV-230.',
  'Проект Север. Код оплаты NP-482.',
  'Проект Юг. Код оплаты VM-619.'
 ]},
 {id:'en-multiple',question:'Give the Orion approval code and delivery code.',expected:['BT-317','DF-864'],forbidden:['JA-140','KH-295'],records:[
  'Atlas approval code JA-140.',
  'Orion delivery code DF-864.',
  'Vega delivery code KH-295.',
  'Orion approval code BT-317.'
 ]},
 {id:'ru-multiple',question:'Назови код оплаты и код поставки проекта Север.',expected:['FG-512','QR-893'],forbidden:['ZX-273','BC-681'],records:[
  'Проект Север. Код поставки QR-893.',
  'Проект Восток. Код поставки ZX-273.',
  'Проект Север. Код оплаты FG-512.',
  'Проект Юг. Код оплаты BC-681.'
 ]}
];
function dense(seed){
 let state=seed>>>0,s='';
 while(s.length<1300){state=(Math.imul(state,1664525)+1013904223)>>>0;s+=state.toString(16).padStart(8,'0')+'|'}
 return s.slice(0,1300);
}
function codePresent(text,code){return new RegExp('\\b'+code+'\\b','i').test(text)}
(async()=>{
 const output=[];
 for(let i=0;i<cases.length;i++){
  const c=cases[i],docs=c.records.map((record,j)=>({name:'record-'+(j+1)+'.log',text:dense(20261208+i*101+j)+'\n'+record}));
  const api=await generate(docs,performance,setTimeout),found=api.rank(c.question);
  assert.ok(found.length>=3,c.id+' insufficient ranked fragments');
  const top1=found.slice(0,1),top3=found.slice(0,3);
  for(const s of found)assert.equal(s.text,docs[s.doc-1].text.slice(s.start-1,s.end),c.id+' bad provenance');
  const full=docs.map((d,j)=>({name:d.name,doc:j+1,start:1,end:d.text.length,text:d.text}));
  const variants=[['full',full],['top1',top1],['top3',top3]].map(([name,sources])=>{
   const prompt=api.draft(c.question,sources),bytes=Buffer.byteLength(prompt);
   assert.ok(bytes<=8192&&Buffer.byteLength(JSON.stringify({model:'local-gguf',messages:[{role:'user',content:prompt}]}))<=16384,c.id+' over budget');
   return {name,prompt,bytes,sources,covered:c.expected.filter(code=>sources.some(s=>codePresent(s.text,code))).length};
  });
  assert.equal(variants[0].covered,c.expected.length);
  assert.equal(variants[2].covered,c.expected.length,c.id+' top3 missed an answer');
  assert.equal(variants[1].covered,1,c.id+' top1 coverage');
  assert.ok(variants[2].bytes<variants[0].bytes/2,c.id+' not a shorter context');
  output.push({id:c.id,question:c.question,expected:c.expected,forbidden:c.forbidden,variants});
  console.log(c.id,variants.map(v=>v.name+': '+v.bytes+' bytes, '+v.covered+'/'+c.expected.length+' answer codes').join('; '));
 }
 if(process.argv[2])fs.writeFileSync(process.argv[2],JSON.stringify({schema:'nexus-retrieval-fixture-v1',cases:output},null,2));
 console.log('PASS 4 retrieval fixtures, 12 prompt variants, exact source spans');
})().catch(e=>{console.error(e);process.exitCode=1});
