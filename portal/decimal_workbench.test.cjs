'use strict';
const {calculateNexusDecimal}=require('./decimal_workbench.js');
function testDecimal(calc){
 const check=(v,m)=>{if(!v)throw Error(m)};
 const cases=[
 ['0.1','0.2','add',2,'even','0.3',true],
 ['9007199254740993','1','add',2,'even','9007199254740994',true],
 ['-1.20','0,3','add',2,'even','-0.9',true],
 ['1','1.0001','subtract',2,'even','-0.0001',true],
 ['0.001','0.002','multiply',2,'even','0.000002',true],
 ['125.50','20','percent',2,'even','25.1',true],
 ['1','8','divide',3,'even','0.125',true],
 ['1','8','divide',2,'even','0.12',false],
 ['3','8','divide',2,'even','0.38',false],
 ['-1','8','divide',2,'away','-0.13',false],
 ['1','-8','divide',2,'zero','-0.12',false],
 ['-1','-8','divide',2,'away','0.13',false],
 ['5','2','divide',0,'even','2',false],
 ['7','2','divide',0,'even','4',false],
 ['-1','1000','divide',2,'even','0.00',false],
 ['0','5','divide',3,'even','0.000',true],
 ['1.2','0.03','divide',2,'even','40.00',true],
 ['9'.repeat(120),'1','add',2,'even','1'+'0'.repeat(120),true],
 ['9'.repeat(120),'9'.repeat(120),'multiply',2,'even',(BigInt('9'.repeat(120))**2n).toString(),true]
 ];
 for(const [a,b,op,p,r,w,e] of cases){const result=calc(a,b,op,p,r);check(result.value===w&&result.exact===e,JSON.stringify({a,b,op,result,w,e}))}
 let rejected=0;for(const f of [()=>calc('1','0','divide'),()=>calc('1e3','1','add'),()=>calc('1 000','1','add'),()=>calc('1,2.3','1','add'),()=>calc('9'.repeat(121),'1','add'),()=>calc('','1','add'),()=>calc('1','1','bad'),()=>calc('1','1','divide',61),()=>calc('1','1','divide',1,'bad'),()=>calc('1','1','divide',1.5)]){try{f()}catch(_){rejected++}}
 check(rejected===10,'invalid');
 let seed=20261205;const rnd=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return Math.floor(seed/4294967296*n)};
 for(let i=0;i<2000;i++){
  const a=rnd(2000001)-1000000,b=rnd(2000001)-1000000;
  const fmt=n=>(n<0?'-':'')+String(Math.abs(n)).padStart(3,'0').replace(/(..)$/ ,'.$1');
  const x=fmt(a),y=fmt(b);
  const sum=calc(x,y,'add').value,back=calc(sum,y,'subtract').value;
  check(calc(back,x,'subtract').value==='0','inverse');
  check(calc(x,y,'multiply').value===calc(y,x,'multiply').value,'commutativity');
  const ref=BigInt(a)*BigInt(b),out=calc(x,y,'multiply').value;
  const m=/^(-?)(\d+)(?:\.(\d+))?$/.exec(out),scaled=BigInt(m[1]+m[2]+(m[3]||'').padEnd(4,'0'));
  check(scaled===ref,'integer reference');
  if(b){
   const q=calc(String(a),String(b),'divide',0,'zero');
   check(q.value===(BigInt(a)/BigInt(b)).toString(),'division reference');
  }
 }
 return {fixtures:cases.length,rejected,seeded:2000};
}
console.log('PASS exact decimal calculations',testDecimal(calculateNexusDecimal));
