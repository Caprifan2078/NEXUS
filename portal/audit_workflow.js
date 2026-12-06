'use strict';
// A deterministic, read-only workflow. No shell, network, model calls or file writes.
const workflowCoreDeps=typeof module!=='undefined'?
 {duplicates:require('./duplicate_core.js').scanExactDuplicates,integrity:require('./integrity_core.js').calculateIntegrity,search:require('./document_search.js').searchNexusDocuments}:
 {duplicates:scanExactDuplicates,integrity:calculateIntegrity,search:searchNexusDocuments};
async function runLocalAudit(files,options={},progress=()=>{},cancel=()=>false){
 if(!Array.isArray(files)||files.length<1||files.length>1000)throw Error('Выберите от 1 до 1000 файлов.');
 if(!options||typeof options!=='object'||Array.isArray(options))throw Error('Неверные параметры сценария.');
 const {duplicates=true,integrity=true,query='',caseSensitive=false}=options;
 if(typeof duplicates!=='boolean'||typeof integrity!=='boolean'||typeof query!=='string'||typeof caseSensitive!=='boolean')throw Error('Неверные параметры сценария.');
 if(query.length>160||/[\r\n]/.test(query)||(query.length&&!query.trim()))throw Error('Введите запрос длиной от 1 до 160 символов без переноса строки.');
 const sources=files.slice(),steps=[];
 if(duplicates)steps.push('duplicates');
 if(integrity)steps.push('integrity');
 if(query)steps.push('search');
 if(!steps.length)throw Error('Выберите хотя бы один этап.');
 let bytes=0;
 const metadata=sources.map(f=>{
  if(!f||typeof f.name!=='string'||!f.name||f.name.length>1024||!Number.isSafeInteger(f.size)||f.size<0||typeof f.arrayBuffer!=='function')throw Error('Неверный файл.');
  const {name,size}=f;bytes+=size;if(bytes>64*1024*1024)throw Error('Лимит исходников: 64 МиБ.');
  return {name,size};
 });
 if(query&&(metadata.length>100||bytes>8*1024*1024||metadata.some(f=>f.size>1024*1024)))throw Error('С поиском: до 100 файлов, 1 МиБ на файл, 8 МиБ всего.');
 // Each selected file is captured lazily at most once. Errors are cached too.
 // Consumers receive independent copies until the final single-read stage.
 // Integrity and search read each file once; their last read transfers ownership
 // of the private snapshot instead of copying it again.
 // This is per-file consistency, not a simultaneous filesystem snapshot.
 const capture={mode:'lazy-per-file',readFiles:0,readFailures:0,bytes:0};
 let finalSingleRead=false;
 const selected=metadata.map(({name,size},i)=>{
  let pending,consumed=false;
  return {name,size,async arrayBuffer(){
   if(cancel())throw Error('Проверка отменена.');
   if(consumed)throw Error('Снимок файла уже передан последнему этапу.');
   if(!pending){
    pending=(async()=>{
     try{
      const data=await sources[i].arrayBuffer();
      if(!(data instanceof ArrayBuffer)||data.byteLength!==size)throw Error('Размер файла изменился.');
      if(cancel())throw Error('Проверка отменена.');
      const snapshot=data.slice(0);
      capture.readFiles++;capture.bytes+=snapshot.byteLength;
      return snapshot;
     }catch(e){if(!cancel())capture.readFailures++;throw e}
    })();
   }
   const snapshot=await pending;
   if(cancel())throw Error('Проверка отменена.');
   if(finalSingleRead){consumed=true;pending=undefined;return snapshot}
   return snapshot.slice(0);
  }};
 });
 // Cache only successful hashes of our own per-run captured file identities.
 // No digest is accepted from file metadata, callers or previous runs.
 const digests=new WeakMap();
 async function snapshotDigest(file,bytes){
  if(cancel())throw Error('Проверка отменена.');
  if(!digests.has(file)){
   const digest=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),b=>b.toString(16).padStart(2,'0')).join('');
   if(cancel())throw Error('Проверка отменена.');
   digests.set(file,digest);
  }
  return digests.get(file);
 }
 const report={schema:'nexus-local-audit-v1',selection:metadata.map((f,i)=>({index:i+1,...f})),options:{duplicates,integrity,query,caseSensitive},capture,steps:[]};
 for(const [index,kind] of steps.entries()){
  if(cancel())return null;
  finalSingleRead=index===steps.length-1&&(kind==='integrity'||kind==='search');
  const notify=(n,total,phase)=>{if(!cancel())progress({kind,step:index+1,steps:steps.length,n,total,phase:phase||'read'})};
  notify(0,selected.length,'start');
  try{
   let result;
   if(kind==='duplicates')result=await workflowCoreDeps.duplicates(selected,notify,cancel,snapshotDigest,true);
   else if(kind==='integrity')result=await workflowCoreDeps.integrity(selected,null,notify,cancel,snapshotDigest,true);
   else result=await workflowCoreDeps.search(selected,query,caseSensitive,notify,cancel);
   if(cancel()||result===null)return null;
   const skipped=result.skipped?.length||0;
   const noSuccessfulFiles=(kind==='integrity'&&result.manifest.files.length===0)||(kind==='search'&&result.checked===0)||(kind==='duplicates'&&skipped===selected.length);
   report.steps.push({kind,status:skipped?(noSuccessfulFiles?'error':'partial'):'success',result});
  }catch(e){
   if(cancel())return null;
   report.steps.push({kind,status:'error',error:String(e.message||e)});
  }
 }
 if(cancel())return null;
 report.status=report.steps.every(s=>s.status==='success')?'success':report.steps.every(s=>s.status==='error')?'error':'partial';
 return report;
}
if(typeof module!=='undefined')module.exports={runLocalAudit};
