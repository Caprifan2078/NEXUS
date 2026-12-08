'use strict';
// A bounded, local-only checksum manifest, never mutates files.
function validateIntegrityManifest(raw){
 const value=typeof raw==='string'?JSON.parse(raw):raw;
 if(!value||value.schema!=='nexus-sha256-v1'||!Array.isArray(value.files)||value.files.length<1||value.files.length>1000)throw Error('Неверный формат отчёта.');
 const seen=new Set(),out=[];
 for(const item of value.files){
  if(!item||typeof item.name!=='string'||!item.name||item.name.length>1024||seen.has(item.name)||!Number.isSafeInteger(item.size)||item.size<0||typeof item.sha256!=='string'||!/^[a-f0-9]{64}$/.test(item.sha256))throw Error('Неверная или повторяющаяся запись отчёта.');
  seen.add(item.name);out.push({name:item.name,size:item.size,sha256:item.sha256});
 }
 return out;
}
// Only a workflow-owned immutable capture may supply a cached digest.
async function calculateIntegrity(files,expected=null,progress=()=>{},cancel=()=>false,digestFor=async(_file,bytes)=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),b=>b.toString(16).padStart(2,'0')).join(''),skipReadErrors=false){
 if(!Array.isArray(files)||(files.length<1&&expected===null)||files.length>1000)throw Error('Выберите от 1 до 1000 файлов.');
 if(files.length&&!globalThis.crypto?.subtle)throw Error('SHA-256 недоступен в этом браузере.');
 const seen=new Set();let total=0;
 for(const f of files){if(typeof f.name!=='string'||!f.name||f.name.length>1024||seen.has(f.name)||!Number.isSafeInteger(f.size)||f.size<0)throw Error('Имена файлов должны быть уникальными; проверьте выбор.');seen.add(f.name);total+=f.size;if(total>64*1024*1024)throw Error('Лимит исходников: 64 МиБ.')}
 const target=expected===null?null:new Map(validateIntegrityManifest(expected).map(x=>[x.name,x]));
 const rows=[],skipped=[],manifest={schema:'nexus-sha256-v1',files:[]};
 let completed=0;
 for(const [index,f] of files.entries()){
  if(cancel())throw Error('Проверка отменена.');
  let bytes;
  try{
   bytes=await f.arrayBuffer();
   if(!(bytes instanceof ArrayBuffer)||bytes.byteLength!==f.size)throw Error('Размер файла изменился.');
  }catch(e){
   if(cancel())throw Error('Проверка отменена.');
   if(!skipReadErrors||target)throw e;
   skipped.push({file:f.name,fileIndex:index+1,reason:String(e.message||e)});
   progress(++completed,files.length);continue;
  }
  if(cancel())throw Error('Проверка отменена.');
  const sha256=await digestFor(f,bytes);
  if(cancel())throw Error('Проверка отменена.');
  const entry={name:f.name,size:f.size,sha256};manifest.files.push(entry);
  const old=target?.get(f.name);rows.push({...entry,status:target?(old?(old.size===f.size&&old.sha256===sha256?'match':'changed'):'new'):'hashed'});
  progress(++completed,files.length);
 }
 if(target)for(const [name,item] of target)if(!seen.has(name))rows.push({...item,status:'missing'});
 if(cancel())throw Error('Проверка отменена.');
 return {manifest,rows,...(skipReadErrors?{skipped}:{}),counts:Object.fromEntries(['match','changed','new','missing','hashed'].map(k=>[k,rows.filter(r=>r.status===k).length]))};
}
if(typeof module!=='undefined')module.exports={calculateIntegrity,validateIntegrityManifest};
