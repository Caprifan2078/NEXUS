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
function mergeNotebooks(existing,incoming){
 const a=validateNotebook(existing),b=validateNotebook(incoming),byId=new Map(a.notes.map(n=>[n.id,n]));
 let added=0;
 for(const n of b.notes){const previous=byId.get(n.id);if(previous){if(previous.title!==n.title||previous.body!==n.body)throw Error('Конфликт ID: импорт отменён, текущие заметки не изменены.')}else{byId.set(n.id,n);added++}}
 return {book:validateNotebook({version:1,notes:[...byId.values()]}),added};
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
// Fit UTF-16 limits without breaking a surrogate pair; mark all truncation.
function clipNoteText(text,limit,suffix='…'){
 if(text.length<=limit)return text;
 if(suffix.length>limit)return '';
 let end=limit-suffix.length;
 if(end>0&&/[\uD800-\uDBFF]/.test(text[end-1]))end--;
 return text.slice(0,end)+suffix;
}
function buildAINoteDraft(model,question,answer,context){
 if(typeof model!=='string'||!model.trim()||model.length>128||typeof question!=='string'||!question.trim()||question.length>8000||typeof answer!=='string'||!answer.trim())throw Error('Некорректный ответ ИИ.');
 if(context!==undefined&&(typeof context!=='string'||!context.trim()||context.length>8000))throw Error('Некорректный контекст ИИ.');
 const prefix='Модель: '+model+'\nВопрос: '+question+(context===undefined?'':'\n\nОтправленный контекст (снимок):\n'+context)+'\n\nОтвет (не проверен):\n';
 const body=prefix+clipNoteText(answer,NOTE_LIMITS.body-prefix.length,'\n[Ответ сокращён для заметки.]');
 return {title:clipNoteText('Ответ ИИ: '+question,NOTE_LIMITS.title),body};
}
if(typeof module!=='undefined')module.exports={NOTE_LIMITS,validateNotebook,mergeNotebooks,writeNotebookNote,filterNotebook,buildAINoteDraft};
