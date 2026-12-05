'use strict';
const {profileNexusTable}=require('./table_profile.js');
function testProfile(profile){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const h=['id','price','name'],rows=[['001','12.5','Анна'],['002','-2.5',''],['001','12.5','Анна'],['003','bad',' '],['004','','Борис']];
 const r=profile(h,rows,[1]);
 check(r.rows===5&&r.columns===3&&r.blankCells===3,'counts');
 check(r.duplicateRows===1&&r.duplicateExamples[0].row===3&&r.duplicateExamples[0].firstRow===1,'duplicate');
 check(r.profiles[0].numeric===null&&r.profiles[0].distinctAtLeast===4,'identifier');
 check(r.profiles[1].numeric.valid===3&&r.profiles[1].numeric.invalid===1&&r.profiles[1].numeric.sum===22.5&&r.profiles[1].numeric.mean===7.5,'numeric');
 check(r.profiles[1].numeric.min===-2.5&&r.profiles[1].numeric.max===12.5,'extrema');
 check(profile(['x'],[['1,5'],['2,5'],['1.5']],[0],'comma').profiles[0].numeric.sum===4,'decimal comma');
 check(profile(['x'],[['1e999'],['1e-999'],['1000000000001'],['0e-999']],[0]).profiles[0].numeric.invalid===3,'range');
 check(profile(['x'],[[''],['no']],[0]).profiles[0].numeric.sum===null,'empty numeric');
 check(profile(['x','y'],[['a','b|c'],['a|b','c']]).duplicateRows===0,'no delimiter collisions');
 check(profile(['x'],[['a'],[' a']]).duplicateRows===0,'exact rows');
 const big=Array.from({length:20000},(_,i)=>[String(i),String(i%100)]);
 const p=profile(['id','value'],big,[1]);check(p.rows===20000&&p.profiles[0].distinctCapped&&p.profiles[1].numeric.sum===990000,'stress');
 const repeated=profile(['x'],Array.from({length:20000},()=>['x']));check(repeated.duplicateRows===19999&&repeated.duplicateExamples.length===100&&repeated.duplicateExamplesTruncated,'bounded examples');
 let rejected=0;for(const f of [()=>profile([],rows),()=>profile(h,[]),()=>profile(['a','a'],[['1','2']]),()=>profile(h,[['x']]),()=>profile(['x'],[[1]]),()=>profile(h,rows,[3]),()=>profile(h,rows,[1,1]),()=>profile(h,rows,[],'bad'),()=>profile(['x'],Array.from({length:20001},()=>['x']))]){try{f()}catch(_){rejected++}}
 check(rejected===9,'invalid');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<500;i++){
  const values=Array.from({length:1+rnd(100)},()=>rnd(2001)-1000),q=profile(['x'],values.map(x=>[String(x)]),[0]);
  const sum=values.reduce((a,b)=>a+b,0),n=q.profiles[0].numeric;
  check(n.sum===sum&&n.min===Math.min(...values)&&n.max===Math.max(...values)&&n.mean===sum/values.length&&q.duplicateRows===values.length-new Set(values).size,'differential');
 }
 return {valid:12,rejected,seeded:500,stressRows:20000,stressCells:40000};
}
console.log('PASS table profile',testProfile(profileNexusTable));

function testDistribution(profile){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const calc=xs=>profile(['x'],xs.map(x=>[String(x)]),[0]).profiles[0].numeric;
 const near=(a,b)=>Math.abs(a-b)<=1e-10*Math.max(1,Math.abs(b));
 let q=calc([1,2,3,4,5]);check(q.median===3&&q.q1===2&&q.q3===4&&q.iqr===2&&near(q.stddev,Math.sqrt(2)),'quartiles odd');
 q=calc([1,2,3,4]);check(q.median===2.5&&q.q1===1.75&&q.q3===3.25,'quartiles even');
 q=calc([7,7,7]);check(q.stddev===0&&q.outliers===0&&q.histogram.length===1&&q.histogram[0].count===3,'constant');
 q=calc([0,0,0,0,100]);check(q.outliers===1&&q.iqr===0,'outlier');
 q=calc([1e12,0.00001,-1e12]);check(q.sum===0.00001,'cancellation');
 q=calc([5e-324,1e-323,1.5e-323]);check(Number.isFinite(q.stddev)&&q.histogram.reduce((a,b)=>a+b.count,0)===3,'subnormal');
 q=calc([-1e12,1e12]);check(near(q.stddev,1e12)&&q.histogram.reduce((a,b)=>a+b.count,0)===2,'range');
 q=calc(['bad','']);check(q.median===null&&q.stddev===null&&q.histogram.length===0,'no valid');
 q=calc([1]);check(q.median===1&&q.stddev===0&&q.histogram[0].count===1,'singleton');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<600;i++){
  const xs=Array.from({length:1+rnd(100)},()=>rnd(2001)-1000),sorted=xs.slice().sort((a,b)=>a-b),r=calc(xs);
  const mean=xs.reduce((a,b)=>a+b,0)/xs.length,sd=Math.sqrt(xs.reduce((a,b)=>a+(b-mean)**2,0)/xs.length);
  const mid=(sorted[Math.floor((xs.length-1)/2)]+sorted[Math.floor(xs.length/2)])/2;
  check(r.median===mid&&near(r.stddev,sd)&&r.q1<=r.median&&r.median<=r.q3,'reference');
  check(r.histogram.reduce((a,b)=>a+b.count,0)===xs.length&&r.histogram.length<=10,'conservation');
  for(const [j,b] of r.histogram.entries())check(b.count===xs.filter(x=>x>=b.lo&&(j===r.histogram.length-1?x<=b.hi:x<b.hi)).length,'bin');
 }
 const close=[1e12-0.003,1e12-0.002,1e12-0.001,1e12],shifted=close.map(x=>x-close[0]),avg=shifted.reduce((a,b)=>a+b,0)/shifted.length;
 const ref=Math.sqrt(shifted.reduce((a,b)=>a+(b-avg)**2,0)/shifted.length);
 check(Math.abs(calc(close).stddev-ref)<1e-14,'large offset tiny spread');
 const maxCells=Array.from({length:20000},(_,i)=>Array.from({length:12},(_,j)=>String(i%100+j)));
 const large=profile(Array.from({length:12},(_,i)=>'c'+i),maxCells,Array.from({length:12},(_,i)=>i));
 check(large.profiles.every(c=>c.numeric.valid===20000&&c.numeric.histogram.reduce((a,b)=>a+b.count,0)===20000),'240000 cells');
 return {fixtures:11,seeded:600,stressCells:240000};
}
console.log('PASS distribution profile',testDistribution(profileNexusTable));
