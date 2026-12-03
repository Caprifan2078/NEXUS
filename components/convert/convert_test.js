'use strict';
const assert=require('node:assert/strict');
const {convert,parseJSON}=require('./convert_core.js');
assert.deepEqual(JSON.parse(convert('a,b\r\n001,"x,y"\r\n','csv','json').text),[{a:'001',b:'x,y'}]);
assert.equal(convert('[{"id":123456789012345678901,"x":null,"y":true}]','json','csv').text,'"id","x","y"\r\n"123456789012345678901","","true"\r\n');
for(const s of ['[]','[{}]','[{"x":1,"x":2}]','[{"x":1},{"y":2}]','[{"x":[]}]','[{"x":01}]','[{"x":1,}]','[{"x":1}]x'])assert.throws(()=>parseJSON(s),Error,s);
for(const s of ['=1+1','+1','-5','@SUM(A1)','  =2','＝1','\tfoo']){const raw=JSON.stringify([{x:s}]);assert.throws(()=>convert(raw,'json','csv'));assert.equal(convert(raw,'json','csv',true).danger,1)}
for(const invalid of ['false','true',1,-1,{},[],null,0,''])assert.throws(()=>convert('[{"x":"=1+1"}]','json','csv',invalid),/явным/);
assert.throws(()=>convert('[{"x":"=1+1"}]','json','csv',false));
assert.equal(convert('[{"x":"=1+1"}]','json','csv',true).danger,1);
for(const value of [null,undefined,123,{},[]])assert.throws(()=>convert(value,'json','csv'),/исходный текст/);
assert.throws(()=>convert('a'.repeat(2*1024*1024+1),'csv','json'),/2 МиБ/);
assert.throws(()=>convert('я'.repeat(1024*1024+1),'csv','json'),/2 МиБ/);
let state=42;function rand(n){state=(Math.imul(state,1664525)+1013904223)>>>0;return state%n}
const alphabet=['a','б','🙂',',',';','\t','\n','\r','"',' ','001',''];const v=()=>Array.from({length:rand(12)},()=>alphabet[rand(alphabet.length)]).join('');
for(let i=0;i<2000;i++){const keys=['A','Б','C'];const data=Array.from({length:rand(7)+1},()=>Object.fromEntries(keys.map(k=>[k,v()])));for(const d of ['csv','tsv','scsv']){const x=convert(JSON.stringify(data),'json',d,true);assert.deepEqual(JSON.parse(convert(x.text,d,'json').text),data)}}
assert.equal(convert('id,name\n'+Array.from({length:20000},(_,i)=>i+',строка '+i).join('\n'),'csv','json').rows,20000);
console.log('PASS 6000 round trips and boundary cases');
