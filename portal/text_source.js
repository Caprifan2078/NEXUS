'use strict';
// Preserve imported bytes as decoded text until an actual edit. A textarea
// normalizes CRLF/CR to LF even on programmatic assignment.
function createNexusTextBuffer(){
 let raw=null,generation=0;
 return {
  begin(){return ++generation},
  current(token){return token===generation},
  commit(token,text){if(token!==generation)return false;if(typeof text!=='string')throw Error('Некорректный текст.');raw=text;return true},
  edit(){generation++;raw=null},
  value(display){return raw===null?display:raw}
 };
}
if(typeof module!=='undefined')module.exports={createNexusTextBuffer};
