'use strict';
// This script is included only by the experimental PDF bundle.
// PDF.js source bytes are supplied by the build, never by a selected document.
let nexusPdfModule;
function nexusPdfBlob(encoded){
 const raw=atob(encoded),bytes=Uint8Array.from(raw,c=>c.charCodeAt(0));
 return URL.createObjectURL(new Blob([bytes],{type:'text/javascript'}));
}
async function loadNexusPdfModule(){
 if(!nexusPdfModule){
  const url=nexusPdfBlob(NEXUS_PDF_MAIN);
  nexusPdfModule=import(url).catch(e=>{nexusPdfModule=null;throw e}).finally(()=>URL.revokeObjectURL(url));
 }
 return nexusPdfModule;
}
async function readNexusPdf(bytes,cancelled=()=>false){
 if(bytes.byteLength>1024*1024)throw Error('Лимит PDF: 1 МиБ.');
 const lib=await loadNexusPdfModule();
 if(lib.version!=='6.5.438')throw Error('Неверная версия PDF.js.');
 if(cancelled())throw Error('Отменено.');
 const workerURL=nexusPdfBlob(NEXUS_PDF_WORKER);
 let worker,task,pdfWorker,timer;
 try{
  worker=new Worker(workerURL,{type:'module'});
  pdfWorker=lib.PDFWorker.create({port:worker});
  task=lib.getDocument({data:new Uint8Array(bytes),worker:pdfWorker,disableWorkerRendering:true,useWasm:false,useWorkerFetch:false,useSystemFonts:false,disableFontFace:true,enableXfa:false,disableAutoFetch:true,disableStream:true,disableRange:true});
  const guard=new Promise((_,reject)=>{
   task.onPassword=()=>reject(Error('PDF с паролем не поддерживается.'));
   worker.addEventListener('error',()=>reject(Error('Не удалось запустить PDF-процессор.')),{once:true});
   const deadline=performance.now()+15000;
   timer=setInterval(()=>{if(cancelled()||performance.now()>deadline)reject(Error(cancelled()?'Отменено.':'Истекло время обработки PDF.'))},100);
  });
  const extract=async()=>{
   const doc=await task.promise;
   if(doc.numPages>100)throw Error('Лимит PDF: 100 страниц.');
   const pages=[],pageStarts=[];let units=0,lines=0;
   for(let p=1;p<=doc.numPages;p++){
    if(cancelled())throw Error('Отменено.');
    const page=await doc.getPage(p),reader=page.streamTextContent().getReader();
    let parts=[],lastEol=true;
    try{
     while(true){
      const {done,value}=await reader.read();if(done)break;
      for(const item of value.items){
       if(typeof item.str!=='string')continue;
       const part=(lastEol?'':' ')+item.str.replace(/\r\n?/g,'\n').replace(/\0/g,'')+(item.hasEOL?'\n':'');
       units+=part.length;if(units>1024*1024)throw Error('Лимит текста PDF: 1 МиБ.');
       parts.push(part);lastEol=!!item.hasEOL;
      }
     }
    }finally{reader.releaseLock();page.cleanup()}
    const text=parts.join('').trimEnd();pageStarts.push(lines);pages.push(text);
    lines+=(text.match(/\n/g)||[]).length+1;
   }
   const text=pages.join('\n');
   if(!text.trim())throw Error('Текст не обнаружен. OCR пока не поддерживается.');
   if(new TextEncoder().encode(text).length>1024*1024)throw Error('Лимит текста PDF: 1 МиБ.');
   return {text,pageStarts};
  };
  return await Promise.race([extract(),guard]);
 }finally{
  clearInterval(timer);
  // A stalled parser cannot keep the worker alive indefinitely.
  if(task){try{await Promise.race([task.destroy(),new Promise(r=>setTimeout(r,250))])}catch(_){}}
  if(pdfWorker&&!pdfWorker.destroyed){try{pdfWorker.destroy()}catch(_){}}
  if(worker)worker.terminate();
  URL.revokeObjectURL(workerURL);
 }
}
