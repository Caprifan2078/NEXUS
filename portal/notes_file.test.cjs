'use strict';
const assert=require('node:assert/strict');
global.validateNotebook=require('./notes_core.js').validateNotebook;
const {saveVerifiedNotebookFile:save}=require('./notes_file.js');
const book={version:1,notes:[{id:'a',title:'Тема',body:'Привет 🌍'}]};
function mock(mode){
 let blob=new Blob(['original']),stage=null,aborted=false;
 const handle={kind:'file',name:'test.json',async createWritable(){return {
  async write(v){stage=v;if(mode==='write')throw Error('write error')},
  async close(){if(mode==='close')throw Error('close error');blob=mode==='corrupt'?new Blob([new Uint8Array((await stage.arrayBuffer()).byteLength)]):stage},
  async abort(){aborted=true;stage=null}
 }},async getFile(){return blob}};
 return {picker:async o=>{assert.equal(o.suggestedName,'nexus-notes.json');if(mode==='cancel')throw new DOMException('cancel','AbortError');return handle},state:()=>({blob,aborted})};
}
(async()=>{
 let m=mock('ok');const r=await save(book,m.picker);
 assert.equal(r.name,'test.json');assert.deepEqual(JSON.parse(await m.state().blob.text()),book);
 for(const mode of ['write','close']){m=mock(mode);await assert.rejects(save(book,m.picker),/error/);assert.equal(m.state().aborted,true);assert.equal(await m.state().blob.text(),'original')}
 m=mock('cancel');await assert.rejects(save(book,m.picker),{name:'AbortError'});assert.equal(await m.state().blob.text(),'original');
 m=mock('corrupt');await assert.rejects(save(book,m.picker),/Содержимое/);
 let called=false;await assert.rejects(save({version:2,notes:[]},async()=>{called=true}),/формат/);assert.equal(called,false);
 console.log('PASS verified notebook save: roundtrip, cancelled picker, failed write/close, byte mismatch');
})().catch(e=>{console.error(e);process.exitCode=1});
