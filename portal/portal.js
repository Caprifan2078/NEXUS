'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 let result=null,entries=null,selected=[],busy=false,readGeneration=0;
 function table(target,head,rows){
  const root=$(target);root.replaceChildren();if(!rows.length)return;
  const t=document.createElement('table'),h=document.createElement('tr');
  for(const name of head){const c=document.createElement('th');c.scope='col';c.textContent=name;h.append(c)}
  const thead=document.createElement('thead');thead.append(h);t.append(thead);
  const tbody=document.createElement('tbody');
  for(const row of rows){const tr=document.createElement('tr');for(const value of row){const c=document.createElement('td');c.textContent=String(value);tr.append(c)}tbody.append(tr)}
  t.append(tbody);root.append(t);
 }
 function download(blob,name){const url=URL.createObjectURL(blob),a=document.createElement('a');a.href=url;a.download=name;document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(url),2000)}
 function invalidate(){result=null;$('saveTable').disabled=true;$('result').value='';$('quality').replaceChildren()}
 for(const id of ['source','from','to','allow'])$(id).addEventListener('input',()=>{readGeneration++;invalidate();$('convertStatus').textContent='Данные изменились. Выполните конвертацию.'});
 $('tableFile').addEventListener('change',async()=>{
  const f=$('tableFile').files[0],gen=++readGeneration;invalidate();$('source').value='';if(!f)return;
  try{if(f.size>2*1024*1024)throw Error('Лимит 2 МиБ');const text=new TextDecoder('utf-8',{fatal:true}).decode(await f.arrayBuffer());if(gen!==readGeneration)return;$('source').value=text;$('convertStatus').textContent='Файл открыт.'}
  catch(e){if(gen===readGeneration)$('convertStatus').textContent=e.message}
 });
 $('convertBtn').onclick=()=>{invalidate();try{
  const to=$('to').value;result={...convert($('source').value,$('from').value,to,$('allow').checked),to};
  $('result').value=result.text;$('convertStatus').textContent=result.rows+' строк · '+result.cols+' столбцов · '+result.bytes+' байт';
  table('quality',['Столбец','Пустые','Непустые','Похожи на формулы','Различные'],result.columnStats.map(c=>[c.name,c.blank,c.nonBlank,c.formulaLike,c.distinctAtLeast+(c.distinctCapped?'+':'')]));
  $('saveTable').disabled=false;
 }catch(e){$('convertStatus').textContent=e.message}};
 $('saveTable').onclick=()=>{if(result)download(new Blob([result.text],{type:'text/plain;charset=utf-8'}),'nexus-table.'+(result.to==='scsv'?'csv':result.to))};
 const opts=['prefix','suffix','find','replace','number','lower'];
 function resetRename(){entries=null;$('zipBtn').disabled=true;$('renameRows').replaceChildren();$('renameStatus').textContent='Проверьте список.'}
 for(const id of ['files',...opts])$(id).addEventListener('input',resetRename);
 $('preview').onclick=()=>{if(busy)return;resetRename();try{
  selected=Array.from($('files').files);const o={};for(const id of opts)o[id]=['number','lower'].includes(id)?$(id).checked:$(id).value;
  entries=plan(selected,o);table('renameRows',['Исходник','Копия','Байт'],entries.slice(0,200).map(x=>[x.source,x.name,x.size]));
  $('renameStatus').textContent=entries.length+' файлов проверено. Показано '+Math.min(entries.length,200)+'.';$('zipBtn').disabled=false;
 }catch(e){$('renameStatus').textContent=e.message}};
 $('zipBtn').onclick=async()=>{if(busy||!entries)return;busy=true;const snapshot=entries,files=selected;for(const id of ['files',...opts,'preview','zipBtn'])$(id).disabled=true;
  try{const blob=await archive(files,snapshot,(n,total)=>{$('renameStatus').textContent='Архив: '+n+'/'+total});download(blob,'nexus-copies.zip');$('renameStatus').textContent='ZIP создан. Оригиналы не изменены.'}
  catch(e){$('renameStatus').textContent=e.message}
  finally{busy=false;for(const id of ['files',...opts,'preview'])$(id).disabled=false;$('zipBtn').disabled=!entries}
 };
 let dupResult=null,dupBusy=false,dupGeneration=0;
 function clearDuplicates(){dupResult=null;$('dupSave').disabled=true;$('dupRows').replaceChildren()}
 $('dupFiles').onchange=()=>{dupGeneration++;clearDuplicates();$('dupStatus').textContent='Выбор изменился.'};
 $('dupCancel').onclick=()=>{dupGeneration++;$('dupStatus').textContent='Отмена…'};
 $('dupScan').onclick=async()=>{
  if(dupBusy)return;
  clearDuplicates();dupBusy=true;const generation=++dupGeneration;
  $('dupScan').disabled=true;$('dupCancel').disabled=false;$('dupFiles').disabled=true;
  const current=()=>generation===dupGeneration;
  try{
   $('dupStatus').textContent='Проверка файлов…';
   const report=await scanExactDuplicates(Array.from($('dupFiles').files),(n,total)=>{if(current())$('dupStatus').textContent='SHA-256: '+n+'/'+total},()=>!current());
   if(!current())return;
   dupResult=report;
   $('dupStatus').textContent=report.checked+' файлов · '+report.duplicateGroups+' групп · '+report.duplicateCopies+' лишних копий · '+report.duplicateBytes+' байт';
   table('dupRows',['Группа','Файл','Размер'],report.groups.flatMap((g,i)=>g.files.map(f=>[i+1,f.name,g.size])));
   $('dupSave').disabled=false;
  }catch(e){if(current())$('dupStatus').textContent=e.message}
  finally{dupBusy=false;$('dupScan').disabled=false;$('dupCancel').disabled=true;$('dupFiles').disabled=false;if(!current())$('dupStatus').textContent='Проверка отменена.'}
 };
 $('dupSave').onclick=()=>{if(dupResult)download(new Blob([JSON.stringify(dupResult,null,2)],{type:'application/json'}),'nexus-duplicates.json')};
})();