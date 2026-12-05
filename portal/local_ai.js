'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const token=document.querySelector('meta[name="nexus-local-token"]').content;
 const status=$('aiStatus'),answer=$('aiAnswer'),suggestion=$('aiSuggestion'),model=$('aiModel'),question=$('aiQuestion');
 const labels={convert:'Таблицы',rename:'Переименование',duplicates:'Дубликаты',integrity:'Проверка файлов',textdiff:'Сравнение текста',docsearch:'Поиск по документам',notes:'Заметки',textwork:'Обработка текста',jsonwork:'JSON',regexwork:'Регулярные выражения',inventory:'Анализ папок',snapshotdiff:'Сравнение снимков',encoding:'Кодирование',tableprofile:'Качество данных',decimalcalc:'Точный калькулятор',tablediff:'Сравнение и объединение таблиц',datecalc:'Даты и сроки',uuidwork:'UUID',colorwork:'Цвет и контраст',imagework:'Изображения'};
 let active=null,lastAnswer=null,knowledge=[],documentSources=[],preparedContext=null,browsePage=null,browsePages=0,semanticBatch=null,semanticResultKey='',fullScanActive=false;
 const semanticModel=$('semanticModel');
 function invalidateSemantic(){semanticResultKey='';$('semanticResults').replaceChildren();}
 const knowledgeStatus=$('knowledgeStatus'),knowledgeRoot=$('knowledgeResults');
 const docRoot=$('documentContext');
 const selectedKnowledge=()=>[...knowledge.filter((_,i)=>knowledgeRoot.querySelectorAll('input')[i]?.checked),...documentSources.filter((_,i)=>docRoot.querySelectorAll('input')[i]?.checked)];
 function renderDocumentSources(){
  docRoot.replaceChildren();
  for(const item of documentSources){
   const label=document.createElement('label'),check=document.createElement('input'),title=document.createElement('strong'),snippet=document.createElement('p');
   label.className='knowledge-source';check.type='checkbox';check.checked=false;check.addEventListener('change',controls);
   title.textContent=item.file+' · выбор №'+item.fileIndex+(item.page?' · стр. '+item.page:'')+' · строка '+item.line+' · позиция '+item.column;
   snippet.textContent=item.text;snippet.style.whiteSpace='pre-wrap';label.append(check,title,snippet);
   const card=document.createElement('div'),remove=document.createElement('button');card.className='document-source-card';
   remove.type='button';remove.className='secondary context-remove';remove.textContent='Убрать фрагмент';remove.setAttribute('aria-label','Убрать фрагмент: '+item.file);
   remove.onclick=()=>{if(active)return;documentSources=documentSources.filter(x=>x!==item);renderDocumentSources();controls()};
   card.append(label,remove);docRoot.append(card);
  }
  $('documentContextClear').hidden=!documentSources.length;
 }
 function clearKnowledge(){knowledge=[];browsePage=null;browsePages=0;knowledgeRoot.replaceChildren();knowledgeStatus.textContent='';invalidateSemantic();}
 const controls=()=>{
  const length=Array.from(question.value.trim()).length;
  const ready=!!model.value&&!active&&length>0&&length<=4000;
  $('aiModels').disabled=!!active;model.disabled=!!active||!model.options.length;question.disabled=!!active;
  $('aiAsk').disabled=!ready;$('aiRoute').disabled=!ready||length>300;$('aiCancel').disabled=!active;$('aiToNote').disabled=!!active||!lastAnswer;
  $('knowledgeFind').disabled=!!active||length===0;
  $('knowledgeMorphology').disabled=!!active;
  $('knowledgeBrowse').disabled=!!active;
  $('knowledgePrev').hidden=browsePage===null;$('knowledgeNext').hidden=browsePage===null;
  $('knowledgePrev').disabled=!!active||browsePage===0;$('knowledgeNext').disabled=!!active||browsePage+1>=browsePages;
  semanticModel.disabled=!!active||semanticModel.options.length<2;
  for(const input of [...knowledgeRoot.querySelectorAll('input'),...docRoot.querySelectorAll('input')])input.disabled=!!active;
  $('documentContextClear').disabled=!!active;
  for(const button of docRoot.querySelectorAll('button'))button.disabled=!!active;
  const sources=selectedKnowledge(),count=sources.length;
  semanticBatch=null;
  $('semanticBudget').textContent='Выбрано: '+count+' / 16';
  if(count&&semanticModel.value&&question.value.trim())try{semanticBatch=prepareSemanticBatch(semanticModel.value,question.value,sources)}catch(e){$('semanticBudget').textContent+=' · '+e.message}
  if(semanticResultKey&&semanticResultKey!==JSON.stringify(semanticBatch))invalidateSemantic();
  $('semanticRun').disabled=!!active||!semanticBatch;
  $('semanticFull').disabled=!!active||!semanticModel.value||length===0||length>1000||!sources.some(s=>s.kind!=='document');
  preparedContext=null;
  $('knowledgePayload').textContent='';
  $('knowledgeBudget').textContent='Выбрано источников: '+count+' / 4';
  if(count&&count<=4&&question.value.trim()){
   try{
    const prompt=buildKnowledgePrompt(question.value,sources),bytes=new TextEncoder().encode(JSON.stringify({model:model.value,question:prompt})).length;
    if(bytes>20*1024)throw Error('Превышен лимит запроса 20 КиБ.');
    preparedContext={question:question.value,model:model.value,prompt};
    $('knowledgePayload').textContent=prompt;
    $('knowledgeBudget').textContent+=' · '+Array.from(prompt).length+' / 4000 символов · '+bytes+' / 20480 байт';
   }catch(e){$('knowledgeBudget').textContent+=' · '+e.message}
  }else if(count>4)$('knowledgeBudget').textContent+=' · Снимите лишние отметки.';
  $('knowledgePreview').hidden=!preparedContext;
  $('knowledgeAsk').disabled=!ready||!preparedContext;
 };
 async function call(path,payload,onResult){
  if(active)return;
  const body=JSON.stringify(payload);
  if(new TextEncoder().encode(body).length>(path==='/api/semantic'?64:20)*1024){status.textContent='Запрос превышает лимит размера. Сократите текст или число источников.';return}
  lastAnswer=null;answer.textContent='';suggestion.replaceChildren();
  const controller=new AbortController();active=controller;controls();status.textContent='Обработка локальной моделью…';
  const timer=setTimeout(()=>controller.abort(),105000);
  try{
   const response=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Token':token},body,signal:controller.signal,credentials:'omit',redirect:'error'});
   if(!response.ok)throw Error('HTTP '+response.status);
   const result=await response.json();
   if(controller.signal.aborted)return;
   onResult(result);status.textContent='Готово.';
  }catch(e){status.textContent=controller.signal.aborted?'Операция отменена или истекло время.':'Локальный сервер недоступен или запрос отклонён: '+e.message}
  finally{clearTimeout(timer);active=null;controls()}
 }
 $('aiModels').onclick=()=>call('/api/models',{},r=>{
  model.replaceChildren();semanticModel.replaceChildren();
  const placeholder=document.createElement('option');placeholder.value='';placeholder.textContent='Выберите модель эмбеддингов';semanticModel.append(placeholder);
  for(const name of r.models){const option=document.createElement('option');option.value=name;option.textContent=name;model.append(option);semanticModel.append(option.cloneNode(true))}
  invalidateSemantic();
 });
 $('aiAsk').onclick=()=>call('/api/ask',{model:model.value,question:question.value},r=>{if(typeof r.answer!=='string')throw Error('Неверный ответ');answer.textContent=r.answer;lastAnswer={question:question.value,answer:r.answer,model:model.value}});
 document.addEventListener('nexus-document-context',e=>{
  const d=e.detail;if(!d||!d.source)return;
  if(active){d.error='Дождитесь завершения запроса или отмените его.';return}
  if(documentSources.some(x=>x.id===d.source.id&&x.file===d.source.file&&x.text===d.source.text)){d.error='Фрагмент уже добавлен.';return}
  if(documentSources.length>=4){d.error='Лимит: четыре фрагмента документов. Очистите список в разделе ИИ.';return}
  // A new document selection can reuse its local index. Avoid collisions across snapshots.
  const source={...d.source};
  source.snapshot=crypto.randomUUID();
  documentSources.push(source);renderDocumentSources();controls();d.accepted=true;
 });
 $('documentContextClear').onclick=()=>{if(active)return;documentSources=[];renderDocumentSources();controls()};
 $('knowledgeFind').onclick=()=>{
  if(active)return;clearKnowledge();const detail={query:question.value,morphology:$('knowledgeMorphology').checked,results:[]};
  document.dispatchEvent(new CustomEvent('nexus-knowledge-search',{detail}));
  if(detail.error){knowledgeStatus.textContent=detail.error;controls();return}
  renderKnowledge(detail.results);
  knowledgeStatus.textContent=knowledge.length?'Найдено фрагментов: '+knowledge.length+'. Отметьте только нужные.':'Подходящие сохранённые заметки не найдены.';
  controls();
 };
 function renderKnowledge(items){
  knowledge=items;knowledgeRoot.replaceChildren();
  for(const item of knowledge){
   const label=document.createElement('label'),check=document.createElement('input'),title=document.createElement('strong'),snippet=document.createElement('p');
   check.type='checkbox';check.addEventListener('change',controls);title.textContent=item.title+' · '+item.id;
   snippet.textContent=item.text;snippet.style.whiteSpace='pre-wrap';snippet.style.overflowWrap='anywhere';
   label.className='knowledge-source';label.append(check,title,snippet);knowledgeRoot.append(label);
  }
 }
 function browse(page){
  if(active)return;clearKnowledge();const detail={page};document.dispatchEvent(new CustomEvent('nexus-knowledge-browse',{detail}));
  if(detail.error||!detail.result){knowledgeStatus.textContent=detail.error||'Блокнот недоступен.';controls();return}
  browsePage=detail.result.page;browsePages=detail.result.pages;renderKnowledge(detail.result.items);
  knowledgeStatus.textContent='Страница '+(browsePage+1)+' / '+browsePages+' · первые фрагменты заметок. Отметьте нужные.';
  controls();
 }
 $('knowledgeBrowse').onclick=()=>browse(0);
 $('knowledgePrev').onclick=()=>{if(browsePage>0)browse(browsePage-1)};
 $('knowledgeNext').onclick=()=>{if(browsePage!==null&&browsePage+1<browsePages)browse(browsePage+1)};
 semanticModel.onchange=()=>{invalidateSemantic();controls()};
 $('semanticRun').onclick=()=>{
  if(active||!semanticBatch)return;
  const payload=semanticBatch,selected=selectedKnowledge().map(s=>({...s})),key=JSON.stringify(payload);
  invalidateSemantic();
  call('/api/semantic',payload,r=>{
   const hits=validateSemanticHits(r.hits,selected.length);
   if(JSON.stringify(semanticBatch)!==key)return;
   semanticResultKey=key;
   for(const hit of hits){const item=selected[hit.index],li=document.createElement('li');
    li.textContent=(item.kind==='document'?item.file:item.title)+' · близость '+hit.score.toFixed(3);
    $('semanticResults').append(li)
   }
  });
 };
 $('semanticFull').onclick=async()=>{
  if(active)return;
  const ids=selectedKnowledge().filter(s=>s.kind!=='document').map(s=>s.id);
  const detail={ids};document.dispatchEvent(new CustomEvent('nexus-knowledge-full-scan',{detail}));
  let batches;try{
   if(detail.error)throw Error(detail.error);
   batches=prepareFullNoteBatches(semanticModel.value,question.value,detail.chunks);
  }catch(e){status.textContent=e.message;return}
  if(!confirm('Передать локальной модели эмбеддингов полный текст '+ids.length+' выбранных заметок ('+detail.chunks.length+' фрагментов, '+batches.length+' запросов)? Документы не отправляются.'))return;
  invalidateSemantic();lastAnswer=null;answer.textContent='';suggestion.replaceChildren();
  const controller=new AbortController();active=controller;fullScanActive=true;controls();
  const timer=setTimeout(()=>controller.abort(),300000);
  status.textContent='Семантический поиск: 0 / '+batches.length;
  try{
   const result=await scanFullNotes(batches,async payload=>{
    const response=await fetch('/api/semantic',{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Token':token},body:JSON.stringify(payload),signal:controller.signal,credentials:'omit',redirect:'error'});
    if(!response.ok)throw Error('HTTP '+response.status);
    return response.json();
   },()=>controller.signal.aborted,(done,total)=>{status.textContent='Семантический поиск: '+done+' / '+total});
   if(!result||controller.signal.aborted)return;
   clearKnowledge();for(const input of docRoot.querySelectorAll('input'))input.checked=false;
   renderKnowledge(result);
   knowledgeStatus.textContent='Лучшие фрагменты полного текста: '+result.length+'. Отметьте источники для ответа.';
   for(const [i,item] of result.entries()){
    const label=knowledgeRoot.querySelectorAll('label')[i];
    const info=document.createElement('p');info.textContent='Близость '+item.score.toFixed(3)+' · позиция '+item.start;label.append(info)
   }
   status.textContent='Полный поиск завершён. Источники не выбраны автоматически.';
  }catch(e){status.textContent=controller.signal.aborted?'Полный поиск отменён.':'Полный поиск не завершён: '+e.message}
  finally{clearTimeout(timer);if(controller.signal.aborted)status.textContent='Полный поиск отменён.';fullScanActive=false;active=null;controls()}
 };
 $('knowledgeAsk').onclick=()=>{
  if(active||!preparedContext)return;
  const snapshot={...preparedContext};
  call('/api/ask',{model:snapshot.model,question:snapshot.prompt},r=>{
   if(typeof r.answer!=='string')throw Error('Неверный ответ');
   answer.textContent=r.answer;lastAnswer={question:snapshot.question,answer:r.answer,model:snapshot.model,context:snapshot.prompt};
  });
 };
 $('knowledgeMorphology').addEventListener('change',()=>{clearKnowledge();controls()});
 document.addEventListener('nexus-knowledge-changed',()=>{if(fullScanActive&&active)active.abort();clearKnowledge();controls()});
 $('aiRoute').onclick=()=>call('/api/route',{model:model.value,question:question.value},r=>{
  if(!Object.prototype.hasOwnProperty.call(labels,r.answer)){answer.textContent='Выберите инструмент вручную.';return}
  const link=document.createElement('a');link.href='#'+r.answer;link.textContent='Открыть раздел: '+labels[r.answer];suggestion.append(link);
 });
 $('aiToNote').onclick=()=>{if(!lastAnswer||active)return;const detail={...lastAnswer,accepted:false};document.dispatchEvent(new CustomEvent('nexus-ai-note',{detail}));status.textContent=detail.accepted?'Создан черновик заметки.':'Черновик не изменён.'};
 question.addEventListener('input',()=>{clearKnowledge();for(const input of docRoot.querySelectorAll('input'))input.checked=false;lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 model.addEventListener('change',()=>{for(const input of [...knowledgeRoot.querySelectorAll('input'),...docRoot.querySelectorAll('input')])input.checked=false;lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 $('aiCancel').onclick=()=>{if(active)active.abort()};
 controls();
})();
