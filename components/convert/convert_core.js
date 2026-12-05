'use strict';
const MAX=2*1024*1024, OUT=8*1024*1024, ROWS=20000, COLS=128, CELLS=250000;
const encoder=new TextEncoder();
const delimiters={csv:',',scsv:';',tsv:'\t'};
function fail(s){throw new Error(s)}
function bounded(s){if(typeof s!=='string')fail('Ожидался исходный текст.');if(s.length>MAX||encoder.encode(s).length>MAX)fail('Лимит исходного текста: 2 МиБ.');if(s.includes('\0')||/[\uD800-\uDFFF]/u.test(s))fail('Недопустимый символ в исходном тексте.');return s.replace(/^\uFEFF/,'')}
function headers(h){if(!h.length||h.length>COLS||h.some(x=>!x.trim())||new Set(h).size!==h.length)fail('Заголовки должны быть непустыми, уникальными (до 128).');return h}
function parseDelimited(s,d,{allowEmptyRows=false}={}){if(!Object.values(delimiters).includes(d)||typeof allowEmptyRows!=='boolean')fail('Некорректный разделитель или режим.');s=bounded(s);if(!s.length)fail('Нет данных.');let rows=[],row=[],field='',state=0,ended=false,cells=0;
 function put(){if(row.length>=COLS||++cells>CELLS)fail('Превышен лимит столбцов или ячеек.');row.push(field);field='';state=0}
 function line(){put();if(rows.length>=ROWS+1)fail('Лимит 20 000 строк данных.');rows.push(row);row=[];ended=true}
 for(let i=0;i<s.length;i++){const c=s[i];ended=false;if(state===2){if(c==='"'){if(s[i+1]==='"'){field+='"';i++}else state=3}else field+=c;continue}
 if(c===d){put();continue}if(c==='\r'||c==='\n'){if(c==='\r'&&s[i+1]==='\n')i++;line();continue}
 if(state===3)fail('Лишний символ после закрывающей кавычки: строка '+(rows.length+1));if(c==='"'){if(state!==0)fail('Кавычка внутри неэкранированного поля.');state=2}else{field+=c;state=1}}
 if(state===2)fail('Незакрытая кавычка.');if(!ended)line();const h=headers(rows.shift());if(!rows.length&&!allowEmptyRows)fail('Нужна хотя бы одна строка данных.');if(rows.some(r=>r.length!==h.length))fail('Число полей не совпадает с заголовком.');return {h,rows,typed:0}}
