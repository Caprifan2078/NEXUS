'use strict';
// Store tool IDs only. No filenames, input text, model requests or timestamps.
const NEXUS_SHORTCUT_KEY='nexus.shortcuts.v1';
function shortcutState(raw,allowed){
 const clean=(list,max)=>Array.isArray(list)?[...new Set(list.filter(x=>typeof x==='string'&&allowed.includes(x)))].slice(0,max):[];
 if(!raw||raw.version!==1)return {version:1,pins:[],recent:[]};
 return {version:1,pins:clean(raw.pins,6),recent:clean(raw.recent,5)};
}
function readShortcutState(storage,allowed){
 try{const raw=storage.getItem(NEXUS_SHORTCUT_KEY);if(typeof raw==='string'&&raw.length<=4096)return shortcutState(JSON.parse(raw),allowed)}catch(_){}
 return shortcutState(null,allowed);
}
function changeShortcut(state,action,id,allowed){
 const s=shortcutState(state,allowed);
 if(action==='clear')return shortcutState(null,allowed);
 if(!allowed.includes(id))return s;
 if(action==='pin'){
  if(s.pins.includes(id))s.pins=s.pins.filter(x=>x!==id);
  else if(s.pins.length<6)s.pins.push(id);
 }else if(action==='visit')s.recent=[id,...s.recent.filter(x=>x!==id)].slice(0,5);
 return s;
}
function writeShortcutState(storage,state,allowed){
 try{storage.setItem(NEXUS_SHORTCUT_KEY,JSON.stringify(shortcutState(state,allowed)));return true}catch(_){return false}
}
function importShortcutState(text,allowed){
 if(typeof text!=='string'||text.length>4096)throw Error('Файл настроек больше допустимого размера.');
 const value=JSON.parse(text);
 if(!value||value.version!==1||!Array.isArray(value.pins)||!Array.isArray(value.recent))throw Error('Некорректный формат настроек.');
 return shortcutState(value,allowed);
}
if(typeof module!=='undefined')module.exports={shortcutState,readShortcutState,changeShortcut,writeShortcutState,importShortcutState,NEXUS_SHORTCUT_KEY};
