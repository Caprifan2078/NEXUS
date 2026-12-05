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
// Restricted expression grammar; reduced rational intermediates, no eval.
// One final rounding step avoids cumulative rounding of intermediate divisions.
function calculateNexusExpression(source,places=2,rounding='even'){
 if(typeof source!=='string'||source.length>2048)throw Error('Выражение: до 2048 символов.');
 if(!Number.isInteger(places)||places<0||places>60||!['even','away','zero'].includes(rounding))throw Error('Некорректные параметры округления.');
 const text=source.replace(/×/g,'*').replace(/÷/g,'/').replace(/−/g,'-');
 let i=0,tokens=0;
 const limit=10n**512n;
 const abs=x=>x<0n?-x:x;
 function gcd(a,b){a=abs(a);b=abs(b);while(b){const t=a%b;a=b;b=t}return a}
 function rational(n,d){
  if(!d)throw Error('Деление на ноль.');
  if(!n)return {n:0n,d:1n};
  if(d<0n){n=-n;d=-d}
  const g=gcd(n,d);n/=g;d/=g;
  if(abs(n)>=limit||d>=limit)throw Error('Промежуточная дробь превышает 512 цифр.');
  return {n,d};
 }
 function skip(){while(i<text.length&&/[ \t\r\n]/.test(text[i]))i++}
 function token(){if(++tokens>512)throw Error('Слишком много элементов выражения.')}
 function fail(){throw Error('Некорректное выражение: позиция '+(i+1)+'.')}
 function take(c){skip();if(text[i]===c){i++;token();return true}return false}
 function atom(depth){
  if(depth>32)throw Error('Слишком глубокая вложенность.');
  skip();let a;
  if(take('+'))return atom(depth+1);
  if(take('-')){const b=atom(depth+1);return {n:-b.n,d:b.d}}
  if(take('(')){a=sum(depth+1);if(!take(')'))fail()}
  else{
   const m=/[0-9]+(?:[.,][0-9]+)?/y;m.lastIndex=i;
   const hit=m.exec(text);if(!hit)fail();i=m.lastIndex;token();
   const v=parseNexusDecimal(hit[0]);a=rational(v.coef,decimalPow(v.scale));
  }
  if(take('%'))a=rational(a.n,a.d*100n);
  return a;
 }
 function product(depth){
  let a=atom(depth);
  while(true){
   if(take('*')){const b=atom(depth);a=rational(a.n*b.n,a.d*b.d)}
   else if(take('/')){const b=atom(depth);a=rational(a.n*b.d,a.d*b.n)}
   else return a;
  }
 }
 function sum(depth){
  let a=product(depth);
  while(true){
   if(take('+')){const b=product(depth);a=rational(a.n*b.d+b.n*a.d,a.d*b.d)}
   else if(take('-')){const b=product(depth);a=rational(a.n*b.d-b.n*a.d,a.d*b.d)}
   else return a;
  }
 }
 const value=sum(0);skip();if(i!==text.length)fail();
 const numerator=abs(value.n)*decimalPow(places),den=value.d;
 let coef=numerator/den;
 const remainder=numerator%den,twice=remainder*2n;
 if(rounding!=='zero'&&(twice>den||(twice===den&&(rounding==='away'||coef%2n===1n))))coef++;
 if(value.n<0n)coef=-coef;
 return {value:decimalString(coef,places,false),exact:remainder===0n,fraction:value.n.toString()+'/'+value.d.toString(),places,rounding};
}
if(typeof module!=='undefined')module.exports={calculateNexusDecimal,parseNexusDecimal,calculateNexusExpression};
