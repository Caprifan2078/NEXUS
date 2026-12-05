'use strict';
const {inspectNexusRaster,fitNexusRaster}=require('./image_workbench.js');
function testRaster(inspect,fit){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const ascii=s=>[...s].map(c=>c.charCodeAt(0)),be=x=>[x>>>24,x>>>16&255,x>>>8&255,x&255],le=x=>be(x).reverse();
 const pngChunk=(s,d)=>[...be(d.length),...ascii(s),...d,0,0,0,0];
 const png=(w,h,extra=[])=>Uint8Array.from([137,80,78,71,13,10,26,10,...pngChunk('IHDR',[...be(w),...be(h),8,6,0,0,0]),...extra,...pngChunk('IDAT',[1]),...pngChunk('IEND',[])]);
 const jpg=(w,h)=>Uint8Array.from([255,216,255,192,0,8,8,h>>8,h&255,w>>8,w&255,0,255,218,0,2,255,217]);
 const chunk=(s,d)=>[...ascii(s),...le(d.length),...d,...(d.length%2?[0]:[])];
 const webp=(...chunks)=>{const a=[...ascii('WEBP'),...chunks.flat()];return Uint8Array.from([...ascii('RIFF'),...le(a.length),...a])};
 const lossless=(w,h)=>chunk('VP8L',[47,...le((w-1)|((h-1)<<14))]);
 const lossy=(w,h)=>chunk('VP8 ',[0,0,0,157,1,42,w&255,w>>8,h&255,h>>8]);
 check(inspect(png(640,480)).width===640,'png');
 check(inspect(jpg(640,480)).height===480,'jpeg');
 check(inspect(webp(lossless(640,480))).width===640,'webp lossless');
 check(inspect(webp(lossy(640,480))).height===480,'webp lossy');
 check(inspect(webp(chunk('VP8X',[0,0,0,0,127,2,0,223,1,0]),lossless(640,480))).height===480,'extended webp');
 check(fit(400,200,100,100).height===50,'fit');
 check(fit(400,200,800,800).width===400,'no upscale');
 check(fit(400,200,800,800,true).width===800,'upscale');
 check(fit(1,8192,1,1).height===1,'thin');
 let rejected=0;
 for(const f of [()=>inspect(png(100000,1)),()=>inspect(png(8192,8192)),()=>inspect(png(1,1,pngChunk('acTL',[0,0,0,1,0,0,0,0]))),()=>inspect(png(1,1).slice(0,-1)),()=>inspect(jpg(100,100).slice(0,-1)),()=>inspect(webp(chunk('ANIM',[0,0,0,0,0,0]),lossless(1,1))),()=>inspect(webp(chunk('VP8X',[2,0,0,0,0,0,0,0,0,0]),lossless(1,1))),()=>inspect(webp(chunk('VP8X',[0,0,0,0,1,0,0,0,0,0]),lossless(1,1))),()=>inspect(webp(lossless(1,1),lossless(1,1))),()=>inspect(Uint8Array.from(ascii('<svg onload=alert(1)>'))),()=>fit(10,10,0,100),()=>fit(1,1,8192,8192,true)]){try{f()}catch(_){rejected++}}
 check(rejected===12,'reject');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<5000;i++){
  const w=1+rnd(2000),h=1+rnd(2000),mw=1+rnd(2000),mh=1+rnd(2000),d=fit(w,h,mw,mh);
  check(d.width<=mw&&d.height<=mh&&d.width<=w&&d.height<=h,'fit bounds');
  check(inspect(png(w,h)).height===h&&inspect(jpg(w,h)).width===w&&inspect(webp(lossless(w,h))).height===h,'dimensions');
 }
 return {fixtures:9,rejected,seeded:5000};
}
console.log('PASS raster preflight',testRaster(inspectNexusRaster,fitNexusRaster));
