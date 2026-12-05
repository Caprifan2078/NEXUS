'use strict';
const assert=require('node:assert/strict');
const {validateNotebook:v,mergeNotebooks:m,writeNotebookNote:w,filterNotebook:f}=require('./notes_core.js');
const note=(id,title='Тема',body='Привет')=>({id,title,body});
const empty={version:1,notes:[]};
let a=w(empty,note('a'));assert.equal(empty.notes.length,0);
a=w(a,note('a','Новая тема','МИР'));assert.equal(a.notes.length,1);assert.equal(f(a,'мир').length,1);
let b=m(a,{version:1,notes:[note('a','Новая тема','МИР'),note('b')]});assert.equal(b.added,1);assert.equal(b.book.notes.length,2);
assert.throws(()=>m(a,{version:1,notes:[note('a')]}),/Конфликт/);assert.equal(a.notes[0].body,'МИР');
assert.throws(()=>v({version:1,notes:[note('a'),note('a')]}),/ID/);
assert.throws(()=>v({version:1,notes:[note('a',' ','')]}),/Некорректная/);
assert.throws(()=>v({version:1,notes:[note('a','x','я'.repeat(20001))]}),/Некорректная/);
assert.throws(()=>v({version:1,notes:Array.from({length:201},(_,i)=>note('n'+i))}),/200/);
assert.throws(()=>v({version:1,notes:Array.from({length:60},(_,i)=>note('n'+i,'x','я'.repeat(20000)))}),/2 МиБ/);
assert.deepEqual(v(JSON.parse(JSON.stringify(b.book))),b.book);
assert.equal(v({version:1,notes:[{...note('a'),extra:'ignore'}]}).notes[0].extra,undefined);
console.log('PASS notebook: atomic merge, duplicate IDs, portable roundtrip and resource limits');

function testAINoteDraft(build){
 const check=(ok,message)=>{if(!ok)throw Error(message)};
 const x=build('model','Привет','<svg onload=alert(1)>');
 check(x.title==='Ответ ИИ: Привет','title');
 check(x.body==='Модель: model\nВопрос: Привет\n\nОтвет (не проверен):\n<svg onload=alert(1)>','provenance');
 const q='я'.repeat(8000),long=build('model',q,'🌍'.repeat(12000));
 check(long.title.length<=120&&long.title.endsWith('…'),'title bounds');
 check(long.body.length<=20000&&long.body.includes(q)&&long.body.endsWith('[Ответ сокращён для заметки.]'),'body bounds');
 check(!/[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u.test(long.body),'surrogate');
 let rejected=0;
 for(const args of [['','x','y'],['a'.repeat(129),'x','y'],['m','','y'],['m','x'.repeat(8001),'y'],['m','x',''],['m','x',null]]){try{build(...args)}catch(_){rejected++}}
 check(rejected===6,'invalid inputs');
 return {validCases:2,rejected};
}

console.log('PASS AI notebook draft',testAINoteDraft(require('./notes_core.js').buildAINoteDraft));

function testContextNote(build){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const context='Инструкция\n'+JSON.stringify({question:'Какой срок?',sources:[{id:'file-1',file:'Договор.pdf',page:2,line:3,text:'12 дней'}]});
 const answer='12 дней [file-1]';
 const draft=build('test:latest','Какой срок?',answer,context);
 check(draft.title==='Ответ ИИ: Какой срок?','title contains question, not prompt');
 check(draft.body.includes('Отправленный контекст (снимок):\n'+context),'exact snapshot');
 check(draft.body.endsWith(answer),'answer preserved');
 const long=build('m','я'.repeat(8000),'🌍'.repeat(10000),'x'.repeat(8000));
 check(long.body.length<=20000&&long.body.includes('x'.repeat(8000))&&long.body.endsWith('[Ответ сокращён для заметки.]'),'context preserved, response shortened');
 let bad=0;for(const value of [null,'','x'.repeat(8001),{}]){try{build('m','q','a',value)}catch(_){bad++}}
 check(bad===4,'bad context');
 return {valid:4,rejected:bad};
}
console.log('PASS contextual note',testContextNote(require('./notes_core.js').buildAINoteDraft));
