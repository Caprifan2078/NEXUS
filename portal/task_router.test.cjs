'use strict';
const {routeNexusTask}=require('./task_router.js');
function runRouterTests(route){
 const samples=[
 ['Преобразуй CSV в JSON','convert'],['convert csv to json','convert'],['анализ таблицы','convert'],['переименовать файлы','rename'],['Rename 500 files','rename'],['найди дубликаты','duplicates'],['найти одинаковые файлы','duplicates'],['Find identical files','duplicates'],['проверить целостность','integrity'],['SHA-256','integrity'],['compare two text versions','textdiff'],['сравни два текста','textdiff'],['поиск фразы в документах','docsearch'],['найди слово в DOCX','docsearch'],['Find phrase in documents','docsearch'],['создай заметку','notes'],['open notebook','notes'],['ＮＯＴＥＳ','notes'],['найди дубликаты и создай заметку','ambiguous'],['сравнить текст и найти фразу','ambiguous'],['удали дубликаты','manual'],['do not rename files','manual'],["don't delete duplicate files",'manual'],['не ищи документы','manual'],['найди фразу в PDF','manual'],['convert XLSX to CSV','manual'],['найди файл','unknown'],['find a file','unknown'],['search inside documents','docsearch'],['поиск по документам','docsearch'],['очисти дубликаты','manual'],['удали все заметки','manual'],['переименуй файлы','rename'],['сортируй строки','textwork'],['нормализуй пробелы','textwork'],['count words','unknown'],['форматировать JSON','jsonwork'],['validate json','jsonwork'],['minify JSON','jsonwork'],['проверить регулярное выражение','regexwork'],['test regex','regexwork'],['анализ размера папки','inventory'],['folder size','inventory'],['инвентаризация файлов','inventory'],['привет','unknown'],['какая погода','unknown'],['','empty'],['...','empty'],['x'.repeat(301),'invalid'],[null,'invalid'],['<img src=x onerror=alert(1)>','unknown']
 ];
 function check(ok,msg){if(!ok)throw Error(msg)}
 for(const [input,want] of samples){const r=route(input);check((r.status==='match'?r.tools[0].id:r.status)===want,JSON.stringify({input,want,r}));check(r.tools.every(x=>['convert','rename','duplicates','integrity','textdiff','docsearch','notes','textwork','jsonwork','regexwork','inventory'].includes(x.id)),'unexpected route')}
 const tokens=['найти','файл','дубликаты','заметки','удали','не','сравнить','текст','csv','переименовать','💣','pdf','xyz'];
 let n=0;
 for(const a of tokens)for(const b of tokens)for(const c of tokens){const input=[a,b,c].join(' '),r=route(input);check(JSON.stringify(r)===JSON.stringify(route(input)),'non deterministic');check(new Set(r.tools.map(x=>x.id)).size===r.tools.length,'duplicate routes');if(['удали','не'].some(x=>[a,b,c].includes(x)))check(r.tools.length===0,'unsafe suggestion');n++}
 return {examples:samples.length,combinations:n};
}
console.log('PASS task routing',runRouterTests(routeNexusTask));

for(const [query,caps,want] of [["найди фразу в PDF",{},"manual"],["найди фразу в PDF",{"pdf":true},"docsearch"],["search inside pdf",{"pdf":true},"docsearch"],["convert PDF to CSV",{"pdf":true},"manual"],["OCR PDF",{"pdf":true},"unknown"]]){const result=routeNexusTask(query,caps);if((result.status==='match'?result.tools[0].id:result.status)!==want)throw Error('PDF capability routing: '+query)}
