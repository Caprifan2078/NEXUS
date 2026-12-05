'use strict';
// A bounded JSON grammar parser: keep original string/number lexemes, never
// coerce numeric values to JS Number or build objects from untrusted keys.
const JSON_WORK_LIMIT=256*1024;
function jsonWorkBytes(s){let n=0;for(const c of s){const p=c.codePointAt(0);n+=p<=127?1:p<=2047?2:p<=65535?3:4}return n}
function formatNexusJSON(source,mode='pretty'){
 if(typeof source!=='string'||source.length>JSON_WORK_LIMIT||jsonWorkBytes(source)>JSON_WORK_LIMIT)throw Error('JSON больше 256 КиБ.');
 if(mode!=='pretty'&&mode!=='compact')throw Error('Неизвестный режим.');
 // A literal unpaired UTF-16 surrogate cannot be exported faithfully as UTF-8.
 // ASCII JSON escapes remain literal and are not rewritten.
 for(const c of source){const cp=c.codePointAt(0);if(cp>=0xd800&&cp<=0xdfff)throw Error('В исходном тексте некорректный символ Unicode.');}
 let i=0,bytes=0;const out=[],stats={values:0,objects:0,arrays:0,keys:0,maxDepth:0};
 const pretty=mode==='pretty';
 function fail(message){const lines=source.slice(0,i).split(/\r\n|\r|\n/);throw Error(message+' Строка '+lines.length+', позиция '+(lines.at(-1).length+1)+'.')}
 function emit(s){bytes+=jsonWorkBytes(s);if(bytes>2*1024*1024)fail('Результат больше 2 МиБ.');out.push(s)}
 function ws(){while(i<source.length&&/[ \t\r\n]/.test(source[i]))i++}
 function indent(depth){if(pretty)emit('\n'+'  '.repeat(depth))}
 function stringToken(){
  const start=i++;while(i<source.length){
   const c=source[i++];
   if(c==='"'){const raw=source.slice(start,i);try{return {raw,key:JSON.parse(raw)}}catch(_){fail('Некорректная строка.')} }
   if(c==='\\'){if(i>=source.length)fail('Незавершённое экранирование.');const e=source[i++];if(e==='u'){if(!/^[0-9a-fA-F]{4}$/.test(source.slice(i,i+4)))fail('Некорректное Unicode-экранирование.');i+=4}else if(!'"\\/bfnrt'.includes(e))fail('Некорректное экранирование.')}
   else if(c.charCodeAt(0)<32)fail('Управляющий символ внутри строки.');
  }
  fail('Незавершённая строка.');
 }
 const number=/-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/y;
 const numeric=number;
 function value(depth){
  ws();if(depth>32)fail('Вложенность больше 32.');
  if(++stats.values>40000)fail('Больше 40000 значений.');
  stats.maxDepth=Math.max(stats.maxDepth,depth);
  const c=source[i];
  if(c==='"'){emit(stringToken().raw);return}
  if(c==='{'||c==='['){
   const object=c==='{',close=object?'}':']',keys=new Set();
   if(object)stats.objects++;else stats.arrays++;
   emit(c);i++;ws();
   if(source[i]===close){emit(close);i++;return}
   while(true){
    indent(depth+1);
    if(object){
     ws();if(source[i]!=='"')fail('Ожидался ключ объекта.');
     const key=stringToken();if(keys.has(key.key))fail('Повторяющийся ключ объекта.');
     keys.add(key.key);stats.keys++;emit(key.raw);ws();if(source[i]!==':')fail('Ожидалось двоеточие.');i++;emit(pretty?': ':':');
    }
    value(depth+1);ws();
    if(source[i]===close){i++;indent(depth);emit(close);return}
    if(source[i]!==',')fail('Ожидалась запятая или конец контейнера.');
    i++;emit(',');ws();
   }
  }
  for(const literal of ['true','false','null'])if(source.startsWith(literal,i)){emit(literal);i+=literal.length;return}
  numeric.lastIndex=i;const m=numeric.exec(source);if(m){emit(m[0]);i=numeric.lastIndex;return}
  fail('Ожидалось значение JSON.');
 }
 value(0);ws();if(i!==source.length)fail('Лишние данные после JSON.');
 return {text:out.join(''),stats,inputBytes:jsonWorkBytes(source),outputBytes:bytes};
}
if(typeof module!=='undefined')module.exports={formatNexusJSON,JSON_WORK_LIMIT};
