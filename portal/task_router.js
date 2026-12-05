'use strict';
function routeNexusTask(input,capabilities={}) {
 if(typeof input!=='string'||input.length>300)return {status:'invalid',tools:[]};
 const q=input.normalize('NFKC').toLowerCase().replace(/ё/g,'е');
 const words=q.match(/[\p{L}\p{N}]+/gu)||[];
 if(!words.length)return {status:'empty',tools:[]};
 const has=(...terms)=>terms.some(t=>words.includes(t));
 const starts=(...prefixes)=>words.some(w=>prefixes.some(p=>w.startsWith(p)));
 if(has('не','нет','not','never','no','dont','without')||/\bdon['’]t\b/.test(q))return {status:'manual',tools:[]};
 // Only suggest safe navigation; destructive operations are not supported.
 if(starts('удал','стереть','сотри','уничтож','очист','destroy','delete','wipe','erase','remove','purge'))return {status:'manual',tools:[]};
 const found=[];
 const add=(id,reason)=>found.push({id,reason});
 const compare=starts('сравн','сопостав','compare','diff');
 const search=starts('найт','найд','найди','поиск','искать','ищ','search','find','locat');
 const text=starts('текст','строк','верси','редакц','text','line','version','revision');
 const document=starts('документ','файл','document','file')||has('docx','txt','md')||(capabilities.pdf===true&&has('pdf'));
 const format=has('csv','tsv','json','excel');
 const tableTask=has('csv','tsv')||starts('таблиц','table','spreadsheet');
 const rowDuplicates=tableTask&&starts('дубликат','duplicate','повторяющ','одинаков','identical')&&starts('строк','row');
 const colorTask=starts('контраст','палитр','contrast','palette')||has('rgb','hsl','wcag');
 if(starts('конверт','преобраз','convert','transform')&&(format||starts('таблиц','table','spreadsheet')))add('convert','Преобразование таблиц CSV, TSV и JSON');
 else if(starts('таблиц','spreadsheet')&&starts('анализ','профил','analy','profile'))add('convert','Анализ структуры таблицы');
 if(starts('переимен','rename'))add('rename','Создание копий файлов с новыми именами');
 if(!rowDuplicates&&(starts('дубликат','duplicate')||(search&&starts('одинаков','повторяющ','identical','duplicate'))))add('duplicates','Поиск одинаковых файлов без удаления');
 if(starts('целостност','контрольн','checksum','integrity','хеш','hash')||has('sha256','sha'))add('integrity','Проверка контрольных сумм файлов');
 if(compare&&text)add('textdiff','Построчное сравнение двух текстов');
 if(search&&(text||starts('фраз','слов','phrase','word')||(document&&(has('внутри','inside','within')||/\bsearch\s+(?:in|through)\b/.test(q)||/(?:^|\s)поиск\s+по\s+документ/.test(q))))&&!starts('дубликат','duplicate','одинаков','identical'))add('docsearch','Поиск фразы в локальных документах');
 if((text||starts('пробел','строк','слов','whitespace','word'))&&starts('сортир','нормализ','обработ','подсчет','посчитай','sort','normalize','count'))add('textwork','Статистика и обработка текста');
 if(has('json')&&starts('форматир','валидир','провер','minify','pretty','validate','format'))add('jsonwork','Проверка структуры и форматирование JSON');
 if(has('regex','regexp')||starts('регулярн'))add('regexwork','Проверка регулярного выражения');
 if(starts('инвентаризац','inventory')||((starts('папк','каталог','folder','directory')||has('files'))&&starts('размер','анализ','size','analy','statistic')))add('inventory','Инвентаризация выбранной папки');
 if(compare&&starts('снимк','snapshot'))add('snapshotdiff','Сравнение двух снимков файлов');
 if(has('base64','base64url')||has('hex')&&!colorTask||(has('url')&&starts('кодир','декодир','encode','decode')))add('encoding','Обратимое кодирование UTF-8 текста');
 if(rowDuplicates||((has('csv','tsv')||starts('таблиц','table'))&&starts('качеств','пропуск','quality','missing','profile')))add('tableprofile','Пропуски, дубликаты строк и числовая статистика');
 if(starts('калькулятор','арифметик','calculator')||has('decimal')&&starts('calculate','арифметик','точн'))add('decimalcalc','Точная десятичная арифметика');
 if((compare||starts('объедин','соедин','join','merge'))&&(has('csv','tsv')||starts('таблиц','table')))add('tablediff','Сравнение и объединение таблиц по ключевым столбцам');
 if(starts('календар','срок')||(starts('дат','дней','рабоч','date','day','deadline')&&starts('рассчит','посчит','вычисл','calculate','count','between','add')))add('datecalc','Расчёт календарных и рабочих дней');
 if(has('uuid','guid'))add('uuidwork','Генерация и проверка UUID');
 if(colorTask)add('colorwork','Цвет и контраст');
 if((starts('изображ','фото','image','photo')||has('png','jpeg','jpg','webp'))&&starts('размер','уменьш','сж','конверт','resize','compress','convert'))add('imagework','Размер и формат растрового изображения');
 if(starts('замет','блокнот','notebook','note')||has('notes'))add('notes','Создание и поиск заметок');
 // Do not suggest a format we cannot read, even if other search words match.
 if(has('svg','gif','raw','heic','tiff','avif','bmp')&&found.some(x=>x.id==='imagework'))return {status:'manual',tools:[]};
 if(found.some(x=>x.id==='imagework')&&has('csv','tsv','json','pdf','docx','xlsx','xls'))return {status:'manual',tools:[]};
 if((has('xlsx','xls','pptx','ppt','ocr')&&found.some(x=>x.id==='docsearch'||x.id==='convert'||x.id==='tableprofile'||x.id==='tablediff'))||(has('pdf')&&found.some(x=>x.id==='convert'||x.id==='tableprofile'||x.id==='tablediff'||(x.id==='docsearch'&&capabilities.pdf!==true))))return {status:'manual',tools:[]};
 return {status:found.length===1?'match':found.length?'ambiguous':'unknown',tools:found};
}
if(typeof module!=='undefined')module.exports={routeNexusTask};
