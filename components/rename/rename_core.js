'use strict';
const MAX_FILES=1000, MAX_BYTES=64*1024*1024, enc=new TextEncoder();
function validateName(s){
 if(typeof s!=='string'||!s.length||s.length>180||enc.encode(s).length>240||/[<>:"/\\|?*\x00-\x1f\x7f\u202a-\u202e\u2066-\u2069\uD800-\uDFFF]/u.test(s)||/^[ ]|[ .]$/.test(s)||s==='.'||s==='..'||/^(con|prn|aux|nul|com[0-9¹²³]|lpt[0-9¹²³]|conin\$|conout\$)(?:\.|$)/i.test(s))throw Error('Недопустимое имя: '+String(s).slice(0,100));
 const portable=s.normalize('NFKC');
 if(/[<>:"/\\|?*\x00-\x1f\x7f]/u.test(portable)||/^[ ]|[ .]$/.test(portable)||/^(con|prn|aux|nul|com[0-9]|lpt[0-9]|conin\$|conout\$)$/i.test(portable.split('.')[0].trimEnd()))throw Error('Непереносимое имя: '+s.slice(0,100));
 return s;
}
function plan(files,opt){
 if(!Array.isArray(files)||!files.length||files.length>MAX_FILES)throw Error('Выберите от 1 до 1000 файлов.');
 const {prefix='',suffix='',find='',replace='',number=false,start=1,width=3,lower=false}=opt;
 if([prefix,suffix,find,replace].some(x=>typeof x!=='string'||x.length>180)||!Number.isInteger(start)||start<0||start>999999||!Number.isInteger(width)||width<1||width>6)throw Error('Недопустимые параметры.');
 let total=0;const used=new Set();
 return files.map((f,i)=>{
  if(typeof f.name!=='string'||!f.name||f.name.length>1024||!Number.isSafeInteger(f.size)||f.size<0||(total+=f.size)>MAX_BYTES)throw Error('Лимит исходников: 64 МиБ, до 1000 файлов.');
  const dot=f.name.lastIndexOf('.');let stem=dot>0?f.name.slice(0,dot):f.name,ext=dot>0?f.name.slice(dot):'';
  if(find)stem=stem.split(find).join(replace);
  let name=(number?String(start+i).padStart(width,'0')+'_':'')+prefix+stem+suffix+ext;
  if(lower)name=name.toLowerCase();name=validateName(name.normalize('NFC'));
  const key=name.normalize('NFKC').toUpperCase();if(used.has(key))throw Error('Конфликт имён: '+name);used.add(key);
  return {source:f.name,name,size:f.size};
 });
}
const table=Uint32Array.from({length:256},(_,i)=>{let c=i;for(let j=0;j<8;j++)c=c&1?0xedb88320^(c>>>1):c>>>1;return c>>>0});
function crc32(bytes){let c=0xffffffff;for(let i=0;i<bytes.length;i++)c=table[(c^bytes[i])&255]^(c>>>8);return (c^0xffffffff)>>>0}
function record(size){const b=new Uint8Array(size),v=new DataView(b.buffer);return {b,u16:(i,x)=>v.setUint16(i,x,true),u32:(i,x)=>v.setUint32(i,x,true)}}
// STORE-only ZIP; files are read once, CRC32 checked by ordinary ZIP readers.
async function archive(files,entries,progress=()=>{}){
 if(files.length!==entries.length||!files.length||files.length>MAX_FILES)throw Error('Неверный список.');
 const used=new Set();let total=0;const jobs=[];
 for(let i=0;i<files.length;i++){const f=files[i],e=entries[i];validateName(e.name);const key=e.name.normalize('NFKC').toUpperCase();if(used.has(key)||e.source!==f.name||e.size!==f.size||!Number.isSafeInteger(f.size)||f.size<0||(total+=f.size)>MAX_BYTES)throw Error('Конфликт или изменённый список.');used.add(key);jobs.push({file:f,name:e.name,source:e.source,size:e.size})}
 const chunks=[],central=[];let offset=0,centralSize=0;
 for(let i=0;i<jobs.length;i++){
  const e=jobs[i],name=enc.encode(e.name),bytes=new Uint8Array(await e.file.arrayBuffer());if(bytes.length!==e.size)throw Error('Размер файла изменился: '+e.source);
  const crc=crc32(bytes),h=record(30),c=record(46);
  h.u32(0,0x04034b50);h.u16(4,20);h.u16(6,0x800);h.u16(12,33);h.u32(14,crc);h.u32(18,bytes.length);h.u32(22,bytes.length);h.u16(26,name.length);
  c.u32(0,0x02014b50);c.u16(4,20);c.u16(6,20);c.u16(8,0x800);c.u16(14,33);c.u32(16,crc);c.u32(20,bytes.length);c.u32(24,bytes.length);c.u16(28,name.length);c.u32(42,offset);
  chunks.push(h.b,name,bytes);central.push(c.b,name);offset+=30+name.length+bytes.length;centralSize+=46+name.length;progress(i+1,jobs.length);
 }
 const end=record(22);end.u32(0,0x06054b50);end.u16(8,jobs.length);end.u16(10,jobs.length);end.u32(12,centralSize);end.u32(16,offset);
 return new Blob([...chunks,...central,end.b],{type:'application/zip'});
}
if(typeof module!=='undefined')module.exports={plan,archive,crc32,validateName,MAX_BYTES,MAX_FILES};
