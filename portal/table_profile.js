'use strict';
// Exact row equality. Numeric statistics are opt-in and approximate IEEE-754,
// never silently applied to identifiers or the source table.
function profileNexusTable(header,rows,numericIndices=[],decimal='dot'){
 if(!Array.isArray(header)||!header.length||header.length>128||!Array.isArray(rows)||!rows.length||rows.length>20000||header.length*rows.length>250000)throw Error('Недопустимый размер таблицы.');
 if(header.some(x=>typeof x!=='string'||!x.trim())||new Set(header).size!==header.length)throw Error('Некорректные заголовки.');
 if(!Array.isArray(numericIndices)||numericIndices.some(x=>!Number.isInteger(x)||x<0||x>=header.length)||new Set(numericIndices).size!==numericIndices.length||!['dot','comma'].includes(decimal))throw Error('Некорректный выбор числовых столбцов.');
 const selected=new Set(numericIndices),seen=new Map(),duplicateExamples=[];
 const columns=header.map((name,index)=>({name,index,blank:0,nonBlank:0,distinct:new Set(),capped:false,numeric:selected.has(index)?{valid:0,invalid:0,min:null,max:null,sum:0,correction:0}:null}));
 let duplicates=0,blankCells=0,units=0;
 const num=decimal==='dot'?/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/:/^[+-]?(?:\d+(?:,\d*)?|,\d+)(?:[eE][+-]?\d+)?$/;
 for(let i=0;i<rows.length;i++){
  const row=rows[i];
  if(!Array.isArray(row)||row.length!==header.length||row.some(x=>typeof x!=='string'))throw Error('Некорректная строка.');
  const key=JSON.stringify(row);
  units+=key.length;if(units>8*1024*1024)throw Error('Превышен лимит представления строк.');
  if(seen.has(key)){duplicates++;if(duplicateExamples.length<100)duplicateExamples.push({row:i+1,firstRow:seen.get(key)})}
  else seen.set(key,i+1);
  for(let j=0;j<row.length;j++){
   const raw=row[j],v=raw.trim(),c=columns[j];
   if(!v){c.blank++;blankCells++;continue}
   c.nonBlank++;
   if(!c.capped&&!c.distinct.has(raw)){if(c.distinct.size===256)c.capped=true;else c.distinct.add(raw)}
   if(c.numeric){
    const n=c.numeric;
    // Keep magnitude bounded so sums remain finite and huge integers are not
    // silently accepted. Decimals/exponents are approximate by definition.
    const x=num.test(v)?Number(decimal==='comma'?v.replace(',','.'):v):NaN;
    if(!Number.isFinite(x)||Math.abs(x)>1e12||(x===0&&/[1-9]/.test(v.split(/[eE]/)[0]))){n.invalid++;continue}
    n.valid++;n.min=n.min===null?x:Math.min(n.min,x);n.max=n.max===null?x:Math.max(n.max,x);
    const y=x-n.correction,t=n.sum+y;n.correction=(t-n.sum)-y;n.sum=t;
   }
  }
 }
 return {version:1,kind:'nexus-table-profile',rows:rows.length,columns:header.length,blankCells,duplicateRows:duplicates,duplicateExamples,duplicateExamplesTruncated:duplicates>100,decimal,profiles:columns.map(({distinct,capped,numeric,...c})=>({...c,distinctAtLeast:distinct.size,distinctCapped:capped,numeric:numeric?{valid:numeric.valid,invalid:numeric.invalid,min:numeric.min,max:numeric.max,sum:numeric.valid?numeric.sum:null,mean:numeric.valid?numeric.sum/numeric.valid:null}:null}))};
}
if(typeof module!=='undefined')module.exports={profileNexusTable};
