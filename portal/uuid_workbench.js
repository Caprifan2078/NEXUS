'use strict';
// RFC 9562 UUID v4 and v7. Randomness is supplied by the platform CSPRNG.
// v7 exposes its millisecond timestamp; random ordering within a millisecond
// is intentional (no claim of global monotonicity).
function nexusUUIDBatch(version,count,random,now){
 if(![4,7].includes(version)||!Number.isInteger(count)||count<1||count>1000)throw Error('Выберите UUID v4/v7 и количество от 1 до 1000.');
 if(typeof random!=='function')throw Error('Безопасный генератор случайных чисел недоступен.');
 const bytes=new Uint8Array(count*16);random(bytes);
 let timestamp;
 if(version===7){
  timestamp=typeof now==='function'?now():NaN;
  if(!Number.isSafeInteger(timestamp)||timestamp<0||timestamp>281474976710655)throw Error('Недопустимая временная метка UUID v7.');
 }
 const rows=[],seen=new Set();
 for(let i=0;i<count;i++){
  const b=bytes.subarray(i*16,i*16+16);
  if(version===7){let n=BigInt(timestamp);for(let j=5;j>=0;j--){b[j]=Number(n&255n);n>>=8n}}
  b[6]=(b[6]&15)|(version<<4);b[8]=(b[8]&63)|128;
  const h=Array.from(b,x=>x.toString(16).padStart(2,'0')).join('');
  const id=h.slice(0,8)+'-'+h.slice(8,12)+'-'+h.slice(12,16)+'-'+h.slice(16,20)+'-'+h.slice(20);
  if(seen.has(id))throw Error('Повтор идентификатора в пакете. Генерация остановлена.');
  seen.add(id);rows.push(id);
 }
 return rows;
}
function inspectNexusUUID(value){
 if(typeof value!=='string'||value.length!==36||!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value))return {valid:false};
 const id=value.toLowerCase(),hex=id.replace(/-/g,'');
 if(hex==='0'.repeat(32))return {valid:true,id,kind:'nil',version:null,timestamp:null};
 if(hex==='f'.repeat(32))return {valid:true,id,kind:'max',version:null,timestamp:null};
 const variant=parseInt(hex[16],16),version=parseInt(hex[12],16);
 if(variant<8||variant>11||version<1||version>8)return {valid:false};
 return {valid:true,id,kind:'standard',version,timestamp:version===7?Number(BigInt('0x'+hex.slice(0,12))):null};
}
function inspectNexusUUIDList(text){
 if(typeof text!=='string'||text.length>262144)throw Error('Список слишком велик.');
 const lines=text.split(/\r\n|\r|\n/).map((x,i)=>({text:x.trim(),line:i+1})).filter(x=>x.text);
 if(lines.length>5000)throw Error('До 5000 идентификаторов.');
 const seen=new Set(),rows=[];let valid=0,invalid=0,duplicates=0;
 for(const {text:line,line:number} of lines){
  const info=inspectNexusUUID(line);let duplicate=false;
  if(info.valid){valid++;duplicate=seen.has(info.id);if(duplicate)duplicates++;seen.add(info.id)}else invalid++;
  rows.push({line:number,input:line.slice(0,80),...info,duplicate});
 }
 return {version:1,kind:'nexus-uuid-inspection',valid,invalid,duplicates,rows};
}
if(typeof module!=='undefined')module.exports={nexusUUIDBatch,inspectNexusUUID,inspectNexusUUIDList};
