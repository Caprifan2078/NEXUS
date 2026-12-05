'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const task=$('localPlannerTask'),editor=$('auditPlanText'),status=$('localPlannerStatus'),generate=$('localPlannerGenerate'),cancel=$('localPlannerCancel');
 let active=null,editorRevision=0;
 editor.addEventListener('input',()=>editorRevision++);
 $('auditPlanApply').addEventListener('click',()=>editorRevision++);
 generate.onclick=async()=>{
  if(active)return;
  const text=task.value,revision=editorRevision;
  if(!text.trim()||new TextEncoder().encode(text).length>8192){status.textContent='Введите задачу до 8192 байт.';return}
  const controller=new AbortController();active=controller;
  task.disabled=true;generate.disabled=true;cancel.disabled=false;status.textContent='Локальная модель формирует план…';
  try{
   const response=await fetch('./plan',{method:'POST',headers:{'Content-Type':'application/json','X-Nexus-Session':NEXUS_PLANNER_SESSION},body:JSON.stringify({task:text}),credentials:'omit',cache:'no-store',signal:controller.signal});
   const data=await response.json();
   if(active!==controller)return;
   if(!response.ok)throw Error(data.error||'Ошибка планировщика.');
   const {plan}=validateAuditPlan(data.plan);
   if(editorRevision!==revision||editor.disabled){status.textContent='План получен, но редактор изменился или занят. Запустите генерацию повторно.';return}
   editor.value=JSON.stringify(plan,null,2);editor.dispatchEvent(new Event('input'));
   editor.closest('details').open=true;editor.focus();
   status.textContent='Черновик готов. Проверьте и примените план, затем отдельно запустите сценарий.';
  }catch(e){if(active===controller)status.textContent=controller.signal.aborted?'Ожидание отменено. Модель может завершать запрос на сервере.':String(e.message||e)}
  finally{if(active===controller){active=null;task.disabled=false;generate.disabled=false;cancel.disabled=true}}
 };
 cancel.onclick=()=>{if(active)active.abort()};
})();
