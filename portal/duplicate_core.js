'use strict';
// Exact duplicates by size and SHA-256, with byte-for-byte confirmation.
// Local only; never modify, delete or move a selected file.
// Compare in bounded chunks so a large matching file does not monopolize
// the browser event loop. Small files keep the synchronous fast path.
async function sameBytes(a,b,cancel=()=>false){
 if(cancel())throw Error('Проверка отменена.');
 if(a.length!==b.length)return false;
 const words=Math.floor(a.length/4),aw=new Uint32Array(a.buffer,a.byteOffset,words),bw=new Uint32Array(b.buffer,b.byteOffset,words);
 const chunkWords=262144;
 let deadline=performance.now()+8;
 for(let start=0;start<words;start+=chunkWords){
  const end=Math.min(start+chunkWords,words);
  for(let i=start;i<end;i++)if(aw[i]!==bw[i])return false;
  if(cancel())throw Error('Проверка отменена.');
  if(end<words&&(start===0||performance.now()>=deadline)){
   await new Promise(resolve=>setTimeout(resolve,0));
   if(cancel())throw Error('Проверка отменена.');
   deadline=performance.now()+8;
  }
 }
 for(let i=words*4;i<a.length;i++)if(a[i]!==b[i])return false;
 return true;
}
// The optional digest provider is internal to the audit workflow and may only
// reuse digests of its immutable per-file captures. Standalone scans rehash.
async function scanExactDuplicates(files,progress=()=>{},cancel=()=>false,digestFor=async(_file,bytes)=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),b=>b.toString(16).padStart(2,'0')).join(''),skipReadErrors=false){
 if(!Array.isArray(files)||files.length<1||files.length>1000)throw Error('Выберите от 1 до 1000 файлов.');
 if(!globalThis.crypto?.subtle)throw Error('SHA-256 недоступен. Откройте портал локально в современном браузере.');
 const jobs=files.map((f,i)=>{
  if(!f||typeof f.arrayBuffer!=='function'||typeof f.name!=='string'||f.name.length>1024||!Number.isSafeInteger(f.size)||f.size<0)throw Error('Неверный файл.');
  return {file:f,name:f.name,size:f.size,index:i};
 });
 if(jobs.reduce((sum,j)=>sum+j.size,0)>64*1024*1024)throw Error('Лимит исходников: 64 МиБ.');
 const bySize=new Map();for(const j of jobs){if(!bySize.has(j.size))bySize.set(j.size,[]);bySize.get(j.size).push(j)}
 const candidates=[...bySize.values()].filter(g=>g.length>1).flat(),groups=new Map();
 const skipped=[];
 let completed=0,hashed=0;
 if(cancel())throw Error('Проверка отменена.');
 progress(0,candidates.length,'hash');
 for(const j of candidates){
  if(cancel())throw Error('Проверка отменена.');
  let bytes;
  try{
   const data=await j.file.arrayBuffer();
   if(!(data instanceof ArrayBuffer)||data.byteLength!==j.size)throw Error('Размер файла изменился.');
   bytes=new Uint8Array(data);
  }catch(e){
   if(cancel())throw Error('Проверка отменена.');
   if(!skipReadErrors)throw e;
   skipped.push({file:j.name,fileIndex:j.index+1,reason:String(e?.message||e)});
   progress(++completed,candidates.length,'hash');continue;
  }
  if(cancel())throw Error('Проверка отменена.');
  const digest=await digestFor(j.file,bytes);hashed++;
  if(cancel())throw Error('Проверка отменена.');
  const key=j.size+':'+digest;
  if(!groups.has(key))groups.set(key,{sha256:digest,size:j.size,entries:[]});
  groups.get(key).entries.push(j);
  progress(++completed,candidates.length,'hash');
 }
 const duplicates=[];
 const verificationTotal=[...groups.values()].reduce((n,g)=>n+(g.entries.length>1?g.entries.length:0),0);
 let verified=0;
 if(cancel())throw Error('Проверка отменена.');
 if(verificationTotal)progress(0,verificationTotal,'verify');
 for(const group of groups.values()){
  if(group.entries.length<2)continue;
  if(cancel())throw Error('Проверка отменена.');
  const first=new Uint8Array(await group.entries[0].file.arrayBuffer());
  if(first.length!==group.size)throw Error('Размер файла изменился.');
  if(cancel())throw Error('Проверка отменена.');
  const confirmed=await digestFor(group.entries[0].file,first);
  if(confirmed!==group.sha256)throw Error('Содержимое файла изменилось. Повторите проверку.');
  if(cancel())throw Error('Проверка отменена.');
  progress(++verified,verificationTotal,'verify');
  for(const entry of group.entries.slice(1)){
   if(cancel())throw Error('Проверка отменена.');
   const bytes=new Uint8Array(await entry.file.arrayBuffer());
   if(cancel())throw Error('Проверка отменена.');
   if(!await sameBytes(bytes,first,cancel))throw Error('Файлы изменились или не совпадают побайтово.');
   progress(++verified,verificationTotal,'verify');
  }
  duplicates.push({sha256:group.sha256,size:group.size,files:group.entries.map(({index,name})=>({index,name}))});
 }
 if(cancel())throw Error('Проверка отменена.');
 return {checked:jobs.length,hashed,...(skipReadErrors?{skipped}:{}),duplicateGroups:duplicates.length,duplicateCopies:duplicates.reduce((n,g)=>n+g.files.length-1,0),duplicateBytes:duplicates.reduce((n,g)=>n+g.size*(g.files.length-1),0),groups:duplicates};
}
if(typeof module!=='undefined')module.exports={scanExactDuplicates};