// Restricted JSON table grammar: scalar tokens only. Preserve numeric lexemes exactly.
function parseJSON(s){s=bounded(s);let i=0,h=null,rows=[],typed=0,cells=0;
 const ws=/[\x20\t\r\n]*/y, str=/"(?:[^"\\\x00-\x1f]|\\(?:["\\/bfnrt]|u[0-9a-fA-F]{4}))*"/y, scalar=/-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null/y;
 function skip(){ws.lastIndex=i;ws.exec(s);i=ws.lastIndex}function eat(c){skip();if(s[i]===c){i++;return true}return false}function need(c){if(!eat(c))fail('Ожидалось '+c+' (позиция '+(i+1)+').')}
 function token(re){skip();re.lastIndex=i;const m=re.exec(s);if(!m)return null;i=re.lastIndex;return m[0]}
 function string(){const t=token(str);if(t===null)fail('Ожидалась строка JSON.');const v=JSON.parse(t);if(v.includes('\0')||/[\uD800-\uDFFF]/u.test(v))fail('Недопустимый символ в JSON.');return v}
 need('[');if(eat(']'))fail('Нужна хотя бы одна запись.');do{need('{');const m=new Map();if(eat('}'))fail('Пустой объект.');do{const k=string();if(m.has(k))fail('Повторяющийся ключ JSON: '+k);need(':');skip();let v;if(s[i]==='"')v=string();else{v=token(scalar);if(v===null)fail('Допускаются только строки, числа, true, false и null.');typed++;if(v==='null')v=''}if(m.size>=COLS||++cells>CELLS)fail('Превышен лимит столбцов или ячеек.');m.set(k,v)}while(eat(','));need('}');if(!h)h=headers([...m.keys()]);if(m.size!==h.length||h.some(k=>!m.has(k)))fail('У всех объектов должны совпадать ключи.');if(rows.length>=ROWS)fail('Лимит 20 000 строк данных.');rows.push(h.map(k=>m.get(k)))}while(eat(','));need(']');skip();if(i!==s.length)fail('Лишние данные после JSON.');return {h,rows,typed}}
function risky(v){return /^[\s\uFEFF]*[=+\-@＝＋－＠]/u.test(v)||/^[\t\r\n]/.test(v)}
// Bounded diagnostics; no coercion of identifiers, dates or numeric lexemes.
function columnProfile(h,rows){
 const distinctLimit=256;
 const columns=h.map(name=>({name,blank:0,nonBlank:0,formulaLike:0,maxLength:0,distinct:new Set(),capped:false}));
 for(const row of rows)for(let j=0;j<h.length;j++){
  const v=row[j],c=columns[j];c.maxLength=Math.max(c.maxLength,v.length);
  if(!v.trim())c.blank++;else c.nonBlank++;
  if(risky(v))c.formulaLike++;
  if(!c.capped&&!c.distinct.has(v)){if(c.distinct.size===distinctLimit)c.capped=true;else c.distinct.add(v)}
 }
 return columns.map(({distinct,capped,...c})=>({...c,distinctAtLeast:distinct.size,distinctCapped:capped}));
}
// Automatic detection only if one structured interpretation is unambiguous.
function detectFormat(s){
 s=bounded(s);
 if(s.trimStart().startsWith('[')){
  try{const t=parseJSON(s);return {format:'json',candidates:['json'],rows:t.rows.length,cols:t.h.length}}catch(e){return {format:null,candidates:[],reason:'invalid_json'}}
 }
 const candidates=[];
 for(const [format,d] of Object.entries(delimiters)){
  try{const t=parseDelimited(s,d);if(t.h.length>=2)candidates.push({format,rows:t.rows.length,cols:t.h.length})}catch(e){}
 }
 if(candidates.length!==1)return {format:null,candidates:candidates.map(c=>c.format),reason:candidates.length?'ambiguous':'manual_required'};
 return {...candidates[0],candidates:[candidates[0].format]};
}
function convert(s,from,to,allow=false){if(typeof allow!=='boolean')fail('Подтверждение риска должно быть явным.');if(from==='auto'){const found=detectFormat(s);if(!found.format)fail('Не удалось однозначно определить формат. Выберите его вручную.');from=found.format}if(from===to||!(from==='json'||Object.hasOwn(delimiters,from))||!(to==='json'||Object.hasOwn(delimiters,to)))fail('Выберите два разных формата.');const {h,rows,typed}=from==='json'?parseJSON(s):parseDelimited(s,delimiters[from]);let chunks=[],size=0,danger=0;function add(x){size+=encoder.encode(x).length;if(size>OUT)fail('Лимит результата: 8 МиБ.');chunks.push(x)}
 if(to==='json'){add('[\n');rows.forEach((r,i)=>{const pairs=h.map((k,j)=>JSON.stringify(k)+': '+JSON.stringify(r[j]));add('  {'+pairs.join(', ')+'}'+(i===rows.length-1?'\n':',\n'))});add(']\n')}else{const d=delimiters[to];for(const row of [h,...rows]){for(const v of row)if(risky(v))danger++;if(danger&&!allow)fail('Найдены поля, похожие на формулы (включая отрицательные числа). Экспорт заблокирован. Для точного экспорта подтвердите риск и открывайте как текст.');add(row.map(v=>'"'+v.replace(/"/g,'""')+'"').join(d)+'\r\n')}}return {text:chunks.join(''),rows:rows.length,cols:h.length,typed,danger,bytes:size,header:h,preview:rows.slice(0,20),columnStats:columnProfile(h,rows)}}
if(typeof module!=='undefined')module.exports={convert,parseDelimited,parseJSON,detectFormat};

