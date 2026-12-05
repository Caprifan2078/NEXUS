'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const token=document.querySelector('meta[name="nexus-local-token"]').content;
 const status=$('aiStatus'),answer=$('aiAnswer'),suggestion=$('aiSuggestion'),model=$('aiModel'),question=$('aiQuestion');
 const labels={convert:'Таблицы',rename:'Переименование',duplicates:'Дубликаты',integrity:'Проверка файлов',textdiff:'Сравнение текста',docsearch:'Поиск по документам',notes:'Заметки'};
 let active=null,lastAnswer=null;
 const controls=()=>{
  const length=Array.from(question.value.trim()).length;
  const ready=!!model.value&&!active&&length>0&&length<=4000;
  $('aiModels').disabled=!!active;model.disabled=!!active||!model.options.length;question.disabled=!!active;
  $('aiAsk').disabled=!ready;$('aiRoute').disabled=!ready||length>300;$('aiCancel').disabled=!active;$('aiToNote').disabled=!!active||!lastAnswer;
 };
 async function call(path,payload,onResult){
  if(active)return;
  lastAnswer=null;answer.textContent='';suggestion.replaceChildren();
  const controller=new AbortController();active=controller;controls();status.textContent='Обработка локальной моделью…';
  const timer=setTimeout(()=>controller.abort(),105000);
  try{
   const response=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Token':token},body:JSON.stringify(payload),signal:controller.signal,credentials:'omit',redirect:'error'});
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
 $('aiRoute').onclick=()=>call('/api/route',{model:model.value,question:question.value},r=>{
  if(!Object.prototype.hasOwnProperty.call(labels,r.answer)){answer.textContent='Выберите инструмент вручную.';return}
  const link=document.createElement('a');link.href='#'+r.answer;link.textContent='Открыть раздел: '+labels[r.answer];suggestion.append(link);
 });
 $('aiToNote').onclick=()=>{if(!lastAnswer||active)return;const detail={...lastAnswer,accepted:false};document.dispatchEvent(new CustomEvent('nexus-ai-note',{detail}));status.textContent=detail.accepted?'Создан черновик заметки.':'Черновик не изменён.'};
 question.addEventListener('input',()=>{lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 model.addEventListener('change',()=>{lastAnswer=null;answer.textContent='';suggestion.replaceChildren();controls()});
 $('aiCancel').onclick=()=>{if(active)active.abort()};
 controls();
})();
