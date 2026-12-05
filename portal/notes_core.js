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
if(typeof module!=='undefined')module.exports={NOTE_LIMITS,validateNotebook,mergeNotebooks,writeNotebookNote,filterNotebook};
