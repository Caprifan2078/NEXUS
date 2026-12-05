'use strict';
const {parseNexusColor,describeNexusColor,analyzeNexusColors}=require('./color_workbench.js');
function testColors(parse,describe,analyze){
 const check=(v,m)=>{if(!v)throw Error(m)};
 check(describe(parse('#abc')).hex==='#AABBCC','short hex');
 check(describe(parse('rgb(64, 224, 208)')).hex==='#40E0D0','rgb');
 check(describe(parse('hsl(0,100%,50%)')).hex==='#FF0000','red');
 check(describe(parse('hsl(120,100%,50%)')).hex==='#00FF00','green');
 check(describe(parse('hsl(240,100%,50%)')).hex==='#0000FF','blue');
 check(describe(parse('hsl(360,100%,50%)')).hex==='#FF0000','wrap');
 check(analyze('#000','#fff').ratio===21,'black white');
 check(analyze('#123','#123').ratio===1,'same');
 check(!analyze('#777','#fff').aaNormal&&analyze('#767676','#fff').aaNormal,'threshold');
 check(analyze('#777','#fff').suggestion.ratio>=4.5,'suggestion');
 check(analyze('#fff','#fff').bestBlackWhite.hex==='#000000','extreme');
 let rejected=0;for(const x of ['red','#ab','#abcd','#12345678','rgb(256,0,0)','rgb(-1,0,0)','rgb(1.2,0,0)','hsl(361,50%,50%)','hsl(0,101%,50%)','rgba(0,0,0,1)','url(x)','hsl(NaN,0%,0%)','x'.repeat(101)]){try{parse(x)}catch(_){rejected++}}
 check(rejected===13,'reject');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<5000;i++){
  const a=describe([rnd(256),rnd(256),rnd(256)]),b=describe([rnd(256),rnd(256),rnd(256)]);
  const h=a.hsl.map(x=>x.toFixed(6));const rgb=parse('hsl('+h[0]+','+h[1]+'%,'+h[2]+'%)');
  check(rgb.every((x,j)=>x===a.rgb[j]),'HSL roundtrip');
  const r=analyze(a.hex,b.hex),q=analyze(b.hex,a.hex);
  check(r.ratio===q.ratio&&r.ratio>=1&&r.ratio<=21,'symmetry and bounds');
  check(r.bestBlackWhite.ratio>=4.5&&r.suggestion.ratio>=4.5,'contrast recommendation');
  check(r.aaNormal===(r.ratio>=4.5)&&r.aaaNormal===(r.ratio>=7),'unrounded thresholds');
 }
 return {fixtures:11,rejected,seeded:5000};
}
console.log('PASS color workbench',testColors(parseNexusColor,describeNexusColor,analyzeNexusColors));
