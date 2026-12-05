'use strict';
const {inventoryFiles}=require('./inventory_core.js');
function testInventory(run){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const f=(path,size=0)=>({name:path.split('/').at(-1),webkitRelativePath:path,size,lastModified:123,get arrayBuffer(){throw Error('content read forbidden')}});
 const list=[f('Архив/Фото/a.JPG',100),f('Архив/Фото/b.jpg',50),f('Архив/.hidden'),f('Архив/Документы/a.txt',10),f('Архив/root.txt',1)];
 const r=run(list);
 check(r.count===5&&r.bytes===161&&r.empty===1&&r.root==='Архив','totals');
 check(r.extensions[0].name==='jpg'&&r.extensions[0].count===2&&r.extensions[0].bytes===150,'extensions');
 check(r.folders[0].name==='Фото'&&r.folders[0].bytes===150,'folders');
 check(r.files[0].path==='Архив/Фото/a.JPG'&&r.files.at(-1).path==='Архив/.hidden','largest first');
 check(JSON.stringify(r)===JSON.stringify(run([...list].reverse())),'determinism');
 check(run([{name:'a.txt',size:1,lastModified:123,webkitRelativePath:''},{name:'B.txt',size:2,lastModified:123,webkitRelativePath:''}],'files').root===null,'file mode');
 check(run([f('root/.hidden'),f('root/a.'),f('root/a.tar.gz')]).extensions.some(x=>x.name==='gz'),'suffix rules');
 const huge=Array.from({length:10000},(_,i)=>f('root/sub/file-'+i+'.bin',1000000000));
 const s=run(huge);check(s.count===10000&&s.bytes===10000000000000&&s.extensions.length===1,'metadata stress');
 const invalid=[()=>run([]),()=>run([f('root/a'),f('root/a')]),()=>run([f('root/../x')]),()=>run([f('/root/a')]),()=>run([f('C:/root/a')]),()=>run([f('root/a\\b')]),()=>run([f('root/a'),f('other/b')]),()=>run([f('root/a',-1)]),()=>run([f('root/a',Number.MAX_SAFE_INTEGER),f('root/b',1)]),()=>run([f('root/a')],'bad'),()=>run([...huge,f('root/extra')]),()=>run([f('root/a'.padEnd(4097,'x'))]),()=>run([f('a/b')],'files')];
 let rejected=0;for(const fn of invalid){try{fn()}catch(_){rejected++}}check(rejected===invalid.length,'invalid paths or limits');
 return {valid:8,rejected,stressFiles:s.count,stressBytes:s.bytes};
}
console.log('PASS metadata inventory',testInventory(inventoryFiles));
