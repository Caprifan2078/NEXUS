'use strict';
const assert=require('node:assert/strict');
const {compareNexusText:diff}=require('./text_diff.js');
assert.deepEqual(diff('',''),{added:0,removed:0,unchanged:0,rows:[]});
assert.equal(diff('a\r\nб','a\nб').unchanged,2);
assert.equal(diff('a','a\n').added,1);
assert.deepEqual(diff('а\nстарое\nб','а\nновое\nб').rows.map(r=>r.kind),['same','removed','added','same']);
assert.equal(diff('x','x ').removed,1);
assert.equal(diff('','<script>').rows[0].text,'<script>');
assert.throws(()=>diff('ы'.repeat(131073),''),/256/);
assert.throws(()=>diff('x\n'.repeat(2000),''),/2000/);
const big=diff(Array(2000).fill('a').join('\n'),Array(2000).fill('b').join('\n'));
assert.equal(big.rows.length,4000);assert.equal(big.added,2000);assert.equal(big.removed,2000);
// Verify reconstruction and optimality on exhaustive tiny binary sequences.
const seq=[[]];for(let n=1;n<=5;n++)for(let k=0;k<2**n;k++)seq.push(Array.from({length:n},(_,i)=>(k>>i)&1?'a':'b'));
function lcs(a,b){if(!a.length||!b.length)return 0;return a[0]===b[0]?1+lcs(a.slice(1),b.slice(1)):Math.max(lcs(a.slice(1),b),lcs(a,b.slice(1)))}
for(const a of seq)for(const b of seq){const r=diff(a.join('\n'),b.join('\n'));assert.equal(r.unchanged,lcs(a,b));assert.deepEqual(r.rows.filter(x=>x.kind!=='added').map(x=>x.text),a);assert.deepEqual(r.rows.filter(x=>x.kind!=='removed').map(x=>x.text),b)}
console.log('PASS text comparison: bounds, Unicode, reconstruction and 3969 exhaustive pairs');

{const a=Array.from({length:2000},(_,i)=>'line '+i),b=a.slice();b[1800]='changed';const r=diff(a.join('\n'),b.join('\n'));assert.equal(r.unchanged,1999);assert.equal(r.added,1);assert.equal(r.removed,1);assert.deepEqual(r.rows.filter(x=>x.kind!=='added').map(x=>x.text),a);assert.deepEqual(r.rows.filter(x=>x.kind!=='removed').map(x=>x.text),b);assert.equal(r.rows.find(x=>x.kind==='removed').before,1801);}
