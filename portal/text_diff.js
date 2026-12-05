'use strict';
// Exact bounded line comparison. CRLF/CR are normalized; all other text is preserved.
function compareNexusText(before,after){
 const maxBytes=256*1024,maxLines=2000,encoder=new TextEncoder();
 function lines(s){
  if(typeof s!=='string'||s.length>maxBytes||encoder.encode(s).length>maxBytes)throw new Error('Лимит текста: 256 КиБ на сторону.');
  const result=s===''?[]:s.replace(/\r\n?/g,'\n').split('\n');
  if(result.length>maxLines)throw new Error('Лимит: 2000 строк на сторону.');
  return result;
 }
 const originalA=lines(before),originalB=lines(after);
 let prefix=0;while(prefix<originalA.length&&prefix<originalB.length&&originalA[prefix]===originalB[prefix])prefix++;
 const a=originalA.slice(prefix),b=originalB.slice(prefix),n=a.length,m=b.length,width=m+1;
 const dp=new Uint16Array((n+1)*width);
 for(let i=n-1;i>=0;i--)for(let j=m-1;j>=0;j--){
  const k=i*width+j;
  dp[k]=a[i]===b[j]?1+dp[k+width+1]:Math.max(dp[k+width],dp[k+1]);
 }
 const rows=originalA.slice(0,prefix).map((text,i)=>({kind:'same',before:i+1,after:i+1,text}));let i=0,j=0,added=0,removed=0,unchanged=prefix;
 while(i<n||j<m){
  if(i<n&&j<m&&a[i]===b[j]){rows.push({kind:'same',before:prefix+i+1,after:prefix+j+1,text:a[i]});i++;j++;unchanged++}
  else if(i<n&&(j===m||dp[(i+1)*width+j]>=dp[i*width+j+1])){rows.push({kind:'removed',before:prefix+i+1,after:null,text:a[i++]});removed++}
  else{rows.push({kind:'added',before:null,after:prefix+j+1,text:b[j++]});added++}
 }
 return {added,removed,unchanged,rows};
}
if(typeof module!=='undefined')module.exports={compareNexusText};
