'use strict';
const {transformNexusText,textWorkStats}=require('./text_workbench.js');
function testTextWorkbench(run,stats){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const cases=[
 ['  А \t\r\n Б  \r\n','trim','А\nБ\n'],
 [' А \t Б \n   В  ','spaces','А Б\nВ'],
 ['б\nа\nб\n','unique','б\nа\n'],
 ['б\nа\nб\n','sort','а\nб\nб\n'],
 ['\n \t\nа\n\n','blank','а\n'],
 ['\r\n\r','lf','\n\n'],
 ['','unique',''],
 ['a\r\nb','stats','a\r\nb'],
 ['a\n\n','unique','a\n\n'],
 ['\u00a0A\u00a0','trim','\u00a0A\u00a0'],
 ['<svg onload=alert(1)>','stats','<svg onload=alert(1)>']
 ];
 for(const [input,op,want] of cases){const r=run(input,op);check(r.text===want&&r.changed===(input!==want),op)}
 const st=stats('Ёлка 🌍\r\nhello-world');check(st.bytes===26&&st.characters===19&&st.words===2&&st.lines===2,JSON.stringify(st));
 check(stats('').lines===0,'empty');
 const dense='а\n'.repeat(65000);const result=run(dense,'unique');check(result.text==='а\n'&&result.before.lines===65001,'large input');
 let rejected=0;for(const f of [()=>run('x','bad'),()=>stats(null),()=>stats('x\0'),()=>stats('я'.repeat(131073)),()=>stats('x'.repeat(262145))]){try{f()}catch(_){rejected++}}
 check(rejected===5,'limits');
 return {transformations:cases.length,other:3,rejected,stressLines:65001};
}
console.log('PASS text workbench',testTextWorkbench(transformNexusText,textWorkStats));

require('node:assert/strict').throws(()=>transformNexusText('\ud800','stats'));
