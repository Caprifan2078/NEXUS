'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs');const {plan,archive,crc32,MAX_BYTES}=require('./rename_core');
const f=(name,bytes)=>new File([bytes],name);const names=(files,opt)=>plan(files,opt).map(e=>e.name);
(async()=>{
assert.equal(crc32(Buffer.from('123456789')),0xcbf43926);
assert.deepEqual(names([f('Отчёт.TXT','a'),f('.gitignore','b')],{prefix:'A_',suffix:'_2',number:true,lower:true}),['001_a_отчёт_2.txt','002_a_.gitignore_2']);
assert.deepEqual(names([f('a-a.tar.gz','a')],{find:'a',replace:'b'}),['b-b.tbr.gz']);
for(const name of ['../x','x/y','x\\y','CON.txt','LPT¹.txt','CON .txt','ＣＯＮ.txt','x／y','x．','a.','a ','x\0y','x\u202ey','x'.repeat(181)])assert.throws(()=>plan([{name,size:0}],{}));
for(const pair of [['a.txt','A.TXT'],['е\u0308.txt','ё.txt'],['A.txt','Ａ.txt']])assert.throws(()=>plan(pair.map(name=>({name,size:1})),{}),/Конфликт/);
assert.throws(()=>plan([{name:'a',size:MAX_BYTES+1}],{}));assert.throws(()=>plan(Array.from({length:1001},(_,i)=>({name:String(i),size:0})),{}));
assert.throws(()=>plan([{name:'a',size:1}],{start:-1}));
const files=Array.from({length:1000},(_,i)=>f('Файл '+i+'.bin',Buffer.from([i%256,(i>>8)&255])));const entries=plan(files,{number:true,start:0,prefix:'Архив_'});assert.equal(new Set(entries.map(x=>x.name)).size,1000);let progress=0;const b=await archive(files,entries,i=>progress=i);assert.equal(progress,1000);fs.writeFileSync('evidence/rename-test.zip',Buffer.from(await b.arrayBuffer()));
const large=[f('big.bin',new Uint8Array(MAX_BYTES).fill(123))];const t=performance.now(),zip=await archive(large,plan(large,{}));assert.ok(zip.size>MAX_BYTES);console.log('PASS 64 MiB archive: '+(performance.now()-t).toFixed(1)+' ms');
await assert.rejects(archive(files,entries.map((x,i)=>i===1?{...x,name:entries[0].name}:x)),/Конфликт/);await assert.rejects(archive([{name:'a',size:1,arrayBuffer:async()=>new ArrayBuffer(0)}],[{source:'a',name:'b',size:1}]),/Размер/);
const mutable=[f('a.txt','a'),f('b.txt','b')],snapshot=plan(mutable,{});const stable=await archive(mutable,snapshot,i=>{if(i===1){snapshot[1].name='../escape';mutable.pop()}});const raw=Buffer.from(await stable.arrayBuffer());assert.ok(raw.includes(Buffer.from('b.txt')));assert.ok(!raw.includes(Buffer.from('../escape')));assert.equal(raw.readUInt16LE(raw.length-12),2);
console.log('PASS names, conflict/limits, CRC, 1000 entries, altered bytes, immutable archive plan');
})().catch(e=>{console.error(e);process.exitCode=1});
