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
if(typeof module!=='undefined')module.exports={compareNexusTables};
