const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const src=fs.readFileSync(path.join(__dirname,'portal.js'),'utf8');
function cut(a,b){const i=src.indexOf(a),j=src.indexOf(b,i);assert.ok(i>=0&&j>i,a);return src.slice(i,j)}
const validate=cut(' function validateVectors(','\n kbSemanticCancel.onclick');
const build=cut(' kbSemanticBuild.onclick=','\n async function searchKBSemantic');
const run=new Function('mode', 'return (async()=>{'+
 'const old={digest:"a".repeat(64),vectors:[Float32Array.of(1)]};'+
 'let kbVectors=mode==="initial-busy"?null:old,kbJob=null,kbSemanticJob=null,calls=0,controls=0,clears=0;'+
 'const kbIndex=Array.from({length:5},()=>({snippet:"fixture"})),kbSemanticBuild={},kbSemanticStatus={textContent:""},kbControls=()=>controls++,kbClearResults=()=>clears++,kbBytes=s=>Buffer.byteLength(s),window={confirm:()=>mode!=="decline"};'+
 'const busy=()=>Object.assign(Error("busy"),{retryableEmbedding:true});'+
 'const kbEmbed=async(batch,signal)=>{calls++;if(mode==="busy"||mode==="initial-busy")throw busy();'+
 'if(mode==="cancel")kbSemanticJob.abort();if(mode==="bad")return {};if(mode==="coerced")return {digest:["a".repeat(64)],vectors:batch.map(()=>Array(1024).fill(1))};'+
 'if(calls===2&&(mode==="changed-busy"||mode==="same-busy"))throw busy();'+
 'if(calls===2&&(mode==="changed-cancel"||mode==="same-cancel"))kbSemanticJob.abort();'+
 'const digest=(mode.startsWith("changed")||mode==="new-success"||mode==="mixed"&&calls===2?"b":"a").repeat(64);'+
 'return {digest,vectors:batch.map(()=>Array.from({length:1024},(_,i)=>i===0?1:0))}};'+validate+build+
 'await kbSemanticBuild.onclick();return {same:kbVectors===old,empty:kbVectors===null,digest:kbVectors?.digest,count:kbVectors?.vectors.length,calls,controls,clears,finished:kbSemanticJob===null,status:kbSemanticStatus.textContent};})()');
(async()=>{
 for(const mode of ['decline','busy','cancel','same-busy','same-cancel','changed-busy','changed-cancel','bad','coerced','mixed','initial-busy','success','new-success']){
  const r=await run(mode);
  assert.equal(r.finished,true,mode);
  const preserved=['decline','busy','cancel','same-busy','same-cancel'].includes(mode);
  const invalidated=['changed-busy','changed-cancel','bad','coerced','mixed','initial-busy'].includes(mode);
  assert.equal(r.same,preserved,mode);assert.equal(r.empty,invalidated,mode);
  assert.equal(r.clears,Number(['changed-busy','changed-cancel','bad','coerced','mixed','new-success'].includes(mode)),mode);
  assert.equal(r.calls,mode==='decline'?0:['busy','cancel','bad','coerced','initial-busy'].includes(mode)?1:2,mode);
  if(preserved&&mode!=='decline')assert.match(r.status,/Предыдущий индекс сохранён/);
  if(mode==='success'||mode==='new-success'){assert.equal(r.count,5);assert.equal(r.digest,(mode==='success'?'a':'b').repeat(64))}
 }
 console.log('PASS semantic rebuild: 13 atomicity, model identity and cancellation scenarios');
})().catch(e=>{console.error(e);process.exitCode=1});
