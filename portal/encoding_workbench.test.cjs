'use strict';
const {transformNexusEncoding}=require('./encoding_workbench.js');
function testEncoding(run){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const cases=[['','base64',''],['f','base64','Zg=='],['fo','base64','Zm8='],['foo','base64','Zm9v'],['foobar','base64','Zm9vYmFy'],['Привет','base64','0J/RgNC40LLQtdGC'],['🌍','base64','8J+MjQ=='],['🌍','base64url','8J-MjQ'],['Я','hex','d0af'],['a +/?#','url','a%20%2B%2F%3F%23']];
 for(const [text,format,encoded] of cases){
  check(run(text,format,'encode').text===encoded,'encode '+format);
  check(run(encoded,format,'decode').text===text,'decode '+format);
 }
 check(run('D0AF','hex','decode').text==='Я','uppercase hex');
 check(run('a+b','url','decode').text==='a+b','plus stays literal');
 const invalid=[['A','base64'],['Zh==','base64'],['Zg','base64'],['Zg== ','base64'],['Zg==','base64url'],['Zh','base64url'],['8J+MjQ','base64url'],['//8=','base64'],['c080','hex'],['eda080','hex'],['f4908080','hex'],['a','hex'],['zz','hex'],['%','url'],['%FF','url'],['%ED%A0%80','url']];
 let rejected=0;for(const [x,f] of invalid){try{run(x,f,'decode')}catch(_){rejected++}}
 for(const f of [()=>run(String.fromCharCode(0xd800),'hex','encode'),()=>run('x'.repeat(262145),'hex','encode'),()=>run('🌍'.repeat(131072),'url','encode'),()=>run('a','bad','encode'),()=>run('a','hex','bad')]){try{f()}catch(_){rejected++}}
 check(rejected===invalid.length+5,'invalid rejection');
 const stress='я🌍'.repeat(16000);
 for(const f of ['base64','base64url','hex','url']){const encoded=run(stress,f,'encode').text; if(encoded.length<=262144)check(run(encoded,f,'decode').text===stress,'stress '+f)}
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<1000;i++){
  let text='';for(let j=0,n=rnd(40);j<n;j++){let cp=rnd(0x110000);if(cp>=0xd800&&cp<=0xdfff)cp=32;text+=String.fromCodePoint(cp)}
  for(const f of ['base64','base64url','hex','url'])check(run(run(text,f,'encode').text,f,'decode').text===text,'seeded '+f);
 }
 return {vectors:cases.length,rejected,seededRoundtrips:4000,stressUnits:stress.length};
}
console.log('PASS text encodings',testEncoding(transformNexusEncoding));
