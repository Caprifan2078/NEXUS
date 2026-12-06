'use strict';
// A deliberately limited DOCX reader: standard word/document.xml only.
// No extraction to disk, external relationships, macros, or HTML rendering.
const NEXUS_DOCX_XML_LIMIT=2*1024*1024;
async function readNexusDocx(bytes){
 const data=new Uint8Array(bytes),v=new DataView(data.buffer,data.byteOffset,data.byteLength);
 const fail=()=>{throw Error('Повреждённый или неподдерживаемый DOCX.')};
 const u16=i=>v.getUint16(i,true),u32=i=>v.getUint32(i,true);
 if(data.length<22||data.length>1024*1024)fail();
 let end=-1;
 for(let i=data.length-22;i>=Math.max(0,data.length-65557);i--)if(u32(i)===0x06054b50&&i+22+u16(i+20)===data.length){end=i;break}
 if(end<0||u16(end+4)||u16(end+6))fail();
 const count=u16(end+10),size=u32(end+12),start=u32(end+16);
 if(!count||count>4096||count!==u16(end+8)||start+size!==end)fail();
 const target='word/document.xml',decoder=new TextDecoder('utf-8',{fatal:true});
 let cursor=start,entry=null;
 for(let i=0;i<count;i++){
  if(cursor+46>end||u32(cursor)!==0x02014b50)fail();
  const flags=u16(cursor+8),method=u16(cursor+10),crc=u32(cursor+16),compressed=u32(cursor+20),plain=u32(cursor+24);
  const namesize=u16(cursor+28),extra=u16(cursor+30),comment=u16(cursor+32),disk=u16(cursor+34),local=u32(cursor+42);
  const next=cursor+46+namesize+extra+comment;
  if(next>end||disk)fail();
  // Compare exact ASCII bytes without decoding arbitrary names from other entries.
  const name=data.subarray(cursor+46,cursor+46+namesize);
  if(name.length===target.length&&name.every((c,j)=>c===target.charCodeAt(j))){
   if(entry)fail();entry={flags,method,crc,compressed,plain,local};
  }
  cursor=next;
 }
 if(cursor!==end||!entry)fail();
 const {flags,method,crc,compressed,plain,local}=entry;
 if(flags&~0x080e||![0,8].includes(method)||plain>NEXUS_DOCX_XML_LIMIT||!plain||!compressed||local+30>start||u32(local)!==0x04034b50)fail();
 if(u16(local+6)!==flags||u16(local+8)!==method)fail();
 const localFields=[u32(local+14),u32(local+18),u32(local+22)],expectedFields=[crc,compressed,plain];
 if(localFields.some((value,i)=>value!==expectedFields[i]&&(!(flags&8)||value!==0)))fail();
 const nameSize=u16(local+26),offset=local+30+nameSize+u16(local+28);
 if(nameSize!==target.length||offset+compressed>start||!data.subarray(local+30,local+30+nameSize).every((c,j)=>c===target.charCodeAt(j)))fail();
 if(flags&8){
  const descriptor=offset+compressed;
  const matches=i=>i+12<=start&&u32(i)===crc&&u32(i+4)===compressed&&u32(i+8)===plain;
  if(!matches(descriptor)&&!(descriptor+4<=start&&u32(descriptor)===0x08074b50&&matches(descriptor+4)))fail();
 }
 let xmlBytes;
 const packed=data.subarray(offset,offset+compressed);
 if(method===0){if(compressed!==plain)fail();xmlBytes=packed}
 else{
  if(typeof DecompressionStream!=='function')throw Error('Браузер не поддерживает распаковку DOCX.');
  let stream;try{stream=new DecompressionStream('deflate-raw')}catch(e){throw Error('Браузер не поддерживает распаковку DOCX.')}
  const reader=new Blob([packed]).stream().pipeThrough(stream).getReader();
  xmlBytes=new Uint8Array(plain);let used=0;
  try{
   while(true){const {done,value}=await reader.read();if(done)break;if(used+value.length>plain){await reader.cancel();fail()}xmlBytes.set(value,used);used+=value.length}
   if(used!==plain)fail();
  }catch(e){try{await reader.cancel()}catch(_){}throw e}
  finally{reader.releaseLock()}
 }
 if(crc32(xmlBytes)!==crc)fail();
 const xml=decoder.decode(xmlBytes);
 if(xml.includes('\0')||/<!DOCTYPE|<!ENTITY/i.test(xml))fail();
 const doc=new DOMParser().parseFromString(xml,'application/xml');
 if(doc.getElementsByTagNameNS('*','parsererror').length)fail();
 const root=doc.documentElement,ns=root.namespaceURI;
 if(root.localName!=='document'||!['http://schemas.openxmlformats.org/wordprocessingml/2006/main','http://purl.oclc.org/ooxml/wordprocessingml/main'].includes(ns))fail();
 const body=Array.from(root.children).find(e=>e.localName==='body'&&e.namespaceURI===ns);
 if(!body)fail();
 const parts=[];let units=0,paragraphs=0;
 const walker=doc.createTreeWalker(body,1);
 let node=walker.nextNode();
 while(node){
  if(node.namespaceURI===ns){
   let part='';
   if(node.localName==='p'){if(paragraphs++)part='\n'}
   else if(node.localName==='t'){
    // Valid Word text is a leaf. Reject nested markup to avoid repeatedly walking hostile subtrees.
    if(node.childElementCount)fail();part=node.textContent;
   }
   else if(node.localName==='tab')part='\t';
   else if(node.localName==='br'||node.localName==='cr')part='\n';
   if(part){units+=part.length;if(units>1024*1024)throw Error('Лимит извлечённого текста: 1 МиБ.');parts.push(part)}
  }
  node=walker.nextNode();
 }
 const text=parts.join('');
 if(new TextEncoder().encode(text).length>1024*1024)throw Error('Лимит извлечённого текста: 1 МиБ.');
 return text;
}
