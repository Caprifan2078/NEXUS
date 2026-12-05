'use strict';
// Self-contained function: only trusted source is copied into the dedicated worker.
// User patterns and text travel as data, never as JavaScript source.
function scanNexusRegex(pattern,text,flags){
 if(typeof pattern!=='string'||!pattern.length||pattern.length>512||typeof text!=='string'||text.length>131072)throw Error('Лимит: шаблон 1–512 и текст до 131072 единиц UTF-16.');
 if(typeof flags!=='string'||!/^[ims]*$/.test(flags)||new Set(flags).size!==flags.length)throw Error('Некорректные флаги.');
 const re=new RegExp(pattern,'gu'+flags),rows=[];
 function preview(s,limit){
  if(s===undefined)return null;
  let end=Math.min(s.length,limit);
  if(end<s.length&&/[\uDC00-\uDFFF]/.test(s[end]))end--;
  return {text:s.slice(0,end),length:s.length,truncated:end<s.length};
 }
 let match,truncated=false;
 while((match=re.exec(text))!==null){
  if(rows.length===500){truncated=true;break}
  rows.push({offset:match.index,length:match[0].length,match:preview(match[0],240),
   groups:match.slice(1,9).map(s=>preview(s,120)),groupCount:match.length-1});
  if(match[0].length===0){
   const code=text.codePointAt(re.lastIndex);
   re.lastIndex+=code!==undefined&&code>0xffff?2:1;
  }
 }
 return {pattern,flags:'gu'+flags,rows,truncated};
}
function nexusRegexWorkerSource(){
 return "'use strict';\n"+scanNexusRegex.toString()+"\nself.onmessage=e=>{try{const d=e.data;self.postMessage({ok:true,result:scanNexusRegex(d.pattern,d.text,d.flags)})}catch(err){self.postMessage({ok:false,error:String(err.message||err).slice(0,512)})}};";
}
if(typeof module!=='undefined')module.exports={scanNexusRegex,nexusRegexWorkerSource};
