'use strict';
// A user-selected file, never an implicit overwrite or a browser-storage promise.
async function saveVerifiedNotebookFile(book,picker){
 const payload=JSON.stringify(validateNotebook(book));
 const handle=await picker({suggestedName:'nexus-notes.json',types:[{description:'NEXUS JSON',accept:{'application/json':['.json']}}]});
 if(!handle||handle.kind!=='file')throw Error('Не выбран файл.');
 const writable=await handle.createWritable();
 try{
  await writable.write(new Blob([payload],{type:'application/json'}));
  await writable.close();
 }catch(e){try{await writable.abort()}catch(_){}throw e}
 const saved=await handle.getFile(),expected=new TextEncoder().encode(payload);
 if(saved.size!==expected.length)throw Error('Размер записанного файла не совпадает. Скачайте резервную копию.');
 const got=new Uint8Array(await saved.arrayBuffer());
 if(got.length!==expected.length||!got.every((b,i)=>b===expected[i]))throw Error('Содержимое записанного файла не совпадает. Скачайте резервную копию.');
 return {name:handle.name||saved.name,bytes:expected.length};
}
if(typeof module!=='undefined')module.exports={saveVerifiedNotebookFile};
