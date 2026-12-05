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
