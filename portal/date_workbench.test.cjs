'use strict';
const {parseNexusDate,formatNexusDate,calculateNexusDates}=require('./date_workbench.js');
function testDates(parse,format,calc){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const week=[true,true,true,true,true,false,false];
 const base={mode:'period',start:'2024-02-28',end:'2024-03-01',weekdays:week,excluded:[]};
 let r=calc(base);check(r.elapsedDays===2&&r.inclusiveDays===3&&r.workingDaysInclusive===3,'leap');
 check(parse('0001-01-01')===0&&format(0)==='0001-01-01','origin');
 check(format(parse('9999-12-31'))==='9999-12-31','max');
 check(calc({...base,mode:'calendar',start:'2024-02-28',offset:1}).end==='2024-02-29','add leap');
 check(calc({...base,mode:'calendar',start:'1900-02-28',offset:1}).end==='1900-03-01','century');
 check(calc({...base,mode:'calendar',start:'2000-02-28',offset:1}).end==='2000-02-29','400 year');
 const shift={...base,mode:'work',start:'2024-03-01',offset:1};
 check(calc(shift).end==='2024-03-04','weekend');
 check(calc({...shift,excluded:['2024-03-04','2024-03-04','2024-03-03']}).end==='2024-03-05','exclusions');
 check(calc({...shift,start:'2024-03-04',offset:-1}).end==='2024-03-01','negative');
 check(calc({...shift,start:'2024-03-04',offset:-1,excluded:['2024-03-01']}).end==='2024-02-29','negative exclusion');
 check(calc({...shift,start:'2024-03-02',offset:0}).end==='2024-03-02','zero');
 check(calc({...base,start:'2024-03-01',end:'2024-03-03'}).workingDaysInclusive===1,'inclusive');
 check(calc({...base,start:'2024-03-02',end:'2024-03-02'}).workingDaysInclusive===0,'weekend single');
 check(calc({...shift,weekdays:[false,false,false,false,false,false,true]}).end==='2024-03-03','custom');
 check(calc({...shift,weekdays:Array(7).fill(true)}).end==='2024-03-02','all days');
 let rejected=0;for(const f of [()=>parse('0000-01-01'),()=>parse('1900-02-29'),()=>parse('2024-04-31'),()=>parse('2024-1-01'),()=>parse('2024-00-01'),()=>format(-1),()=>format(3652059),()=>calc({...base,end:'2024-02-27'}),()=>calc({...base,weekdays:Array(7).fill(false)}),()=>calc({...base,excluded:['bad']}),()=>calc({...shift,offset:1.2}),()=>calc({...shift,start:'9999-12-31',offset:1}),()=>calc({...shift,start:'0001-01-01',offset:-1}),()=>calc({...shift,offset:1000001}),()=>calc({...shift,excluded:Array(1001).fill('2024-03-04')})]){try{f()}catch(_){rejected++}}
 check(rejected===15,'reject');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<2000;i++){
  const n=rnd(3652059),s=format(n);check(parse(s)===n,'roundtrip');
  const js=new Date(0);js.setUTCFullYear(Number(s.slice(0,4)),Number(s.slice(5,7))-1,Number(s.slice(8,10)));js.setUTCHours(0,0,0,0);
  check((js.getUTCDay()+6)%7===n%7&&js.toISOString().slice(0,10)===s,'UTC reference');
 }
 for(let i=0;i<1000;i++){
  const a=parse('2000-01-01')+rnd(10000),k=rnd(201)-100;
  const weekdays=Array.from({length:7},()=>rnd(2)===1);weekdays[0]=true;
  const exclusions=Array.from({length:20},()=>format(a+rnd(101)-50)),excludedSet=new Set(exclusions);
  const working=n=>weekdays[n%7]&&!excludedSet.has(format(n));
  let n=a,left=Math.abs(k);while(left){n+=Math.sign(k);if(working(n))left--}
  const out=calc({mode:'work',start:format(a),offset:k,weekdays,excluded:exclusions});
  check(out.end===format(n)&&out.workingDaysShift===k,'shift reference');
  let count=0;for(let j=Math.min(a,n);j<=Math.max(a,n);j++)if(working(j))count++;
  check(out.workingDaysInclusive===count,'count reference');
 }
 const stress=calc({...shift,start:'0001-01-01',offset:1000000,excluded:Array.from({length:1000},(_,i)=>format(i))});
 check(stress.workingDaysShift===1000000,'million workdays');
 return {fixtures:16,rejected,roundtrips:2000,referenceShifts:1000,stress:1000000};
}
console.log('PASS civil date calculations',testDates(parseNexusDate,formatNexusDate,calculateNexusDates));

function testOverrides(parse,format,calc){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const b={mode:'work',start:'2024-03-01',offset:1,weekdays:[true,true,true,true,true,false,false],excluded:[],included:[]};
 check(calc({...b,included:['2024-03-02']}).end==='2024-03-02','makeup Saturday');
 check(calc({...b,included:['2024-03-02','2024-03-02']}).workingDaysShift===1,'duplicate');
 check(calc({...b,start:'2024-03-04',offset:-1,included:['2024-03-03']}).end==='2024-03-03','negative');
 check(calc({...b,mode:'period',end:'2024-03-04',excluded:['2024-03-04'],included:['2024-03-02']}).workingDaysInclusive===2,'transfer');
 check(calc({...b,included:['2024-03-04']}).end==='2024-03-04','ordinary workday');
 let rejected=0;for(const f of [()=>calc({...b,included:['2024-03-02'],excluded:['2024-03-02']}),()=>calc({...b,included:['1900-02-29']}),()=>calc({...b,included:null}),()=>calc({...b,excluded:Array(600).fill('2024-03-04'),included:Array(401).fill('2024-03-02')})]){try{f()}catch(_){rejected++}}
 check(rejected===4,'negative cases');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<2000;i++){
  const a=parse('2000-01-01')+rnd(10000),k=rnd(201)-100;
  const weekdays=Array.from({length:7},()=>rnd(2)===1);weekdays[0]=true;
  const off=new Set(),on=new Set();
  for(let j=0;j<40;j++){const d=format(a+rnd(101)-50);if(rnd(2)){off.add(d);on.delete(d)}else{on.add(d);off.delete(d)}}
  const work=n=>on.has(format(n))||(!off.has(format(n))&&weekdays[n%7]);
  let n=a,left=Math.abs(k);while(left){n+=Math.sign(k);if(work(n))left--}
  const out=calc({mode:'work',start:format(a),offset:k,weekdays,excluded:[...off],included:[...on]});
  check(out.end===format(n)&&out.workingDaysShift===k,'shift');
  let count=0;for(let j=Math.min(a,n);j<=Math.max(a,n);j++)if(work(j))count++;
  check(out.workingDaysInclusive===count,'count');
 }
 return {fixtures:5,rejected,seeded:2000};
}
console.log('PASS workday overrides',testOverrides(parseNexusDate,formatNexusDate,calculateNexusDates));
