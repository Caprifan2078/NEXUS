'use strict';
if(typeof module!=='undefined'){ /* Node dependency loaded below. */ }
const snapshotInventory=typeof module!=='undefined'?require('./inventory_core.js').inventoryFiles:inventoryFiles;
const snapshotOrder=(a,b)=>a<b?-1:a>b?1:0;
// Reconstruct inventory from validated file metadata. Never trust reported totals.
const SNAPSHOT_MAX_BYTES=16*1024*1024;
function validateInventorySnapshot(s){
 if(!s||s.version!==1||!['folder','files'].includes(s.mode)||!Array.isArray(s.files)||s.files.length<1||s.files.length>10000)throw Error('Некорректный снимок NEXUS.');
 const records=s.files.map(f=>{
  if(!f||typeof f.path!=='string')throw Error('Некорректная запись снимка.');
  return {name:f.path.split('/').at(-1),webkitRelativePath:s.mode==='folder'?f.path:'',size:f.bytes,lastModified:f.lastModified};
 });
 const rebuilt=snapshotInventory(records,s.mode);
 if(rebuilt.root!==s.root||rebuilt.count!==s.count||rebuilt.bytes!==s.bytes||rebuilt.empty!==s.empty)throw Error('Метаданные снимка не совпадают с итогами.');
 if(s.mode==='files'&&s.files.some(f=>f.path.includes('/')))throw Error('Некорректный путь отдельного файла.');
 return rebuilt;
}
function compareInventorySnapshots(before,after){
 const a=validateInventorySnapshot(before),b=validateInventorySnapshot(after);
 if(a.mode!==b.mode||a.root!==b.root)throw Error('Снимки должны относиться к одному режиму и имени корневой папки.');
 const old=new Map(a.files.map(f=>[f.path,f])),now=new Map(b.files.map(f=>[f.path,f]));
 const rows=[],counts={added:0,removed:0,size:0,time:0,same:0};
 for(const path of [...new Set([...old.keys(),...now.keys()])].sort(snapshotOrder)){
  const x=old.get(path),y=now.get(path);
  const status=!x?'added':!y?'removed':x.bytes!==y.bytes?'size':x.lastModified!==y.lastModified?'time':'same';
  counts[status]++;
  if(status!=='same')rows.push({path,status,beforeBytes:x?.bytes??null,afterBytes:y?.bytes??null,beforeModified:x?.lastModified??null,afterModified:y?.lastModified??null});
 }
 return {version:1,kind:'nexus-inventory-diff',mode:a.mode,root:a.root,counts,beforeBytes:a.bytes,afterBytes:b.bytes,deltaBytes:b.bytes-a.bytes,rows};
}
if(typeof module!=='undefined')module.exports={compareInventorySnapshots,validateInventorySnapshot,SNAPSHOT_MAX_BYTES};
