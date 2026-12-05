'use strict';
const {shortcutState,readShortcutState,changeShortcut,writeShortcutState}=require('./shortcuts.js');
function testShortcuts(clean,read,change,write){
 const ids=['a','b','c','d','e','f','g','h'];
 const check=(v,m)=>{if(!v)throw Error(m)};
 let s=clean({version:1,pins:['a','a','invalid','b',null],recent:['h','h','a']},ids);
 check(s.pins.join(',')==='a,b'&&s.recent.join(',')==='h,a','sanitize');
 for(const id of ids)s=change(s,'pin',id,ids);
 check(s.pins.length===6&&s.pins.join(',')==='c,d,e,f,g,h','bounded pins');
 s=change(s,'pin','a',ids);check(s.pins.length===6,'full cap');
 s=change(s,'pin','c',ids);check(s.pins.length===5,'unpin');
 for(const id of ids)s=change(s,'visit',id,ids);
 check(s.recent.join(',')==='h,g,f,e,d','bounded recency');
 s=change(s,'visit','f',ids);check(s.recent.join(',')==='f,h,g,e,d','dedup and move');
 check(JSON.stringify(s)===JSON.stringify(change(s,'visit','invalid',ids)),'reject unknown');
 let raw=null;const storage={getItem:()=>raw,setItem:(_,v)=>{raw=v}};
 check(write(storage,s,ids)&&JSON.stringify(read(storage,ids))===JSON.stringify(s),'roundtrip');
 raw='{"version":1,"pins":["a"],"recent":[],"text":"private"}';check(!Object.hasOwn(read(storage,ids),'text'),'strip extras');
 raw='not JSON';check(read(storage,ids).pins.length===0,'corrupt storage');
 raw='x'.repeat(4097);check(read(storage,ids).recent.length===0,'oversize');
 const blocked={getItem(){throw Error('denied')},setItem(){throw Error('denied')}};
 check(!write(blocked,s,ids)&&read(blocked,ids).pins.length===0,'blocked storage');
 check(change(s,'clear',null,ids).recent.length===0&&change(s,'clear',null,ids).pins.length===0,'clear');
 return {checks:13};
}
console.log('PASS shortcuts',testShortcuts(shortcutState,readShortcutState,changeShortcut,writeShortcutState));

function testShortcutImport(load){
 const ids=['a','b'];
 const v=load('{"version":1,"pins":["a","unknown","a"],"recent":["b"],"extra":"ignored"}',ids);
 if(JSON.stringify(v)!=='{"version":1,"pins":["a"],"recent":["b"]}')throw Error('import sanitization');
 let rejected=0;for(const x of ['{}','null','not json','{"version":2,"pins":[],"recent":[]}','x'.repeat(4097),'{"version":1,"pins":{},"recent":[]}']){try{load(x,ids)}catch(_){rejected++}}
 if(rejected!==6)throw Error('invalid import accepted');return {valid:1,rejected};
}
console.log('PASS portable shortcut import',testShortcutImport(require('./shortcuts.js').importShortcutState));
