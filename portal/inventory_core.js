'use strict';
// Metadata-only inventory: never read, hash, open, modify or delete file contents.
const INVENTORY_LIMIT=10000;
function inventoryCompare(a,b){return a<b?-1:a>b?1:0}
function inventoryExtension(name){
 const dot=name.lastIndexOf('.');
 return dot>0&&dot<name.length-1?name.slice(dot+1).toLowerCase():'';
}
function inventoryFiles(files,mode='folder'){
 if(!Array.isArray(files)||files.length<1||files.length>INVENTORY_LIMIT||!['folder','files'].includes(mode))throw Error('Выберите от 1 до 10000 файлов.');
 const rows=[],extensions=new Map(),folders=new Map(),seen=new Set();let total=0,pathUnits=0,root=null,empty=0;
 function add(map,key,size){
  const v=map.get(key)||{name:key,count:0,bytes:0};v.count++;v.bytes+=size;map.set(key,v)
 }
 for(const f of files){
  if(!f||typeof f.name!=='string'||!f.name||!Number.isSafeInteger(f.size)||f.size<0||!Number.isSafeInteger(f.lastModified)||f.lastModified<0)throw Error('Некорректные метаданные файла.');
  if(mode==='files'&&f.webkitRelativePath)throw Error('Для относительных путей выберите режим папки.');
  const path=mode==='folder'?f.webkitRelativePath:f.name;
  if(typeof path!=='string'||!path||path.length>4096||/[\x00-\x1f\x7f\\]/.test(path))throw Error('Некорректный относительный путь.');
  const parts=path.split('/');
  if(parts.some(p=>!p||p==='.'||p==='..')||/^[A-Za-z]:/.test(parts[0])||parts.at(-1)!==f.name||(mode==='folder'?parts.length<2:parts.length!==1))throw Error('Некорректная структура пути.');
  if(mode==='folder'){if(root===null)root=parts[0];if(parts[0]!==root)throw Error('Выберите одну корневую папку.')}
  if(seen.has(path))throw Error('Повторяющийся путь. Выберите папку вместо отдельных одноимённых файлов.');
  seen.add(path);pathUnits+=path.length;if(pathUnits>2000000)throw Error('Суммарная длина путей превышает лимит.');
  total+=f.size;if(!Number.isSafeInteger(total))throw Error('Суммарный размер превышает безопасную точность.');
  if(!f.size)empty++;
  const extension=inventoryExtension(f.name);
  const folder=mode==='folder'&&parts.length>2?parts[1]:'';
  add(extensions,extension,f.size);add(folders,folder,f.size);
  rows.push({path,bytes:f.size,extension,lastModified:f.lastModified});
 }
 const order=(a,b)=>b.bytes-a.bytes||inventoryCompare(a.name,b.name);
 rows.sort((a,b)=>b.bytes-a.bytes||inventoryCompare(a.path,b.path));
 return {version:1,mode,root,count:rows.length,bytes:total,empty,extensions:[...extensions.values()].sort(order),folders:[...folders.values()].sort(order),files:rows};
}
if(typeof module!=='undefined')module.exports={inventoryFiles,inventoryExtension,INVENTORY_LIMIT};
