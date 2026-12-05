'use strict';
// Exact finite decimal arithmetic on bounded BigInt coefficients.
// Division is explicitly rounded; no floating-point numeric conversion.
function parseNexusDecimal(text){
 if(typeof text!=='string'||text.length>260)throw Error('Слишком длинное число.');
 const m=/^([+-]?)([0-9]+)(?:[.,]([0-9]+))?$/.exec(text.trim());
 if(!m||(m[2].length+(m[3]||'').length)>120)throw Error('Введите десятичное число: до 120 цифр, без группировки и экспоненты.');
 return {coef:BigInt((m[1]==='-'?'-':'')+m[2]+(m[3]||'')),scale:(m[3]||'').length};
}
function decimalPow(n){return 10n**BigInt(n)}
function decimalString(coef,scale,trim=true){
 if(coef===0n&&trim)return '0';
 const sign=coef<0n?'-':'';
 let digits=(coef<0n?-coef:coef).toString().padStart(scale+1,'0');
 let s=scale?digits.slice(0,-scale)+'.'+digits.slice(-scale):digits;
 if(trim&&scale)s=s.replace(/0+$/,'').replace(/\.$/,'');
 return sign+s;
}
function calculateNexusDecimal(left,right,operation,places=2,rounding='even'){
 if(!['add','subtract','multiply','divide','percent'].includes(operation))throw Error('Неизвестная операция.');
 if(!Number.isInteger(places)||places<0||places>60||!['even','away','zero'].includes(rounding))throw Error('Некорректные параметры округления.');
 const a=parseNexusDecimal(left),b=parseNexusDecimal(right);
 let coef,scale,rounded=false;
 if(operation==='add'||operation==='subtract'){
  scale=Math.max(a.scale,b.scale);
  const x=a.coef*decimalPow(scale-a.scale),y=b.coef*decimalPow(scale-b.scale);
  coef=operation==='add'?x+y:x-y;
 }else if(operation==='multiply'||operation==='percent'){
  coef=a.coef*b.coef;scale=a.scale+b.scale+(operation==='percent'?2:0);
 }else{
  if(b.coef===0n)throw Error('Деление на ноль.');
  let numerator=a.coef*decimalPow(b.scale+places),denominator=b.coef*decimalPow(a.scale);
  const negative=(numerator<0n)!==(denominator<0n);
  if(numerator<0n)numerator=-numerator;if(denominator<0n)denominator=-denominator;
  coef=numerator/denominator;const remainder=numerator%denominator;
  rounded=remainder!==0n;
  const twice=remainder*2n;
  if(rounding!=='zero'&&(twice>denominator||(twice===denominator&&(rounding==='away'||coef%2n===1n))))coef++;
  if(negative)coef=-coef;
  scale=places;
 }
 return {value:decimalString(coef,scale,operation!=='divide'),exact:!rounded,operation,places:operation==='divide'?places:null,rounding:operation==='divide'?rounding:null};
}
if(typeof module!=='undefined')module.exports={calculateNexusDecimal,parseNexusDecimal};
