'use strict';
// Reversible UTF-8 text encodings, not encryption. No network or execution.
const ENCODING_LIMIT=262144,ENCODING_OUTPUT_LIMIT=1048576;
const ENCODING_ALPHABET='ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
function encodingUTF8(text){
 // encodeURIComponent rejects literal unpaired surrogates instead of replacing them.
 const escaped=encodeURIComponent(text),bytes=[];
 for(let i=0;i<escaped.length;i++){
  if(escaped[i]==='%'){bytes.push(parseInt(escaped.slice(i+1,i+3),16));i+=2}
  else bytes.push(escaped.charCodeAt(i));
 }
 return bytes;
}
function encodingText(bytes){
 const parts=bytes.map(b=>'%'+b.toString(16).padStart(2,'0'));
 try{return decodeURIComponent(parts.join(''))}catch(_){throw Error('Данные не являются корректным UTF-8 текстом.')}
}
function encodingBase64(bytes,url=false){
 const a=ENCODING_ALPHABET,parts=[];
 for(let i=0;i<bytes.length;i+=3){
  const n=bytes[i]<<16|(bytes[i+1]||0)<<8|(bytes[i+2]||0);
  parts.push(a[n>>>18]+a[n>>>12&63]+(i+1<bytes.length?a[n>>>6&63]:'=')+(i+2<bytes.length?a[n&63]:'='));
 }
 const s=parts.join('');
 return url?s.replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,''):s;
}
function decodingBase64(text,url=false){
 if(url){
  if(!/^[A-Za-z0-9_-]*$/.test(text)||text.length%4===1)throw Error('Некорректный Base64URL без дополнения.');
 }else if(!/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(text)){
  throw Error('Некорректный Base64.');
 }
 let s=url?text.replace(/-/g,'+').replace(/_/g,'/'):text;
 s=s.replace(/=+$/,'');
 let acc=0,bits=0;const bytes=[];
 for(const c of s){
  acc=acc<<6|ENCODING_ALPHABET.indexOf(c);bits+=6;
  if(bits>=8){bits-=8;bytes.push(acc>>>bits&255);acc&=(1<<bits)-1}
 }
 if(encodingBase64(bytes,url)!==text)throw Error('Неканоническое представление Base64.');
 return bytes;
}
function transformNexusEncoding(text,format,direction){
 if(typeof text!=='string'||text.length>ENCODING_LIMIT)throw Error('Входной текст больше 262144 единиц UTF-16.');
 if(!['base64','base64url','hex','url'].includes(format)||!['encode','decode'].includes(direction))throw Error('Неизвестный режим.');
 let out;
 if(direction==='encode'){
  let bytes;try{bytes=encodingUTF8(text)}catch(_){throw Error('Некорректная последовательность Unicode.')}
  if(format==='url')out=encodeURIComponent(text);
  else if(format==='hex')out=bytes.map(x=>x.toString(16).padStart(2,'0')).join('');
  else out=encodingBase64(bytes,format==='base64url');
 }else if(format==='url'){
  try{out=decodeURIComponent(text);encodingUTF8(out)}catch(_){throw Error('Некорректное URL-кодирование или UTF-8.')}
 }else if(format==='hex'){
  if(text.length%2||!/^[0-9a-fA-F]*$/.test(text))throw Error('HEX должен содержать пары шестнадцатеричных цифр.');
  const bytes=[];for(let i=0;i<text.length;i+=2)bytes.push(parseInt(text.slice(i,i+2),16));
  out=encodingText(bytes);
 }else out=encodingText(decodingBase64(text,format==='base64url'));
 if(out.length>ENCODING_OUTPUT_LIMIT)throw Error('Результат превышает лимит 1048576 единиц UTF-16.');
 return {text:out,inputUnits:text.length,outputUnits:out.length,format,direction};
}
if(typeof module!=='undefined')module.exports={transformNexusEncoding,encodingUTF8,encodingBase64,decodingBase64,ENCODING_LIMIT};
