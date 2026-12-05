'use strict';
// Bounded preflight of common static raster containers, not a full decoder.
const NEXUS_IMAGE_BYTES=12*1024*1024,NEXUS_IMAGE_PIXELS=16000000,NEXUS_IMAGE_EDGE=8192;
function nexusImageSize(w,h){
 if(!Number.isInteger(w)||!Number.isInteger(h)||w<1||h<1||w>NEXUS_IMAGE_EDGE||h>NEXUS_IMAGE_EDGE||w*h>NEXUS_IMAGE_PIXELS)throw Error('Размер изображения превышает лимит 8192 на сторону / 16 Мп.');
 return {width:w,height:h};
}
function inspectNexusRaster(b){
 if(!(b instanceof Uint8Array)||b.length<12||b.length>NEXUS_IMAGE_BYTES)throw Error('Файл должен быть от 12 байт до 12 МиБ.');
 const v=new DataView(b.buffer,b.byteOffset,b.byteLength),n=b.length;
 const u16=(p,l=false)=>v.getUint16(p,l),u32=(p,l=false)=>v.getUint32(p,l);
 const tag=(p,s)=>p+s.length<=n&&[...s].every((c,i)=>b[p+i]===c.charCodeAt(0));
 const bad=()=>{throw Error('Повреждённый или неподдерживаемый растровый файл.')};
 const animated=()=>{throw Error('Анимированные изображения не поддерживаются.')};
 let dim=null,mime;
 if([137,80,78,71,13,10,26,10].every((x,i)=>b[i]===x)){
  mime='image/png';let p=8,ended=false,data=false,chunks=0;
  while(p+12<=n){
   if(++chunks>10000)bad();
   const len=u32(p),end=p+12+len;if(end>n)bad();
   if(tag(p+4,'acTL')||tag(p+4,'fcTL')||tag(p+4,'fdAT'))animated();
   if(p===8){
    if(!tag(p+4,'IHDR')||len!==13)bad();
    dim=nexusImageSize(u32(p+8),u32(p+12));
   }else if(tag(p+4,'IHDR'))bad();
   if(tag(p+4,'IDAT'))data=true;
   if(tag(p+4,'IEND')){if(len!==0||end!==n)bad();ended=true;break}
   p=end;
  }
  if(!ended||!data||!dim)bad();
 }else if(b[0]===255&&b[1]===216){
  mime='image/jpeg';let p=2,scan=false,segments=0;
  if(b[n-2]!==255||b[n-1]!==217)bad();
  while(p<n){
   if(++segments>10000||b[p++]!==255)bad();
   while(p<n&&b[p]===255)p++;
   if(p>=n)bad();const marker=b[p++];
   if(marker===217||marker===216||marker===0||marker>=208&&marker<=215)bad();
   if(p+2>n)bad();const len=u16(p);if(len<2||p+len>n)bad();
   if(marker>=192&&marker<=207&&![196,200,204].includes(marker)){
    if(![192,193,194].includes(marker)||len<8||dim)bad();
    dim=nexusImageSize(u16(p+5),u16(p+3));
   }
   if(marker===218){if(!dim)bad();scan=true;break}
   p+=len;
  }
  if(!scan)bad();
 }else if(tag(0,'RIFF')&&tag(8,'WEBP')){
  mime='image/webp';if(u32(4,true)!==n-8)bad();
  let p=12,canvas=null,chunks=0;
  while(p+8<=n){
   if(++chunks>10000)bad();
   const len=u32(p+4,true),q=p+8,end=q+len+(len%2);if(end>n)bad();
   if(tag(p,'ANIM')||tag(p,'ANMF'))animated();
   if(tag(p,'VP8X')){
    if(canvas||p!==12||len!==10)bad();if(b[q]&2)animated();
    canvas=nexusImageSize(1+b[q+4]+256*b[q+5]+65536*b[q+6],1+b[q+7]+256*b[q+8]+65536*b[q+9]);
   }else if(tag(p,'VP8L')){
    if(dim||len<5||b[q]!==47)bad();
    const bits=u32(q+1,true);if(bits>>>29)bad();
    dim=nexusImageSize((bits&16383)+1,((bits>>>14)&16383)+1);
   }else if(tag(p,'VP8 ')){
    if(dim||len<10||(b[q]&1)||b[q+3]!==157||b[q+4]!==1||b[q+5]!==42)bad();
    dim=nexusImageSize(u16(q+6,true)&16383,u16(q+8,true)&16383);
   }
   p=end;
  }
  if(p!==n||!dim||canvas&&(canvas.width!==dim.width||canvas.height!==dim.height))bad();
 }else bad();
 return {mime,...dim};
}
function fitNexusRaster(w,h,maxW,maxH,upscale=false){
 nexusImageSize(w,h);
 if(!Number.isInteger(maxW)||!Number.isInteger(maxH)||maxW<1||maxH<1||maxW>NEXUS_IMAGE_EDGE||maxH>NEXUS_IMAGE_EDGE||typeof upscale!=='boolean')throw Error('Укажите целые размеры 1–8192.');
 const f=Math.min(maxW/w,maxH/h,upscale?Infinity:1);
 return nexusImageSize(Math.max(1,Math.floor(w*f+1e-9)),Math.max(1,Math.floor(h*f+1e-9)));
}
if(typeof module!=='undefined')module.exports={inspectNexusRaster,fitNexusRaster,nexusImageSize};
