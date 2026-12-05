'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const task=$('localPlannerTask'),editor=$('auditPlanText'),status=$('localPlannerStatus'),generate=$('localPlannerGenerate'),cancel=$('localPlannerCancel');
 const model=$('localPlannerModel'),refresh=$('localPlannerRefresh'),modelsStatus=$('localPlannerModelsStatus');
 let active=null,editorRevision=0,discovering=false;
 function controls(){model.disabled=!!active||discovering;refresh.disabled=!!active||discovering;generate.disabled=!!active||discovering||!model.value}
 async function discover(){
  if(active||discovering)return;
  discovering=true;const previous=model.value;controls();modelsStatus.textContent='Проверка локального Ollama…';
  try{
   const response=await fetch('./models',{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Session':NEXUS_PLANNER_SESSION},body:'{}',credentials:'omit',cache:'no-store',signal:AbortSignal.timeout(10000)});
   const data=await response.json();
   if(!response.ok)throw Error(data.error||'Не удалось получить список моделей.');
   if(!Array.isArray(data.models)||!data.models.every(n=>typeof n==='string'&&n.length<=128))throw Error('Некорректный список моделей.');
   model.replaceChildren(new Option('Выберите модель',''));
   for(const name of data.models)model.add(new Option(name,name));
   model.value=data.models.includes(previous)?previous:data.models.includes(data.preferred)?data.preferred:'';
   modelsStatus.textContent=data.models.length?'Доступно локальных моделей: '+data.models.length+'.':'Нет доступных локальных моделей. Установите модель в Ollama и обновите список.';
  }catch(e){model.replaceChildren(new Option('Выберите модель',''));modelsStatus.textContent=String(e.message||e)}
  finally{discovering=false;controls()}
 }
 model.onchange=()=>{controls();status.textContent='Модель изменена. Существующий черновик не изменён.'};
 refresh.onclick=discover;
 controls();discover();
 editor.addEventListener('input',()=>editorRevision++);
 $('auditPlanApply').addEventListener('click',()=>editorRevision++);
 generate.onclick=async()=>{
  if(active||discovering||!model.value)return;
  const text=task.value,revision=editorRevision,selectedModel=model.value;
  if(!text.trim()||new TextEncoder().encode(text).length>8192){status.textContent='Введите задачу до 8192 байт.';return}
  const controller=new AbortController();active=controller;
  task.disabled=true;controls();cancel.disabled=false;status.textContent='Локальная модель формирует план…';
  try{
   const response=await fetch('./plan',{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Session':NEXUS_PLANNER_SESSION},body:JSON.stringify({task:text,model:selectedModel}),credentials:'omit',cache:'no-store',signal:controller.signal});
   const data=await response.json();
   if(active!==controller)return;
   if(!response.ok)throw Error(data.error||'Ошибка планировщика.');
   const {plan}=validateAuditPlan(data.plan);
   if(editorRevision!==revision||editor.disabled){status.textContent='План получен, но редактор изменился или занят. Запустите генерацию повторно.';return}
   editor.value=JSON.stringify(plan,null,2);editor.dispatchEvent(new Event('input'));
   editor.closest('details').open=true;editor.focus();
   status.textContent='Черновик готов ('+selectedModel+'). Проверьте и примените план, затем отдельно запустите сценарий.';
  }catch(e){if(active===controller)status.textContent=controller.signal.aborted?'Ожидание отменено. Модель может завершать запрос на сервере.':String(e.message||e)}
  finally{if(active===controller){active=null;task.disabled=false;controls();cancel.disabled=true}}
 };
 cancel.onclick=()=>{if(active)active.abort()};
})();
