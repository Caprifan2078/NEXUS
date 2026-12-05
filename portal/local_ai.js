'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const token=document.querySelector('meta[name="nexus-local-token"]').content;
 const status=$('aiStatus'),answer=$('aiAnswer'),suggestion=$('aiSuggestion'),model=$('aiModel'),question=$('aiQuestion');
 const labels={convert:'Таблицы',rename:'Переименование',duplicates:'Дубликаты',integrity:'Проверка файлов',textdiff:'Сравнение текста',docsearch:'Поиск по документам',notes:'Заметки'};
 let active=null,lastAnswer=null,knowledge=[],documentSources=[];
 const knowledgeStatus=$('knowledgeStatus'),knowledgeRoot=$('knowledgeResults');
 const docRoot=$('documentContext');
 const selectedKnowledge=()=>[...knowledge.filter((_,i)=>knowledgeRoot.querySelectorAll('input')[i]?.checked),...documentSources.filter((_,i)=>docRoot.querySelectorAll('input')[i]?.checked)];
 function renderDocumentSources(){
  docRoot.replaceChildren();
  for(const item of documentSources){
   const label=document.createElement('label'),check=document.createElement('input'),title=document.createElement('strong'),snippet=document.createElement('p');
   label.className='knowledge-source';check.type='checkbox';check.checked=false;check.addEventListener('change',controls);
   title.textContent=item.file+' · выбор №'+item.fileIndex+(item.page?' · стр. '+item.page:'')+' · строка '+item.line+' · позиция '+item.column;
   snippet.textContent=item.text;snippet.style.whiteSpace='pre-wrap';label.append(check,title,snippet);docRoot.append(label);
  }
  $('documentContextClear').hidden=!documentSources.length;
 }
 function clearKnowledge(){knowledge=[];knowledgeRoot.replaceChildren();knowledgeStatus.textContent='';}
 const controls=()=>{
  const length=Array.from(question.value.trim()).length;
  const ready=!!model.value&&!active&&length>0&&length<=4000;
  $('aiModels').disabled=!!active;model.disabled=!!active||!model.options.length;question.disabled=!!active;
  $('aiAsk').disabled=!ready;$('aiRoute').disabled=!ready||length>300;$('aiCancel').disabled=!active;$('aiToNote').disabled=!!active||!lastAnswer;
  $('knowledgeFind').disabled=!!active||length===0;
  for(const input of [...knowledgeRoot.querySelectorAll('input'),...docRoot.querySelectorAll('input')])input.disabled=!!active;
  $('documentContextClear').disabled=!!active;
  const count=selectedKnowledge().length;
  $('knowledgeAsk').disabled=!ready||!count||count>4;
 };
 async function call(path,payload,onResult){
  if(active)return;
  const body=JSON.stringify(payload);
  if(new TextEncoder().encode(body).length>20*1024){status.textContent='Запрос превышает лимит 20 КиБ. Сократите текст или число источников.';return}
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
  model.replaceChildren();
  for(const name of r.models){const option=document.createElement('option');option.value=name;option.textContent=name;model.append(option)}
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
  if(active)return;clearKnowledge();const detail={query:question.value,results:[]};
  document.dispatchEvent(new CustomEvent('nexus-knowledge-search',{detail}));
  if(detail.error){knowledgeStatus.textContent=detail.error;controls();return}
  knowledge=detail.results;
  for(const item of knowledge){
   const label=document.createElement('label'),check=document.createElement('input'),title=document.createElement('strong'),snippet=document.createElement('p');
   check.type='checkbox';check.addEventListener('change',controls);title.textContent=item.title+' · '+item.id;
   snippet.textContent=item.text;snippet.style.whiteSpace='pre-wrap';snippet.style.overflowWrap='anywhere';
   label.className='knowledge-source';label.append(check,title,snippet);knowledgeRoot.append(label);
  }
  knowledgeStatus.textContent=knowledge.length?'Найдено фрагментов: '+knowledge.length+'. Отметьте только нужные.':'Подходящие сохранённые заметки не найдены.';
  controls();
 };
 $('knowledgeAsk').onclick=()=>{
  let prompt;try{prompt=buildKnowledgePrompt(question.value,selectedKnowledge())}catch(e){knowledgeStatus.textContent=e.message;return}
  call('/api/ask',{model:model.value,question:prompt},r=>{
   if(typeof r.answer!=='string')throw Error('Неверный ответ');
   answer.textContent=r.answer;lastAnswer={question:prompt,answer:r.answer,model:model.value};
  });
 };
 document.addEventListener('nexus-knowledge-changed',()=>{clearKnowledge();controls()});
 $('aiRoute').onclick=()=>call('/api/route',{model:model.value,question:question.value},r=>{
  if(!Object.prototype.hasOwnProperty.call(labels,r.answer)){answer.textContent='Выберите инструмент вручную.';return}
  const link=document.createElement('a');link.href='#'+r.answer;link.textContent='Открыть раздел: '+labels[r.answer];suggestion.append(link);
 });
 $('aiToNote').onclick=()=>{if(!lastAnswer||active)return;const detail={...lastAnswer,accepted:false};document.dispatchEvent(new CustomEvent('nexus-ai-note',{detail}));status.textContent=detail.accepted?'Создан черновик заметки.':'Черновик не изменён.'};
 question.addEventListener('input',()=>{clearKnowledge();lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 model.addEventListener('change',()=>{lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 $('aiCancel').onclick=()=>{if(active)active.abort()};
 controls();
})();
