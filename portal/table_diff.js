'use strict';
// Exact text keys and cell comparisons; no coercion, formula execution or writes.
function compareNexusTables(before,after,keys){
 function validate(t){
  if(!t||!Array.isArray(t.h)||t.h.length<1||t.h.length>128||t.h.some(x=>typeof x!=='string'||!x.trim())||new Set(t.h).size!==t.h.length||!Array.isArray(t.rows)||t.rows.length<1||t.rows.length>20000||t.h.length*t.rows.length>250000)throw Error('Некорректная структура таблицы.');
  let budget=0;
  for(const row of t.rows){
   if(!Array.isArray(row)||row.length!==t.h.length||row.some(x=>typeof x!=='string'))throw Error('Некорректная строка.');
   for(const cell of row){budget+=cell.length;if(budget>2097152)throw Error('Превышен лимит текста таблицы.')}
  }
 }
 validate(before);validate(after);
 const header=before.h.slice();
 if(after.h.length!==header.length||header.some(x=>!after.h.includes(x)))throw Error('Наборы заголовков должны совпадать.');
 if(!Array.isArray(keys)||keys.length<1||keys.length>4||new Set(keys).size!==keys.length||keys.some(k=>!header.includes(k)))throw Error('Выберите от одного до четырёх уникальных ключевых столбцов.');
 const keyIndices=keys.map(k=>header.indexOf(k)),order=header.map(k=>after.h.indexOf(k));
 function index(rows,reorder,side){
  const map=new Map();
  for(let i=0;i<rows.length;i++){
   const row=reorder?order.map(j=>rows[i][j]):rows[i];
   const key=keyIndices.map(j=>row[j]);
   if(key.some(x=>!x.trim()))throw Error(side+': пустой ключ в строке '+(i+1)+'.');
   const id=JSON.stringify(key);
   if(map.has(id))throw Error(side+': повторный ключ в строках '+map.get(id).line+' и '+(i+1)+'.');
   map.set(id,{key,row,line:i+1});
  }
  return map;
 }
 const a=index(before.rows,false,'Прежняя таблица'),b=index(after.rows,true,'Новая таблица');
 const counts={added:0,removed:0,changed:0,same:0},rows=[];let budget=0;
 function add(record){
  budget+=JSON.stringify(record).length;
  if(budget>12*1024*1024)throw Error('Отчёт слишком велик. Разделите таблицы на части.');
  rows.push(record);
 }
 for(const [id,x] of a){
  const y=b.get(id);
  if(!y){counts.removed++;add({status:'removed',key:x.key,beforeLine:x.line,afterLine:null,before:x.row});continue}
  const changes=[];
  for(let j=0;j<header.length;j++)if(x.row[j]!==y.row[j])changes.push({column:j,before:x.row[j],after:y.row[j]});
  if(changes.length){counts.changed++;add({status:'changed',key:x.key,beforeLine:x.line,afterLine:y.line,changes})}else counts.same++;
 }
 for(const [id,y] of b)if(!a.has(id)){counts.added++;add({status:'added',key:y.key,beforeLine:null,afterLine:y.line,after:y.row})}
 return {version:1,kind:'nexus-table-diff',header,keys:keys.slice(),beforeRows:a.size,afterRows:b.size,counts,rows};
}
// Join by unique exact text keys. Preserve both sides' non-key fields;
// absent-side cells are null, distinct from an existing empty string.
function joinNexusTables(left,right,keys,mode='left'){
 if(!['inner','left','full'].includes(mode))throw Error('Неизвестный тип объединения.');
 function index(t,side){
  if(!t||!Array.isArray(t.h)||t.h.length<1||t.h.length>128||t.h.some(x=>typeof x!=='string'||!x.trim())||new Set(t.h).size!==t.h.length||!Array.isArray(t.rows)||!t.rows.length||t.rows.length>20000||t.h.length*t.rows.length>250000)throw Error('Некорректная структура таблицы.');
  if(!Array.isArray(keys)||keys.length<1||keys.length>4||new Set(keys).size!==keys.length||keys.some(k=>!t.h.includes(k)))throw Error('Выберите 1–4 общих ключевых столбца.');
  const indices=keys.map(k=>t.h.indexOf(k)),fields=t.h.map((_,i)=>i).filter(i=>!indices.includes(i)),map=new Map();let budget=0;
  for(let i=0;i<t.rows.length;i++){
   const row=t.rows[i];
   if(!Array.isArray(row)||row.length!==t.h.length||row.some(x=>typeof x!=='string'))throw Error('Некорректная строка.');
   for(const v of row){budget+=v.length;if(budget>2097152)throw Error('Превышен лимит текста таблицы.')}
   const key=indices.map(j=>row[j]);if(key.some(v=>!v.trim()))throw Error(side+': пустой ключ в строке '+(i+1)+'.');
   const id=JSON.stringify(key);if(map.has(id))throw Error(side+': повторный ключ в строках '+map.get(id).line+' и '+(i+1)+'.');
   map.set(id,{key,values:fields.map(j=>row[j]),line:i+1});
  }
  return {map,fields:fields.map(i=>t.h[i])};
 }
 const a=index(left,'Левая таблица'),b=index(right,'Правая таблица');
 const columns=keys.map(name=>({side:'key',name})).concat(a.fields.map(name=>({side:'left',name})),b.fields.map(name=>({side:'right',name})));
 const used=new Set();
 const header=columns.map(c=>{
  const base=(c.side==='key'?'Ключ: ':c.side==='left'?'A: ':'B: ')+c.name;let label=base,n=2;
  while(used.has(label))label=base+' ('+n+++')';used.add(label);return label;
 });
 const rows=[],provenance=[],counts={matched:0,leftOnly:0,rightOnly:0};let budget=0;
 function add(x,y){
  if((rows.length+1)*header.length>250000)throw Error('Результат превышает 250000 ячеек.');
  const row=(x||y).key.concat(x?x.values:Array(a.fields.length).fill(null),y?y.values:Array(b.fields.length).fill(null));
  budget+=JSON.stringify(row).length;if(budget>8*1024*1024)throw Error('Результат превышает лимит 8 МиБ текста.');
  rows.push(row);provenance.push({left:x?.line??null,right:y?.line??null});
 }
 for(const [id,x] of a.map){
  const y=b.map.get(id);
  if(y){counts.matched++;add(x,y)}
  else{counts.leftOnly++;if(mode!=='inner')add(x,null)}
 }
 for(const [id,y] of b.map)if(!a.map.has(id)){counts.rightOnly++;if(mode==='full')add(null,y)}
 return {version:1,kind:'nexus-table-join',mode,keys:keys.slice(),columns,header,counts,rows,provenance};
}
// CSV is deliberately blocked for potentially executable spreadsheet cells.
// JSON preserves null vs empty; CSV cannot represent that distinction.
function exportNexusJoinCSV(report){
 if(!report||report.kind!=='nexus-table-join'||!Array.isArray(report.header)||!Array.isArray(report.rows))throw Error('Нет результата объединения.');
 const risk=v=>/^[\s\uFEFF]*[=+\-@＝＋－＠]/u.test(v)||/^[\t\r\n]/.test(v);
 const parts=[];let units=0;
 for(const row of [report.header,...report.rows]){
  if(!Array.isArray(row)||row.length!==report.header.length||row.some(v=>v!==null&&typeof v!=='string'))throw Error('Некорректный результат.');
  if(row.some(v=>v!==null&&risk(v)))throw Error('CSV заблокирован: найдены значения, похожие на формулы. Используйте JSON.');
  const line=row.map(v=>'"'+(v??'').replace(/"/g,'""')+'"').join(',')+'\r\n';units+=line.length;if(units>8*1024*1024)throw Error('CSV превышает лимит результата.');parts.push(line);
 }
 return parts.join('');
}
if(typeof module!=='undefined')module.exports={compareNexusTables,joinNexusTables,exportNexusJoinCSV};
