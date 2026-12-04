'use strict';
const assert=require('node:assert/strict');
const {webcrypto}=require('node:crypto');
if(!globalThis.crypto?.subtle)Object.defineProperty(globalThis,'crypto',{value:webcrypto,configurable:true});
const {scanExactDuplicates}=require('./duplicate_core.js');
function file(name,first,second=first){
 let reads=0;
 return {name,size:first.length,arrayBuffer:async()=>Uint8Array.from(++reads===1?first:second).buffer};
}
(async()=>{
 await assert.rejects(scanExactDuplicates([file('a',[1],[2]),file('b',[1],[2])]),/изменилось/);
 await assert.rejects(scanExactDuplicates([file('a',[1]),file('b',[1],[2])]),/не совпадают/);
 const stable=await scanExactDuplicates([file('a',[1]),file('b',[1]),file('c',[2]),file('d',[])]);
 assert.equal(stable.duplicateGroups,1);assert.equal(stable.duplicateBytes,1);
 assert.equal(stable.groups[0].sha256,'4bf5122f344554c53bde2ebb8cd2b7e3d1600ad631c385a5d7cce23c7785459a');
 await assert.rejects(scanExactDuplicates([file('a',[1]),file('b',[1])],()=>{},()=>true),/отменена/);
 let cancelled=false,reads=0;
 const changing={name:'b',size:1,arrayBuffer:async()=>{if(++reads===2){cancelled=true;return Uint8Array.of(2).buffer}return Uint8Array.of(1).buffer}};
 await assert.rejects(scanExactDuplicates([file('a',[1]),changing],()=>{},()=>cancelled),/отменена/);
 const many=await scanExactDuplicates(Array.from({length:1000},(_,i)=>file('f'+i,[i%10])));
 assert.equal(many.duplicateGroups,10);assert.equal(many.duplicateCopies,990);
 for(const n of [0,1,3,4,5,1023,1024,1025]){const data=new Uint8Array(n).fill(17);const pair=await scanExactDuplicates([file('a',data),file('b',data)]);assert.equal(pair.duplicateCopies,1);if(n){const changed=data.slice();changed[n-1]=18;await assert.rejects(scanExactDuplicates([file('a',data),file('b',data,changed)]),/не совпадают/);}}
 console.log('PASS duplicate snapshot integrity, real SHA-256, cancellation');
})().catch(e=>{console.error(e);process.exitCode=1});
