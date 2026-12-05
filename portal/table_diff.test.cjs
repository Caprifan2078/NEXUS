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

function testJoin(join,csv){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const a={h:['id','name'],rows:[['001','А'],['002',''],['003','В']]};
 const b={h:['price','id','name'],rows:[['10','001','АА'],['30','003','В'],['40','004','Г']]};
 const full=join(a,b,['id'],'full');
 check(JSON.stringify(full.counts)===JSON.stringify({matched:2,leftOnly:1,rightOnly:1}),'counts');
 check(full.header.join('|')==='Ключ: id|A: name|B: price|B: name','column provenance');
 check(JSON.stringify(full.rows[1])===JSON.stringify(['002','',null,null]),'null vs empty');
 check(full.rows[3][0]==='004'&&full.rows[3][1]===null,'right only');
 check(full.provenance[3].left===null&&full.provenance[3].right===3,'row provenance');
 check(join(a,b,['id'],'inner').rows.length===2,'inner');
 check(join(a,b,['id'],'left').rows.length===3,'left');
 check(join({h:['id'],rows:[['01']]},{h:['id'],rows:[['1']]},['id'],'inner').rows.length===0,'exact key');
 const c={h:['x','y','v'],rows:[['a|b','c','1'],['a','b|c','2']]};
 check(join(c,c,['x','y'],'inner').counts.matched===2,'composite');
 check(csv(full).includes('"002","","",""\r\n'),'quoted csv');
 check(csv(join({h:['id','v'],rows:[['a','x,"y"\n']]}, {h:['id'],rows:[['a']]},['id'])).includes('"x,""y""\n"'),'escaping');
 const danger=join({h:['id','v'],rows:[['a','=1+1']]},{h:['id'],rows:[['a']]},['id']);
 let rejected=0;for(const f of [()=>csv(danger),()=>join(a,b,['bad']),()=>join(a,b,[]),()=>join(a,b,['id','id']),()=>join(a,b,['id'],'bad'),()=>join({...a,rows:[['x','1'],['x','2']]},b,['id']),()=>join({...a,rows:[[' ','1']]},b,['id']),()=>join({...a,rows:[['a',1]]},b,['id']),()=>join({...a,h:['id','id']},b,['id'])]){try{f()}catch(_){rejected++}}
 check(rejected===9,'invalid');
 const big={h:['id','v'],rows:Array.from({length:20000},(_,i)=>[String(i),'A'])};
 const big2={h:['id','v'],rows:Array.from({length:20000},(_,i)=>[String(i+10000),'B'])};
 const stress=join(big,big2,['id'],'full');check(stress.rows.length===30000&&stress.counts.matched===10000,'stress');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<500;i++){
  const make=()=>({h:['id','v'],rows:Array.from({length:40},(_,j)=>[String(j),String(rnd(4))]).filter((_,j)=>j===0||rnd(3)>0)});
  const x=make(),y=make(),both=join(x,y,['id'],'full'),left=join(x,y,['id'],'left'),inner=join(x,y,['id'],'inner');
  const overlap=x.rows.filter(r=>y.rows.some(s=>s[0]===r[0])).length;
  check(both.rows.length===x.rows.length+y.rows.length-overlap&&left.rows.length===x.rows.length&&inner.rows.length===overlap,'reference sizes');
  check(both.rows.every(r=>{const p=x.rows.find(v=>v[0]===r[0]),q=y.rows.find(v=>v[0]===r[0]);return r[1]===(p?.[1]??null)&&r[2]===(q?.[1]??null)}),'reference values');
 }
 return {valid:12,rejected,seeded:500,stressRows:stress.rows.length};
}
const {joinNexusTables,exportNexusJoinCSV}=require('./table_diff.js');
console.log('PASS keyed table join',testJoin(joinNexusTables,exportNexusJoinCSV));

// Guard output amplification and fullwidth/formula-leading cells.
const assert=require('node:assert/strict');
const wide={h:['id',...Array.from({length:127},(_,i)=>'c'+i)],rows:Array.from({length:1000},(_,i)=>[String(i),...Array(127).fill('v')])};
assert.throws(()=>joinNexusTables(wide,wide,['id'],'full'),/250000/);
for(const value of ['=1','  +1','-1','@SUM(A1)','＝1','\tvalue','\nvalue']){
 const a={h:['id','v'],rows:[['001',value]]},b={h:['id'],rows:[['001']]};
 assert.throws(()=>exportNexusJoinCSV(joinNexusTables(a,b,['id'])),/CSV заблокирован/);
}
console.log('PASS join output and CSV formula guard');

const emptyTable={h:['id','v'],rows:[]},oneTable={h:['id','v'],rows:[['001','a']]};
const emptyAssert=require('node:assert/strict');
emptyAssert.deepEqual(compareNexusTables(oneTable,emptyTable,['id']).counts,{added:0,removed:1,changed:0,same:0});
emptyAssert.deepEqual(compareNexusTables(emptyTable,oneTable,['id']).counts,{added:1,removed:0,changed:0,same:0});
emptyAssert.deepEqual(compareNexusTables(emptyTable,emptyTable,['id']).counts,{added:0,removed:0,changed:0,same:0});
emptyAssert.equal(joinNexusTables(emptyTable,oneTable,['id'],'left').rows.length,0);
emptyAssert.deepEqual(joinNexusTables(emptyTable,oneTable,['id'],'full').rows,[['001',null,'a']]);
emptyAssert.equal(joinNexusTables(oneTable,emptyTable,['id'],'inner').rows.length,0);
console.log('PASS header-only table comparisons and joins');
