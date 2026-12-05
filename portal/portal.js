'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const sections=['home','convert','rename','duplicates','integrity','textdiff','docsearch','notes','textwork','jsonwork','regexwork','inventory','snapshotdiff','encoding','tableprofile','decimalcalc','tablediff','datecalc','uuidwork','colorwork','imagework'];
 function navigate(){
  const requested=location.hash.slice(1),active=sections.includes(requested)?requested:'home';
  for(const id of sections){$(id).hidden=id!==active;const link=document.querySelector('nav a[href="#'+id+'"]');if(id===active)link.setAttribute('aria-current','page');else link.removeAttribute('aria-current')}
  const nav=document.querySelector('nav'),current=nav.querySelector('[aria-current=page]');
  if(current&&nav.scrollWidth>nav.clientWidth){const a=current.getBoundingClientRect(),b=nav.getBoundingClientRect();if(a.left<b.left||a.right>b.right)nav.scrollLeft+=a.left-b.left}
 }
 // Initial navigation follows shortcut initialization below.
 const tools=Array.from(document.querySelectorAll('.home-grid a'));
 const toolGroups=Array.from(document.querySelectorAll('.tool-group'));
 const categoryButtons=Array.from(document.querySelectorAll('.category-filter button'));
 let activeCategory='all';
 function normalizedToolText(s){return s.normalize('NFKC').toLowerCase().replace(/ё/g,'е')}
 function filterTools(){
  const q=normalizedToolText($('toolSearch').value).trim().split(/\s+/).filter(Boolean);let count=0;
  for(const group of toolGroups){
   let visible=0;
   for(const a of group.querySelectorAll('a')){
    const hay=normalizedToolText(a.textContent+' '+a.dataset.keywords);
    a.hidden=(activeCategory!=='all'&&group.dataset.group!==activeCategory)||!q.every(t=>hay.includes(t));
    if(!a.hidden){count++;visible++}
   }
   group.hidden=visible===0;
  }
  $('toolCount').textContent=count?(q.length||activeCategory!=='all'?'Найдено: '+count+' из '+tools.length:'Доступно: '+tools.length+' инструментов'):'Ничего не найдено. Измените запрос или категорию.';
 }
 function setCategory(category){
  activeCategory=category;
  for(const button of categoryButtons)button.setAttribute('aria-pressed',String(button.dataset.category===category));
  filterTools();
 }
 for(const button of categoryButtons)button.onclick=()=>setCategory(button.dataset.category);
 $('toolSearch').addEventListener('input',filterTools);
 $('toolSearch').addEventListener('keydown',e=>{if(e.key==='Escape'){$('toolSearch').value='';setCategory('all')}else if(e.key==='Enter'){const visible=tools.filter(a=>!a.hidden);if(visible.length===1){e.preventDefault();visible[0].click()}}});
 filterTools();
 const taskLabels={convert:'Таблицы',rename:'Переименование',duplicates:'Дубликаты',integrity:'Проверка файлов',textdiff:'Сравнение текста',docsearch:'Поиск по документам',notes:'Заметки',textwork:'Обработка текста',jsonwork:'JSON',regexwork:'Регулярные выражения',inventory:'Анализ папок',snapshotdiff:'Сравнение снимков',encoding:'Кодирование',tableprofile:'Качество данных',decimalcalc:'Точный калькулятор',tablediff:'Сравнение и объединение таблиц',datecalc:'Даты и сроки',uuidwork:'UUID',colorwork:'Цвет и контраст',imagework:'Изображения'};
 const shortcutIds=sections.filter(id=>id!=='home');
 let shortcutStorage=null;try{shortcutStorage=window.localStorage}catch(_){}
 let shortcuts=readShortcutState(shortcutStorage,shortcutIds);
 let shortcutPersistent=writeShortcutState(shortcutStorage,shortcuts,shortcutIds);
 const pinButtons=new Map();
 function renderShortcuts(){
  for(const [target,ids,label] of [['shortcutPins',shortcuts.pins,'Избранное'],['shortcutRecent',shortcuts.recent,'Недавние']]){
   const root=$(target);root.replaceChildren();
   const title=document.createElement('strong');title.textContent=label+(ids.length?'':' · пока пусто');root.append(title);
   for(const id of ids){const a=document.createElement('a');a.href='#'+id;a.textContent=taskLabels[id];root.append(a)}
  }
  for(const [id,b] of pinButtons){const pinned=shortcuts.pins.includes(id);b.textContent=pinned?'★ В избранном':'☆ В избранное';b.setAttribute('aria-pressed',String(pinned));b.setAttribute('aria-label',(pinned?'Убрать из избранного: ':'В избранное: ')+taskLabels[id])}
  $('shortcutClear').disabled=!shortcuts.pins.length&&!shortcuts.recent.length;
  $('shortcutStatus').textContent=shortcutPersistent?'До 6 избранных и 5 недавних. Для переноса между запусками EXE скачайте настройки.':'Сохранение недоступно: быстрый доступ действует только до закрытия страницы.';
 }
 function updateShortcuts(action,id){
  shortcuts=changeShortcut(shortcuts,action,id,shortcutIds);
  shortcutPersistent=writeShortcutState(shortcutStorage,shortcuts,shortcutIds);
  renderShortcuts();
 }
 for(const id of shortcutIds){
  const row=document.createElement('div'),b=document.createElement('button');row.className='tool-pin-row';b.type='button';
  b.onclick=()=>{if(shortcuts.pins.length>=6&&!shortcuts.pins.includes(id)){b.textContent='Лимит: 6 избранных';return}updateShortcuts('pin',id)};
  row.append(b);$(id).prepend(row);pinButtons.set(id,b);
 }
 $('shortcutClear').onclick=()=>{if(confirm('Очистить избранные и недавние инструменты?'))updateShortcuts('clear',null)};
 $('shortcutExport').onclick=()=>download(new Blob([JSON.stringify(shortcutState(shortcuts,shortcutIds),null,2)],{type:'application/json'}),'nexus-shortcuts.json');
 $('shortcutImport').onchange=async()=>{
  const input=$('shortcutImport'),file=input.files[0];if(!file)return;
  input.disabled=true;
  try{
   if(file.size>4096)throw Error('Файл настроек больше 4 КиБ.');
   const imported=importShortcutState(new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer()),shortcutIds);
   if(!confirm('Заменить избранные и недавние инструменты настройками из файла?'))return;
   shortcuts=imported;shortcutPersistent=writeShortcutState(shortcutStorage,shortcuts,shortcutIds);renderShortcuts();
   $('shortcutStatus').textContent='Настройки загружены.'+(shortcutPersistent?'':' Сохранение доступно только до закрытия страницы.');
  }catch(e){$('shortcutStatus').textContent=e.message}
  finally{input.value='';input.disabled=false}
 };
 function navigateWorkspace(){navigate();const id=location.hash.slice(1);if(shortcutIds.includes(id))updateShortcuts('visit',id)}
 window.addEventListener('hashchange',navigateWorkspace);renderShortcuts();navigateWorkspace();
 function suggestTask(){
  const root=$('taskSuggestions'),result=routeNexusTask($('taskRequest').value,{pdf:typeof readNexusPdf==='function'});
  root.replaceChildren();
  const msg=document.createElement('p');
  msg.textContent=({match:'Подходящий раздел:',ambiguous:'Есть несколько вариантов. Выберите нужный:',unknown:'Не удалось определить задачу. Выберите инструмент вручную.',manual:'Запрос требует ручного выбора или содержит неподдерживаемое действие.',empty:'Опишите задачу.',invalid:'Запрос слишком длинный.'})[result.status];
  root.append(msg);
  for(const tool of result.tools){
   if(!Object.prototype.hasOwnProperty.call(taskLabels,tool.id))continue;
   const a=document.createElement('a');a.href='#'+tool.id;
   a.textContent=taskLabels[tool.id]+' — '+tool.reason;
   root.append(a);
  }
 }
 $('taskSuggest').onclick=suggestTask;
 $('taskRequest').addEventListener('keydown',e=>{if(e.key==='Enter'){e.preventDefault();suggestTask()}});
 $('taskRequest').addEventListener('input',()=>$('taskSuggestions').replaceChildren());
 let iwResult=null,iwGeneration=0,iwBusy=false;
 function resetImageWork(){
  iwGeneration++;iwResult=null;$('iwSave').disabled=true;$('iwPreview').hidden=true;$('iwPreview').width=1;$('iwPreview').height=1;$('iwRows').replaceChildren();$('iwStatus').textContent='Параметры изменились.';
 }
 for(const id of ['iwFile','iwWidth','iwHeight','iwFormat','iwQuality','iwUpscale'])$(id).addEventListener('input',resetImageWork);
 $('iwRun').onclick=async()=>{
  if(iwBusy)return;resetImageWork();const generation=iwGeneration;let bitmap=null,canvas=null,preview=null;
  iwBusy=true;$('iwRun').disabled=true;$('iwStatus').textContent='Обработка…';
  try{
   const file=$('iwFile').files[0],format=$('iwFormat').value,quality=Number($('iwQuality').value),w=Number($('iwWidth').value),h=Number($('iwHeight').value),up=$('iwUpscale').checked;
   if(!file||file.size>NEXUS_IMAGE_BYTES)throw Error('Выберите файл до 12 МиБ.');
   if(!['image/png','image/jpeg','image/webp'].includes(format)||!Number.isInteger(quality)||quality<1||quality>100)throw Error('Некорректный формат или качество.');
   if(!Number.isInteger(w)||!Number.isInteger(h)||w<1||h<1||w>NEXUS_IMAGE_EDGE||h>NEXUS_IMAGE_EDGE)throw Error('Укажите целые размеры 1–8192.');
   const bytes=new Uint8Array(await file.arrayBuffer());if(generation!==iwGeneration)return;
   const source=inspectNexusRaster(bytes);
   bitmap=await createImageBitmap(new Blob([bytes],{type:source.mime}),{imageOrientation:'from-image'});if(generation!==iwGeneration)return;
   nexusImageSize(bitmap.width,bitmap.height);
   if(!((bitmap.width===source.width&&bitmap.height===source.height)||(bitmap.width===source.height&&bitmap.height===source.width)))throw Error('Размер декодированного изображения не совпадает с заголовком.');
   const out=fitNexusRaster(bitmap.width,bitmap.height,w,h,up);
   canvas=document.createElement('canvas');canvas.width=out.width;canvas.height=out.height;const ctx=canvas.getContext('2d');if(!ctx)throw Error('Canvas недоступен.');
   if(format==='image/jpeg'){ctx.fillStyle='#FFFFFF';ctx.fillRect(0,0,out.width,out.height)}
   ctx.imageSmoothingEnabled=true;ctx.imageSmoothingQuality='high';ctx.drawImage(bitmap,0,0,out.width,out.height);bitmap.close();bitmap=null;
   const blob=await new Promise(resolve=>canvas.toBlob(resolve,format,quality/100));if(generation!==iwGeneration)return;
   if(!blob||blob.type!==format||blob.size>NEXUS_IMAGE_BYTES)throw Error('Кодек недоступен или результат больше 12 МиБ.');
   const check=inspectNexusRaster(new Uint8Array(await blob.arrayBuffer()));if(generation!==iwGeneration)return;
   if(check.mime!==format||check.width!==out.width||check.height!==out.height)throw Error('Формат или размер результата не совпадает.');
   preview=await createImageBitmap(blob);if(generation!==iwGeneration)return;
   if(preview.width!==out.width||preview.height!==out.height)throw Error('Размер повторно декодированного результата не совпадает.');
   const target=$('iwPreview'),d=fitNexusRaster(out.width,out.height,640,640);target.width=d.width;target.height=d.height;const p=target.getContext('2d');if(p)p.drawImage(preview,0,0,d.width,d.height);target.hidden=false;
   iwResult={blob,format};table('iwRows',['Показатель','Значение'],[['Исходный размер',source.width+' × '+source.height],['Результат',out.width+' × '+out.height],['Исходный файл, Б',file.size],['Результат, Б',blob.size],['Формат',format]]);
   $('iwSave').disabled=false;$('iwStatus').textContent='Готово.';
  }catch(e){if(generation===iwGeneration)$('iwStatus').textContent=e.message||'Не удалось декодировать изображение.'}
  finally{if(bitmap)bitmap.close();if(preview)preview.close();if(canvas){canvas.width=1;canvas.height=1}iwBusy=false;$('iwRun').disabled=false}
 };
 $('iwSave').onclick=()=>{if(iwResult)download(iwResult.blob,'nexus-image.'+({'image/png':'png','image/jpeg':'jpg','image/webp':'webp'}[iwResult.format]))};
 let cwReport=null;
 function resetColorWork(){
  cwReport=null;$('cwSave').disabled=true;$('cwApply').disabled=true;$('cwPreview').hidden=true;$('cwRows').replaceChildren();$('cwStatus').textContent='Цвета изменились.';
 }
 for(const id of ['cwForeground','cwBackground'])$(id).addEventListener('input',resetColorWork);
 $('cwRun').onclick=()=>{
  resetColorWork();
  try{
   cwReport=analyzeNexusColors($('cwForeground').value,$('cwBackground').value);
   const r=cwReport,fmt=c=>c.hex+' · rgb('+c.rgb.join(', ')+') · hsl('+c.hsl[0].toFixed(3)+', '+c.hsl[1].toFixed(3)+'%, '+c.hsl[2].toFixed(3)+'%)';
   const yes=v=>v?'Соответствует':'Не соответствует';
   table('cwRows',['Показатель','Результат'],[['Текст',fmt(r.foreground)],['Фон',fmt(r.background)],['Контраст',r.ratio.toFixed(4)+' : 1'],['AA обычный',yes(r.aaNormal)],['AA крупный',yes(r.aaLarge)],['AAA обычный',yes(r.aaaNormal)],['AAA крупный',yes(r.aaaLarge)],['Лучший чёрный/белый',r.bestBlackWhite.hex],['Предлагаемый текст',r.suggestion.hex+' · '+r.suggestion.ratio.toFixed(4)+' : 1']]);
   const canvas=$('cwPreview'),ctx=canvas.getContext('2d');if(ctx){ctx.fillStyle=r.background.hex;ctx.fillRect(0,0,640,120);ctx.fillStyle=r.foreground.hex;ctx.font='24px sans-serif';ctx.fillText('Пример текста / Sample text',20,48);ctx.font='bold 30px sans-serif';ctx.fillText('NEXUS · '+r.foreground.hex,20,92);canvas.hidden=false}
   $('cwSave').disabled=false;$('cwApply').disabled=r.aaNormal;$('cwStatus').textContent='Проверка готова. Порог оценивается без округления.';
  }catch(e){$('cwStatus').textContent=e.message}
 };
 $('cwApply').onclick=()=>{if(cwReport){$('cwForeground').value=cwReport.suggestion.hex;resetColorWork();$('cwRun').click()}};
 $('cwSave').onclick=()=>{if(cwReport)download(new Blob([JSON.stringify(cwReport,null,2)],{type:'application/json'}),'nexus-color-contrast.json')};
 let uuGenerated=null,uuReport=null;
 function resetUUIDGen(){uuGenerated=null;$('uuOutput').value='';$('uuSave').disabled=true;$('uuStatus').textContent='Параметры изменились.'}
 for(const id of ['uuVersion','uuCount'])$(id).addEventListener('input',resetUUIDGen);
 $('uuGenerate').onclick=()=>{
  resetUUIDGen();
  try{
   if(!globalThis.crypto?.getRandomValues)throw Error('Безопасный генератор недоступен.');
   uuGenerated=nexusUUIDBatch(Number($('uuVersion').value),Number($('uuCount').value),b=>crypto.getRandomValues(b),()=>Date.now());
   $('uuOutput').value=uuGenerated.join('\n');$('uuSave').disabled=false;$('uuStatus').textContent='Сгенерировано: '+uuGenerated.length+'.';
  }catch(e){$('uuStatus').textContent=e.message}
 };
 $('uuSave').onclick=()=>{if(uuGenerated)download(new Blob([uuGenerated.join('\n')+'\n'],{type:'text/plain;charset=utf-8'}),'nexus-uuid.txt')};
 function resetUUIDInspect(){uuReport=null;$('uuReport').disabled=true;$('uuRows').replaceChildren();$('uuInspectStatus').textContent='Список изменился.'}
 $('uuInput').addEventListener('input',resetUUIDInspect);
 $('uuInspect').onclick=()=>{
  resetUUIDInspect();
  try{
   uuReport=inspectNexusUUIDList($('uuInput').value);
   table('uuRows',['Запись','UUID','Версия','Время UTC','Статус'],uuReport.rows.slice(0,200).map(r=>[r.line,r.input,r.valid?(r.version??r.kind):'—',r.timestamp===null||r.timestamp===undefined?'—':new Date(r.timestamp).toISOString(),r.valid?(r.duplicate?'Повтор':'Формат корректен'):'Некорректен']));
   $('uuInspectStatus').textContent='Корректных: '+uuReport.valid+'; некорректных: '+uuReport.invalid+'; повторов: '+uuReport.duplicates+'.';$('uuReport').disabled=false;
  }catch(e){$('uuInspectStatus').textContent=e.message}
 };
 $('uuReport').onclick=()=>{if(uuReport)download(new Blob([JSON.stringify(uuReport)],{type:'application/json'}),'nexus-uuid-report.json')};
 let dtReport=null;
 function resetDateCalc(){
  dtReport=null;$('dtSave').disabled=true;$('dtRows').replaceChildren();$('dtStatus').textContent='Параметры изменились.';
  const period=$('dtMode').value==='period';$('dtEndLabel').hidden=!period;$('dtOffsetLabel').hidden=period;
 }
 for(const id of ['dtMode','dtStart','dtEnd','dtOffset','dtExcluded','dtIncluded'])$(id).addEventListener('input',resetDateCalc);
 $('dtWeek').addEventListener('change',resetDateCalc);
 $('dtRun').onclick=()=>{
  resetDateCalc();
  try{
   const mode=$('dtMode').value;
   if(mode!=='period'&&!$('dtOffset').value.trim())throw Error('Укажите число дней.');
   const weekdays=[...$('dtWeek').querySelectorAll('input')].map(x=>x.checked);
   const excluded=$('dtExcluded').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
   dtReport=calculateNexusDates({mode,start:$('dtStart').value,end:$('dtEnd').value,offset:Number($('dtOffset').value),weekdays,excluded,included:$('dtIncluded').value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean)});
   const r=dtReport,days=['Пн','Вт','Ср','Чт','Пт','Сб','Вс'];
   table('dtRows',['Показатель','Значение'],[['Начальная дата',r.start+' · '+days[r.startWeekday]],['Конечная дата',r.end+' · '+days[r.endWeekday]],['Разность дат, дней',r.elapsedDays],['Календарных дней включительно',r.inclusiveDays],['Рабочих дней включительно',r.workingDaysInclusive],['Рабочих дней без начальной даты (со знаком)',r.workingDaysShift]]);
   $('dtStatus').textContent='Расчёт готов по заданному календарю.';$('dtSave').disabled=false;
  }catch(e){$('dtStatus').textContent=e.message}
 };
 $('dtSave').onclick=()=>{if(dtReport)download(new Blob([JSON.stringify(dtReport,null,2)],{type:'application/json'}),'nexus-date-calculation.json')};
 let tdParsed=null,tdReport=null,tjReport=null;
 function resetJoinReport(){tjReport=null;$('tjJSON').disabled=true;$('tjCSV').disabled=true;$('tjRows').replaceChildren();$('tjStatus').textContent='Результат ещё не рассчитан.'}
 const tdRaw={A:null,B:null},tdReads={A:0,B:0},tdBusy={A:false,B:false};
 const tdNames={added:'Добавлена',removed:'Отсутствует',changed:'Изменена'};
 function resetTableDiffReport(){
  resetJoinReport();tdReport=null;$('tdSave').disabled=true;$('tdSummary').hidden=true;$('tdSummary').replaceChildren();$('tdRows').replaceChildren();
 }
 function resetTableDiff(){
  tdParsed=null;resetTableDiffReport();$('tdRun').disabled=true;$('tjRun').disabled=true;$('tdKeys').replaceChildren();$('tdStatus').textContent='Входные данные изменились.';
 }
 for(const side of ['A','B']){
  $('td'+side).addEventListener('input',()=>{tdRaw[side]=null;tdReads[side]++;resetTableDiff()});
  $('tdFormat'+side).addEventListener('input',resetTableDiff);
  $('tdFile'+side).onchange=async()=>{
   const input=$('tdFile'+side),file=input.files[0];if(!file)return;
   const version=++tdReads[side];tdRaw[side]=null;resetTableDiff();$('td'+side).value='';tdBusy[side]=true;input.disabled=true;$('tdPrepare').disabled=true;
   try{
    if(file.size>2*1024*1024)throw Error('Файл больше 2 МиБ.');
    const text=new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer());if(tdReads[side]!==version)return;
    tdRaw[side]=text;$('td'+side).value=text;$('tdStatus').textContent='Файл прочитан.';
   }catch(e){if(tdReads[side]===version)$('tdStatus').textContent=e.message}
   finally{tdBusy[side]=false;input.disabled=false;input.value='';$('tdPrepare').disabled=tdBusy.A||tdBusy.B}
  };
 }
 $('tdPrepare').onclick=()=>{
  if(tdBusy.A||tdBusy.B)return;resetTableDiff();
  try{
   const d={csv:',',scsv:';',tsv:'\t'},a=parseDelimited(tdRaw.A??$('tdA').value,d[$('tdFormatA').value]),b=parseDelimited(tdRaw.B??$('tdB').value,d[$('tdFormatB').value]);
   if(!a.h.some(x=>b.h.includes(x)))throw Error('Нет общих ключевых столбцов.');
   tdParsed={a,b};const p=document.createElement('p');p.textContent='Выберите 1–4 ключевых столбца:';$('tdKeys').append(p);
   for(const [i,name] of a.h.entries()){if(!b.h.includes(name))continue;const label=document.createElement('label'),box=document.createElement('input');box.type='checkbox';box.value=String(i);box.onchange=()=>{resetTableDiffReport();$('tdStatus').textContent='Выбор ключей изменился.'};label.append(box,document.createTextNode(' '+name));$('tdKeys').append(label)}
   $('tdRun').disabled=a.h.length!==b.h.length||a.h.some(x=>!b.h.includes(x));$('tjRun').disabled=false;$('tdStatus').textContent='Таблицы прочитаны: '+a.rows.length+' и '+b.rows.length+' строк.'+($('tdRun').disabled?' Заголовки различаются: доступно объединение.':'');
  }catch(e){$('tdStatus').textContent=e.message}
 };
 function renderTableDiff(){
  if(!tdReport)return;
  const filter=$('tdFilter').value,rows=tdReport.rows.filter(r=>filter==='all'||r.status===filter);
  const clip=s=>s.length>240?s.slice(0,240)+'…':s;
  table('tdRows',['Ключ','Статус','Строка до / после','Изменения'],rows.slice(0,200).map(r=>[clip(JSON.stringify(r.key)),tdNames[r.status],(r.beforeLine??'—')+' / '+(r.afterLine??'—'),r.changes?clip(r.changes.map(c=>tdReport.header[c.column]+': '+JSON.stringify(c.before)+' → '+JSON.stringify(c.after)).join(' | ')):'Полная строка в JSON']));
  $('tdStatus').textContent='Изменений: '+tdReport.rows.length+'. В категории: '+rows.length+'. Показано: '+Math.min(rows.length,200)+'.';
 }
 $('tdFilter').onchange=renderTableDiff;
 $('tdRun').onclick=()=>{
  if(!tdParsed)return;resetTableDiffReport();
  try{
   const keys=[...$('tdKeys').querySelectorAll('input:checked')].map(x=>tdParsed.a.h[Number(x.value)]);
   tdReport=compareNexusTables(tdParsed.a,tdParsed.b,keys);
   for(const [name,value] of [['Добавлены',tdReport.counts.added],['Отсутствуют',tdReport.counts.removed],['Изменены',tdReport.counts.changed],['Без изменений',tdReport.counts.same]]){
    const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=name;div.append(num,label);$('tdSummary').append(div)
   }
   $('tdSummary').hidden=false;renderTableDiff();$('tdSave').disabled=false;
  }catch(e){$('tdStatus').textContent=e.message}
 };
 $('tdSave').onclick=()=>{if(tdReport)download(new Blob([JSON.stringify(tdReport)],{type:'application/json'}),'nexus-table-diff.json')};
 $('tjMode').onchange=resetJoinReport;
 $('tjRun').onclick=()=>{
  if(!tdParsed)return;resetJoinReport();
  try{
   const keys=[...$('tdKeys').querySelectorAll('input:checked')].map(x=>tdParsed.a.h[Number(x.value)]);
   tjReport=joinNexusTables(tdParsed.a,tdParsed.b,keys,$('tjMode').value);
   table('tjRows',tjReport.header.slice(0,16),tjReport.rows.slice(0,50).map(r=>r.slice(0,16).map(v=>v===null?'(нет строки)':v.length>240?v.slice(0,240)+'…':v)));
   const c=tjReport.counts;$('tjStatus').textContent='Совпадений: '+c.matched+'; только A: '+c.leftOnly+'; только B: '+c.rightOnly+'. Результат: '+tjReport.rows.length+' строк.';
   $('tjJSON').disabled=false;$('tjCSV').disabled=false;
  }catch(e){$('tjStatus').textContent=e.message}
 };
 $('tjJSON').onclick=()=>{if(tjReport)download(new Blob([JSON.stringify(tjReport)],{type:'application/json'}),'nexus-table-join.json')};
 $('tjCSV').onclick=()=>{if(tjReport)try{download(new Blob([exportNexusJoinCSV(tjReport)],{type:'text/csv;charset=utf-8'}),'nexus-table-join.csv')}catch(e){$('tjStatus').textContent=e.message}};
 let dcResult=null;
 function resetDecimal(){
  dcResult=null;$('dcOutput').value='';$('dcSave').disabled=true;$('dcReuse').disabled=true;$('dcDivision').hidden=$('dcOp').value!=='divide';$('dcStatus').textContent='Входные данные изменились.';
 }
 for(const id of ['dcA','dcB','dcOp','dcPlaces','dcRounding'])$(id).addEventListener('input',resetDecimal);
 $('dcRun').onclick=()=>{
  resetDecimal();
  try{
   const division=$('dcOp').value==='divide',places=division?Number($('dcPlaces').value):2;
   if(division&&$('dcPlaces').value==='')throw Error('Укажите число знаков после запятой.');
   dcResult=calculateNexusDecimal($('dcA').value,$('dcB').value,$('dcOp').value,places,$('dcRounding').value);
   $('dcOutput').value=dcResult.value;$('dcStatus').textContent=dcResult.exact?'Точный результат.':'Результат округлён по выбранному правилу.';$('dcSave').disabled=false;
   try{parseNexusDecimal(dcResult.value);$('dcReuse').disabled=false}catch(_){}
  }catch(e){$('dcStatus').textContent=e.message}
 };
 $('dcReuse').onclick=()=>{if(dcResult){$('dcA').value=dcResult.value;resetDecimal();$('dcStatus').textContent='Результат перенесён в A.'}};
 $('dcSave').onclick=()=>{if(dcResult)download(new Blob([dcResult.value],{type:'text/plain;charset=utf-8'}),'nexus-decimal.txt')};
 let deResult=null;
 function resetExpression(){
  deResult=null;$('deOutput').value='';$('deFraction').value='';$('deSave').disabled=true;$('deStatus').textContent='Выражение или параметры изменились.';
 }
 for(const id of ['deInput','dePlaces','deRounding'])$(id).addEventListener('input',resetExpression);
 $('deRun').onclick=()=>{
  resetExpression();
  try{
   if($('dePlaces').value==='')throw Error('Укажите число знаков после запятой.');
   deResult=calculateNexusExpression($('deInput').value,Number($('dePlaces').value),$('deRounding').value);
   $('deOutput').value=deResult.value;$('deFraction').value=deResult.fraction;$('deSave').disabled=false;
   $('deStatus').textContent=deResult.exact?'Точный десятичный результат.':'Десятичный результат округлён. Точная дробь сохранена.';
  }catch(e){$('deStatus').textContent=e.message}
 };
 $('deSave').onclick=()=>{if(deResult)download(new Blob([JSON.stringify(deResult,null,2)],{type:'application/json'}),'nexus-expression.json')};
 let tpParsed=null,tpReport=null,tpGeneration=0,tpLoading=false;
 function resetProfileReport(){
  tpReport=null;$('tpSave').disabled=true;$('tpSummary').hidden=true;$('tpSummary').replaceChildren();$('tpRows').replaceChildren();$('tpDistribution').hidden=true;$('tpHistogramColumn').replaceChildren();$('tpHistogram').replaceChildren();
 }
 function resetProfile(){
  tpGeneration++;tpParsed=null;resetProfileReport();$('tpRun').disabled=true;$('tpColumns').replaceChildren();$('tpStatus').textContent='Входные данные изменились.';
 }
 for(const id of ['tpInput','tpFormat'])$(id).addEventListener('input',resetProfile);
 $('tpDecimal').addEventListener('input',()=>{resetProfileReport();$('tpStatus').textContent='Рассчитайте статистику заново.'});
 $('tpFile').onchange=async()=>{
  resetProfile();const file=$('tpFile').files[0],generation=tpGeneration;if(!file)return;
  tpLoading=true;$('tpPrepare').disabled=true;$('tpFile').disabled=true;$('tpInput').value='';
  try{
   if(file.size>2*1024*1024)throw Error('Файл больше 2 МиБ.');
   const s=new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer());if(generation!==tpGeneration)return;
   $('tpInput').value=s;$('tpStatus').textContent='Файл прочитан. Выберите разделитель.';
  }catch(e){if(generation===tpGeneration)$('tpStatus').textContent=e.message}
  finally{tpLoading=false;$('tpPrepare').disabled=false;$('tpFile').disabled=false}
 };
 $('tpPrepare').onclick=()=>{
  if(tpLoading)return;resetProfile();
  try{
   const d={csv:',',scsv:';',tsv:'\t'}[$('tpFormat').value];
   tpParsed=parseDelimited($('tpInput').value,d);
   const p=document.createElement('p');p.textContent='Выберите столбцы для приблизительной числовой статистики (необязательно):';$('tpColumns').append(p);
   for(const [i,name] of tpParsed.h.entries()){
    const label=document.createElement('label'),input=document.createElement('input');input.type='checkbox';input.value=String(i);
    input.onchange=()=>{resetProfileReport();$('tpStatus').textContent='Рассчитайте статистику заново.'};
    label.append(input,document.createTextNode(' '+name));$('tpColumns').append(label)
   }
   $('tpRun').disabled=false;$('tpStatus').textContent='Прочитано строк: '+tpParsed.rows.length+'.';
  }catch(e){$('tpStatus').textContent=e.message}
 };
 function profileNumber(x){return x===null?'—':Number(x.toPrecision(10)).toString()}
 function renderProfileHistogram(){
  const target=$('tpHistogram');target.replaceChildren();if(!tpReport)return;
  const c=tpReport.profiles[Number($('tpHistogramColumn').value)],n=c?.numeric;if(!n)return;
  const max=Math.max(1,...n.histogram.map(b=>b.count));
  for(const [i,b] of n.histogram.entries()){
   const row=document.createElement('div'),label=document.createElement('span'),meter=document.createElement('meter'),count=document.createElement('span');
   row.className='tp-bin';label.textContent='['+String(b.lo)+'; '+String(b.hi)+(i===n.histogram.length-1?']':')');
   count.textContent=String(b.count);meter.min=0;meter.max=max;meter.value=b.count;meter.setAttribute('aria-label',label.textContent+': '+b.count);row.append(label,meter,count);target.append(row)
  }
 }
 $('tpHistogramColumn').onchange=renderProfileHistogram;
 $('tpRun').onclick=()=>{
  if(!tpParsed)return;resetProfileReport();
  try{
   const indices=[...$('tpColumns').querySelectorAll('input:checked')].map(x=>Number(x.value));
   tpReport=profileNexusTable(tpParsed.h,tpParsed.rows,indices,$('tpDecimal').value);
   for(const [name,value] of [['Строк',tpReport.rows],['Столбцов',tpReport.columns],['Пропусков',tpReport.blankCells],['Повторных строк',tpReport.duplicateRows]]){
    const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=name;div.append(num,label);$('tpSummary').append(div)
   }
   const show=profileNumber;
   table('tpRows',['Столбец','Пустых','Различных','Чисел','Ошибок','Мин','Макс','Сумма','Среднее','Медиана','Q1','Q3','IQR','Ст. откл.','Выбросы'],tpReport.profiles.map(c=>[c.name,c.blank,c.distinctAtLeast+(c.distinctCapped?'+':''),c.numeric?.valid??'—',c.numeric?.invalid??'—',show(c.numeric?.min??null),show(c.numeric?.max??null),show(c.numeric?.sum??null),show(c.numeric?.mean??null),show(c.numeric?.median??null),show(c.numeric?.q1??null),show(c.numeric?.q3??null),show(c.numeric?.iqr??null),show(c.numeric?.stddev??null),c.numeric?.outliers??'—']));
   for(const c of tpReport.profiles.filter(c=>c.numeric?.valid)){
    const o=document.createElement('option');o.value=String(c.index);o.textContent=c.name;$('tpHistogramColumn').append(o)
   }
   $('tpDistribution').hidden=!$('tpHistogramColumn').options.length;renderProfileHistogram();
   $('tpSummary').hidden=false;$('tpSave').disabled=false;$('tpStatus').textContent='Отчёт готов. Номера первых повторных строк доступны в JSON.';
  }catch(e){$('tpStatus').textContent=e.message}
 };
 $('tpSave').onclick=()=>{if(tpReport)download(new Blob([JSON.stringify(tpReport,null,2)],{type:'application/json'}),'nexus-table-profile.json')};
 let encodingResult=null;
 function resetEncoding(){
  encodingResult=null;$('encOutput').value='';$('encSave').disabled=true;$('encSwap').disabled=true;$('encStatus').textContent='Входные данные изменились.';
 }
 for(const id of ['encInput','encFormat','encDirection'])$(id).addEventListener('input',resetEncoding);
 $('encRun').onclick=()=>{
  resetEncoding();
  try{
   encodingResult=transformNexusEncoding($('encInput').value,$('encFormat').value,$('encDirection').value);
   $('encOutput').value=encodingResult.text;
   $('encStatus').textContent='Готово: '+encodingResult.inputUnits+' → '+encodingResult.outputUnits+' единиц UTF-16.';
   $('encSave').disabled=false;$('encSwap').disabled=encodingResult.outputUnits>ENCODING_LIMIT;
  }catch(e){$('encStatus').textContent=e.message}
 };
 $('encSwap').onclick=()=>{
  if(!encodingResult||encodingResult.outputUnits>ENCODING_LIMIT)return;
  $('encInput').value=encodingResult.text;
  $('encDirection').value=encodingResult.direction==='encode'?'decode':'encode';
  resetEncoding();$('encStatus').textContent='Обратная операция подготовлена. Нажмите «Преобразовать».';
 };
 $('encSave').onclick=()=>{if(encodingResult)download(new Blob([encodingResult.text],{type:'text/plain;charset=utf-8'}),'nexus-encoding.txt')};
 let sdReport=null,sdGeneration=0,sdBusy=false;
 const sdLabels={added:'Появился',removed:'Отсутствует',size:'Размер',time:'Время'};
 function resetSnapshotDiff(){
  sdGeneration++;sdReport=null;$('sdSave').disabled=true;$('sdSummary').hidden=true;$('sdSummary').replaceChildren();$('sdRows').replaceChildren();$('sdStatus').textContent='Выбор изменился.';
 }
 for(const id of ['sdBefore','sdAfter'])$(id).onchange=resetSnapshotDiff;
 function renderSnapshotDiff(){
  if(!sdReport)return;
  const filter=$('sdFilter').value,rows=sdReport.rows.filter(r=>filter==='all'||r.status===filter);
  table('sdRows',['Путь','Изменение','Было, Б','Стало, Б'],rows.slice(0,200).map(r=>[r.path,sdLabels[r.status],r.beforeBytes??'—',r.afterBytes??'—']));
  $('sdStatus').textContent='Изменений: '+sdReport.rows.length+'. В категории: '+rows.length+'. Показано: '+Math.min(rows.length,200)+'.';
 }
 $('sdFilter').onchange=renderSnapshotDiff;
 $('sdRun').onclick=async()=>{
  if(sdBusy)return;resetSnapshotDiff();const generation=sdGeneration;
  sdBusy=true;$('sdRun').disabled=true;
  try{
   async function load(id){
    const f=$(id).files[0];if(!f||f.size>SNAPSHOT_MAX_BYTES)throw Error('Выберите два снимка до 16 МиБ.');
    return JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(await f.arrayBuffer()));
   }
   const a=await load('sdBefore'),b=await load('sdAfter');if(generation!==sdGeneration)return;
   sdReport=compareInventorySnapshots(a,b);
   for(const [name,value] of [['Появились',sdReport.counts.added],['Отсутствуют',sdReport.counts.removed],['Размер / время',sdReport.counts.size+sdReport.counts.time],['Разница, Б',sdReport.deltaBytes]]){
    const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=name;div.append(num,label);$('sdSummary').append(div)
   }
   $('sdSummary').hidden=false;renderSnapshotDiff();$('sdSave').disabled=false;
  }catch(e){if(generation===sdGeneration)$('sdStatus').textContent=e.message}
  finally{sdBusy=false;$('sdRun').disabled=false}
 };
 $('sdSave').onclick=()=>{if(sdReport)download(new Blob([JSON.stringify(sdReport,null,2)],{type:'application/json'}),'nexus-snapshot-diff.json')};
 let invReport=null,invMode='folder';
 function resetInventory(){
  invReport=null;$('invSave').disabled=true;$('invSummary').hidden=true;
  for(const id of ['invSummary','invExt','invDirs','invLargest'])$(id).replaceChildren();
  $('invStatus').textContent='Выбор изменился.';
 }
 $('invFolder').onchange=()=>{invMode='folder';$('invFiles').value='';resetInventory()};
 $('invFiles').onchange=()=>{invMode='files';$('invFolder').value='';resetInventory()};
 function inventorySize(bytes){return bytes<1024?bytes+' Б':bytes<1048576?(bytes/1024).toFixed(1)+' КиБ':bytes<1073741824?(bytes/1048576).toFixed(1)+' МиБ':(bytes/1073741824).toFixed(2)+' ГиБ'}
 $('invRun').onclick=()=>{
  resetInventory();
  try{
   const chosen=$(invMode==='folder'?'invFolder':'invFiles').files;
   if(chosen.length>INVENTORY_LIMIT)throw Error('Лимит: 10000 файлов.');
   const r=inventoryFiles(Array.from(chosen),invMode);
   invReport=r;
   for(const [name,value] of [['Файлов',r.count],['Размер',inventorySize(r.bytes)],['Пустых',r.empty],['Расширений',r.extensions.length]]){
    const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=name;div.append(num,label);$('invSummary').append(div)
   }
   $('invSummary').hidden=false;
   table('invExt',['Расширение','Файлы','Размер'],r.extensions.slice(0,100).map(x=>[x.name||'(без расширения)',x.count,inventorySize(x.bytes)]));
   table('invDirs',['Подкаталог','Файлы','Размер'],r.folders.slice(0,100).map(x=>[x.name||'(корневые файлы)',x.count,inventorySize(x.bytes)]));
   table('invLargest',['Относительный путь','Размер'],r.files.slice(0,100).map(x=>[x.path,inventorySize(x.bytes)]));
   $('invStatus').textContent='Готово: '+r.count+' файлов. Полный список в JSON.';$('invSave').disabled=false;
  }catch(e){$('invStatus').textContent=e.message}
 };
 $('invSave').onclick=()=>{if(invReport)download(new Blob([JSON.stringify(invReport,null,2)],{type:'application/json'}),'nexus-inventory.json')};
 let rxJob=null,rxReport=null;
 function stopRegex(message){
  if(rxJob){clearTimeout(rxJob.timer);rxJob.worker.terminate();URL.revokeObjectURL(rxJob.url);rxJob=null}
  $('rxRun').disabled=false;$('rxCancel').disabled=true;
  if(message)$('rxStatus').textContent=message;
 }
 function resetRegex(){
  stopRegex();rxReport=null;$('rxRows').replaceChildren();$('rxSave').disabled=true;$('rxStatus').textContent='Входные данные изменились.';
 }
 for(const id of ['rxPattern','rxText','rxI','rxM','rxS'])$(id).addEventListener('input',resetRegex);
 $('rxCancel').onclick=()=>{stopRegex('Поиск отменён.');$('rxSave').disabled=true};
 $('rxRun').onclick=()=>{
  resetRegex();const pattern=$('rxPattern').value,text=$('rxText').value;
  const flags=($('rxI').checked?'i':'')+($('rxM').checked?'m':'')+($('rxS').checked?'s':'');
  if(!pattern){$('rxStatus').textContent='Введите шаблон.';return}
  let url,worker;
  try{
   url=URL.createObjectURL(new Blob([nexusRegexWorkerSource()],{type:'text/javascript'}));worker=new Worker(url);
   const job={url,worker,timer:0};rxJob=job;
   $('rxRun').disabled=true;$('rxCancel').disabled=false;$('rxStatus').textContent='Поиск…';
   job.timer=setTimeout(()=>{if(rxJob===job)stopRegex('Превышено время поиска (2 секунды). Упростите шаблон.')},2000);
   worker.onmessage=e=>{
    if(rxJob!==job)return;stopRegex();
    if(!e.data.ok){$('rxStatus').textContent=e.data.error;return}
    rxReport=e.data.result;
    table('rxRows',['Позиция','Длина','Совпадение','Группы'],rxReport.rows.map(r=>[r.offset,r.length,r.match.text+(r.match.truncated?'…':''),r.groups.map((g,i)=>(i+1)+': '+(g===null?'(нет)':g.text+(g.truncated?'…':''))).join(' | ')+(r.groupCount>8?' | …':'')]));
    $('rxStatus').textContent='Совпадений: '+rxReport.rows.length+(rxReport.truncated?'+ (лимит отчёта)':'')+'.';$('rxSave').disabled=false;
   };
   worker.onerror=()=>{if(rxJob===job)stopRegex('Не удалось запустить обработчик регулярных выражений.')};
   worker.postMessage({pattern,text,flags});
  }catch(e){if(rxJob)stopRegex(e.message);else{if(worker)worker.terminate();if(url)URL.revokeObjectURL(url);$('rxStatus').textContent=e.message}}
 };
 $('rxSave').onclick=()=>{if(rxReport)download(new Blob([JSON.stringify(rxReport,null,2)],{type:'application/json'}),'nexus-regex.json')};
 let jwResult=null,jwGeneration=0,jwLoading=false;
 function resetJSONWork(){jwGeneration++;jwResult=null;$('jwOutput').value='';$('jwStats').replaceChildren();$('jwSave').disabled=true;$('jwStatus').textContent='Входные данные изменились.'}
 $('jwInput').addEventListener('input',resetJSONWork);$('jwMode').addEventListener('change',resetJSONWork);
 $('jwFile').onchange=async()=>{
  resetJSONWork();const generation=jwGeneration,file=$('jwFile').files[0];if(!file)return;
  $('jwInput').value='';jwLoading=true;$('jwRun').disabled=true;$('jwFile').disabled=true;
  try{
   if(file.size>JSON_WORK_LIMIT)throw Error('Файл больше 256 КиБ.');
   const input=new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer());if(generation!==jwGeneration)return;
   $('jwInput').value=input;$('jwStatus').textContent='Файл прочитан. Проверьте JSON.';
  }catch(e){if(generation===jwGeneration)$('jwStatus').textContent=e.message}
  finally{jwLoading=false;$('jwRun').disabled=false;$('jwFile').disabled=false}
 };
 $('jwRun').onclick=()=>{
  if(jwLoading)return;resetJSONWork();
  try{const r=formatNexusJSON($('jwInput').value,$('jwMode').value);jwResult=r;$('jwOutput').value=r.text;
   table('jwStats',['Показатель','Значение'],[['Значения',r.stats.values],['Объекты',r.stats.objects],['Массивы',r.stats.arrays],['Ключи',r.stats.keys],['Глубина',r.stats.maxDepth],['Входные байты',r.inputBytes],['Выходные байты',r.outputBytes]]);
   $('jwStatus').textContent='JSON корректен. Оригинал не изменён.';$('jwSave').disabled=false;
  }catch(e){$('jwStatus').textContent=e.message}
 };
 $('jwSave').onclick=()=>{if(jwResult)download(new Blob([jwResult.text],{type:'application/json'}),'nexus-formatted.json')};
 let twResult=null,twGeneration=0;
 function invalidateTextWork(){twGeneration++;twResult=null;$('twOutput').value='';$('twStats').replaceChildren();$('twSave').disabled=true;$('twStatus').textContent='Входные данные изменились.'}
 $('twInput').addEventListener('input',invalidateTextWork);
 $('twOp').addEventListener('change',invalidateTextWork);
 $('twFile').onchange=async()=>{
  invalidateTextWork();const generation=twGeneration,file=$('twFile').files[0];if(!file)return;
  $('twInput').value='';
  try{
   if(file.size>TEXT_WORK_LIMIT)throw Error('Файл больше 256 КиБ.');
   const text=new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer());if(generation!==twGeneration)return;
   textWorkStats(text);$('twInput').value=text;$('twStatus').textContent='Файл прочитан. Выберите операцию.';
  }catch(e){if(generation===twGeneration)$('twStatus').textContent=e.message}
 };
 $('twRun').onclick=()=>{
  invalidateTextWork();
  try{
   const r=transformNexusText($('twInput').value,$('twOp').value);twResult=r;$('twOutput').value=r.text;
   table('twStats',['Показатель','До','После'],[['Байты UTF-8',r.before.bytes,r.after.bytes],['Символы',r.before.characters,r.after.characters],['Слова',r.before.words,r.after.words],['Строки',r.before.lines,r.after.lines]]);
   $('twStatus').textContent=r.changed?'Предпросмотр изменённого текста. Оригинал не изменён.':'Текст не изменился.';$('twSave').disabled=false;
  }catch(e){$('twStatus').textContent=e.message}
 };
 $('twSave').onclick=()=>{if(twResult)download(new Blob([twResult.text],{type:'text/plain;charset=utf-8'}),'nexus-text.txt')};
 let notebook={version:1,notes:[]},noteId=null,noteDirty=false,bookDirty=false,noteBusy=false,backupPending=false;
 const noteMsg=s=>$('noteStatus').textContent=s;
 document.addEventListener('nexus-knowledge-search',e=>{const d=e.detail;if(!d||typeof d.query!=='string')return;try{d.results=rankKnowledge(notebook.notes,d.query,{morphology:d.morphology!==false})}catch(err){d.error=err.message}});
 document.addEventListener('nexus-knowledge-browse',e=>{const d=e.detail;if(!d)return;try{d.result=browseKnowledge(notebook.notes,d.page)}catch(err){d.error=err.message}});
 document.addEventListener('nexus-knowledge-full-scan',e=>{const d=e.detail;if(!d)return;try{d.chunks=planFullNoteScan(notebook.notes,d.ids)}catch(err){d.error=err.message}});
 function knowledgeChanged(){document.dispatchEvent(new Event('nexus-knowledge-changed'))}
 function noteControls(){
  $('noteSave').disabled=noteBusy||!noteDirty;
  $('noteExport').disabled=noteBusy||noteDirty;
  $('noteWriteFile').hidden=typeof window.showSaveFilePicker!=='function';
  $('noteWriteFile').disabled=noteBusy||noteDirty;
  $('noteBackupConfirm').hidden=!backupPending;
  $('noteBackupConfirm').disabled=noteBusy||noteDirty;
  $('noteDelete').disabled=noteBusy||noteDirty||!noteId;
  for(const id of ['noteNew','noteTitle','noteBody','noteList','noteQuery','noteImport'])$(id).disabled=noteBusy;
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
 function openNoteDraft(title,body,origin){
  if(noteBusy||!allowNoteSwitch())return false;
  noteOpen(null);
  $('noteTitle').value=title.slice(0,NOTE_LIMITS.title);
  $('noteBody').value=body.slice(0,NOTE_LIMITS.body);
  noteDirty=true;noteControls();noteMsg(origin+' Проверьте текст и сохраните заметку.');
  location.hash='notes';navigate();$('noteTitle').focus();return true;
 }
 document.addEventListener('nexus-ai-note',e=>{
  const d=e.detail;if(!d||typeof d.question!=='string'||typeof d.answer!=='string'||typeof d.model!=='string')return;
  try{const draft=buildAINoteDraft(d.model,d.question,d.answer,d.context);d.accepted=openNoteDraft(draft.title,draft.body,'Черновик из локального ИИ.')}catch(e){d.accepted=false;noteMsg(e.message)}
 });
 function draftFromMatch(row,query){
  if(noteBusy){$('docStatus').textContent='Импорт блокнота ещё выполняется.';return}
  if(!allowNoteSwitch())return;
  noteOpen(null);
  $('noteTitle').value=('Найдено: '+query).slice(0,NOTE_LIMITS.title);
  $('noteBody').value='Запрос: '+query+'\nФайл: '+row.file+' (выбор №'+row.fileIndex+')\n'+(row.page?'Страница: '+row.page+'\n':'')+'Строка: '+row.line+', позиция: '+row.column+'\n\n'+row.snippet;
  noteDirty=true;noteControls();noteMsg('Черновик из поиска. Проверьте текст и сохраните заметку.');
  location.hash='notes';navigate();$('noteTitle').focus();
 }
 for(const id of ['noteTitle','noteBody'])$(id).addEventListener('input',()=>{noteDirty=true;noteControls();noteMsg('Есть несохранённые изменения. Сначала сохраните заметку.')});
 $('noteQuery').oninput=noteList;
 $('noteList').onchange=()=>{const id=$('noteList').value;if(allowNoteSwitch()){noteOpen(id);noteMsg('Заметка открыта.')}else noteList()};
 $('noteNew').onclick=()=>{if(allowNoteSwitch()){noteOpen(null);noteMsg('Новая заметка.')}};
 $('noteSave').onclick=()=>{if(noteBusy||!noteDirty)return;try{
  const id=noteId||crypto.randomUUID();
  notebook=writeNotebookNote(notebook,{id,title:$('noteTitle').value,body:$('noteBody').value});
  bookDirty=true;backupPending=false;knowledgeChanged();noteOpen(id);noteMsg('Сохранено в памяти страницы. Скачайте блокнот JSON для постоянного хранения.');
 }catch(e){noteMsg(e.message)}};
 $('noteDelete').onclick=()=>{if(noteBusy||noteDirty||!noteId||!window.confirm('Удалить выбранную заметку из блокнота?'))return;
  notebook={version:1,notes:notebook.notes.filter(n=>n.id!==noteId)};bookDirty=true;backupPending=false;knowledgeChanged();noteOpen(null);noteMsg('Удалено из памяти. Ранее скачанные файлы не изменены. Скачайте обновлённый блокнот.')};
 $('noteWriteFile').onclick=async()=>{
  if(noteBusy||noteDirty||typeof window.showSaveFilePicker!=='function')return;
  noteBusy=true;noteControls();
  try{
   const r=await saveVerifiedNotebookFile(notebook,options=>window.showSaveFilePicker(options));
   bookDirty=false;backupPending=false;noteMsg('Файл записан и проверен: '+r.name+' · '+r.bytes+' байт.');
  }catch(e){noteMsg(e.name==='AbortError'?'Сохранение отменено.':'Запись не подтверждена: '+e.message)}
  finally{noteBusy=false;noteControls()}
 };
 $('noteExport').onclick=()=>{if(noteBusy||noteDirty)return;
  download(new Blob([JSON.stringify(notebook)],{type:'application/json'}),'nexus-notes.json');
  backupPending=true;noteControls();noteMsg('Загрузка запущена. Проверьте файл и подтвердите сохранение.');};
 $('noteBackupConfirm').onclick=()=>{if(!backupPending||noteDirty||noteBusy)return;bookDirty=false;backupPending=false;noteControls();noteMsg('Резервная копия подтверждена пользователем.');};
 $('noteImport').onchange=async()=>{
  const f=$('noteImport').files[0];if(!f)return;
  if(noteBusy||noteDirty){$('noteImport').value='';noteMsg('Сохраните или отмените редактирование перед импортом.');return}
  noteBusy=true;noteControls();
  try{
   if(f.size>NOTE_LIMITS.bytes)throw Error('Лимит JSON: 2 МиБ.');
   const bytes=await f.arrayBuffer();if(bytes.byteLength!==f.size)throw Error('Размер файла изменился.');
   const incoming=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(bytes));
   const r=mergeNotebooks(notebook,incoming);notebook=r.book;if(r.added){bookDirty=true;backupPending=false;knowledgeChanged();}
   noteList();noteMsg('Добавлено заметок: '+r.added+'. Существующие записи не перезаписаны.');
  }catch(e){noteMsg('Импорт не выполнен: '+e.message)}
  finally{$('noteImport').value='';noteBusy=false;noteControls()}
 };
 window.addEventListener('beforeunload',e=>{if(noteDirty||bookDirty||noteBusy){e.preventDefault();e.returnValue=''}});
 noteList();
 let docResult=null,docBusy=false,docGeneration=0;
 function clearDoc(){docResult=null;$('docSave').disabled=true;$('docRows').replaceChildren();$('docSkipped').replaceChildren()}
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
   table('docSkipped',['Пропущенный файл','Причина'],r.skipped.map(x=>[x.file,x.reason]));
   table('docRows',['Файл','Место','Позиция','Фрагмент','Действие'],r.rows.map(x=>[x.file,(x.page?'стр. '+x.page+' / ':'')+x.line,x.column,x.snippet,'']));
   $('docRows').querySelectorAll('tbody tr').forEach((tr,i)=>{const b=document.createElement('button');b.type='button';b.className='secondary clip-note';b.textContent='В заметку';b.setAttribute('aria-label','В заметку: '+r.rows[i].file+', строка '+r.rows[i].line);b.onclick=()=>{if(docResult===r)draftFromMatch(r.rows[i],r.query)};tr.lastElementChild.append(b);if($('aiKnowledge')){const ai=document.createElement('button');ai.type='button';ai.className='secondary clip-ai';ai.textContent='К ИИ';ai.onclick=()=>{if(docResult!==r)return;try{const detail={source:documentKnowledgeSource(r.rows[i]),accepted:false};document.dispatchEvent(new CustomEvent('nexus-document-context',{detail}));if(detail.accepted){location.hash='home';navigate();$('aiKnowledge').open=true;$('aiQuestion').focus()}else $('docStatus').textContent=detail.error||'Фрагмент не добавлен.'}catch(e){$('docStatus').textContent=e.message}};tr.lastElementChild.append(ai)}});
   $('docSave').disabled=false;
  }catch(e){if(current())$('docStatus').textContent=e.message}
  finally{docBusy=false;for(const id of ['docFiles','docQuery','docCase','docRun'])$(id).disabled=false;$('docCancel').disabled=true;if(!current())$('docStatus').textContent='Поиск отменён.'}
 };
 $('docSave').onclick=()=>{if(docResult)download(new Blob([JSON.stringify(docResult,null,2)],{type:'application/json'}),'nexus-document-search.json')};
 let diffResult=null;
 function clearDiff(){diffResult=null;$('diffSave').disabled=true;$('diffRows').replaceChildren();$('diffStatus').textContent='Текст изменился. Выполните сравнение.'}
 for(const id of ['diffBefore','diffAfter'])$(id).addEventListener('input',clearDiff);
 $('diffRun').onclick=()=>{clearDiff();try{
  diffResult=compareNexusText($('diffBefore').value,$('diffAfter').value);
  const r=diffResult,limit=400;
  $('diffStatus').textContent='Добавлено: '+r.added+' · Удалено: '+r.removed+' · Без изменений: '+r.unchanged+(r.rows.length>limit?' · Показано '+limit+' из '+r.rows.length+' строк. Полный результат в отчёте.':'');
  table('diffRows',['Действие','Было','Стало','Текст'],r.rows.slice(0,limit).map(x=>[{same:'=',added:'+',removed:'−'}[x.kind],x.before??'',x.after??'',x.text]));
  $('diffRows').querySelectorAll('tbody tr').forEach((el,i)=>el.classList.add('diff-'+r.rows[i].kind));
  $('diffSave').disabled=false;
 }catch(e){$('diffStatus').textContent=e.message}};
 $('diffSave').onclick=()=>{if(diffResult)download(new Blob([JSON.stringify(diffResult,null,2)],{type:'application/json'}),'nexus-text-diff.json')};
 let result=null,entries=null,selected=[],busy=false,readGeneration=0;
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
 function invalidate(){result=null;$('saveTable').disabled=true;$('result').value='';$('quality').replaceChildren()}
 for(const id of ['source','from','to','allow'])$(id).addEventListener('input',()=>{readGeneration++;invalidate();$('convertStatus').textContent='Данные изменились. Выполните конвертацию.'});
 $('tableFile').addEventListener('change',async()=>{
  const f=$('tableFile').files[0],gen=++readGeneration;invalidate();$('source').value='';if(!f)return;
  try{if(f.size>2*1024*1024)throw Error('Лимит 2 МиБ');const text=new TextDecoder('utf-8',{fatal:true}).decode(await f.arrayBuffer());if(gen!==readGeneration)return;$('source').value=text;$('convertStatus').textContent='Файл открыт.'}
  catch(e){if(gen===readGeneration)$('convertStatus').textContent=e.message}
 });
 $('convertBtn').onclick=()=>{invalidate();try{
  const to=$('to').value;result={...convert($('source').value,$('from').value,to,$('allow').checked),to};
  $('result').value=result.text;$('convertStatus').textContent=result.rows+' строк · '+result.cols+' столбцов · '+result.bytes+' байт';
  table('quality',['Столбец','Пустые','Непустые','Похожи на формулы','Различные'],result.columnStats.map(c=>[c.name,c.blank,c.nonBlank,c.formulaLike,c.distinctAtLeast+(c.distinctCapped?'+':'')]));
  $('saveTable').disabled=false;
 }catch(e){$('convertStatus').textContent=e.message}};
 $('saveTable').onclick=()=>{if(result)download(new Blob([result.text],{type:'text/plain;charset=utf-8'}),'nexus-table.'+(result.to==='scsv'?'csv':result.to))};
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
 function clearDuplicates(){dupResult=null;$('dupSave').disabled=true;$('dupRows').replaceChildren()}
 $('dupFiles').onchange=()=>{dupGeneration++;clearDuplicates();$('dupStatus').textContent='Выбор изменился.'};
 $('dupCancel').onclick=()=>{dupGeneration++;$('dupStatus').textContent='Отмена…'};
 $('dupScan').onclick=async()=>{
  if(dupBusy)return;
  clearDuplicates();dupBusy=true;const generation=++dupGeneration;
  $('dupScan').disabled=true;$('dupCancel').disabled=false;$('dupFiles').disabled=true;
  const current=()=>generation===dupGeneration;
  try{
   $('dupStatus').textContent='Проверка файлов…';
   const report=await scanExactDuplicates(Array.from($('dupFiles').files),(n,total)=>{if(current())$('dupStatus').textContent='SHA-256: '+n+'/'+total},()=>!current());
   if(!current())return;
   dupResult=report;
   $('dupStatus').textContent=report.checked+' файлов · '+report.duplicateGroups+' групп · '+report.duplicateCopies+' лишних копий · '+report.duplicateBytes+' байт';
   table('dupRows',['Группа','Файл','Размер'],report.groups.flatMap((g,i)=>g.files.map(f=>[i+1,f.name,g.size])));
   $('dupSave').disabled=false;
  }catch(e){if(current())$('dupStatus').textContent=e.message}
  finally{dupBusy=false;$('dupScan').disabled=false;$('dupCancel').disabled=true;$('dupFiles').disabled=false;if(!current())$('dupStatus').textContent='Проверка отменена.'}
 };
 $('dupSave').onclick=()=>{if(dupResult)download(new Blob([JSON.stringify(dupResult,null,2)],{type:'application/json'}),'nexus-duplicates.json')};
 let hashResult=null,hashBusy=false,hashGeneration=0;
 const hashLabels={match:'Совпадает',changed:'Изменён',new:'Новый',missing:'Отсутствует',hashed:'Вычислено'};
 function clearHash(){hashResult=null;$('hashSave').disabled=true;$('hashRows').replaceChildren();$('hashSummary').hidden=true;$('hashSummary').replaceChildren()}
 for(const id of ['hashFiles','hashManifest'])$(id).onchange=()=>{hashGeneration++;clearHash();$('hashStatus').textContent='Выбор изменился.'};
 $('hashCancel').onclick=()=>{hashGeneration++;$('hashStatus').textContent='Отмена…'};
 $('hashRun').onclick=async()=>{
  if(hashBusy)return;clearHash();hashBusy=true;const gen=++hashGeneration,current=()=>gen===hashGeneration;
  for(const id of ['hashFiles','hashManifest','hashRun'])$(id).disabled=true;$('hashCancel').disabled=false;
  try{
   let expected=null;const file=$('hashManifest').files[0];
   if(file){if(file.size>2*1024*1024)throw Error('Отчёт больше 2 МиБ.');expected=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer()));validateIntegrityManifest(expected)}
   if(!current())return;
   const report=await calculateIntegrity(Array.from($('hashFiles').files),expected,(n,total)=>{if(current())$('hashStatus').textContent='SHA-256: '+n+'/'+total},()=>!current());
   if(!current())return;
   hashResult=report;
   for(const [key,value] of Object.entries(report.counts)){if(!expected&&key!=='hashed'||expected&&key==='hashed')continue;const div=document.createElement('div'),num=document.createElement('strong'),label=document.createElement('span');num.textContent=String(value);label.textContent=hashLabels[key];div.append(num,label);$('hashSummary').append(div)}
   $('hashSummary').hidden=false;
   table('hashRows',['Файл','Статус','SHA-256'],report.rows.map(r=>[r.name,hashLabels[r.status],r.sha256]));
   $('hashStatus').textContent=report.manifest.files.length?'Готово: '+report.manifest.files.length+' файлов.':'Ни одного файла не выбрано: все записи отчёта отсутствуют в текущем выборе.';$('hashSave').disabled=!report.manifest.files.length;
  }catch(e){if(current())$('hashStatus').textContent=e.message}
  finally{hashBusy=false;for(const id of ['hashFiles','hashManifest','hashRun'])$(id).disabled=false;$('hashCancel').disabled=true;if(!current())$('hashStatus').textContent='Проверка отменена.'}
 };
 $('hashSave').onclick=()=>{if(hashResult?.manifest.files.length)download(new Blob([JSON.stringify(hashResult.manifest,null,2)],{type:'application/json'}),'nexus-sha256.json')};
})();