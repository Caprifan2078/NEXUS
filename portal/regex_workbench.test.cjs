'use strict';
const {scanNexusRegex,nexusRegexWorkerSource}=require('./regex_workbench.js');
function testRegex(scan){
 const check=(v,m)=>{if(!v)throw Error(m)};
 let r=scan('(договор)\\s+(\\d+)','Договор 12, договор 34','i');
 check(r.rows.length===2&&r.rows[0].groups[1].text==='12'&&r.rows[1].groups[1].text==='34','captures');
 r=scan('^x$','x\nx\ny','m');check(r.rows.map(x=>x.offset).join(',')==='0,2','multiline');
 check(scan('a.b','a\nb','s').rows.length===1,'dotall');
 r=scan('(?=.)|$','🌍а','');check(r.rows.map(x=>x.offset).join(',')==='0,2,3','unicode empty matches');
 r=scan('(a)?b','b','');check(r.rows[0].groups[0]===null,'unmatched capture');
 check(scan('z','abc','').rows.length===0,'no matches');
 r=scan('a','a'.repeat(500),'');check(r.rows.length===500&&!r.truncated,'exact cap');
 r=scan('a','a'.repeat(131072),'');check(r.rows.length===500&&r.truncated,'stress cap');
 r=scan('(.+)','x'.repeat(239)+'🌍'+'x'.repeat(300),'');check(r.rows[0].match.text.length===239&&r.rows[0].match.truncated,'surrogate-safe preview');
 r=scan('<svg>','<svg>','');check(r.rows[0].match.text==='<svg>','literal output');
 let rejected=0;for(const f of [()=>scan('','a',''),()=>scan('(','a',''),()=>scan('x'.repeat(513),'a',''),()=>scan('a','a'.repeat(131073),''),()=>scan('a','a','ii'),()=>scan('a','a','g')]){try{f()}catch(_){rejected++}}
 check(rejected===6,'invalid inputs');
 return {valid:10,rejected,stressUnits:131072};
}
console.log('PASS regex workbench',testRegex(scanNexusRegex));

 // Node transport shim for the same static worker body. Browser CSP is tested separately.
const {Worker}=require('node:worker_threads');
const assert=require('node:assert/strict');
const workerCode="const {parentPort}=require('node:worker_threads');global.self={postMessage:v=>parentPort.postMessage(v)};parentPort.on('message',data=>self.onmessage({data}));\n"+nexusRegexWorkerSource();
function workerRun(pattern,text,flags='',timeout=2000,cancel=false){
 return new Promise((resolve,reject)=>{
  const w=new Worker(workerCode,{eval:true});let finished=false;
  const finish=async(result)=>{if(finished)return;finished=true;clearTimeout(timer);try{await w.terminate();resolve(result)}catch(e){reject(e)}};
  const timer=setTimeout(()=>finish(cancel?'cancelled':'timeout'),timeout);
  w.once('message',finish);
  w.once('error',e=>{if(finished)return;finished=true;clearTimeout(timer);w.terminate().finally(()=>reject(e))});
  w.postMessage({pattern,text,flags});
 });
}
(async()=>{
 let ticks=0;const heart=setInterval(()=>ticks++,25);
 try{
  const first=await workerRun('(договор)\\s+(\\d+)','Договор 12, договор 34','i');
  assert.equal(first.result.rows[1].groups[1].text,'34');
  const start=performance.now(),before=ticks;
  assert.equal(await workerRun('(a+)+$','a'.repeat(30000)+'!'),'timeout');
  const elapsed=performance.now()-start,delta=ticks-before;
  assert.ok(delta>=20,'main thread must remain responsive');
  assert.ok(elapsed<6000,'worker termination deadline');
  assert.equal(await workerRun('(a+)+$','a'.repeat(30000)+'!','',50,true),'cancelled');
  const recovery=await workerRun('(?=.)|$','🌍а');
  assert.deepEqual(recovery.result.rows.map(r=>r.offset),[0,2,3]);
  console.log('PASS isolated worker deadline, cancellation, recovery',{timeoutMs:Math.round(elapsed),heartbeatTicks:delta});
 }finally{clearInterval(heart)}
})().catch(e=>{console.error(e);process.exitCode=1});
