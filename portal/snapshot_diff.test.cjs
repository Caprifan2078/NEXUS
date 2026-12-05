'use strict';
const {inventoryFiles}=require('./inventory_core.js');const {compareInventorySnapshots,validateInventorySnapshot}=require('./snapshot_diff.js');
function testSnapshotDiff(make,compare,validate){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const snap=(rows,root='root')=>make(rows.map(([name,size,lastModified])=>({name,webkitRelativePath:root+'/'+name,size,lastModified})));
 const a=snap([['same',1,1],['gone',2,1],['size',3,1],['time',4,1]]);
 const b=snap([['same',1,1],['new',5,1],['size',8,2],['time',4,2]]);
 const r=compare(a,b);check(JSON.stringify(r.counts)===JSON.stringify({added:1,removed:1,size:1,time:1,same:1}),'counts');
 check(r.deltaBytes===8&&r.beforeBytes===10&&r.afterBytes===18,'bytes');
 check(r.rows.map(x=>x.path).join(',')==='root/gone,root/new,root/size,root/time','order');
 check(r.rows[0].afterBytes===null&&r.rows[1].beforeBytes===null,'absent');
 check(compare(a,a).rows.length===0,'identical');
 check(compare(b,a).deltaBytes===-8,'reverse');
 const fake=JSON.parse(JSON.stringify(a));fake.extensions=[{name:'bad',bytes:100}];check(validate(fake).extensions[0].bytes===10,'recomputed aggregates');
 const big=snap(Array.from({length:10000},(_,i)=>['a'+i,i,1]));
 const big2=snap(Array.from({length:10000},(_,i)=>['b'+i,i,1]));
 const d=compare(big,big2);check(d.rows.length===20000&&d.deltaBytes===0,'large');
 let rejected=0;for(const f of [()=>compare(a,snap([['x',1,1]],'other')),()=>validate({...a,count:99}),()=>validate({...a,bytes:0}),()=>validate({...a,files:[a.files[0],a.files[0]]}),()=>validate({...a,files:[{path:'root/../x',bytes:1,lastModified:1}]}),()=>validate({...a,version:2}),()=>validate({...a,files:[]}),()=>validate({...a,mode:'files',root:null}),()=>validate({...a,files:[{path:'root/x',bytes:1,lastModified:-1}]})]){try{f()}catch(_){rejected++}}
 check(rejected===9,'invalid');
 return {valid:8,rejected,stressRows:d.rows.length};
}
console.log('PASS snapshot diff',testSnapshotDiff(inventoryFiles,compareInventorySnapshots,validateInventorySnapshot));
