'use strict';
// A versioned data-only contract for local audit planners, including future models.
// No arbitrary tool names, paths, URLs, scripts, or implicit permission changes.
const AUDIT_PLAN_SCHEMA='nexus-audit-plan-v1';
function auditPlanObject(value,keys){
 if(!value||typeof value!=='object'||Array.isArray(value)||![Object.prototype,null].includes(Object.getPrototypeOf(value)))throw Error('Ожидался объект плана.');
 const actual=Reflect.ownKeys(value);
 if(actual.length!==keys.length||keys.some(k=>!Object.hasOwn(value,k))||actual.some(k=>!keys.includes(k)))throw Error('Неизвестные или отсутствующие поля плана.');
 for(const k of keys){if(!Object.hasOwn(Object.getOwnPropertyDescriptor(value,k),'value'))throw Error('Недопустимое поле плана.')}
}
function validateAuditPlan(value){
 auditPlanObject(value,['schema','steps']);
 if(value.schema!==AUDIT_PLAN_SCHEMA)throw Error('Неподдерживаемая версия плана.');
 if(!Array.isArray(value.steps)||value.steps.length<1||value.steps.length>3)throw Error('План должен содержать от 1 до 3 этапов.');
 let duplicates=false,integrity=false,query='',caseSensitive=false;
 const seen=new Set(),steps=[];
 for(const step of value.steps){
  if(!step||typeof step!=='object'||Array.isArray(step))throw Error('Неверный этап плана.');
  const desc=Object.getOwnPropertyDescriptor(step,'tool');
  if(!desc||!Object.hasOwn(desc,'value'))throw Error('Не указан инструмент.');
  const tool=desc.value;
  if(!['duplicates','integrity','search'].includes(tool))throw Error('Инструмент не разрешён.');
  if(seen.has(tool))throw Error('Повторяющийся этап плана.');
  seen.add(tool);
  if(tool==='search'){
   auditPlanObject(step,['tool','query','caseSensitive']);
   if(typeof step.query!=='string'||!step.query.trim()||step.query.length>160||/[\r\n\x00]/.test(step.query)||typeof step.caseSensitive!=='boolean')throw Error('Неверные параметры поиска.');
   query=step.query;caseSensitive=step.caseSensitive;
  }else{
   auditPlanObject(step,['tool']);
   if(tool==='duplicates')duplicates=true;else integrity=true;
  }
 }
 // The execution order is always canonical, regardless of model output order.
 if(duplicates)steps.push(Object.freeze({tool:'duplicates'}));
 if(integrity)steps.push(Object.freeze({tool:'integrity'}));
 if(query)steps.push(Object.freeze({tool:'search',query,caseSensitive}));
 return Object.freeze({plan:Object.freeze({schema:AUDIT_PLAN_SCHEMA,steps:Object.freeze(steps)}),options:Object.freeze({duplicates,integrity,query,caseSensitive})});
}
function parseAuditPlan(text){
 if(typeof text!=='string'||text.length>4096||new TextEncoder().encode(text).length>4096)throw Error('Лимит JSON-плана: 4 КиБ.');
 let value;try{value=JSON.parse(text)}catch{throw Error('Некорректный JSON-план.')}
 return validateAuditPlan(value);
}
function makeAuditPlan({duplicates,integrity,query,caseSensitive}){
 if(typeof duplicates!=='boolean'||typeof integrity!=='boolean'||typeof query!=='string'||typeof caseSensitive!=='boolean')throw Error('Неверные параметры плана.');
 const steps=[];
 if(duplicates)steps.push({tool:'duplicates'});
 if(integrity)steps.push({tool:'integrity'});
 if(query)steps.push({tool:'search',query,caseSensitive});
 return validateAuditPlan({schema:AUDIT_PLAN_SCHEMA,steps});
}
if(typeof module!=='undefined')module.exports={AUDIT_PLAN_SCHEMA,validateAuditPlan,parseAuditPlan,makeAuditPlan};
