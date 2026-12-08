const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const portal=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
function cut(a,b){const i=portal.indexOf(a),j=portal.indexOf(b,i);assert.ok(i>=0&&j>i,a);return portal.slice(i,j)}
const tokenize=cut(' function kbTokens(','\n async function kbBuild');
const lines=cut(' function kbMatchedLines(','\n function renderKBHits');
const actual=new Function('kbDocs','found','terms',tokenize+lines+'\nreturn kbMatchedLines(found,terms)');
function oracle(docs,found,terms){
 const candidates=new Map(),wanted=new Set(terms);
 for(const [rank,hit] of found.slice(0,20).entries()){
  const p=hit.part,d=docs[p.doc];let start=0;
  for(const raw of d.text.split('\n')){
   const text=raw.endsWith('\r')?raw.slice(0,-1):raw,end=start+text.length;
   if(start<p.end&&end>p.start&&end>start&&text.length<=1200){
    const matched=new Set((text.normalize('NFC').toLowerCase().match(/[\p{L}\p{N}]+/gu)||[]).filter(t=>wanted.has(t))).size;
    const key=p.doc+':'+start+':'+end;
    if(matched&&!candidates.has(key))candidates.set(key,{rank,matched,source:{name:d.name,doc:p.doc+1,start:start+1,end,text}});
   }
   start+=raw.length+1;
  }
 }
 return [...candidates.values()].sort((a,b)=>b.matched-a.matched||a.rank-b.rank||a.source.doc-b.source.doc||a.source.start-b.source.start).slice(0,3).map(x=>x.source);
}
function check(docs,found,terms){
 const got=actual(docs,found,terms);
 assert.deepEqual(got,oracle(docs,found,terms));
 for(const s of got)assert.equal(s.text,docs[s.doc-1].text.slice(s.start-1,s.end));
 return got;
}
const part=(doc,start,end)=>({part:{doc,start,end}});
const fixtures=[
 {name:'LF and CRLF',text:'не то\r\nёж key 🦔\r\nkey target\nпоследняя key'},
 {name:'limit',text:'x'.repeat(1196)+' key\r\n'+'y'.repeat(1197)+' key\nkey end'},
 {name:'long',text:'x'.repeat(2500)+' key\nkey after long\n'+'z'.repeat(4200)+' key'},
 {name:'split',text:'prefix\n'+'а'.repeat(100)+' key target '+'б'.repeat(900)+'\nkey last'},
 {name:'empty',text:'\n\r\n\nkey\n\n'},
];
for(const d of fixtures){
 const docs=[d],found=[];
 for(let i=0;i<d.text.length;i+=371)found.push(part(0,i,Math.min(i+371,d.text.length)));
 check(docs,found,['key','target']);check(docs,found.slice().reverse(),['key']);
 check(docs,found,[]);
}
const doc={name:'dup',text:'abc key target\nabc key'};
assert.equal(check([doc],[part(0,0,9),part(0,8,18),part(0,12,22)],['key','target']).length,2);
assert.equal(check([{name:'long',text:'x'.repeat(1201)+' key'}],[part(0,1200,1205)],['key']).length,0);
const hidden=[{name:'d',text:'x'.repeat(2500)+'\nkey'}];
assert.equal(check(hidden,Array.from({length:20},()=>part(0,0,1)).concat(part(0,2501,2504)),['key']).length,0);
let seed=20261209;
const rnd=n=>((seed=(Math.imul(seed,1664525)+1013904223)>>>0)%n);
const words=['key','target','ёж','🦔','none','x'.repeat(1201),'й'.repeat(1195)+' key','ёж key target'];
for(let i=0;i<300;i++){
 const docs=Array.from({length:3},(_,j)=>({name:'doc-'+j,text:Array.from({length:10+rnd(16)},()=>words[rnd(words.length)]+(rnd(2)?'\r\n':'\n')).join('')+'key'}));
 const found=Array.from({length:1+rnd(25)},()=>{const doc=rnd(docs.length),length=docs[doc].text.length,start=rnd(length);return part(doc,start,Math.min(length,start+1+rnd(1200)))});
 check(docs,found,['key','target','ёж']);
}
console.log('PASS matching lines: 18 boundary fixtures, 300 differential cases');
