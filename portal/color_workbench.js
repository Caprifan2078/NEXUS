'use strict';
// Opaque 8-bit sRGB only. No CSS evaluation or user-controlled style fragments.
function nexusHSLRGB(h,s,l){
 if(![h,s,l].every(Number.isFinite)||h<0||h>360||s<0||s>100||l<0||l>100)throw Error('HSL вне диапазона.');
 h=(h%360)/60;s/=100;l/=100;
 const c=(1-Math.abs(2*l-1))*s,x=c*(1-Math.abs(h%2-1)),m=l-c/2;
 const a=h<1?[c,x,0]:h<2?[x,c,0]:h<3?[0,c,x]:h<4?[0,x,c]:h<5?[x,0,c]:[c,0,x];
 return a.map(v=>Math.max(0,Math.min(255,Math.round((v+m)*255))));
}
function parseNexusColor(text){
 if(typeof text!=='string'||text.length>100)throw Error('Некорректный цвет.');
 const s=text.trim();let m;
 if(/^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i.test(s)){
  let h=s.slice(1);if(h.length===3)h=[...h].map(c=>c+c).join('');
  return [0,2,4].map(i=>parseInt(h.slice(i,i+2),16));
 }
 if((m=/^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$/i.exec(s))){
  const a=m.slice(1).map(Number);if(a.every(v=>v<=255))return a;
 }
 if((m=/^hsl\(\s*(\d{1,3}(?:\.\d{1,6})?)\s*,\s*(\d{1,3}(?:\.\d{1,6})?)%\s*,\s*(\d{1,3}(?:\.\d{1,6})?)%\s*\)$/i.exec(s)))return nexusHSLRGB(...m.slice(1).map(Number));
 throw Error('Введите #RGB, #RRGGBB, rgb(0, 0, 0) или hsl(0, 0%, 0%).');
}
function describeNexusColor(a){
 if(!Array.isArray(a)||a.length!==3||!a.every(x=>Number.isInteger(x)&&x>=0&&x<=255))throw Error('Некорректный RGB.');
 const [r,g,b]=a.map(v=>v/255),max=Math.max(r,g,b),min=Math.min(r,g,b),d=max-min,l=(max+min)/2;
 let h=0,s=0;if(d){s=d/(1-Math.abs(2*l-1));h=60*(max===r?(g-b)/d:max===g?(b-r)/d+2:(r-g)/d+4);h=(h+360)%360}
 const linear=a.map(v=>{const x=v/255;return x<=0.04045?x/12.92:((x+0.055)/1.055)**2.4});
 return {hex:'#'+a.map(v=>v.toString(16).padStart(2,'0')).join('').toUpperCase(),rgb:a.slice(),hsl:[h,s*100,l*100],luminance:0.2126*linear[0]+0.7152*linear[1]+0.0722*linear[2]};
}
function nexusContrast(a,b){return (Math.max(a.luminance,b.luminance)+0.05)/(Math.min(a.luminance,b.luminance)+0.05)}
function analyzeNexusColors(foreground,background){
 const fg=describeNexusColor(parseNexusColor(foreground)),bg=describeNexusColor(parseNexusColor(background)),ratio=nexusContrast(fg,bg);
 const black=describeNexusColor([0,0,0]),white=describeNexusColor([255,255,255]);
 const bk=nexusContrast(black,bg),wh=nexusContrast(white,bg);
 const best=bk>=wh?black:white;
 // Find first passing blend toward the more contrasting extreme, scanning
 // 256 quantized steps; not a perceptual or globally optimal palette.
 let suggestion=fg;
 if(ratio<4.5){
  for(let i=1;i<=255;i++){
   const a=fg.rgb.map((v,j)=>Math.round(v+(best.rgb[j]-v)*i/255));
   const c=describeNexusColor(a);
   if(nexusContrast(c,bg)>=4.5){suggestion=c;break}
  }
 }
 return {version:1,kind:'nexus-color-contrast',foreground:fg,background:bg,ratio,aaNormal:ratio>=4.5,aaLarge:ratio>=3,aaaNormal:ratio>=7,aaaLarge:ratio>=4.5,bestBlackWhite:{hex:best.hex,ratio:Math.max(bk,wh)},suggestion:{hex:suggestion.hex,ratio:nexusContrast(suggestion,bg)}};
}
if(typeof module!=='undefined')module.exports={parseNexusColor,describeNexusColor,analyzeNexusColors};
