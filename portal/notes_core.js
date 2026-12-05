'use strict';
// A portable plaintext notebook. No browser storage or remote synchronization.
const NOTE_LIMITS=Object.freeze({count:200,title:120,body:20000,bytes:2*1024*1024});
function validateNotebook(value){
 const l=NOTE_LIMITS;
 if(!value||value.version!==1||!Array.isArray(value.notes)||value.notes.length>l.count)throw Error('Неверный формат или больше 200 заметок.');
 const seen=new Set(),notes=[];
 for(const n of value.notes){
  if(!n||typeof n.id!=='string'||!/^[a-zA-Z0-9_-]{1,80}$/.test(n.id)||seen.has(n.id)||typeof n.title!=='string'||!n.title.trim()||n.title.length>l.title||typeof n.body!=='string'||n.body.length>l.body)throw Error('Некорректная заметка или повторяющийся ID.');
  seen.add(n.id);notes.push({id:n.id,title:n.title,body:n.body});
 }
 const result={version:1,notes};
 if(new TextEncoder().encode(JSON.stringify(result)).length>l.bytes)throw Error('Лимит блокнота: 2 МиБ.');
 return result;
}
function mergeNotebooks(existing,incoming,{skipConflicts=false}={}){
 const a=validateNotebook(existing),b=validateNotebook(incoming),byId=new Map(a.notes.map(n=>[n.id,n]));
 let added=0,unchanged=0;const conflicts=[];
 for(const n of b.notes){
  const previous=byId.get(n.id);
  if(!previous){byId.set(n.id,n);added++;continue}
  if(previous.title===n.title&&previous.body===n.body){unchanged++;continue}
  if(skipConflicts!==true)throw Error('Конфликт ID: импорт отменён, текущие заметки не изменены.');
  conflicts.push({id:n.id,existingTitle:previous.title,incomingTitle:n.title});
 }
 return {book:validateNotebook({version:1,notes:[...byId.values()]}),added,unchanged,conflicts};
}
function writeNotebookNote(book,n){
 const old=validateNotebook(book);const note=validateNotebook({version:1,notes:[n]}).notes[0];
 const index=old.notes.findIndex(x=>x.id===note.id);
 if(index<0)old.notes.push(note);else old.notes[index]=note;
 return validateNotebook(old);
}
function filterNotebook(book,query){
 const q=query.toLowerCase();return book.notes.filter(n=>n.title.toLowerCase().includes(q)||n.body.toLowerCase().includes(q));
}
// Reports are editable summaries, not substitutes for the full JSON evidence.
function reportNotebookDraft(kind,report){
 let title,summary,rows,render;
 if(kind==='diff'){
  title='Сравнение версий текста';
  summary='Добавлено: '+report.added+'; удалено: '+report.removed+'; без изменений: '+report.unchanged;
  rows=report.rows.filter(r=>r.kind!=='same');
  render=r=>(r.kind==='added'?'+ ':'− ')+(r.before??r.after)+': '+JSON.stringify(r.text);
 }else if(kind==='duplicates'){
  title='Проверка дубликатов';
  summary='Проверено: '+report.checked+'; групп: '+report.duplicateGroups+'; лишних копий: '+report.duplicateCopies+'; байт: '+report.duplicateBytes;
  rows=report.groups.flatMap((g,i)=>g.files.map(f=>({group:i+1,size:g.size,name:f.name,index:f.index})));
  render=r=>'Группа '+r.group+' · '+r.size+' байт · выбор №'+(r.index+1)+': '+JSON.stringify(r.name);
 }else if(kind==='integrity'){
  title='Проверка целостности';
  const c=report.counts;
  summary='Совпадает: '+c.match+'; изменено: '+c.changed+'; новых: '+c.new+'; отсутствует: '+c.missing+'; вычислено: '+c.hashed;
  rows=report.rows;
  const labels={match:'Совпадает',changed:'Изменён',new:'Новый',missing:'Отсутствует',hashed:'Вычислено'};
  render=r=>labels[r.status]+' · '+JSON.stringify(r.name)+' · '+r.size+' байт · '+r.sha256;
 }else if(kind==='search'){
  title='Поиск по документам';
  summary='Запрос: '+JSON.stringify(report.query)+'; регистр: '+(report.caseSensitive?'учитывается':'не учитывается')+'\nПроверено: '+report.checked+'; совпадающих строк: '+report.matchedLines+'; фрагментов в JSON: '+report.shown+'; пропущено файлов: '+report.skipped.length+(report.truncated?' (фрагменты ограничены 500 строками)':'');
  rows=[...report.skipped.map(r=>({...r,failed:true})),...report.fileStats];
  render=r=>'Выбор №'+r.fileIndex+' · '+JSON.stringify(r.file)+' · '+(r.failed?'Пропущен: '+JSON.stringify(r.reason):'совпадений: '+r.matchedLines+'; фрагментов: '+r.shown);
 }else if(kind==='quality'){
  title='Качество таблицы';
  summary='Формат выхода: '+report.to+'; строк: '+report.rows+'; столбцов: '+report.cols+'; байт результата: '+report.bytes+'; полей, похожих на формулы (данные): '+report.columnStats.reduce((n,c)=>n+c.formulaLike,0);
  rows=report.columnStats;
  render=r=>JSON.stringify(r.name)+' · пустых: '+r.blank+'; непустых: '+r.nonBlank+'; похожих на формулы: '+r.formulaLike+'; различных: '+r.distinctAtLeast+(r.distinctCapped?'+':'')+'; макс. длина: '+r.maxLength;
 }else throw Error('Неизвестный вид отчёта.');
 const header=title+'\n'+summary+'\nСводка, не полный отчёт. Для проверки используйте исходный JSON.\n';
 let body=header,shown=0;
 for(const row of rows){
  if(shown>=100)break;
  const line=render(row)+'\n';
  if(body.length+line.length>NOTE_LIMITS.body-200)break;
  body+=line;shown++;
 }
 body+='\nПоказано записей: '+shown+' из '+rows.length+'.';
 if(shown<rows.length)body+=' Остальные записи см. в полном отчёте.';
 return {title,body};
}
if(typeof module!=='undefined')module.exports={NOTE_LIMITS,validateNotebook,mergeNotebooks,writeNotebookNote,filterNotebook,reportNotebookDraft};
