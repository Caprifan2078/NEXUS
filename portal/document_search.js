'use strict';
// A bounded, literal, local search. No document text is sent or persisted.
const NEXUS_SEARCH_LIMITS=Object.freeze({files:100,fileBytes:1024*1024,totalBytes:8*1024*1024,query:160,results:500});
async function searchNexusDocuments(files,query,caseSensitive=false,progress=()=>{},cancelled=()=>false){
 const l=NEXUS_SEARCH_LIMITS;
 if(typeof query!=='string'||!query.trim()||query.length>l.query||/[\r\n]/.test(query))throw Error('Введите запрос длиной от 1 до 160 символов без переноса строки.');
 if(!Array.isArray(files)||!files.length||files.length>l.files)throw Error('Выберите от 1 до 100 файлов.');
 let total=0;
 for(const f of files){if(!f||typeof f.name!=='string'||!Number.isSafeInteger(f.size)||f.size<0||f.size>l.fileBytes)throw Error('Лимит одного файла: 1 МиБ.');total+=f.size;if(total>l.totalBytes)throw Error('Лимит всех файлов: 8 МиБ.')}
 const re=new RegExp(query.replace(/[.*+?^\x24{}()|[\]\\]/g,'\\$&'),caseSensitive?'u':'iu');
 const rows=[],skipped=[],fileStats=[];let matchedLines=0,checked=0,decodedBytes=0;
 for(let i=0;i<files.length;i++){
  if(cancelled())return null;
  const f=files[i];let content;
  try{
   const bytes=await f.arrayBuffer();
   if(bytes.byteLength!==f.size)throw Error('Размер файла изменился.');
   const docx=/\.docx$/i.test(f.name);
   content=docx?await readNexusDocx(bytes):new TextDecoder('utf-8',{fatal:true}).decode(bytes);
   const decoded=docx?new TextEncoder().encode(content).length:bytes.byteLength;
   if(decodedBytes+decoded>l.totalBytes)throw Error('Лимит извлечённого текста всех файлов: 8 МиБ.');
   decodedBytes+=decoded;
   if(content.includes('\0'))throw Error('Двоичные данные не поддерживаются.');
  }catch(e){if(cancelled())return null;skipped.push({file:f.name,fileIndex:i+1,reason:String(e.message||e)});progress(i+1,files.length);continue}
  if(cancelled())return null;
  checked++;
  const stats={file:f.name,fileIndex:i+1,matchedLines:0,shown:0};fileStats.push(stats);
  content=content.replace(/\r\n?/g,'\n');
  // Scan one line at a time: avoid allocating millions of array entries for newline-heavy files.
  let deadline=performance.now()+12;
  for(let offset=0,n=0;offset<=content.length;n++){
   if(n%1024===0){
    if(cancelled())return null;
    if(performance.now()>=deadline){await new Promise(r=>setTimeout(r,0));if(cancelled())return null;deadline=performance.now()+12}
   }
   const next=content.indexOf('\n',offset),end=next===-1?content.length:next;
   const line=content.slice(offset,end);offset=end+1;
   const match=re.exec(line);if(!match)continue;
   matchedLines++;stats.matchedLines++;
   if(rows.length<l.results){
    let start=Math.max(0,match.index-45),end=Math.min(line.length,Math.max(start+240,match.index+match[0].length));
    if(start>0&&/[\uDC00-\uDFFF]/.test(line[start]))start--;
    if(end<line.length&&/[\uDC00-\uDFFF]/.test(line[end]))end++;
    stats.shown++;rows.push({file:f.name,fileIndex:i+1,line:n+1,column:match.index+1,snippet:(start?'…':'')+line.slice(start,end)+(end<line.length?'…':'')});
   }
  }
  progress(i+1,files.length);
 }
 if(cancelled())return null;
 return {query,caseSensitive:!!caseSensitive,checked,matchedLines,shown:rows.length,truncated:matchedLines>rows.length,skipped,rows,fileStats};
}
if(typeof module!=='undefined')module.exports={searchNexusDocuments,NEXUS_SEARCH_LIMITS};
