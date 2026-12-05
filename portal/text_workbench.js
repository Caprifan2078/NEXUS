'use strict';
// Deliberate, deterministic text transformations; no original-file writes.
const TEXT_WORK_LIMIT=256*1024;
function textWorkBytes(s){let n=0;for(const c of s){const p=c.codePointAt(0);n+=p<=127?1:p<=2047?2:p<=65535?3:4}return n}
function textWorkStats(text){
 if(typeof text!=='string'||text.length>TEXT_WORK_LIMIT||textWorkBytes(text)>TEXT_WORK_LIMIT||text.includes('\0')||/[\uD800-\uDFFF]/u.test(text))throw Error('Текст должен быть не больше 256 КиБ и без NUL или повреждённых символов Unicode.');
 const normalized=text.replace(/\r\n?/g,'\n');
 return {bytes:textWorkBytes(text),characters:Array.from(text).length,words:(text.match(/[\p{L}\p{N}]+(?:[-’'][\p{L}\p{N}]+)*/gu)||[]).length,lines:normalized===''?0:normalized.split('\n').length};
}
function transformNexusText(text,operation){
 const before=textWorkStats(text);
 let output=text;
 const lines=text.replace(/\r\n?/g,'\n').split('\n');
 const finalNewline=lines.length>1&&lines.at(-1)==='';
 if(finalNewline)lines.pop();
 switch(operation){
  case 'stats':break;
  case 'trim':output=lines.map(s=>s.replace(/^[ \t]+|[ \t]+$/g,'')).join('\n')+(finalNewline?'\n':'');break;
  case 'spaces':output=lines.map(s=>s.replace(/[ \t]+/g,' ').replace(/^ | $/g,'')).join('\n')+(finalNewline?'\n':'');break;
  case 'unique':output=[...new Set(lines)].join('\n')+(finalNewline?'\n':'');break;
  case 'sort':output=lines.sort((a,b)=>a<b?-1:a>b?1:0).join('\n')+(finalNewline?'\n':'');break;
  case 'blank':output=lines.filter(s=>!/^[ \t]*$/.test(s)).join('\n');if(output&&finalNewline)output+='\n';break;
  case 'lf':output=text.replace(/\r\n?/g,'\n');break;
  default:throw Error('Неизвестная операция.');
 }
 const after=textWorkStats(output);
 return {text:output,before,after,changed:text!==output};
}
if(typeof module!=='undefined')module.exports={transformNexusText,textWorkStats,TEXT_WORK_LIMIT};
