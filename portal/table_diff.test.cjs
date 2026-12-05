'use strict';
const {compareNexusTables}=require('./table_diff.js');
function testTableDiff(run){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const a={h:['id','name','price'],rows:[['001','А','10'],['002','Б','20'],['003','В','30']]};
 const b={h:['price','id','name'],rows:[['30','003','В'],['11','001','А'],['40','004','Г']]};
 const r=run(a,b,['id']);
 check(JSON.stringify(r.counts)===JSON.stringify({added:1,removed:1,changed:1,same:1}),'counts');
 check(r.rows[0].changes[0].column===2&&r.rows[0].changes[0].before==='10'&&r.rows[0].changes[0].after==='11','changed');
 check(r.rows[0].beforeLine===1&&r.rows[0].afterLine===2,'provenance');
 check(r.rows[1].status==='removed'&&r.rows[2].status==='added','order');
 check(run(a,a,['id']).rows.length===0,'identical');
 check(run(b,a,['id']).counts.added===r.counts.removed,'reverse');
 const c={h:['a','b','v'],rows:[['x|y','z','1'],['x','y|z','2'],['01','2','3'],['1','2','4']]};
 check(run(c,c,['a','b']).counts.same===4,'composite collisions');
 check(run({h:['id'],rows:[['01']]},{h:['id'],rows:[['1']]},['id']).counts.added===1,'no coercion');
 check(run({h:['id','v'],rows:[['x',' ']]},{h:['id','v'],rows:[['x','']]},['id']).counts.changed===1,'exact values');
 let rejected=0;for(const f of [()=>run(a,b,[]),()=>run(a,b,['id','id']),()=>run(a,b,['bad']),()=>run(a,{...b,h:['price','id','other']},['id']),()=>run({h:['id'],rows:[['x'],['x']]},{h:['id'],rows:[['x']]},['id']),()=>run({h:['id'],rows:[[' ']]},{h:['id'],rows:[['x']]},['id']),()=>run({h:['id'],rows:[[1]]},b,['id']),()=>run({h:['id'],rows:[]},b,['id']),()=>run({h:['id','id'],rows:[['a','b']]},b,['id'])]){try{f()}catch(_){rejected++}}
 check(rejected===9,'invalid');
 const big={h:['id','v'],rows:Array.from({length:20000},(_,i)=>[String(i),'old'])};
 const big2={h:['id','v'],rows:Array.from({length:20000},(_,i)=>[String(i+10000),'new'])};
 const large=run(big,big2,['id']);check(large.rows.length===30000&&large.counts.changed===10000&&large.counts.added===10000&&large.counts.removed===10000,'stress');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<500;i++){
  const make=()=>({h:['id','value'],rows:Array.from({length:40},(_,j)=>[String(j),String(rnd(4))]).filter((_,j)=>j===0||rnd(3)>0)});
  const x=make(),y=make(),p=run(x,y,['id']),counts={added:0,removed:0,changed:0,same:0};
  for(let j=0;j<40;j++){const u=x.rows.find(z=>z[0]===String(j)),v=y.rows.find(z=>z[0]===String(j));if(!u&&!v)continue;if(!u)counts.added++;else if(!v)counts.removed++;else if(u[1]!==v[1])counts.changed++;else counts.same++}
  check(JSON.stringify(p.counts)===JSON.stringify(counts),'differential');
 }
 return {valid:10,rejected,seeded:500,stressChanges:large.rows.length};
}
console.log('PASS keyed table comparison',testTableDiff(compareNexusTables));
