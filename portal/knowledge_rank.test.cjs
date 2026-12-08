const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');
const source=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
const start=source.indexOf(' function rankKBLexical(terms){'),end=source.indexOf('\n kbSearch.onclick=',start);
assert.ok(start>=0&&end>start,'knowledge rank function not found');
const sandbox={kbIndex:[]};vm.createContext(sandbox);vm.runInContext(source.slice(start,end),sandbox);
function reference(terms){
 const n=sandbox.kbIndex.length,avg=sandbox.kbIndex.reduce((a,x)=>a+x.length,0)/Math.max(n,1),df=new Map(terms.map(t=>[t,sandbox.kbIndex.filter(x=>x.freq.has(t)).length]));
 const found=[];
 for(const part of sandbox.kbIndex){
  let score=0,matched=0;
  for(const t of terms){const f=part.freq.get(t)||0;if(!f)continue;matched++;
   const idf=Math.log(1+(n-df.get(t)+0.5)/(df.get(t)+0.5));
   score+=idf*f*2.2/(f+1.2*(0.25+0.75*part.length/avg));
  }
  if(matched)found.push({part,score,matched});
 }
 found.sort((a,b)=>b.matched-a.matched||b.score-a.score||a.part.doc-b.part.doc||a.part.start-b.part.start);
 return found;
}
let seed=20261208;
function rnd(n){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed%n}
const words=['проверка','проект','система','ошибка','сеть','данные','файл','query','rank','search','машина','время','other','ёж','документ','test'];
function makeIndex(n){return Array.from({length:n},(_,i)=>{const freq=new Map();let length=0;for(const w of words){const v=rnd(5);if(v){freq.set(w,v);length+=v}}return {doc:Math.floor(i/300),start:i*1200,length:Math.max(length,1),freq}})}
let count=0;
function compare(terms){
 const actual=sandbox.rankKBLexical(terms),expected=reference(terms);
 assert.equal(actual.length,expected.length);
 for(let i=0;i<actual.length;i++){
  assert.equal(actual[i].part,expected[i].part);
  assert.equal(actual[i].matched,expected[i].matched);
  assert.equal(actual[i].score,expected[i].score);
 }
 count++;
}
for(let i=0;i<200;i++){sandbox.kbIndex=makeIndex(rnd(400));compare(words.filter(()=>rnd(3)===0))}
for(const n of [0,1,128,3500,12000]){
 sandbox.kbIndex=makeIndex(n);
 for(const q of [[],['absent'],['проект'],words.slice(0,12)])compare(q);
}
console.log('PASS knowledge ranking differential:',count);
