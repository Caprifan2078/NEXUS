'use strict';
const {createNexusTextBuffer}=require('./text_source.js');
function testBuffer(make){
 const assert=(v,m)=>{if(!v)throw Error(m)};
 const b=make();assert(b.value('old')==='old','initial');
 const token=b.begin();assert(b.commit(token,'a\r\nb\r')&&b.value('a\nb\n')==='a\r\nb\r','raw');
 const stale=b.begin(),fresh=b.begin();assert(!b.commit(stale,'bad')&&b.current(fresh),'stale read');
 assert(b.value('a\nb\n')==='a\r\nb\r','failed load preserves previous');
 b.edit();assert(!b.commit(fresh,'bad')&&b.value('edit')==='edit','edit wins');
 const next=b.begin();assert(b.commit(next,'')&&b.value('fallback')==='','empty');
 return {checks:6};
}
console.log('PASS transactional text buffer',testBuffer(createNexusTextBuffer));
