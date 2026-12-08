const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const portal=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
const chat=fs.readFileSync(path.join(__dirname,'local_planner.js'),'utf8');
function cut(s,a,b){
 const start=s.indexOf(a),end=s.indexOf(b,start);
 assert.ok(start>=0&&end>start,'missing source marker '+a);
 return s.slice(start,end);
}
const validation=cut(portal,' function kbValidText(','\n function kbTokens(');
const transaction=cut(portal,' async function kbTransaction(','\n kbImport.onclick');
const draft=cut(chat,' function knowledgeDraft(',"\n window.addEventListener('nexus-knowledge-draft'");
const budget=cut(chat,' function chatRequest(','\n function updateChatControls(');
const fits=cut(chat,' function fitsDraft(','\n function clearChatDocument(');
const constants='const KB_COUNT=30,KB_TEXT=4*1024*1024,KB_BACKUP=8*1024*1024,kbBytes=s=>new TextEncoder().encode(s).length;\n';
const valid=new Function(constants+validation+'\nreturn kbValidText')();
const old=s=>typeof s==='string'&&s.trim()&&!/[\x00\uFFFD]/.test(s)&&!Array.from(s.matchAll(/[\uD800-\uDFFF]/gu)).length;
let seed=20261208;
const rnd=n=>((seed=(Math.imul(seed,1664525)+1013904223)>>>0)%n);
const alphabet=['a',' ','ё','🦔','\uD800','\uDC00','\0','\uFFFD','\n','\u0301','界'];
for(let i=0;i<1000;i++){
 const s=Array.from({length:rnd(100)},()=>alphabet[rnd(alphabet.length)]).join('');
 assert.equal(valid(s),old(s));
}
assert.equal(valid('ёж 🦔'),true);
assert.equal(valid('\uD800'),false);
assert.equal(valid('\uDC00'),false);
const runTransaction=new Function('mode',constants+validation+`
 let kbDocs=[{name:'a',text:'source'}],kbIndex=[{doc:0}],kbVectors={digest:'a'},kbJob=null,kbSemanticJob=null;
 let builds=0,renders=0,kbStatus={textContent:''},kbSemanticStatus={textContent:'ready'};
 const oldDocs=kbDocs,oldIndex=kbIndex,oldVectors=kbVectors;
 const kbControls=()=>{},kbRender=()=>renders++;
 const kbBuild=async()=>{builds++;if(mode==='cancel')kbJob.cancelled=true;return [{doc:0}]};
 `+transaction+`
 const next=mode==='duplicate'?{docs:[...kbDocs],note:'duplicate'}:
  mode==='restore'?{backup:{schema:'nexus-knowledge-v1',documents:[...kbDocs]}}:
  mode==='invalid'?{backup:{schema:'nexus-knowledge-v1',documents:[...kbDocs],extra:1}}:
  {docs:[{name:'b',text:'new'}]};
 return kbTransaction(async()=>next).then(()=>({docsSame:kbDocs===oldDocs,indexSame:kbIndex===oldIndex,vectorsSame:kbVectors===oldVectors,builds,renders,finished:kbJob===null,status:kbStatus.textContent}));
 `);
const sources=[
 {doc:2,name:'source A',start:1,end:3,text:'ёж 🦔'},
 {doc:1,name:'source B',start:120,end:123,text:'abc\n123'},
 {doc:3,name:'third',start:5,end:7,text:'XYZ'},
];
const runDraft=new Function('mode','sources',`
 let active=mode==='busy'?{}:null,discovering=false;
 const chatInput={value:mode==='append'||mode==='decline'?'existing':mode==='over'?'x'.repeat(8000):'',focus(){this.focused=true}};
 const history=[],recentContext={checked:false},model={value:'local-gguf'},byteLength=s=>new TextEncoder().encode(s).length;
 const chatStatus={textContent:''},status={textContent:''},location={hash:''};
 let updates=0,confirmations=0;
 const $=()=>status,window={confirm(){confirmations++;return mode!=='decline'}},updateChatControls=()=>updates++;
 `+budget+fits+draft+`
 const before=chatInput.value;
 if(mode==='invalid-unicode')sources[0].name='bad'+String.fromCharCode(0xd800);
 insertKnowledgeDraft('Which?',sources);
 return {before,value:chatInput.value,status:status.textContent,updates,confirmations,focus:!!chatInput.focused,hash:location.hash,chatStatus:chatStatus.textContent};
 `);
(async()=>{
 for(const mode of ['duplicate','restore','invalid','cancel','change']){
  const x=await runTransaction(mode),changed=mode==='change';
  assert.equal(x.finished,true);
  for(const key of ['docsSame','indexSame','vectorsSame'])assert.equal(x[key],!changed,mode);
  assert.equal(x.builds,Number(changed||mode==='cancel'));
  assert.equal(x.renders,Number(changed));
  if(mode==='duplicate'||mode==='restore')assert.match(x.status,/Индексы сохранены/);
 }
 for(const mode of ['success','busy','over','append','decline','invalid-unicode']){
  const x=runDraft(mode,JSON.parse(JSON.stringify(sources))),ok=mode==='success'||mode==='append';
  assert.equal(x.updates,Number(ok),mode);assert.equal(x.focus,ok);
  assert.equal(x.confirmations,Number(mode==='append'||mode==='decline'));
  if(ok){
   assert.equal(x.hash,'chat');assert.equal(x.value.split('Вопрос:').length,2);
   for(const s of sources){assert.ok(x.value.includes(s.text));assert.ok(x.value.includes('Источник №'+s.doc+': '+s.name));assert.ok(x.value.includes(s.start+'–'+s.end))}
  }else assert.equal(x.value,x.before,'rejected draft changed');
 }
 console.log('PASS knowledge transfer: 1003 validation, 5 transactions, 6 draft scenarios');
})().catch(e=>{console.error(e);process.exitCode=1});
