const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');
const {performance}=require('node:perf_hooks');
const source=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
const start=source.indexOf(' function kbTokens(s){'),end=source.indexOf('\n function kbClearResults',start);
assert.ok(start>=0&&end>start,'knowledge build functions not found');
const sandbox={performance,setTimeout};vm.createContext(sandbox);
vm.runInContext('const KB_PARTS=12000;\n'+source.slice(start,end),sandbox);
async function reference(docs){
 const index=[];
 for(let doc=0;doc<docs.length;doc++){
  const text=docs[doc].text;
  for(let start=0;start<text.length;){
   let end=Math.min(start+1200,text.length);
   if(end<text.length){
    const boundary=text.lastIndexOf(' ',end);
    if(boundary>start+800)end=boundary+1;
    if(/[\uDC00-\uDFFF]/.test(text[end]))end--;
   }
   const snippet=text.slice(start,end),tokens=snippet.normalize('NFC').toLowerCase().match(/[\p{L}\p{N}]+/gu)||[];
   if(tokens.length){
    const freq=new Map();for(const t of tokens)freq.set(t,(freq.get(t)||0)+1);
    index.push({doc,start,end,snippet,freq,length:tokens.length});
   }
   start=end;
  }
 }
 return index;
}
const plain=index=>JSON.stringify(Array.from(index,p=>({...p,freq:Array.from(p.freq)})));
let seed=20261208;
const rnd=n=>((seed=(Math.imul(seed,1664525)+1013904223)>>>0)%n);
const chars=['a',' ','ё','界','🦔','\n','\t','\u0301'];
(async()=>{
 let count=0;
 async function compare(docs,oldDocs=[],oldIndex=[]){
  const before=plain(oldIndex),actual=await sandbox.kbBuild(docs,{},oldDocs,oldIndex);
  assert.equal(plain(actual),plain(await reference(docs)));
  assert.equal(plain(oldIndex),before,'old index mutated');
  count++;return actual;
 }
 for(let i=0;i<100;i++){
  const docs=Array.from({length:3},(_,j)=>({name:String(j),text:Array.from({length:1000+rnd(3000)},()=>chars[rnd(chars.length)]).join('')}));
  const prev=await compare(docs);
  for(const next of [docs.slice(1),[docs[2],docs[0]],docs.concat({name:'new',text:'hello '.repeat(400)}),[{...docs[0],text:'changed'},docs[1]]])await compare(next,docs,prev);
 }
 for(const boundary of [799,800,801,1199,1200,1201])await compare([{name:'a',text:'x'.repeat(boundary)+' '+'🦔'+'x'.repeat(2500)}]);
 const docs=[{name:'a',text:'x'.repeat(1024*1024)},{name:'b',text:'y'.repeat(1024*1024)},{name:'c',text:'тест данных проект '.repeat(28000)}];
 const previous=await sandbox.kbBuild(docs,{});
 const next=docs.concat({name:'d',text:'новый документ '.repeat(500)});
 await compare(next,docs,previous);
 const reused=await sandbox.kbBuild(next,{},docs,previous);
 assert.equal(reused[0],previous[0],'unchanged fragment was rebuilt');
 assert.equal(await sandbox.kbBuild(next,{cancelled:true},docs,previous),null);
 // Deterministic cancellation at a yield rather than relying on CPU speed.
 const cancel={cancelled:false};
 const cancellationSandbox={performance:{now:(()=>{let n=0;return ()=>n+=13})()},setTimeout:fn=>{cancel.cancelled=true;fn()}};
 vm.createContext(cancellationSandbox);
 vm.runInContext('const KB_PARTS=12000;\n'+source.slice(start,end),cancellationSandbox);
 assert.equal(await cancellationSandbox.kbBuild(next,cancel,docs,previous),null);
 const limited={performance,setTimeout};vm.createContext(limited);
 vm.runInContext('const KB_PARTS=1;\n'+source.slice(start,end),limited);
 await assert.rejects(limited.kbBuild(next,{},docs,previous),/Слишком много/);
 console.log('PASS knowledge index differential:',count,'; cancellation: 2; limit: 1');
})().catch(e=>{console.error(e);process.exitCode=1});
