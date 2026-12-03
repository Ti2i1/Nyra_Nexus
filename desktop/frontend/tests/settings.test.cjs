// Run with npm run test:settings. Pure preference logic, no browser or network.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const ts = require('typescript');
const raw = fs.readFileSync(path.join(__dirname,'../src/settings.ts'),'utf8');
const {outputText}=ts.transpileModule(raw,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.CommonJS}});
const store=new Map(), style=new Map();let events=0;
const moduleShim={exports:{}};
const document={documentElement:{dataset:{},style:{setProperty:(k,v)=>style.set(k,v),removeProperty:k=>style.delete(k)}}};
vm.runInNewContext(outputText,{exports:moduleShim.exports,module:moduleShim,localStorage:{getItem:k=>store.get(k)??null,setItem:(k,v)=>store.set(k,v)},window:{dispatchEvent:()=>events++,matchMedia:()=>({matches:true})},document,Event:class{}});
const s=moduleShim.exports;
assert.equal(s.value('maxTokens'),8192);
for(const f of s.numericSettings){const p=s.defaults();p.values[f.key]=f.min;assert.equal(s.value(f.key,s.sanitize(p)),f.min);p.values[f.key]=f.max;assert.equal(s.value(f.key,s.sanitize(p)),f.max);p.values[f.key]=f.max+1;assert.equal(s.value(f.key,s.sanitize(p)),f.auto);}
const p=s.defaults();p.values.maxTokens=128;p.values.messageLimit=0;p.values.rosterLimit=1;p.values.bloom=100;p.theme='system';p.compact=true;p.palette.cyan='#123abc';p.apiKey='not-a-real-key';
s.saveSettings(p);assert.equal(events,1);assert.equal(s.value('maxTokens'),128);assert.equal(s.value('messageLimit'),0);assert.equal(s.value('rosterLimit'),1);assert.ok(!store.get('nyra.settings.v1').includes('not-a-real-key'));
s.applyAppearance();assert.equal(document.documentElement.dataset.theme,'dark');assert.equal(document.documentElement.dataset.density,'compact');assert.equal(style.get('--bloom-strength'),'1');assert.equal(style.get('--arctic-cyan'),'#123ABC');
const invalid=s.sanitize({values:{maxTokens:-1,parallelism:1.5,chatTokens:1000000},palette:{cyan:'url(evil)',blue:'#123'}});assert.equal(Object.keys(invalid.values).length,0);assert.equal(Object.keys(invalid.palette).length,0);
store.set('nyra.settings.v1','{invalid');assert.equal(s.value('maxTokens'),8192);s.applyAppearance();assert.ok(!style.has('--arctic-cyan'));console.log('PASS: settings boundaries, persistence, invalid input, no arbitrary properties, palette and system appearance.');
