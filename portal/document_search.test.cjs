'use strict';
const assert=require('node:assert/strict');
const {searchNexusDocuments:search}=require('./document_search.js');
const file=(name,text)=>{const bytes=new TextEncoder().encode(text);return {name,size:bytes.length,arrayBuffer:async()=>bytes.buffer}};
(async()=>{
 let r=await search([file('a.txt','Привет\r\nМИР\nx.y'),file('b.txt','мир\nмир')],'мир');
 assert.equal(r.matchedLines,3);assert.deepEqual(r.rows.map(x=>[x.file,x.line]),[['a.txt',2],['b.txt',1],['b.txt',2]]);
 assert.equal((await search([file('a','МИР\nмир')],'мир',true)).matchedLines,1);
 assert.equal((await search([file('a','xay\nx.y')],'x.y')).matchedLines,1);
 assert.equal((await search([file('a','a$b\naxb')],'a$b')).matchedLines,1);
 assert.equal((await search([file('a','<img>')],'<img>')).rows[0].snippet,'<img>');
 r=await search([file('a','x\n'.repeat(700))],'x');assert.equal(r.matchedLines,700);assert.equal(r.shown,500);assert.equal(r.truncated,true);
 r=await search([file('a','a'.repeat(500)+'мир')],'мир');assert.equal(r.rows[0].column,501);assert.ok(r.rows[0].snippet.includes('мир'));
 r=await search([file('binary','x\0'),file('ok','x')],'x');assert.equal(r.skipped.length,1);assert.equal(r.checked,1);
 await assert.rejects(search([file('a','a')],' '),/160/);
 await assert.rejects(search([{name:'large',size:1048577}],'a'),/1 МиБ/);
 await assert.rejects(search(Array(9).fill({name:'large',size:1048576}),'a'),/8 МиБ/);
 assert.equal(await search([file('a','a')],'a',false,()=>{},()=>true),null);
 // Worst-case permitted input: 8 MiB of tiny lines, without a giant split array.
 const dense=file('dense.txt','x\n'.repeat(524288));
 r=await search(Array(8).fill(dense),'x');
 assert.equal(r.matchedLines,4194304);assert.equal(r.shown,500);assert.equal(r.rows[499].line,500);
 assert.equal(r.query,'x');assert.equal(r.caseSensitive,false);
 let checks=0;assert.equal(await search([dense],'x',false,()=>{},()=>++checks>4),null);
 console.log('PASS document search: literal matching, limits, Cyrillic, cancellation and truncation');
})().catch(e=>{console.error(e);process.exitCode=1});
