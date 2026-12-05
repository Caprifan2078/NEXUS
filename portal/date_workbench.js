'use strict';
// Proleptic Gregorian civil dates, independent of timezone and DST.
// Ordinal zero is 0001-01-01 (Monday).
function nexusLeap(y){return y%4===0&&(y%100!==0||y%400===0)}
function nexusYearStart(y){const n=y-1;return 365*n+Math.floor(n/4)-Math.floor(n/100)+Math.floor(n/400)}
const NEXUS_DATE_MAX=nexusYearStart(10000)-1;
function nexusMonthLength(y,m){return [31,nexusLeap(y)?29:28,31,30,31,30,31,31,30,31,30,31][m-1]}
function parseNexusDate(s){
 if(typeof s!=='string'||!/^\d{4}-\d{2}-\d{2}$/.test(s))throw Error('Дата должна быть в формате ГГГГ-ММ-ДД.');
 const [y,m,d]=s.split('-').map(Number);
 if(y<1||y>9999||m<1||m>12||d<1||d>nexusMonthLength(y,m))throw Error('Несуществующая календарная дата.');
 let n=nexusYearStart(y)+d-1;for(let i=1;i<m;i++)n+=nexusMonthLength(y,i);return n;
}
function formatNexusDate(n){
 if(!Number.isInteger(n)||n<0||n>NEXUS_DATE_MAX)throw Error('Дата выходит за диапазон 0001–9999.');
 let lo=1,hi=10000;
 while(lo+1<hi){const mid=Math.floor((lo+hi)/2);if(nexusYearStart(mid)<=n)lo=mid;else hi=mid}
 let d=n-nexusYearStart(lo),m=1;
 while(d>=nexusMonthLength(lo,m)){d-=nexusMonthLength(lo,m);m++}
 return String(lo).padStart(4,'0')+'-'+String(m).padStart(2,'0')+'-'+String(d+1).padStart(2,'0');
}
function nexusCalendar(weekdays,excluded,included=[]){
 if(!Array.isArray(weekdays)||weekdays.length!==7||weekdays.some(x=>typeof x!=='boolean')||!weekdays.some(Boolean))throw Error('Выберите хотя бы один рабочий день недели.');
 if(!Array.isArray(excluded)||!Array.isArray(included)||excluded.length+included.length>1000)throw Error('До 1000 исключений календаря суммарно.');
 const off=new Set(excluded.map(parseNexusDate)),on=new Set(included.map(parseNexusDate));
 if([...on].some(n=>off.has(n)))throw Error('Одна дата указана одновременно рабочей и нерабочей.');
 const holidays=[...off].filter(n=>weekdays[n%7]).sort((a,b)=>a-b);
 const makeup=[...on].filter(n=>!weekdays[n%7]).sort((a,b)=>a-b);
 function bound(list,n){let a=0,b=list.length;while(a<b){const m=(a+b)>>1;if(list[m]<n)a=m+1;else b=m}return a}
 const perWeek=weekdays.filter(Boolean).length;
 function count(lo,hi){
  if(lo>hi)return 0;
  const length=hi-lo+1;let n=Math.floor(length/7)*perWeek;
  for(let i=0;i<length%7;i++)if(weekdays[(lo+i)%7])n++;
  return n-(bound(holidays,hi+1)-bound(holidays,lo))+(bound(makeup,hi+1)-bound(makeup,lo));
 }
 return {count,weekdays:weekdays.slice(),excluded:[...new Set(excluded)].sort(),included:[...new Set(included)].sort()};
}
function calculateNexusDates(input){
 if(!input||!['period','calendar','work'].includes(input.mode))throw Error('Неизвестный режим.');
 const a=parseNexusDate(input.start),cal=nexusCalendar(input.weekdays,input.excluded,input.included===undefined?[]:input.included);
 let b;
 if(input.mode==='period'){
  b=parseNexusDate(input.end);if(b<a)throw Error('Конечная дата раньше начальной.');
 }else{
  const k=input.offset;
  if(!Number.isInteger(k)||Math.abs(k)>1000000)throw Error('Смещение: целое число от −1000000 до 1000000.');
  if(input.mode==='calendar')b=a+k;
  else if(k===0)b=a;
  else if(k>0){
   if(cal.count(a+1,NEXUS_DATE_MAX)<k)throw Error('Результат выходит за диапазон дат.');
   let lo=a+1,hi=NEXUS_DATE_MAX;
   while(lo<hi){const m=Math.floor((lo+hi)/2);if(cal.count(a+1,m)>=k)hi=m;else lo=m+1}b=lo;
  }else{
   if(cal.count(0,a-1)<-k)throw Error('Результат выходит за диапазон дат.');
   let lo=0,hi=a-1;
   while(lo<hi){const m=Math.ceil((lo+hi)/2);if(cal.count(m,a-1)>=-k)lo=m;else hi=m-1}b=lo;
  }
 }
 const end=formatNexusDate(b),lo=Math.min(a,b),hi=Math.max(a,b);
 return {version:1,kind:'nexus-date-calculation',mode:input.mode,start:input.start,end,offset:input.mode==='period'?null:input.offset,elapsedDays:b-a,inclusiveDays:hi-lo+1,workingDaysInclusive:cal.count(lo,hi),workingDaysShift:b===a?0:b>a?cal.count(a+1,b):-cal.count(b,a-1),startWeekday:a%7,endWeekday:b%7,weekdays:cal.weekdays,excluded:cal.excluded,included:cal.included};
}
if(typeof module!=='undefined')module.exports={parseNexusDate,formatNexusDate,calculateNexusDates,nexusCalendar};
