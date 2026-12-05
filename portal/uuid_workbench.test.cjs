'use strict';
const {nexusUUIDBatch,inspectNexusUUID,inspectNexusUUIDList}=require('./uuid_workbench.js');
function testUUID(make,inspect,list){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const zero=b=>b.fill(0),ones=b=>b.fill(255);
 check(make(4,1,zero)[0]==='00000000-0000-4000-8000-000000000000','v4 bits');
 check(make(4,1,ones)[0]==='ffffffff-ffff-4fff-bfff-ffffffffffff','v4 mask');
 const r=make(7,1,zero,()=>0x017f22e279b0)[0];
 check(r==='017f22e2-79b0-7000-8000-000000000000','v7 timestamp');
 check(inspect(r).timestamp===0x017f22e279b0,'timestamp decode');
 check(inspect('00000000-0000-0000-0000-000000000000').kind==='nil','nil');
 check(inspect('FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF').kind==='max','max');
 check(inspect('FFFFFFFF-FFFF-4FFF-BFFF-FFFFFFFFFFFF').id==='ffffffff-ffff-4fff-bfff-ffffffffffff','normalize');
 for(const bad of ['x','00000000-0000-4000-7000-000000000000','00000000-0000-9000-8000-000000000000','00000000-0000-4000-8000-00000000000g'])check(!inspect(bad).valid,'invalid syntax');
 const a=list(r+'\n'+r.toUpperCase()+'\nwrong\n');check(a.valid===2&&a.invalid===1&&a.duplicates===1,'list');
 let rejected=0;for(const f of [()=>make(1,1,zero),()=>make(4,0,zero),()=>make(4,1001,zero),()=>make(4,1,null),()=>make(4,2,zero),()=>make(7,1,zero,()=>-1),()=>make(7,1,zero,()=>281474976710656),()=>list('x\n'.repeat(5001))]){try{f()}catch(_){rejected++}}
 check(rejected===8,'reject');
 let seed=20261205;const random=b=>{for(let i=0;i<b.length;i++){seed=(Math.imul(seed,1664525)+1013904223)>>>0;b[i]=seed>>>24}};
 for(let i=0;i<20;i++)for(const v of [4,7]){
  const batch=make(v,1000,random,()=>1700000000000+i);
  check(new Set(batch).size===1000,'unique within batch');
  for(const id of batch){const x=inspect(id);check(x.valid&&x.version===v&&(v===4?x.timestamp===null:x.timestamp===1700000000000+i),'generated metadata')}
 }
 return {fixtures:12,rejected,generated:40000};
}
console.log('PASS UUID workbench',testUUID(nexusUUIDBatch,inspectNexusUUID,inspectNexusUUIDList));

const assertUUID=require('node:assert/strict');
assertUUID.deepEqual(inspectNexusUUIDList('\n00000000-0000-4000-8000-000000000000\r\r\nbad').rows.map(r=>r.line),[2,4]);
assertUUID.equal(inspectNexusUUID('00000000-0000-4000-8000-000000000000\n').valid,false);
