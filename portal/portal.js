'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const sections=['home','convert','rename','duplicates','integrity','textdiff','docsearch','notes','audit','texttools','extract','jsonview','chat','images','pdf','knowledge'];
 const mobileNav=$('mobileNav');
 let mobileGroup=mobileNav;
 for(const node of document.querySelectorAll('nav > *')){
  if(node.classList.contains('nav-group')){
   mobileGroup=document.createElement('optgroup');mobileGroup.label=node.textContent;mobileNav.append(mobileGroup);
  }else if(node.tagName==='A'){mobileGroup.append(new Option(node.textContent,node.hash.slice(1)))}
 }
 mobileNav.onchange=()=>{if(sections.includes(mobileNav.value))location.hash=mobileNav.value};
 function navigate(){
  const requested=location.hash.slice(1),active=sections.includes(requested)?requested:'home';
  mobileNav.value=active;
  for(const id of sections){$(id).hidden=id!==active;const link=document.querySelector('nav a[href="#'+id+'"]');if(id===active)link.setAttribute('aria-current','page');else link.removeAttribute('aria-current')}
 }
 window.addEventListener('hashchange',navigate);navigate();
 const tools=Array.from(document.querySelectorAll('.home-grid a'));
 function filterTools(){const q=$('toolSearch').value.toLowerCase().trim().split(/\s+/).filter(Boolean);let count=0;for(const a of tools){const hay=(a.textContent+' '+a.dataset.keywords).toLowerCase();a.hidden=!q.every(t=>hay.includes(t));if(!a.hidden)count++} for(const group of document.querySelectorAll('.home-group'))group.hidden=!Array.from(group.querySelectorAll('a')).some(a=>!a.hidden); $('toolCount').textContent=count?'Найдено: '+count+' из '+tools.length:'Ничего не найдено. Измените запрос.'}
 $('toolSearch').addEventListener('input',filterTools);
 $('toolSearch').addEventListener('keydown',e=>{if(e.key==='Escape'){$('toolSearch').value='';filterTools()}else if(e.key==='Enter'){const visible=tools.filter(a=>!a.hidden);if(visible.length===1){e.preventDefault();visible[0].click()}}});
 const textInput=$('textToolsInput'),textAction=$('textToolsAction'),textOutput=$('textToolsOutput');
 let textResult=null;
 function invalidateTextResult(){textResult=null;textOutput.value='';$('textToolsSave').disabled=true;$('textToolsStatus').textContent='';}
 function updateTextStats(){
  invalidateTextResult();const value=textInput.value;
  if(value.length>100000){$('textToolsStatus').textContent='Лимит: 100 000 символов.';return}
  $('textToolsChars').textContent=String(Array.from(value).length);
  $('textToolsWords').textContent=String((value.match(/[\p{L}\p{N}][\p{L}\p{N}\p{M}]*/gu)||[]).length);
  $('textToolsLines').textContent=String(value?value.split('\n').length:0);
  $('textToolsBytes').textContent=String(new TextEncoder().encode(value).length);
 }
 textInput.addEventListener('input',updateTextStats);textAction.addEventListener('change',invalidateTextResult);
 $('textToolsRun').onclick=()=>{
  invalidateTextResult();const value=textInput.value;
  if(value.length>100000){$('textToolsStatus').textContent='Лимит: 100 000 символов.';return}
  switch(textAction.value){
   case 'trim':textResult=value.split('\n').map(s=>s.trim()).join('\n');break;
   case 'spaces':textResult=value.replace(/[ \t]+/g,' ');break;
   case 'upper':textResult=value.toUpperCase();break;
   case 'lower':textResult=value.toLowerCase();break;
   default:$('textToolsStatus').textContent='Неизвестное действие.';return;
  }
  textOutput.value=textResult;$('textToolsSave').disabled=false;$('textToolsStatus').textContent='Копия готова. Исходный текст не изменён.';
 };
 $('textToolsSave').onclick=()=>{if(textResult!==null)download(new Blob([textResult],{type:'text/plain;charset=utf-8'}),'nexus-text.txt')};
 updateTextStats();
 const extractFile=$('extractFile'),extractOutput=$('extractOutput');
 let extractRevision=0,extracted=null;
 extractFile.addEventListener('change',async()=>{
  const revision=++extractRevision,file=extractFile.files[0];
  extracted=null;extractOutput.value='';$('extractSave').disabled=$('extractEdit').disabled=true;
  if(!file){$('extractStatus').textContent='Выберите документ.';return}
  $('extractStatus').textContent='Чтение документа…';
  try{
   if(file.size>1024*1024)throw Error('Лимит файла: 1 МиБ.');
   const bytes=await file.arrayBuffer();
   if(revision!==extractRevision)return;
   if(bytes.byteLength!==file.size)throw Error('Размер файла изменился.');
   const text=/\.docx$/i.test(file.name)?await readNexusDocx(bytes):new TextDecoder('utf-8',{fatal:true}).decode(bytes);
   if(revision!==extractRevision)return;
   if(text.includes('\0'))throw Error('Двоичные данные не поддерживаются.');
   extracted=text;extractOutput.value=text;$('extractSave').disabled=false;$('extractEdit').disabled=text.length>100000;
   $('extractStatus').textContent='Текст извлечён: '+new TextEncoder().encode(text).length+' байт UTF-8.'+(text.length>100000?' Для редактора слишком большой; доступен экспорт TXT.':'');
  }catch(e){if(revision===extractRevision)$('extractStatus').textContent='Не удалось открыть: '+String(e.message||e)}
 });
 $('extractSave').onclick=()=>{if(extracted!==null)download(new Blob([extracted],{type:'text/plain;charset=utf-8'}),'nexus-document.txt')};
 $('extractEdit').onclick=()=>{
  if(extracted===null||extracted.length>100000)return;
  if(textInput.value&&textInput.value!==extracted&&!window.confirm('Заменить текущий текст в редакторе извлечённым?'))return;
  textInput.value=extracted;updateTextStats();location.hash='texttools';navigate();textInput.focus();
 };
 const jsonInput=$('jsonInput'),jsonOutput=$('jsonOutput');let jsonResult=null;
 function clearJson(){jsonResult=null;jsonOutput.value='';$('jsonSave').disabled=true;$('jsonStatus').textContent=''}
 jsonInput.addEventListener('input',clearJson);
 function formatJson(pretty){
  clearJson();
  try{
   const source=jsonInput.value;
   if(source.length>100000)throw Error('Лимит JSON: 100 000 символов.');
   JSON.parse(source); // syntax check only: never serialize the parsed numbers or keys.
   let depth=0,inString=false,escaped=false,out=[],size=0;
   const emit=value=>{size+=value.length;if(size>2*1024*1024)throw Error('Результат превышает 2 МиБ символов.');out.push(value)};
   const newline=()=>{if(pretty)emit('\n'+'  '.repeat(depth))};
   for(let i=0;i<source.length;i++){
    const ch=source[i];
    if(inString){emit(ch);if(escaped)escaped=false;else if(ch==='\\')escaped=true;else if(ch==='"')inString=false;continue}
    if(/[ \t\r\n]/.test(ch))continue;
    if(ch==='"'){inString=true;emit(ch);continue}
    if(ch==='{'||ch==='['){
     emit(ch);depth++;if(depth>128)throw Error('Слишком глубокая вложенность JSON (более 128).');
     if(!/^[ \t\r\n]*[\]}]/.test(source.slice(i+1)))newline();
    }else if(ch==='}'||ch===']'){
     depth--;const prev=out[out.length-1];
     if(prev!=='{'&&prev!=='[')newline();emit(ch);
    }else if(ch===','){emit(ch);newline()}
    else if(ch===':')emit(pretty?': ':':');
    else emit(ch);
   }
   jsonResult=out.join('');jsonOutput.value=jsonResult;$('jsonSave').disabled=false;$('jsonStatus').textContent='Синтаксис корректен. Значения сохранены без преобразования.';
  }catch(e){$('jsonStatus').textContent='JSON не обработан: '+String(e.message||e)}
 }
 $('jsonPretty').onclick=()=>formatJson(true);$('jsonCompact').onclick=()=>formatJson(false);
 $('jsonSave').onclick=()=>{if(jsonResult!==null)download(new Blob([jsonResult],{type:'application/json'}),'nexus-formatted.json')};
 const imgFile=$('imageFile'),imgW=$('imageWidth'),imgH=$('imageHeight'),imgLock=$('imageLock'),imgRotation=$('imageRotation'),imgFormat=$('imageFormat'),imgQuality=$('imageQuality'),imgRun=$('imageRun'),imgSave=$('imageSave'),imgCanvas=$('imagePreview'),imgStatus=$('imageStatus'),imgInfo=$('imageSourceInfo');
 let imgBitmap=null,imgResult=null,imgRevision=0,imgLoading=false,imgBusy=false;
 function imageHeader(bytes){
  const v=new DataView(bytes),n=v.byteLength;
  const valid=(w,h)=>Number.isInteger(w)&&Number.isInteger(h)&&w>0&&h>0&&w<=8192&&h<=8192&&w*h<=16000000;
  const result=(w,h,mime)=>{if(!valid(w,h))throw Error('Изображение превышает лимит размеров.');return {w,h,mime}};
  if(n>=33&&v.getUint32(0)===0x89504e47&&v.getUint32(4)===0x0d0a1a0a&&v.getUint32(8)===13&&v.getUint32(12)===0x49484452)return result(v.getUint32(16),v.getUint32(20),'image/png');
  if(n>=4&&v.getUint16(0)===0xffd8){
   let i=2;
   while(i<n){
    if(v.getUint8(i++)!==255)break;
    while(i<n&&v.getUint8(i)===255)i++;
    if(i>=n)break;
    const marker=v.getUint8(i++);
    if(marker===0xd9||marker===0xda)break;
    if(marker===1||marker>=0xd0&&marker<=0xd7)continue;
    if(i+2>n)break;
    const len=v.getUint16(i);if(len<2||i+len>n)break;
    if([0xc0,0xc1,0xc2].includes(marker)&&len>=8)return result(v.getUint16(i+5),v.getUint16(i+3),'image/jpeg');
    i+=len;
   }
  }
  throw Error('Неподдерживаемый или повреждённый PNG/JPEG.');
 }
 function imageControls(){
  const ready=!!imgBitmap&&!imgLoading&&!imgBusy;
  imgW.disabled=imgH.disabled=imgLock.disabled=imgRotation.disabled=imgFormat.disabled=!ready;
  imgQuality.disabled=!ready||imgFormat.value==='image/png';
  imgRun.disabled=!ready;imgSave.disabled=!ready||!imgResult;
 }
 function clearImageResult(){
  imgResult=null;imgCanvas.hidden=true;imgCanvas.width=imgCanvas.height=1;imgStatus.textContent='';imageControls();
 }
 imgFile.onchange=async()=>{
  const revision=++imgRevision,file=imgFile.files[0];
  if(imgBitmap)imgBitmap.close();
  imgBitmap=null;imgLoading=!!file;imgBusy=false;imgW.value=imgH.value='';clearImageResult();
  imgInfo.textContent=file?'Читаем изображение…':'Выберите изображение.';
  if(!file)return;
  let bitmap=null;
  try{
   if(file.size>12*1024*1024)throw Error('Лимит файла: 12 МиБ.');
   const bytes=await file.arrayBuffer();if(revision!==imgRevision)return;
   if(bytes.byteLength!==file.size)throw Error('Размер файла изменился.');
   const header=imageHeader(bytes);
   bitmap=await createImageBitmap(new Blob([bytes],{type:header.mime}));
   if(revision!==imgRevision)return;
   if(!((bitmap.width===header.w&&bitmap.height===header.h)||(bitmap.width===header.h&&bitmap.height===header.w)))throw Error('Размер декодированного изображения не соответствует заголовку.');
   imgBitmap=bitmap;bitmap=null;
   const scale=Math.min(1,4096/imgBitmap.width,4096/imgBitmap.height);
   imgW.value=Math.max(1,Math.round(imgBitmap.width*scale));imgH.value=Math.max(1,Math.round(imgBitmap.height*scale));
   imgInfo.textContent=file.name+' · '+imgBitmap.width+' × '+imgBitmap.height+' · '+file.size+' байт';
  }catch(e){if(revision===imgRevision)imgInfo.textContent='Не удалось открыть: '+String(e.message||e)}
  finally{if(bitmap)bitmap.close();if(revision===imgRevision){imgLoading=false;imageControls()}}
 };
 function updateImageSize(changed){
  if(imgBitmap&&imgLock.checked){
   const value=Number(changed.value);
   if(Number.isInteger(value)&&value>=1&&value<=4096){
    const other=changed===imgW?imgH:imgW,ratio=changed===imgW?imgBitmap.height/imgBitmap.width:imgBitmap.width/imgBitmap.height;
    const adjusted=Math.max(1,Math.round(value*ratio));
    if(adjusted<=4096)other.value=adjusted;else{other.value=4096;changed.value=Math.max(1,Math.round(4096/ratio))}
   }
  }
  clearImageResult();
 }
 imgW.oninput=()=>updateImageSize(imgW);imgH.oninput=()=>updateImageSize(imgH);
 imgLock.onchange=()=>updateImageSize(imgW);
 for(const field of [imgRotation,imgFormat,imgQuality])field.onchange=clearImageResult;
 imgQuality.oninput=clearImageResult;
 imgRun.onclick=async()=>{
  if(!imgBitmap||imgLoading||imgBusy)return;
  clearImageResult();
  const w=Number(imgW.value),h=Number(imgH.value),rotation=Number(imgRotation.value),mime=imgFormat.value,quality=Number(imgQuality.value);
  if(![w,h].every(n=>Number.isInteger(n)&&n>=1&&n<=4096)||w*h>16000000||![0,90,180,270].includes(rotation)||!['image/png','image/jpeg','image/webp'].includes(mime)||mime!=='image/png'&&(!Number.isInteger(quality)||quality<10||quality>100)){imgStatus.textContent='Проверьте размеры и качество.';return}
  const revision=imgRevision;imgBusy=true;imageControls();imgStatus.textContent='Создаём изображение…';
  try{
   const swapped=rotation===90||rotation===270;
   imgCanvas.width=swapped?h:w;imgCanvas.height=swapped?w:h;
   const ctx=imgCanvas.getContext('2d');if(!ctx)throw Error('Canvas недоступен.');
   if(mime==='image/jpeg'){ctx.fillStyle='#fff';ctx.fillRect(0,0,imgCanvas.width,imgCanvas.height)}
   ctx.translate(imgCanvas.width/2,imgCanvas.height/2);ctx.rotate(rotation*Math.PI/180);ctx.imageSmoothingQuality='high';ctx.drawImage(imgBitmap,-w/2,-h/2,w,h);
   const blob=await new Promise(resolve=>imgCanvas.toBlob(resolve,mime,quality/100));
   if(revision!==imgRevision)return;
   if(!blob||blob.type!==mime)throw Error('Браузер не поддерживает выбранный формат.');
   imgResult=blob;imgCanvas.hidden=false;imgStatus.textContent='Готово: '+imgCanvas.width+' × '+imgCanvas.height+' · '+blob.size+' байт.';
  }catch(e){if(revision===imgRevision){clearImageResult();imgStatus.textContent=String(e.message||e)}}
  finally{if(revision===imgRevision){imgBusy=false;imageControls()}}
 };
 imgSave.onclick=()=>{if(imgResult&&!imgBusy)download(imgResult,'nexus-image.'+({'image/png':'png','image/jpeg':'jpg','image/webp':'webp'}[imgResult.type]))};
 imageControls();
 const pdfFiles=$('pdfFiles'),pdfOrder=$('pdfOrder'),pdfUp=$('pdfUp'),pdfDown=$('pdfDown'),pdfOrientation=$('pdfOrientation'),pdfQuality=$('pdfQuality'),pdfRun=$('pdfRun'),pdfCancel=$('pdfCancel'),pdfSave=$('pdfSave'),pdfStatus=$('pdfStatus');
 let pdfSelection=[],pdfResult=null,pdfJob=null;
 function pdfControls(){
  const busy=!!pdfJob,i=pdfOrder.selectedIndex;
  pdfFiles.disabled=pdfOrder.disabled=pdfOrientation.disabled=pdfQuality.disabled=busy;
  pdfUp.disabled=busy||i<=0;pdfDown.disabled=busy||i<0||i>=pdfSelection.length-1;
  pdfRun.disabled=busy||!pdfSelection.length;pdfCancel.disabled=!busy||pdfJob.cancelled;pdfSave.disabled=busy||!pdfResult;
 }
 function invalidatePdf(){pdfResult=null;pdfStatus.textContent=pdfSelection.length?'Выбрано страниц: '+pdfSelection.length+'.':'Выберите файлы.';pdfControls()}
 function renderPdfOrder(index=0){
  pdfOrder.replaceChildren(...pdfSelection.map((f,i)=>new Option((i+1)+'. '+f.name,String(i))));
  pdfOrder.selectedIndex=pdfSelection.length?index:-1;invalidatePdf();
 }
 pdfFiles.onchange=()=>{
  if(pdfJob)return;
  const files=Array.from(pdfFiles.files);pdfSelection=[];
  if(files.length>30||files.some(f=>f.size>12*1024*1024)||files.reduce((n,f)=>n+f.size,0)>64*1024*1024){
   renderPdfOrder();pdfStatus.textContent='Превышен лимит количества или размера файлов.';return;
  }
  pdfSelection=files;renderPdfOrder();
 };
 function movePdf(delta){
  if(pdfJob)return;const i=pdfOrder.selectedIndex,j=i+delta;
  if(i<0||j<0||j>=pdfSelection.length)return;
  [pdfSelection[i],pdfSelection[j]]=[pdfSelection[j],pdfSelection[i]];renderPdfOrder(j);
 }
 pdfOrder.onchange=pdfControls;pdfUp.onclick=()=>movePdf(-1);pdfDown.onclick=()=>movePdf(1);
 pdfOrientation.onchange=invalidatePdf;pdfQuality.oninput=invalidatePdf;
 pdfCancel.onclick=()=>{if(pdfJob){pdfJob.cancelled=true;pdfStatus.textContent='Отмена обработки…';pdfControls()}};
 // PDF 1.4, ASCII object syntax and binary JPEG streams. Offsets are measured
 // in bytes; filenames and other user-controlled text never enter PDF syntax.
 function buildImagePdf(pages,orientation){
  const enc=new TextEncoder(),parts=[],offsets=[0];let length=0;
  const append=value=>{const bytes=typeof value==='string'?enc.encode(value):value;parts.push(bytes);length+=bytes.byteLength};
  const object=(id,body)=>{offsets[id]=length;append(id+' 0 obj\n');for(const part of body)append(part);append('\nendobj\n')};
  const kids=pages.map((_,i)=>(3+3*i)+' 0 R').join(' ');
  append('%PDF-1.4\n');append(new Uint8Array([37,226,227,207,211,10]));
  object(1,['<< /Type /Catalog /Pages 2 0 R >>']);
  object(2,['<< /Type /Pages /Count '+pages.length+' /Kids ['+kids+'] >>']);
  const num=n=>String(Math.round(n*1000)/1000);
  pages.forEach((page,i)=>{
   const id=3+3*i,wide=orientation==='landscape'||orientation==='auto'&&page.w>page.h;
   const pw=wide?841.89:595.28,ph=wide?595.28:841.89,margin=28.35;
   const scale=Math.min((pw-2*margin)/page.w,(ph-2*margin)/page.h),w=page.w*scale,h=page.h*scale;
   const content='q\n'+num(w)+' 0 0 '+num(h)+' '+num((pw-w)/2)+' '+num((ph-h)/2)+' cm\n/Im0 Do\nQ\n';
   object(id,['<< /Type /Page /Parent 2 0 R /MediaBox [0 0 '+pw+' '+ph+'] /Resources << /XObject << /Im0 '+(id+1)+' 0 R >> >> /Contents '+(id+2)+' 0 R >>']);
   object(id+1,['<< /Type /XObject /Subtype /Image /Width '+page.w+' /Height '+page.h+' /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length '+page.data.byteLength+' >>\nstream\n',page.data,'\nendstream']);
   object(id+2,['<< /Length '+enc.encode(content).byteLength+' >>\nstream\n',content,'endstream']);
  });
  const xref=length;
  append('xref\n0 '+offsets.length+'\n0000000000 65535 f \n');
  for(let i=1;i<offsets.length;i++)append(String(offsets[i]).padStart(10,'0')+' 00000 n \n');
  append('trailer\n<< /Size '+offsets.length+' /Root 1 0 R >>\nstartxref\n'+xref+'\n%%EOF\n');
  return new Blob(parts,{type:'application/pdf'});
 }
 pdfRun.onclick=async()=>{
  if(pdfJob||!pdfSelection.length)return;
  invalidatePdf();const quality=Number(pdfQuality.value),orientation=pdfOrientation.value;
  if(!Number.isInteger(quality)||quality<30||quality>95||!['auto','portrait','landscape'].includes(orientation)){pdfStatus.textContent='Проверьте параметры PDF.';return}
  const job={cancelled:false},files=pdfSelection.slice(),pages=[];pdfJob=job;pdfControls();
  let total=0,index=0;
  try{
   for(const file of files){
    if(job.cancelled)return;
    pdfStatus.textContent='Обработка страницы '+(index+1)+' из '+files.length+'…';
    let bitmap=null,canvas=null;
    try{
     const bytes=await file.arrayBuffer();if(job.cancelled)return;
     if(bytes.byteLength!==file.size)throw Error('Размер файла изменился.');
     const header=imageHeader(bytes);
     bitmap=await createImageBitmap(new Blob([bytes],{type:header.mime}));if(job.cancelled)return;
     if(!((bitmap.width===header.w&&bitmap.height===header.h)||(bitmap.width===header.h&&bitmap.height===header.w)))throw Error('Размер изображения не соответствует заголовку.');
     const scale=Math.min(1,2400/Math.max(bitmap.width,bitmap.height)),w=Math.max(1,Math.round(bitmap.width*scale)),h=Math.max(1,Math.round(bitmap.height*scale));
     canvas=document.createElement('canvas');canvas.width=w;canvas.height=h;
     const ctx=canvas.getContext('2d');if(!ctx)throw Error('Canvas недоступен.');
     ctx.fillStyle='#fff';ctx.fillRect(0,0,w,h);ctx.imageSmoothingQuality='high';ctx.drawImage(bitmap,0,0,w,h);
     const blob=await new Promise(resolve=>canvas.toBlob(resolve,'image/jpeg',quality/100));if(job.cancelled)return;
     if(!blob||blob.type!=='image/jpeg')throw Error('Не удалось кодировать JPEG.');
     total+=blob.size;if(total>64*1024*1024)throw Error('Результат превышает 64 МиБ JPEG-данных.');
     const data=new Uint8Array(await blob.arrayBuffer());if(job.cancelled)return;
     pages.push({w,h,data});
    }finally{if(bitmap)bitmap.close();if(canvas)canvas.width=canvas.height=1}
    index++;
    await new Promise(resolve=>setTimeout(resolve,0));
   }
   if(job.cancelled)return;
   pdfResult=buildImagePdf(pages,orientation);
   pdfStatus.textContent='Готово: '+pages.length+' стр. · '+pdfResult.size+' байт.';
  }catch(e){pdfResult=null;pdfStatus.textContent='Ошибка страницы '+(index+1)+': '+String(e.message||e)}
  finally{if(job.cancelled){pdfResult=null;pdfStatus.textContent='Обработка отменена. PDF не создан.'}pdfJob=null;pdfControls()}
 };
 pdfSave.onclick=()=>{if(pdfResult&&!pdfJob)download(pdfResult,'nexus-scans.pdf')};
 pdfControls();
 const kbFiles=$('kbFiles'),kbImport=$('kbImport'),kbCancel=$('kbCancel'),kbExport=$('kbExport'),kbRestore=$('kbRestore'),kbStatus=$('kbStatus'),kbDocuments=$('kbDocuments'),kbRemove=$('kbRemove'),kbQuery=$('kbQuery'),kbSearch=$('kbSearch'),kbSearchStatus=$('kbSearchStatus'),kbResults=$('kbResults');
 const kbEncoder=new TextEncoder(),KB_TEXT=4*1024*1024,KB_BACKUP=8*1024*1024,KB_COUNT=30,KB_PARTS=12000;
 let kbDocs=[],kbIndex=[],kbJob=null,kbAI=false,kbEmbed=null,kbSemanticJob=null,kbVectors=null;
 const kbSemanticBuild=$('kbSemanticBuild'),kbHybridSearch=$('kbHybridSearch'),kbSemanticSearch=$('kbSemanticSearch'),kbSemanticCancel=$('kbSemanticCancel'),kbSemanticStatus=$('kbSemanticStatus');
 const kbBytes=s=>kbEncoder.encode(s).length;
 function kbValidText(s){return typeof s==='string'&&s.trim()&&!/[\x00\uFFFD]/.test(s)&&!/[\uD800-\uDFFF]/u.test(s)}
 function kbValidate(value){
  if(!value||Object.keys(value).length!==2||value.schema!=='nexus-knowledge-v1'||!Array.isArray(value.documents)||value.documents.length>KB_COUNT)throw Error('Неверный формат базы.');
  let bytes=0;const docs=[];
  for(const d of value.documents){
   if(!d||Object.keys(d).length!==2||typeof d.name!=='string'||!d.name.trim()||d.name.length>255||/[\x00-\x1f\uFFFD]/.test(d.name)||!kbValidText(d.text))throw Error('Некорректный документ.');
   bytes+=kbBytes(d.text);if(bytes>KB_TEXT)throw Error('Лимит текста базы: 4 МиБ.');
   if(docs.some(x=>x.name===d.name&&x.text===d.text))throw Error('Повторяющийся документ в резервной копии.');
   docs.push({name:d.name,text:d.text});
  }
  if(kbBytes(JSON.stringify({schema:'nexus-knowledge-v1',documents:docs}))>KB_BACKUP)throw Error('Лимит резервной копии: 8 МиБ.');
  return docs;
 }
 function kbTokens(s){return s.normalize('NFC').toLowerCase().match(/[\p{L}\p{N}]+/gu)||[]}
 async function kbBuild(docs,job,previousDocs=[],previousIndex=[]){
  const index=[];let deadline=performance.now()+12;
  // Reuse only exact, previously committed documents. Remap positions when
  // a document moves; never modify the old index during a transaction.
  const groups=new Map();
  for(const part of previousIndex){
   if(!groups.has(part.doc))groups.set(part.doc,[]);
   groups.get(part.doc).push(part);
  }
  for(let doc=0;doc<docs.length;doc++){
   if(job.cancelled)return null;
   const text=docs[doc].text;
   const prior=previousDocs.findIndex(d=>d.name===docs[doc].name&&d.text===text);
   if(prior>=0){
    for(const part of groups.get(prior)||[]){
     if(job.cancelled)return null;
     index.push(prior===doc?part:{...part,doc});
     if(index.length>KB_PARTS)throw Error('Слишком много фрагментов.');
     if(performance.now()>=deadline){await new Promise(r=>setTimeout(r,0));deadline=performance.now()+12}
    }
    continue;
   }
   for(let start=0;start<text.length;){
    if(job.cancelled)return null;
    let end=Math.min(start+1200,text.length);
    if(end<text.length){
     // Only spaces after start+800 can affect the chosen boundary.
     const boundary=text.slice(start+801,end+1).lastIndexOf(' ');
     if(boundary>=0)end=start+802+boundary;
     if(/[\uDC00-\uDFFF]/.test(text[end]))end--;
    }
    const snippet=text.slice(start,end),tokens=kbTokens(snippet);
    if(tokens.length){
     const freq=new Map();for(const t of tokens)freq.set(t,(freq.get(t)||0)+1);
     index.push({doc,start,end,snippet,freq,length:tokens.length});
     if(index.length>KB_PARTS)throw Error('Слишком много фрагментов.');
    }
    start=end;
    if(performance.now()>=deadline){await new Promise(r=>setTimeout(r,0));deadline=performance.now()+12}
   }
  }
  return job.cancelled?null:index;
 }
 function kbClearResults(){kbResults.replaceChildren();kbSearchStatus.textContent=''}
 function kbControls(){
  const busy=!!kbJob||!!kbSemanticJob;
  kbSemanticBuild.disabled=busy||!kbEmbed||!kbIndex.length||kbIndex.length>128;
  kbHybridSearch.disabled=kbSemanticSearch.disabled=busy||!kbVectors||!kbQuery.value.trim();
  kbSemanticCancel.disabled=!kbSemanticJob||kbSemanticJob.signal.aborted;
  kbQuery.disabled=!!kbSemanticJob;
  kbFiles.disabled=kbRestore.disabled=kbDocuments.disabled=busy;
  kbImport.disabled=busy||!kbFiles.files.length;kbCancel.disabled=!kbJob||kbJob.cancelled;
  kbExport.disabled=busy||!kbDocs.length;kbRemove.disabled=busy||kbDocuments.selectedIndex<0;
  kbSearch.disabled=busy||!kbIndex.length||!kbQuery.value.trim();
 }
 function kbRender(){
  kbDocuments.replaceChildren(...kbDocs.map((d,i)=>new Option((i+1)+'. '+d.name,String(i))));
  kbStatus.textContent='Документов: '+kbDocs.length+' · фрагментов: '+kbIndex.length+' · UTF-8: '+kbDocs.reduce((n,d)=>n+kbBytes(d.text),0)+' байт. База хранится в памяти.';
  kbClearResults();kbControls();
 }
 kbFiles.onchange=kbControls;kbDocuments.onchange=kbControls;
 kbQuery.oninput=()=>{kbClearResults();kbControls()};
 kbCancel.onclick=()=>{if(kbJob){kbJob.cancelled=true;kbStatus.textContent='Отмена…';kbControls()}};
 async function kbTransaction(produce){
  if(kbJob||kbSemanticJob)return;const job={cancelled:false};kbJob=job;kbControls();kbStatus.textContent='Подготовка базы…';
  try{
   const next=await produce(job);if(!next||job.cancelled)return;
   const docs=kbValidate(Object.prototype.hasOwnProperty.call(next,'backup')?next.backup:{schema:'nexus-knowledge-v1',documents:next.docs});
   if(docs.length===kbDocs.length&&docs.every((d,i)=>d.name===kbDocs[i].name&&d.text===kbDocs[i].text)){
    kbStatus.textContent='База не изменилась. Индексы сохранены.'+(next.note?' '+next.note:'');return;
   }
   const index=await kbBuild(docs,job,kbDocs,kbIndex);if(!index||job.cancelled)return;
   kbDocs=docs;kbIndex=index;kbVectors=null;kbSemanticStatus.textContent=index.length>128?'Для смыслового индекса оставьте не более 128 фрагментов.':'Индекс не построен.';kbRender();
   if(next.note)kbStatus.textContent+=' '+next.note;
  }catch(e){kbStatus.textContent='База не изменена: '+String(e.message||e)}
  finally{if(job.cancelled)kbStatus.textContent='Операция отменена. База не изменена.';kbJob=null;kbControls()}
 }
 kbImport.onclick=()=>kbTransaction(async job=>{
  const files=Array.from(kbFiles.files);if(files.length>KB_COUNT||files.some(f=>f.size>1024*1024)||files.reduce((n,f)=>n+f.size,0)>KB_TEXT)throw Error('Превышен лимит выбранных файлов.');
  const docs=kbDocs.slice();let added=0,skipped=0,bytes=docs.reduce((n,d)=>n+kbBytes(d.text),0);
  for(const f of files){
   if(job.cancelled)return null;
   kbStatus.textContent='Читаем '+f.name+'…';
   const raw=await f.arrayBuffer();if(raw.byteLength!==f.size)throw Error('Размер файла изменился.');
   const text=/\.docx$/i.test(f.name)?await readNexusDocx(raw):new TextDecoder('utf-8',{fatal:true}).decode(raw);
   if(!kbValidText(text))throw Error('Пустой или двоичный документ: '+f.name);
   if(docs.some(d=>d.name===f.name&&d.text===text)){skipped++;continue}
   bytes+=kbBytes(text);if(docs.length>=KB_COUNT||bytes>KB_TEXT)throw Error('Лимит базы достигнут.');
   docs.push({name:f.name,text});added++;
  }
  return {docs,note:'Добавлено: '+added+'; точных повторов: '+skipped+'.'};
 });
 kbRestore.onchange=()=>{
  const file=kbRestore.files[0];kbRestore.value='';if(!file||kbJob||kbSemanticJob)return;
  if(kbDocs.length&&!window.confirm('Заменить текущую базу? Сначала сохраните её при необходимости.'))return;
  kbTransaction(async()=>{if(file.size>KB_BACKUP)throw Error('Лимит JSON: 8 МиБ.');
   const raw=await file.arrayBuffer();if(raw.byteLength!==file.size)throw Error('Размер файла изменился.');
   return {backup:JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(raw))};
  });
 };
 kbRemove.onclick=()=>{const i=kbDocuments.selectedIndex;if(i<0||kbJob||!window.confirm('Удалить документ из базы? Исходный файл не изменится.'))return;kbTransaction(async()=>({docs:kbDocs.filter((_,n)=>n!==i)}))};
 kbExport.onclick=()=>{if(!kbJob&&kbDocs.length)download(new Blob([JSON.stringify({schema:'nexus-knowledge-v1',documents:kbDocs})],{type:'application/json'}),'nexus-knowledge.json')};
 // Exact Unicode word retrieval; BM25 scores are relative, not probabilities.
 function rankKBLexical(terms){
  const n=kbIndex.length,avg=kbIndex.reduce((a,x)=>a+x.length,0)/Math.max(n,1);
  const idfs=terms.map(t=>{
   let df=0;for(const part of kbIndex)if(part.freq.has(t))df++;
   return Math.log(1+(n-df+0.5)/(df+0.5));
  });
  const found=[];
  for(const part of kbIndex){
   let score=0,matched=0;const norm=1.2*(0.25+0.75*part.length/avg);
   for(let i=0;i<terms.length;i++){const f=part.freq.get(terms[i])||0;if(!f)continue;matched++;
    score+=idfs[i]*f*2.2/(f+norm);
   }
   if(matched)found.push({part,score,matched});
  }
  found.sort((a,b)=>b.matched-a.matched||b.score-a.score||a.part.doc-b.part.doc||a.part.start-b.part.start);
  return found;
 }
 kbSearch.onclick=()=>{
  if(kbJob||kbSemanticJob)return;kbClearResults();
  const terms=[...new Set(kbTokens(kbQuery.value))];
  if(!terms.length||terms.length>12||kbQuery.value.length>160){kbSearchStatus.textContent='Введите от 1 до 12 разных слов.';return}
  renderKBHits(rankKBLexical(terms),terms);
 };
 // Reciprocal rank fusion: scores from different retrieval methods are not comparable.
 function fuseKBHits(lexical,semantic){
  const hits=new Map();
  for(const [list,kind] of [[lexical,'lexical'],[semantic,'semantic']]){
   list.forEach((hit,i)=>{
    const part=hit.part;
    if(!hits.has(part))hits.set(part,{part,score:0,lexicalRank:null,semanticRank:null});
    const item=hits.get(part);item[kind+'Rank']=i+1;item.score+=1/(60+i+1);
   });
  }
  return [...hits.values()].sort((a,b)=>b.score-a.score||(a.lexicalRank??Infinity)-(b.lexicalRank??Infinity)||a.part.doc-b.part.doc||a.part.start-b.part.start);
 }
 function kbSource(part){
  const d=kbDocs[part.doc];
  return {name:d.name,doc:part.doc+1,start:part.start+1,end:part.end,text:part.snippet};
 }
 // Optional exact-line extraction from the first twenty ranked fragments.
 // Keep full original lines and exact UTF-16 spans; never cut a long line
 // into an apparent complete record. This is lexical evidence, not an answer.
 function kbMatchedLines(found,terms){
  if(!terms.length)return [];
  const wanted=new Set(terms),seen=new Set(),candidates=[];
  for(const [rank,hit] of found.slice(0,20).entries()){
   const p=hit.part,d=kbDocs[p.doc],text=d.text;
   // Read a bounded window. Ignore incomplete edge lines rather than
   // pretending a partial record is a whole source.
   const before=Math.max(0,p.start-1202),after=Math.min(text.length,p.end+1202),window=text.slice(before,after);
   let offset=0,completeStart=before===0||text[before-1]==='\n';
   while(offset<window.length){
    const newline=window.indexOf('\n',offset),stop=newline<0?window.length:newline;
    const start=before+offset,rawEnd=before+stop,end=rawEnd>start&&text[rawEnd-1]==='\r'?rawEnd-1:rawEnd;
    if(completeStart&&(newline>=0||after===text.length)&&start<p.end&&end>p.start&&end>start&&end-start<=1200){
     const key=p.doc+':'+start+':'+end;
     if(!seen.has(key)){
      seen.add(key);
      const line=text.slice(start,end),matched=new Set(kbTokens(line).filter(t=>wanted.has(t))).size;
      if(matched)candidates.push({rank,matched,source:{name:d.name,doc:p.doc+1,start:start+1,end,text:line}});
     }
    }
    if(newline<0)break;
    offset=newline+1;completeStart=true;
   }
  }
  candidates.sort((a,b)=>b.matched-a.matched||a.rank-b.rank||a.source.doc-b.source.doc||a.source.start-b.source.start);
  return candidates.slice(0,3).map(x=>x.source);
 }
 function renderKBHits(found,terms,mode='lexical'){
  kbSearchStatus.textContent=(mode==='hybrid'?'Комбинированное ранжирование. ':mode==='semantic'?'Ранжирование по смыслу. ':'')+'Найдено фрагментов: '+found.length+'. Показано: '+Math.min(20,found.length)+'.';
  const first=found.slice(0,3);
  if(first.length>=2){
   const send=document.createElement('button');send.className='secondary kb-chat-batch';send.type='button';send.hidden=!kbAI;
   send.textContent='Добавить первые '+first.length+' фрагмента в черновик ИИ';
   send.onclick=()=>window.dispatchEvent(new CustomEvent('nexus-knowledge-batch-draft',{detail:{query:kbQuery.value,sources:first.map(hit=>kbSource(hit.part))}}));
   kbResults.append(send);
  }
  if(mode!=='semantic'){
   const lines=kbMatchedLines(found,terms);
   const identical=lines.length===first.length&&lines.every((line,i)=>line.doc===first[i].part.doc+1&&line.start===first[i].part.start+1&&line.end===first[i].part.end);
   if(lines.length&&!identical){
    const details=document.createElement('details'),summary=document.createElement('summary'),note=document.createElement('p'),list=document.createElement('ol');
    details.className='kb-matched-lines';summary.textContent='Строки с совпадениями ('+lines.length+')';note.className='help';
    note.textContent='Отбор из первых 20 найденных фрагментов. Это исходные записи, а не готовый ответ; совпадения могут быть неполными.';
    for(const line of lines){
     const item=document.createElement('li'),meta=document.createElement('p'),body=document.createElement('p');
     meta.className='help';meta.textContent='Источник №'+line.doc+': '+line.name+'; позиции UTF-16 '+line.start+'–'+line.end;
     body.textContent=line.text;body.style.whiteSpace='pre-wrap';body.style.overflowWrap='anywhere';item.append(meta,body);list.append(item);
    }
    const send=document.createElement('button');send.className='secondary kb-chat-lines';send.type='button';send.hidden=!kbAI;
    send.textContent='Добавить строки с совпадениями ('+lines.length+')';
    send.onclick=()=>window.dispatchEvent(new CustomEvent('nexus-knowledge-batch-draft',{detail:{query:kbQuery.value,sources:lines}}));
    details.append(summary,note,list,send);kbResults.append(details);
   }
  }
  for(const hit of found.slice(0,20)){
   const p=hit.part,d=kbDocs[p.doc],card=document.createElement('article'),title=document.createElement('h3'),body=document.createElement('p'),meta=document.createElement('p'),send=document.createElement('button');
   title.textContent=(p.doc+1)+'. '+d.name;meta.className='help';meta.textContent='Позиции UTF-16 '+(p.start+1)+'–'+p.end+(mode==='hybrid'?' · ранг по словам: '+(hit.lexicalRank??'—')+' · ранг по смыслу: '+(hit.semanticRank??'—'):mode==='semantic'?' · близость '+hit.score.toFixed(3):' · слов запроса: '+hit.matched+'/'+terms.length);
   body.textContent=p.snippet;body.style.whiteSpace='pre-wrap';body.style.overflowWrap='anywhere';
   send.className='secondary kb-chat';send.type='button';send.textContent='Добавить в черновик ИИ';send.hidden=!kbAI;
   send.onclick=()=>window.dispatchEvent(new CustomEvent('nexus-knowledge-draft',{detail:{query:kbQuery.value,...kbSource(p)}}));
   card.append(title,meta,body,send);kbResults.append(card);
  }
 };
 function validateVectors(result,count,digest=null){
  if(!result||typeof result.digest!=='string'||!(/^[a-f0-9]{64}$/i.test(result.digest))||digest!==null&&result.digest!==digest||!Array.isArray(result.vectors)||result.vectors.length!==count)throw Error('Модель изменилась или вернула некорректный индекс.');
  const vectors=result.vectors.map(v=>{
   if(!Array.isArray(v)||v.length!==1024||v.some(x=>typeof x!=='number'||!Number.isFinite(x)||Math.abs(x)>1.0001))throw Error('Некорректный вектор.');
   const norm=Math.sqrt(v.reduce((s,x)=>s+x*x,0));if(!Number.isFinite(norm)||norm<0.000001)throw Error('Пустой вектор.');
   return Float32Array.from(v,x=>x/norm);
  });
  return {digest:result.digest,vectors};
 }
 kbSemanticCancel.onclick=()=>{if(kbSemanticJob){kbSemanticJob.abort();kbSemanticStatus.textContent='Отмена ожидания…';kbControls()}};
 kbSemanticBuild.onclick=async()=>{
  if(kbJob||kbSemanticJob||!kbEmbed||!kbIndex.length||kbIndex.length>128)return;
  if(!window.confirm('Передать все '+kbIndex.length+' фрагментов локальной модели BGE-M3 для построения индекса?'))return;
  const controller=new AbortController();kbSemanticJob=controller;kbControls();
  const vectors=[];let digest=null;
  try{
   for(let i=0;i<kbIndex.length;){
    if(controller.signal.aborted)return;
    const batch=[];while(i+batch.length<kbIndex.length&&batch.length<4){
     const next=kbIndex[i+batch.length].snippet;
     if(batch.length&&kbBytes(JSON.stringify({inputs:[...batch,next]}))>16000)break;
     batch.push(next);
    }
    kbSemanticStatus.textContent='Индекс: '+i+' / '+kbIndex.length+' фрагментов.';
    const result=validateVectors(await kbEmbed(batch,controller.signal),batch.length,digest);if(controller.signal.aborted)return;
    digest=result.digest;
    if(kbVectors&&digest!==kbVectors.digest){kbVectors=null;kbClearResults()}
    vectors.push(...result.vectors);i+=batch.length;
   }
   kbVectors={digest,vectors};kbSemanticStatus.textContent='Готово: '+vectors.length+' фрагментов.';
  }catch(e){
   if(!controller.signal.aborted){
    if(e?.retryableEmbedding!==true&&kbVectors){kbVectors=null;kbClearResults()}
    kbSemanticStatus.textContent='Индекс не построен: '+String(e.message||e)+(kbVectors?'. Предыдущий индекс сохранён; его модель проверяется при поиске.':'');
   }
  }
  finally{
   if(controller.signal.aborted)kbSemanticStatus.textContent='Построение отменено.'+(kbVectors?' Предыдущий индекс сохранён; его модель проверяется при поиске.':'');
   kbSemanticJob=null;kbControls()
  }
 };
 async function searchKBSemantic(hybrid){
  if(kbJob||kbSemanticJob||!kbVectors||!kbEmbed||!kbQuery.value.trim()||kbQuery.value.length>160)return;
  const terms=[...new Set(kbTokens(kbQuery.value))];
  if(hybrid&&(!terms.length||terms.length>12)){kbSemanticStatus.textContent='Для комбинированного поиска введите от 1 до 12 разных слов.';return}
  const controller=new AbortController();kbSemanticJob=controller;kbControls();kbClearResults();kbSemanticStatus.textContent=hybrid?'Комбинированный поиск…':'Поиск по смыслу…';
  try{
   const result=validateVectors(await kbEmbed([kbQuery.value],controller.signal),1,kbVectors.digest);
   if(controller.signal.aborted)return;
   const q=result.vectors[0],found=kbVectors.vectors.map((v,i)=>({part:kbIndex[i],score:v.reduce((s,x,j)=>s+x*q[j],0)}));
   found.sort((a,b)=>b.score-a.score||a.part.doc-b.part.doc||a.part.start-b.part.start);
   renderKBHits(hybrid?fuseKBHits(rankKBLexical(terms),found):found,terms,hybrid?'hybrid':'semantic');kbSemanticStatus.textContent='Поиск завершён. Ранжирование не гарантирует правильный ответ.';
  }catch(e){
   if(!controller.signal.aborted){
    if(e?.retryableEmbedding===true){
     kbSemanticStatus.textContent='Поиск не завершён: '+String(e.message||e)+'. Индекс сохранён; повторите поиск.';
    }else{
     kbVectors=null;kbSemanticStatus.textContent='Поиск не завершён: '+String(e.message||e)+'. Постройте индекс заново.';
    }
   }
  }
  finally{if(controller.signal.aborted)kbSemanticStatus.textContent='Поиск отменён.';kbSemanticJob=null;kbControls()}
 };
 kbSemanticSearch.onclick=()=>searchKBSemantic(false);
 kbHybridSearch.onclick=()=>searchKBSemantic(true);
 window.addEventListener('nexus-knowledge-embed-ready',event=>{
  if(typeof event.detail!=='function')return;kbEmbed=event.detail;$('kbSemantic').hidden=false;kbControls();
 });
 window.addEventListener('nexus-knowledge-ai-ready',()=>{kbAI=true;for(const b of kbResults.querySelectorAll('.kb-chat,.kb-chat-batch,.kb-chat-lines'))b.hidden=false});
 kbControls();
 let notebook={version:1,notes:[]},noteId=null,noteDirty=false,bookDirty=false,noteBusy=false,backupPending=false;
 const noteMsg=s=>$('noteStatus').textContent=s;
 function noteControls(){
  $('noteSave').disabled=noteBusy||!noteDirty;
  $('noteExport').disabled=noteBusy||noteDirty;
  $('noteBackupConfirm').hidden=!backupPending;
  $('noteBackupConfirm').disabled=noteBusy||noteDirty;
  $('noteDelete').disabled=noteBusy||noteDirty||!noteId;
  for(const id of ['noteNew','noteTitle','noteBody','noteList','noteQuery','noteImport','noteSkipConflicts'])$(id).disabled=noteBusy;
 }
 function noteList(){
  const list=$('noteList');list.replaceChildren();
  for(const n of notebook.notes.filter(n=>n.id===noteId||filterNotebook({notes:[n]},$('noteQuery').value).length)){const o=document.createElement('option');o.value=n.id;o.textContent=n.title;list.append(o)}
  list.value=noteId||'';noteControls();
 }
 function noteOpen(id){
  const n=notebook.notes.find(x=>x.id===id);noteId=n?n.id:null;
  $('noteTitle').value=n?n.title:'';$('noteBody').value=n?n.body:'';
  noteDirty=false;noteList();
 }
 function allowNoteSwitch(){return !noteDirty||window.confirm('Отменить несохранённые изменения заметки?')}
 function openNotebookDraft(draft,status){
  if(noteBusy){$(status).textContent='Импорт блокнота ещё выполняется.';return}
  if(!allowNoteSwitch())return;
  if(draft.title.length>NOTE_LIMITS.title||draft.body.length>NOTE_LIMITS.body){$(status).textContent='Черновик превышает лимит заметки.';return}
  noteOpen(null);
  $('noteTitle').value=draft.title;$('noteBody').value=draft.body;
  noteDirty=true;noteControls();noteMsg('Черновик из инструмента. Проверьте текст и сохраните заметку.');
  location.hash='notes';navigate();$('noteTitle').focus();
 }
 function draftFromMatch(row,query){
  openNotebookDraft({title:('Найдено: '+query).slice(0,NOTE_LIMITS.title),body:'Запрос: '+query+'\nФайл: '+row.file+' (выбор №'+row.fileIndex+')\nСтрока: '+row.line+', позиция: '+row.column+'\n\n'+row.snippet},'docStatus');
 }
 for(const id of ['noteTitle','noteBody'])$(id).addEventListener('input',()=>{noteDirty=true;noteControls();noteMsg('Есть несохранённые изменения. Сначала сохраните заметку.')});
 $('noteQuery').oninput=noteList;
 $('noteList').onchange=()=>{const id=$('noteList').value;if(allowNoteSwitch()){noteOpen(id);noteMsg('Заметка открыта.')}else noteList()};
 $('noteNew').onclick=()=>{if(allowNoteSwitch()){noteOpen(null);noteMsg('Новая заметка.')}};
 $('noteSave').onclick=()=>{if(noteBusy||!noteDirty)return;try{
  const id=noteId||crypto.randomUUID();
  notebook=writeNotebookNote(notebook,{id,title:$('noteTitle').value,body:$('noteBody').value});
  bookDirty=true;backupPending=false;noteOpen(id);noteMsg('Сохранено в памяти страницы. Скачайте блокнот JSON для постоянного хранения.');
 }catch(e){noteMsg(e.message)}};
 $('noteDelete').onclick=()=>{if(noteBusy||noteDirty||!noteId||!window.confirm('Удалить выбранную заметку из блокнота?'))return;
  notebook={version:1,notes:notebook.notes.filter(n=>n.id!==noteId)};bookDirty=true;backupPending=false;noteOpen(null);noteMsg('Удалено из памяти. Ранее скачанные файлы не изменены. Скачайте обновлённый блокнот.')};
 $('noteExport').onclick=()=>{if(noteBusy||noteDirty)return;
  download(new Blob([JSON.stringify(notebook)],{type:'application/json'}),'nexus-notes.json');
  backupPending=true;noteControls();noteMsg('Загрузка запущена. Проверьте файл и подтвердите сохранение.');};
 $('noteBackupConfirm').onclick=()=>{if(!backupPending||noteDirty||noteBusy)return;bookDirty=false;backupPending=false;noteControls();noteMsg('Резервная копия подтверждена пользователем.');};
 $('noteImport').onchange=async()=>{
  const f=$('noteImport').files[0];if(!f)return;
  if(noteBusy||noteDirty){$('noteImport').value='';noteMsg('Сохраните или отмените редактирование перед импортом.');return}
  const skipConflicts=$('noteSkipConflicts').checked;
  $('noteSkipConflicts').checked=false;
  $('noteConflicts').hidden=true;$('noteConflicts').replaceChildren();
  noteBusy=true;noteControls();
  try{
   if(f.size>NOTE_LIMITS.bytes)throw Error('Лимит JSON: 2 МиБ.');
   const bytes=await f.arrayBuffer();if(bytes.byteLength!==f.size)throw Error('Размер файла изменился.');
   const incoming=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(bytes));
   const r=mergeNotebooks(notebook,incoming,{skipConflicts});notebook=r.book;if(r.added){bookDirty=true;backupPending=false;}
   noteList();noteMsg('Добавлено заметок: '+r.added+'. Без изменений: '+r.unchanged+'. Конфликтов: '+r.conflicts.length+'. Существующие записи не перезаписаны.'+(r.conflicts.length?' Пропущенные версии остаются в исходном JSON.':''));
   if(r.conflicts.length){table('noteConflicts',['ID','Текущая заметка','Пропущенная версия'],r.conflicts.map(c=>[c.id,c.existingTitle,c.incomingTitle]));$('noteConflicts').hidden=false;}
  }catch(e){noteMsg('Импорт не выполнен: '+e.message)}
  finally{$('noteImport').value='';noteBusy=false;noteControls()}
 };
 window.addEventListener('beforeunload',e=>{if(noteDirty||bookDirty){e.preventDefault();e.returnValue=''}});
 noteList();
 let docResult=null,docBusy=false,docGeneration=0;
 function clearDoc(){docResult=null;$('docSave').disabled=true;$('docNote').disabled=true;$('docStats').replaceChildren();$('docRows').replaceChildren();$('docSkipped').replaceChildren()}
 for(const id of ['docFiles','docQuery','docCase'])$(id).addEventListener('input',()=>{docGeneration++;clearDoc();$('docStatus').textContent='Параметры изменились. Выполните поиск.'});
 $('docCancel').onclick=()=>{docGeneration++;clearDoc();$('docStatus').textContent='Отмена…'};
 $('docRun').onclick=async()=>{
  if(docBusy)return;clearDoc();docBusy=true;const generation=++docGeneration;
  const current=()=>generation===docGeneration;
  for(const id of ['docFiles','docQuery','docCase','docRun'])$(id).disabled=true;
  $('docCancel').disabled=false;
  try{
   $('docStatus').textContent='Поиск…';
   const r=await searchNexusDocuments(Array.from($('docFiles').files),$('docQuery').value,$('docCase').checked,(n,total)=>{if(current())$('docStatus').textContent='Обработано '+n+' из '+total},()=>!current());
   if(!current()||!r)return;docResult=r;
   $('docStatus').textContent='Проверено: '+r.checked+' · Совпадающих строк: '+r.matchedLines+' · Показано: '+r.shown+' · Пропущено файлов: '+r.skipped.length+(r.truncated?' · Отчёт ограничен 500 строками.':'');
   table('docSkipped',['Пропущенный файл','Выбор №','Причина'],r.skipped.map(x=>[x.file,x.fileIndex,x.reason]));
   table('docStats',['Файл','Выбор №','Совпадений','Фрагментов в JSON'],r.fileStats.map(x=>[x.file,x.fileIndex,x.matchedLines,x.shown]));
   table('docRows',['Файл','Строка','Позиция','Фрагмент','Действие'],r.rows.map(x=>[x.file,x.line,x.column,x.snippet,'']));
   $('docRows').querySelectorAll('tbody tr').forEach((tr,i)=>{const b=document.createElement('button');b.type='button';b.className='secondary clip-note';b.textContent='В заметку';b.setAttribute('aria-label','В заметку: '+r.rows[i].file+', строка '+r.rows[i].line);b.onclick=()=>{if(docResult===r)draftFromMatch(r.rows[i],r.query)};tr.lastElementChild.append(b)});
   $('docSave').disabled=false;$('docNote').disabled=false;
  }catch(e){if(current())$('docStatus').textContent=e.message}
  finally{docBusy=false;for(const id of ['docFiles','docQuery','docCase','docRun'])$(id).disabled=false;$('docCancel').disabled=true;if(!current())$('docStatus').textContent='Поиск отменён.'}
 };
 $('docSave').onclick=()=>{if(docResult)download(new Blob([JSON.stringify(docResult,null,2)],{type:'application/json'}),'nexus-document-search.json')};
 $('docNote').onclick=()=>{if(docResult)openNotebookDraft(reportNotebookDraft('search',docResult),'docStatus')};
 let diffResult=null;
 function clearDiff(){diffResult=null;$('diffSave').disabled=true;$('diffNote').disabled=true;$('diffRows').replaceChildren();$('diffStatus').textContent='Текст изменился. Выполните сравнение.'}
 for(const id of ['diffBefore','diffAfter'])$(id).addEventListener('input',clearDiff);
 $('diffRun').onclick=()=>{clearDiff();try{
  diffResult=compareNexusText($('diffBefore').value,$('diffAfter').value);
  const r=diffResult,limit=400;
  $('diffStatus').textContent='Добавлено: '+r.added+' · Удалено: '+r.removed+' · Без изменений: '+r.unchanged+(r.rows.length>limit?' · Показано '+limit+' из '+r.rows.length+' строк. Полный результат в отчёте.':'');
  table('diffRows',['Действие','Было','Стало','Текст'],r.rows.slice(0,limit).map(x=>[{same:'=',added:'+',removed:'−'}[x.kind],x.before??'',x.after??'',x.text]));
  $('diffRows').querySelectorAll('tbody tr').forEach((el,i)=>el.classList.add('diff-'+r.rows[i].kind));
  $('diffSave').disabled=false;$('diffNote').disabled=false;
 }catch(e){$('diffStatus').textContent=e.message}};
 $('diffSave').onclick=()=>{if(diffResult)download(new Blob([JSON.stringify(diffResult,null,2)],{type:'application/json'}),'nexus-text-diff.json')};
 $('diffNote').onclick=()=>{if(diffResult)openNotebookDraft(reportNotebookDraft('diff',diffResult),'diffStatus')};
 let result=null,entries=null,selected=[],busy=false,readGeneration=0,tableReadPending=false;
 function table(target,head,rows){
  const root=$(target);root.replaceChildren();if(!rows.length)return;
  const t=document.createElement('table'),h=document.createElement('tr');
  for(const name of head){const c=document.createElement('th');c.scope='col';c.textContent=name;h.append(c)}
  const thead=document.createElement('thead');thead.append(h);t.append(thead);
  const tbody=document.createElement('tbody');
  for(const row of rows){const tr=document.createElement('tr');for(const value of row){const c=document.createElement('td');c.textContent=String(value);tr.append(c)}tbody.append(tr)}
  t.append(tbody);root.append(t);
 }
 function download(blob,name){const url=URL.createObjectURL(blob),a=document.createElement('a');a.href=url;a.download=name;document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(url),2000)}
 function invalidate(){result=null;$('saveTable').disabled=true;$('qualityReport').disabled=true;$('qualityNote').disabled=true;$('result').value='';$('quality').replaceChildren()}
 function tableReading(pending){tableReadPending=pending;$('convertBtn').disabled=pending;}
 $('source').addEventListener('input',()=>{
  readGeneration++;tableReading(false);$('tableFile').value='';invalidate();$('convertStatus').textContent='Данные изменились. Выполните конвертацию.';
 });
 for(const id of ['from','to','allow'])$(id).addEventListener('input',()=>{
  invalidate();if(!tableReadPending)$('convertStatus').textContent='Параметры изменились. Выполните конвертацию.';
 });
 $('tableFile').addEventListener('change',async()=>{
  const f=$('tableFile').files[0],gen=++readGeneration;invalidate();
  if(!f){tableReading(false);$('convertStatus').textContent='Файл не выбран. Исходный текст сохранён.';return}
  tableReading(true);$('convertStatus').textContent='Чтение файла…';
  try{
   if(f.size>2*1024*1024)throw Error('Лимит 2 МиБ');
   const bytes=await f.arrayBuffer();if(gen!==readGeneration)return;
   if(bytes.byteLength!==f.size)throw Error('Размер файла изменился.');
   const text=new TextDecoder('utf-8',{fatal:true}).decode(bytes);
   $('source').value=text;$('convertStatus').textContent='Файл открыт.';
  }catch(e){if(gen===readGeneration){$('tableFile').value='';$('convertStatus').textContent='Файл не открыт: '+e.message+'. Исходный текст сохранён.'}}
  finally{if(gen===readGeneration)tableReading(false)}
 });
 $('convertBtn').onclick=()=>{if(tableReadPending)return;invalidate();try{
  const to=$('to').value;result={...convert($('source').value,$('from').value,to,$('allow').checked),to};
  $('result').value=result.text;$('convertStatus').textContent=result.rows+' строк · '+result.cols+' столбцов · '+result.bytes+' байт';
  table('quality',['Столбец','Пустые','Непустые','Похожи на формулы','Различные'],result.columnStats.map(c=>[c.name,c.blank,c.nonBlank,c.formulaLike,c.distinctAtLeast+(c.distinctCapped?'+':'')]));
  $('saveTable').disabled=false;$('qualityReport').disabled=false;$('qualityNote').disabled=false;
 }catch(e){$('convertStatus').textContent=e.message}};
 $('saveTable').onclick=()=>{if(result)download(new Blob([result.text],{type:'text/plain;charset=utf-8'}),'nexus-table.'+(result.to==='scsv'?'csv':result.to))};
 $('qualityReport').onclick=()=>{if(result){const {rows,cols,to,bytes,typed,danger,columnStats}=result;download(new Blob([JSON.stringify({schema:'nexus-table-quality-v1',rows,cols,to,bytes,typed,danger,columnStats},null,2)],{type:'application/json'}),'nexus-table-quality.json')}};
 $('qualityNote').onclick=()=>{if(result)openNotebookDraft(reportNotebookDraft('quality',result),'convertStatus')};
 const opts=['prefix','suffix','find','replace','number','lower'];
 function resetRename(){entries=null;$('zipBtn').disabled=true;$('renameRows').replaceChildren();$('renameStatus').textContent='Проверьте список.'}
 for(const id of ['files',...opts])$(id).addEventListener('input',resetRename);
 $('preview').onclick=()=>{if(busy)return;resetRename();try{
  selected=Array.from($('files').files);const o={};for(const id of opts)o[id]=['number','lower'].includes(id)?$(id).checked:$(id).value;
  entries=plan(selected,o);table('renameRows',['Исходник','Копия','Байт'],entries.slice(0,200).map(x=>[x.source,x.name,x.size]));
  $('renameStatus').textContent=entries.length+' файлов проверено. Показано '+Math.min(entries.length,200)+'.';$('zipBtn').disabled=false;
 }catch(e){$('renameStatus').textContent=e.message}};
 $('zipBtn').onclick=async()=>{if(busy||!entries)return;busy=true;const snapshot=entries,files=selected;for(const id of ['files',...opts,'preview','zipBtn'])$(id).disabled=true;
  try{const blob=await archive(files,snapshot,(n,total)=>{$('renameStatus').textContent='Архив: '+n+'/'+total});download(blob,'nexus-copies.zip');$('renameStatus').textContent='ZIP создан. Оригиналы не изменены.'}
  catch(e){$('renameStatus').textContent=e.message}
  finally{busy=false;for(const id of ['files',...opts,'preview'])$(id).disabled=false;$('zipBtn').disabled=!entries}
 };
 let dupResult=null,dupBusy=false,dupGeneration=0;
 function clearDuplicates(){dupResult=null;$('dupSave').disabled=true;$('dupNote').disabled=true;$('dupRows').replaceChildren()}
 $('dupFiles').onchange=()=>{dupGeneration++;clearDuplicates();$('dupStatus').textContent='Выбор изменился.'};
 $('dupCancel').onclick=()=>{dupGeneration++;$('dupStatus').textContent='Отмена…'};
 $('dupScan').onclick=async()=>{
  if(dupBusy)return;
  clearDuplicates();dupBusy=true;const generation=++dupGeneration;
  $('dupScan').disabled=true;$('dupCancel').disabled=false;$('dupFiles').disabled=true;
  const current=()=>generation===dupGeneration;
  try{
   $('dupStatus').textContent='Проверка файлов…';
   const report=await scanExactDuplicates(Array.from($('dupFiles').files),(n,total,phase)=>{if(current())$('dupStatus').textContent=(phase==='verify'?'Побайтовая проверка: ':'SHA-256: ')+n+'/'+total},()=>!current());
   if(!current())return;
   dupResult=report;
   $('dupStatus').textContent=report.checked+' файлов · '+report.duplicateGroups+' групп · '+report.duplicateCopies+' лишних копий · '+report.duplicateBytes+' байт';
   table('dupRows',['Группа','Файл','Размер'],report.groups.flatMap((g,i)=>g.files.map(f=>[i+1,f.name,g.size])));
   $('dupSave').disabled=false;$('dupNote').disabled=false;
  }catch(e){if(current())$('dupStatus').textContent=e.message}
  finally{dupBusy=false;$('dupScan').disabled=false;$('dupCancel').disabled=true;$('dupFiles').disabled=false;if(!current())$('dupStatus').textContent='Проверка отменена.'}
 };
 $('dupSave').onclick=()=>{if(dupResult)download(new Blob([JSON.stringify(dupResult,null,2)],{type:'application/json'}),'nexus-duplicates.json')};
 $('dupNote').onclick=()=>{if(dupResult)openNotebookDraft(reportNotebookDraft('duplicates',dupResult),'dupStatus')};
 let hashResult=null,hashBusy=false,hashGeneration=0;
 const hashLabels={match:'Совпадает',changed:'Изменён',new:'Новый',missing:'Отсутствует',hashed:'Вычислено'};
 function clearHash(){hashResult=null;$('hashSave').disabled=true;$('hashNote').disabled=true;$('hashReport').disabled=true;$('hashRows').replaceChildren();$('hashSummary').hidden=true;$('hashSummary').replaceChildren()}
 for(const id of ['hashFiles','hashManifest'])$(id).onchange=()=>{hashGeneration++;clearHash();$('hashStatus').textContent='Выбор изменился.'};
 $('hashCancel').onclick=()=>{hashGeneration++;$('hashStatus').textContent='Отмена…'};
 $('hashRun').onclick=async()=>{
  if(hashBusy)return;clearHash();hashBusy=true;const gen=++hashGeneration,current=()=>gen===hashGeneration;
  for(const id of ['hashFiles','hashManifest','hashRun'])$(id).disabled=true;$('hashCancel').disabled=false;
  try{
   let expected=null;const file=$('hashManifest').files[0];
   if(file){if(file.size>2*1024*1024)throw Error('Отчёт больше 2 МиБ.');const bytes=await file.arrayBuffer();if(!current())return;if(bytes.byteLength!==file.size)throw Error('Размер отчёта изменился.');expected=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(bytes));validateIntegrityManifest(expected)}
   if(!current())return;
   const report=await calculateIntegrity(Array.from($('hashFiles').files),expected,(n,total)=>{if(current())$('hashStatus').textContent='SHA-256: '+n+'/'+total},()=>!current());
   if(!current())return;
   hashResult=report;
   for(const [key,value] of Object.entries(report.counts)){if(!expected&&key!=='hashed'||expected&&key==='hashed')continue;const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=hashLabels[key];div.append(num,label);$('hashSummary').append(div)}
   $('hashSummary').hidden=false;
   table('hashRows',['Файл','Статус','SHA-256'],report.rows.map(r=>[r.name,hashLabels[r.status],r.sha256]));
   $('hashStatus').textContent=report.manifest.files.length?'Готово: '+report.manifest.files.length+' файлов.':'Ни одного файла не выбрано: все записи отчёта отсутствуют в текущем выборе.';$('hashSave').disabled=!report.manifest.files.length;$('hashNote').disabled=false;$('hashReport').disabled=false;
  }catch(e){if(current())$('hashStatus').textContent=e.message}
  finally{hashBusy=false;for(const id of ['hashFiles','hashManifest','hashRun'])$(id).disabled=false;$('hashCancel').disabled=true;if(!current())$('hashStatus').textContent='Проверка отменена.'}
 };
 $('hashSave').onclick=()=>{if(hashResult?.manifest.files.length)download(new Blob([JSON.stringify(hashResult.manifest,null,2)],{type:'application/json'}),'nexus-sha256.json')};
 $('hashReport').onclick=()=>{if(hashResult)download(new Blob([JSON.stringify({schema:'nexus-integrity-report-v1',...hashResult},null,2)],{type:'application/json'}),'nexus-integrity-report.json')};
 $('hashNote').onclick=()=>{if(hashResult)openNotebookDraft(reportNotebookDraft('integrity',hashResult),'hashStatus')};
 let auditResult=null,auditBusy=false,auditGeneration=0,draftPending=false;
 const auditInputs=['auditFiles','auditDup','auditHash','auditQuery','auditCase'];
 const auditPlanControls=['auditPlanText','auditPlanApply','auditPlanExport'];
 const draftEditor=$('auditPlanText'),draftApply=$('auditPlanApply');
 const importLabel=document.createElement('label');importLabel.textContent='Открыть сохранённый план JSON (до 4 КиБ)';
 const planImport=document.createElement('input');planImport.type='file';planImport.accept='.json,application/json';planImport.id='auditPlanImport';importLabel.append(planImport);
 const importStatus=document.createElement('p');importStatus.id='auditPlanImportStatus';importStatus.setAttribute('role','status');
 draftEditor.closest('label').before(importLabel,importStatus);
 let importRevision=0,draftRevision=0;
 function refreshPlanImport(){
  planImport.disabled=auditBusy||draftPending;
 }
 planImport.addEventListener('change',async()=>{
  const file=planImport.files[0],revision=++importRevision,editorRevision=draftRevision,generation=auditGeneration;
  planImport.value='';
  if(!file||auditBusy||draftPending)return;
  importStatus.textContent='Чтение плана…';
  const current=()=>revision===importRevision&&editorRevision===draftRevision&&generation===auditGeneration&&!auditBusy&&!draftPending;
  try{
   if(file.size>4096)throw Error('Лимит JSON-плана: 4 КиБ.');
   const bytes=await file.arrayBuffer();
   if(!current())return;
   if(bytes.byteLength!==file.size)throw Error('Размер файла изменился.');
   const {plan}=parseAuditPlan(new TextDecoder('utf-8',{fatal:true}).decode(bytes));
   draftEditor.value=JSON.stringify(plan,null,2);draftEditor.dispatchEvent(new Event('input'));
   draftEditor.closest('details').open=true;draftPreview.focus();
   importStatus.textContent='План открыт как черновик. Применение и запуск выполняются отдельно.';
  }catch(e){if(current())importStatus.textContent='План не открыт: '+String(e?.message||e)}
 });
 // Deterministic templates use the same validated plan contract as local AI.
 const presets=document.createElement('details');presets.id='auditPresets';
 const presetTitle=document.createElement('summary');presetTitle.textContent='Готовые сценарии без ИИ';
 const presetHelp=document.createElement('p');presetHelp.className='help';presetHelp.textContent='Сформируйте черновик мгновенно, без модели и сетевых запросов. Применение и запуск остаются отдельными действиями.';
 const presetLabel=document.createElement('label');presetLabel.textContent='Сценарий';
 const presetSelect=document.createElement('select');presetSelect.id='auditPresetSelect';
 for(const [value,name] of [['duplicates','Найти точные копии'],['integrity','Рассчитать SHA-256'],['search','Найти текст'],['audit','Копии и SHA-256'],['all','Полная проверка с поиском']]){
  const option=document.createElement('option');option.value=value;option.textContent=name;presetSelect.append(option);
 }
 presetLabel.append(presetSelect);
 const presetQueryLabel=document.createElement('label');presetQueryLabel.textContent='Поисковая фраза';
 const presetQuery=document.createElement('input');presetQuery.id='auditPresetQuery';presetQuery.maxLength=160;presetQueryLabel.append(presetQuery);
 const presetCaseLabel=document.createElement('label');
 const presetCase=document.createElement('input');presetCase.type='checkbox';presetCase.id='auditPresetCase';presetCaseLabel.append(presetCase,document.createTextNode(' Учитывать регистр'));
 const presetCreate=document.createElement('button');presetCreate.type='button';presetCreate.id='auditPresetCreate';presetCreate.className='secondary';presetCreate.textContent='Создать черновик';
 const presetStatus=document.createElement('p');presetStatus.id='auditPresetStatus';presetStatus.setAttribute('role','status');
 presets.append(presetTitle,presetHelp,presetLabel,presetQueryLabel,presetCaseLabel,presetCreate,presetStatus);
 draftEditor.closest('details').before(presets);
 auditPlanControls.push('auditPresetSelect','auditPresetQuery','auditPresetCase','auditPresetCreate');
 function refreshPresets(){
  const needsQuery=['search','all'].includes(presetSelect.value);
  presetQueryLabel.hidden=presetCaseLabel.hidden=!needsQuery;
  presetQuery.disabled=presetCase.disabled=auditBusy||!needsQuery;
  presetSelect.disabled=auditBusy;presetCreate.disabled=auditBusy||draftPending;
  presetStatus.textContent=draftPending?'Сначала примените или отбросьте текущий черновик.':'';
 }
 presetSelect.addEventListener('change',refreshPresets);
 presetCreate.onclick=()=>{
  if(auditBusy||draftPending)return;
  try{
   const kind=presetSelect.value;
   if(!['duplicates','integrity','search','audit','all'].includes(kind))throw Error('Неизвестный сценарий.');
   const needsQuery=kind==='search'||kind==='all';
   if(needsQuery&&!presetQuery.value.trim())throw Error('Введите поисковую фразу.');
   const {plan}=makeAuditPlan({duplicates:['duplicates','audit','all'].includes(kind),integrity:['integrity','audit','all'].includes(kind),query:needsQuery?presetQuery.value:'',caseSensitive:needsQuery&&presetCase.checked});
   draftEditor.value=JSON.stringify(plan,null,2);draftEditor.dispatchEvent(new Event('input'));
   draftEditor.closest('details').open=true;draftPreview.focus();
  }catch(e){presetStatus.textContent=e.message}
 };
 const discardDraft=document.createElement('button');discardDraft.id='auditPlanDiscard';discardDraft.type='button';discardDraft.className='secondary';discardDraft.textContent='Отбросить черновик';draftApply.after(discardDraft);
 const currentSummary=document.createElement('p');currentSummary.id='auditCurrentPlanStatus';currentSummary.className='help';currentSummary.setAttribute('role','status');
 $('auditRun').closest('.row').before(currentSummary);
 $('auditPlanExport').textContent='Скачать текущий план JSON';
 function refreshCurrentPlan(){
  $('auditRun').disabled=auditBusy||draftPending;
  discardDraft.disabled=auditBusy||!draftEditor.value;refreshPresets();refreshPlanImport();
  let description;
  try{
   const {plan}=currentAuditPlan();
   description=plan.steps.map(s=>s.tool==='duplicates'?'точные копии':s.tool==='integrity'?'SHA-256':'поиск «'+s.query+'» ('+(s.caseSensitive?'с учётом регистра':'без учёта регистра')+')').join(' → ');
  }catch(e){description='недопустимые параметры: '+e.message}
  currentSummary.textContent='Текущие параметры запуска: '+description+'. '+(draftPending?'Запуск заблокирован: примените или отбросьте черновик.':'Черновик не ожидает применения.');
 }
 discardDraft.onclick=()=>{
  if(auditBusy)return;
  draftEditor.value='';draftEditor.dispatchEvent(new Event('input'));
  $('auditPlanStatus').textContent='Черновик отброшен. Текущие параметры сохранены.';
 };
 const draftPreview=document.createElement('div');draftPreview.id='auditPlanPreview';draftPreview.tabIndex=-1;draftPreview.setAttribute('role','region');draftPreview.setAttribute('aria-label','Предпросмотр черновика');
 const draftHeading=document.createElement('h3');draftHeading.textContent='Предпросмотр черновика';
 const draftMessage=document.createElement('p');draftMessage.id='auditPlanPreviewStatus';draftMessage.setAttribute('role','status');
 const draftSteps=document.createElement('ol');draftSteps.id='auditPlanPreviewSteps';
 draftPreview.append(draftHeading,draftMessage,draftSteps);draftEditor.closest('label').before(draftPreview);
 function refreshDraftPreview(){
  draftSteps.replaceChildren();
  draftApply.disabled=auditBusy;refreshCurrentPlan();
  if(!draftEditor.value.trim()){draftMessage.textContent='Вставьте план или сформируйте его с помощью локальной модели.';return}
  try{
   const {plan}=parseAuditPlan(draftEditor.value);
   for(const step of plan.steps){
    const item=document.createElement('li');
    if(step.tool==='duplicates')item.textContent='Найти точные копии файлов (без удаления).';
    else if(step.tool==='integrity')item.textContent='Рассчитать контрольные суммы SHA-256.';
    else item.textContent='Найти текст «'+step.query+'» ('+(step.caseSensitive?'с учётом регистра':'без учёта регистра')+').';
    draftSteps.append(item);
   }
   draftMessage.textContent=(draftPending?'Черновик: '+plan.steps.length+' этап(а). Примените план, затем отдельно запустите сценарий.':'План в редакторе: '+plan.steps.length+' этап(а). Запуск использует текущие параметры выше.');
  }catch(e){draftMessage.textContent='Черновик недопустим: '+e.message}
 }
 refreshDraftPreview();
 function currentAuditPlan(){return makeAuditPlan({duplicates:$('auditDup').checked,integrity:$('auditHash').checked,query:$('auditQuery').value,caseSensitive:$('auditCase').checked})}
 $('auditPlanExport').onclick=()=>{
  if(auditBusy)return;
  try{const {plan}=currentAuditPlan();download(new Blob([JSON.stringify(plan,null,2)],{type:'application/json'}),'nexus-audit-plan.json');$('auditPlanStatus').textContent='План скачан. Файлы и результаты не включены.'}
  catch(e){$('auditPlanStatus').textContent=e.message}
 };
 $('auditPlanApply').onclick=()=>{
  if(auditBusy)return;
  try{
   const {plan,options}=parseAuditPlan($('auditPlanText').value);
   $('auditDup').checked=options.duplicates;$('auditHash').checked=options.integrity;
   $('auditQuery').value=options.query;$('auditCase').checked=options.caseSensitive;
   auditGeneration++;clearAudit();$('auditStatus').textContent='План применён. Для выполнения нажмите «Запустить сценарий».';
   $('auditPlanText').value=JSON.stringify(plan,null,2);draftPending=false;draftRevision++;importStatus.textContent='';refreshDraftPreview();
   $('auditPlanStatus').textContent='Проверено этапов: '+plan.steps.length+'. Порядок нормализован. Выполнение не начато.';
  }catch(e){$('auditPlanStatus').textContent='План отклонён: '+e.message}
 };
 $('auditPlanText').addEventListener('input',()=>{draftRevision++;importStatus.textContent='';draftPending=!!draftEditor.value.trim();$('auditPlanStatus').textContent=draftPending?'Черновик не применён.':'Черновик пуст.';refreshDraftPreview()});
 const auditLabels={duplicates:'Дубликаты',integrity:'SHA-256',search:'Поиск'};
 const auditStates={success:'Готово',partial:'Частично',error:'Ошибка'};
 const auditIssues=document.createElement('details');auditIssues.id='auditIssues';auditIssues.hidden=true;
 const issueSummary=document.createElement('summary');issueSummary.id='auditIssuesSummary';issueSummary.textContent='Ошибки и пропущенные файлы';
 const issueHelp=document.createElement('p');issueHelp.className='help';issueHelp.textContent='Один файл может быть пропущен на нескольких этапах. Отсутствие совпадений в неполном отчёте не доказывает их отсутствие во всех файлах.';
 const issueTable=document.createElement('div');issueTable.className='table';issueTable.id='auditIssueRows';
 auditIssues.append(issueSummary,issueHelp,issueTable);$('auditRows').after(auditIssues);
 function renderAuditIssues(report){
  const issues=[];
  for(const step of report.steps){
   if(step.error)issues.push([auditLabels[step.kind],'—','—',step.error]);
   for(const item of step.result?.skipped||[])issues.push([auditLabels[step.kind],String(item.fileIndex),item.file,item.reason]);
  }
  auditIssues.hidden=!issues.length;auditIssues.open=!!issues.length;
  issueSummary.textContent='Ошибки и пропуски: '+issues.length;
  if(issues.length)table('auditIssueRows',['Этап','№ файла','Файл','Причина'],issues);
  else issueTable.replaceChildren();
 }
 const auditDetails=document.createElement('div');auditDetails.id='auditResultDetails';auditIssues.after(auditDetails);
 // Keep the DOM bounded; the full report remains in auditResult for JSON export.
 const auditPreviewLimit=100;
 function addAuditDetail(kind,heading,columns,rows,extra=''){
  const details=document.createElement('details');details.id='auditDetail-'+kind;
  const summary=document.createElement('summary');summary.textContent=heading+' ('+rows.length+')';
  const info=document.createElement('p');info.className='help';
  info.textContent=extra;
  const root=document.createElement('div');root.id='auditDetailRows-'+kind;root.className='table';
  const paging=document.createElement('div');paging.className='row';paging.id='auditDetailPaging-'+kind;
  const status=document.createElement('p');status.id='auditDetailPageStatus-'+kind;status.setAttribute('role','status');
  const prev=document.createElement('button'),next=document.createElement('button');
  prev.type=next.type='button';prev.className=next.className='secondary';
  prev.id='auditDetailPrev-'+kind;next.id='auditDetailNext-'+kind;
  prev.textContent='Назад';next.textContent='Далее';
  prev.setAttribute('aria-label',heading+': предыдущая страница');next.setAttribute('aria-label',heading+': следующая страница');
  prev.setAttribute('aria-controls',root.id);next.setAttribute('aria-controls',root.id);
  const filterLabel=document.createElement('label');filterLabel.textContent='Фильтр по имени файла';
  const filter=document.createElement('input');filter.type='search';filter.id='auditDetailFilter-'+kind;filter.maxLength=1024;
  filter.placeholder='Часть имени файла';filter.setAttribute('aria-controls',root.id);filterLabel.append(filter);
  filterLabel.hidden=rows.length===0;
  const nameColumn=kind==='duplicates'?2:kind==='integrity'?0:1;
  let visibleRows=rows,pages=Math.max(1,Math.ceil(rows.length/auditPreviewLimit)),page=0,rendered=false;
  paging.append(prev,next);paging.hidden=pages===1;prev.disabled=true;next.disabled=pages===1;
  details.append(summary,info,filterLabel,status,paging,root);auditDetails.append(details);
  function renderPage(){
   if(!details.isConnected||!details.open)return;
   const start=page*auditPreviewLimit,end=Math.min(start+auditPreviewLimit,visibleRows.length);
   table(root.id,columns,visibleRows.slice(start,end));
   const filtered=filter.value.trim()?' · По фильтру: '+visibleRows.length+' из '+rows.length:'';
   status.textContent=(visibleRows.length?'Строки '+(start+1)+'–'+end+' из '+visibleRows.length+' · Страница '+(page+1)+'/'+pages:rows.length?'По фильтру ничего не найдено.':'Нет доступных строк.')+filtered;
   paging.hidden=pages===1;
   prev.disabled=page===0;next.disabled=page>=pages-1;rendered=true;
  }
  filter.addEventListener('input',()=>{
   const q=filter.value.trim().normalize('NFC').toLowerCase();
   visibleRows=q?rows.filter(row=>String(row[nameColumn]).normalize('NFC').toLowerCase().includes(q)):rows;
   pages=Math.max(1,Math.ceil(visibleRows.length/auditPreviewLimit));page=0;rendered=false;renderPage();
  });
  prev.onclick=()=>{if(page>0){page--;renderPage()}};
  next.onclick=()=>{if(page<pages-1){page++;renderPage()}};
  details.addEventListener('toggle',()=>{if(details.open&&!rendered)renderPage()});
 }
 function renderAuditDetails(report){
  auditDetails.replaceChildren();
  for(const step of report.steps){
   const r=step.result;if(!r)continue;
   const warning=step.status==='success'?'':'Этап выполнен не полностью. ';
   if(step.kind==='duplicates')addAuditDetail('duplicates','Подтверждённые копии',['Группа','№ файла','Файл','Байт'],r.groups.flatMap((g,i)=>g.files.map(f=>[i+1,f.index+1,f.name,g.size])),warning+'Ни один файл не удалён.');
   if(step.kind==='integrity')addAuditDetail('integrity','Контрольные суммы',['Файл','Байт','SHA-256'],r.manifest.files.map(f=>[f.name,f.size,f.sha256]),warning);
   if(step.kind==='search')addAuditDetail('search','Найденные строки',['№ файла','Файл','Строка','Столбец','Фрагмент'],r.rows.map(f=>[f.fileIndex,f.file,f.line,f.column,f.snippet]),warning+(r.truncated?'Всего совпавших строк: '+r.matchedLines+'. Сам отчёт содержит только '+r.shown+' фрагментов.':''));
  }
 }
 function clearAudit(){importRevision++;importStatus.textContent='';auditDetails.replaceChildren();auditResult=null;$('auditSave').disabled=true;$('auditRows').replaceChildren();auditIssues.hidden=true;auditIssues.open=false;issueTable.replaceChildren();issueSummary.textContent='Ошибки и пропущенные файлы'}
 for(const id of auditInputs)$(id).addEventListener('input',()=>{auditGeneration++;clearAudit();$('auditStatus').textContent='Параметры изменились.';refreshCurrentPlan()});
 $('auditCancel').onclick=()=>{auditGeneration++;clearAudit();$('auditStatus').textContent='Отмена…'};
 $('auditRun').onclick=async()=>{
  if(auditBusy||draftPending)return;clearAudit();auditBusy=true;refreshCurrentPlan();const gen=++auditGeneration,current=()=>gen===auditGeneration;
  for(const id of [...auditInputs,...auditPlanControls,'auditRun'])$(id).disabled=true;
  $('auditCancel').disabled=false;
  try{
   $('auditStatus').textContent='Подготовка сценария…';
   const {plan,options}=currentAuditPlan();
   const report=await runLocalAudit(Array.from($('auditFiles').files),options,p=>{
    if(current())$('auditStatus').textContent='Этап '+p.step+'/'+p.steps+' · '+auditLabels[p.kind]+' · '+(p.phase==='verify'?'побайтовая проверка: ':'')+p.n+'/'+p.total;
   },()=>!current());
   if(!current()||!report)return;
   auditResult={...report,plan};
   table('auditRows',['Этап','Статус','Результат'],report.steps.map(s=>{
    const r=s.result;let detail=s.error||'';
    if(r&&s.kind==='duplicates')detail='Групп: '+r.duplicateGroups+'; лишних копий: '+r.duplicateCopies+'; пропущено: '+(r.skipped?.length||0)+(r.skipped?.length?' (отчёт неполный)':'');
    if(r&&s.kind==='integrity')detail='Контрольных сумм: '+r.manifest.files.length+'; пропущено: '+(r.skipped?.length||0)+(r.skipped?.length?' (отчёт неполный)':'');
    if(r&&s.kind==='search')detail='Совпадений: '+r.matchedLines+'; пропущено: '+r.skipped.length+'; фрагментов: '+r.shown;
    return [auditLabels[s.kind],auditStates[s.status],detail];
   }));
   renderAuditIssues(report);renderAuditDetails(report);
   $('auditStatus').textContent='Сценарий: '+auditStates[report.status]+'. Файлов: '+report.selection.length+'; прочитано: '+report.capture.readFiles+'; ошибок чтения: '+report.capture.readFailures+'. Подробности в JSON.';
   $('auditSave').disabled=false;
  }catch(e){if(current())$('auditStatus').textContent=e.message}
  finally{auditBusy=false;for(const id of [...auditInputs,...auditPlanControls,'auditRun'])$(id).disabled=false;refreshDraftPreview();$('auditCancel').disabled=true;if(!current())$('auditStatus').textContent='Сценарий отменён.'}
 };
 $('auditSave').onclick=()=>{if(auditResult)download(new Blob([JSON.stringify(auditResult,null,2)],{type:'application/json'}),'nexus-local-audit.json')};
})();