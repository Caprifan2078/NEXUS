'use strict';
const {formatNexusJSON}=require('./json_workbench.js');
function testJSONWorkbench(format){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const cases=[
 [' { "n":90071992547409931234567890, "e":1e9999,"zero":-0,"x":[true,false,null] } ','{"n":90071992547409931234567890,"e":1e9999,"zero":-0,"x":[true,false,null]}'],
 ['{"\\u0061":"\\uD83C\\uDF0D","b":"x\\\\y"}','{"\\u0061":"\\uD83C\\uDF0D","b":"x\\\\y"}'],
 ['[ {}, [], 0.0000, -1.20E+002 ]','[{},[],0.0000,-1.20E+002]'],
 ['"строка"','"строка"'],['null','null'],
 ['{"__proto__":1,"constructor":2}','{"__proto__":1,"constructor":2}']
 ];
 for(const [input,want] of cases){
  const c=format(input,'compact'),p=format(input,'pretty');
  check(c.text===want,'lexeme preservation');
  check(format(p.text,'compact').text===want,'roundtrip');
 }
 const bad=['','01','1.','1e','+1','NaN','[1,]','{"a":1,}','{"a":1,"a":2}','{"a":1,"\\u0061":2}','{"a":1 "b":2}','"\\q"','"\\u123"','"a\nb"','true false','{"x":}', '['.repeat(34)+'0'+']'.repeat(34),'x'.repeat(262145),'['+'0,'.repeat(40000)+'0]'];
 let rejected=0;for(const x of bad){try{format(x)}catch(e){rejected++;check(typeof e.message==='string','error message')}}
 check(rejected===bad.length,'invalid accepted');
 // Smaller number for maximum count within the byte budget.
 const dense='['+Array(30000).fill('123').join(',')+']';
 const r=format(dense,'compact');check(r.text===dense&&r.stats.values===30001,'dense');
 check(format('{"a":[1,2]}').text==='{\n  "a": [\n    1,\n    2\n  ]\n}','indent');
 check(format('{"a":[1,2]}').stats.maxDepth===2,'depth');
 let line=false;try{format('{\n "a": }')}catch(e){line=e.message.includes('Строка 2')}
 check(line,'diagnostic');
 return {roundtrips:cases.length,rejected,stressValues:r.stats.values,other:3};
}
console.log('PASS JSON workbench',testJSONWorkbench(formatNexusJSON));

function testJSONSeeded(format){
 let seed=20261205;
 const rand=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 function value(depth){
  const choice=rand(depth<5?7:5);
  if(choice===0)return null;if(choice===1)return !!rand(2);
  if(choice===2)return (rand(100000)-50000)/100;
  if(choice===3)return ['русский 🌍','\n\t"\\','<svg>','',String.fromCharCode(0),'\\u0061'][rand(6)];
  if(choice===4)return rand(100000);
  if(choice===5)return Array.from({length:rand(5)},()=>value(depth+1));
  return Object.fromEntries(Array.from({length:rand(5)},(_,i)=>['ключ '+i,value(depth+1)]));
 }
 for(let i=0;i<1000;i++){
  const raw=JSON.stringify(value(0)),pretty=format(raw,'pretty').text;
  if(format(pretty,'compact').text!==raw||JSON.stringify(JSON.parse(pretty))!==raw)throw Error('roundtrip '+i);
 }
 const deep='['.repeat(32)+Array(33000).fill('0').join(',')+']'.repeat(32);
 if(format(deep,'compact').text!==deep)throw Error('valid bounded compact');
 let rejected=0;
 for(const f of [()=>format(deep,'pretty'),()=>format('"'+String.fromCharCode(0xd800)+'"')]){
  try{f()}catch(_){rejected++}
 }
 if(rejected!==2||format('"\\ud800"','compact').text!=='"\\ud800"')throw Error('limits or escaped lexeme');
 return {seededRoundtrips:1000,rejected,escapedSurrogatePreserved:true};
}
console.log('PASS JSON seeded roundtrips',testJSONSeeded(formatNexusJSON));
