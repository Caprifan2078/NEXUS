const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');

// Test the actual browser functions without booting the entire DOM. The
// named boundaries are intentionally checked so refactors fail loudly.
const source=fs.readFileSync(path.join(__dirname,'local_planner.js'),'utf8');
const start=source.indexOf(' function chatRequest(draft=chatInput.value){');
const end=source.indexOf('\n function updateChatControls(){',start);
assert.ok(start>=0&&end>start,'chat context functions not found');
const sandbox={TextEncoder,history:[],recentContext:{checked:true},model:{value:'test:local'},chatInput:{value:''}};
vm.createContext(sandbox);
vm.runInContext('const byteLength=value=>new TextEncoder().encode(value).length;\n'+source.slice(start,end),sandbox);
const bytes=s=>Buffer.byteLength(s,'utf8');
function reference(draft){
 const messages=(sandbox.recentContext.checked?sandbox.history.slice(-14):sandbox.history).map(({role,content})=>({role,content})).concat({role:'user',content:draft});
 const body={model:sandbox.model.value,messages};
 const fits=()=>body.messages.length<=15&&body.messages.reduce((n,m)=>n+bytes(m.content),0)<=8192&&bytes(JSON.stringify(body))<=16384;
 if(sandbox.recentContext.checked)while(body.messages.length>1&&!fits())body.messages=body.messages.slice(2);
 return body;
}
let checked=0;
function compare(draft){
 for(const recent of [true,false]){
  sandbox.recentContext.checked=recent;
  sandbox.chatInput.value=draft;
  const actual=sandbox.chatRequest();
  const expected=reference(draft);
  assert.equal(JSON.stringify(actual),JSON.stringify(expected));
  assert.equal(actual.messages.at(-1).content,draft);
  checked++;
 }
}
let seed=20261208;
function rnd(n){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed%n}
const chars=['a','ё','界','🦔','\n','"','\\','\u0001','\t','\ud800'];
function str(n){let out='';for(let i=0;i<n;i++)out+=chars[rnd(chars.length)];return out}
for(let i=0;i<500;i++){
 sandbox.history=[];
 for(let j=0,n=rnd(22);j<n;j++)sandbox.history.push({role:'user',content:str(rnd(3000))},{role:'assistant',content:str(rnd(9000)),model:'test:local',truncated:false});
 sandbox.model.value=i%2?'test:local':'escaped"\\model';
 compare(str(rnd(6000)));
}
for(const c of ['a','ё','界','🦔','\u0001','"','\\'])for(const n of [0,1,8191,8192,8193]){
 sandbox.history=[{role:'user',content:c.repeat(100)},{role:'assistant',content:c.repeat(300)}];
 compare(c.repeat(n));
}
console.log('PASS chat context differential:',checked);
