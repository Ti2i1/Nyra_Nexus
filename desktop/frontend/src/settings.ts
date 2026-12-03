// Local UI preferences and defaults, not credentials or permission grants.
export const numericSettings = [
 {key:'chatTokens',label:'Chat output tokens',min:1,max:32768,auto:4096,group:'Inference'},
 {key:'maxTokens',label:'Team output tokens / call',min:128,max:32768,auto:8192,group:'Inference'},
 {key:'parallelism',label:'Parallel requests',min:1,max:8,auto:4,group:'Inference'},
 {key:'localSlots',label:'Shared local inference slots',min:1,max:8,auto:1,group:'Inference'},
 {key:'retries',label:'Local retries / phase',min:0,max:3,auto:2,group:'Inference'},
 {key:'toolCalls',label:'Tools / phase',min:0,max:24,auto:12,group:'Autonomy'},
 {key:'messageLimit',label:'Direct messages / run',min:0,max:64,auto:64,group:'Autonomy'},
 {key:'rosterLimit',label:'Total runtime agent identities',min:1,max:8,auto:8,group:'Autonomy'},
 {key:'taskLimit',label:'Tasks / run',min:1,max:32,auto:16,group:'Autonomy'},
 {key:'agents',label:'Initial team size',min:1,max:8,auto:5,group:'Autonomy'},
 {key:'leadCount',label:'Initial leaders',min:1,max:8,auto:1,group:'Autonomy'},
 {key:'rounds',label:'Legacy worker rounds',min:1,max:4,auto:1,group:'Autonomy'},
 {key:'cycleLimit',label:'Legacy campaign cycles',min:0,max:1000,auto:3,group:'Autonomy'},
 {key:'providerTimeout',label:'New provider timeout (seconds)',min:30,max:1800,auto:600,group:'Inference'},
 {key:'chatPollMs',label:'Chat refresh (ms)',min:250,max:5000,auto:750,group:'Monitoring'},
 {key:'projectPollMs',label:'Project events refresh (ms)',min:500,max:30000,auto:2000,group:'Monitoring'},
 {key:'pollMs',label:'Workspace refresh (ms)',min:500,max:10000,auto:1200,group:'Monitoring'},
 {key:'providerPollMs',label:'Provider UI refresh (ms)',min:1000,max:30000,auto:3500,group:'Monitoring'},
 {key:'debugPollMs',label:'Debug refresh (ms)',min:500,max:30000,auto:1500,group:'Monitoring'},
 {key:'chartSamples',label:'Chart history samples',min:10,max:300,auto:90,group:'Monitoring'},
 {key:'fontSize',label:'Interface text size (px)',min:12,max:19,auto:14,group:'Appearance'},
 {key:'consoleHeight',label:'Console height (px)',min:100,max:650,auto:210,group:'Appearance'},
 {key:'bloom',label:'Arctic Bloom intensity (%)',min:0,max:100,auto:70,group:'Appearance'},
] as const;
export const paletteSettings=[{key:'ice',label:'Arctic Ice',color:'#E6FBFF'},{key:'cyan',label:'Arctic Cyan',color:'#7EE6FF'},{key:'blue',label:'Arctic Blue',color:'#2861FF'},{key:'lilac',label:'Arctic Lilac',color:'#C9A6FF'}] as const;
export type PaletteKey=typeof paletteSettings[number]['key'];
export type NumericKey=typeof numericSettings[number]['key'];
export type Preferences={values:Partial<Record<NumericKey,number>>;palette:Partial<Record<PaletteKey,string>>; compact:boolean; reducedMotion:boolean; automaticSources:boolean; adaptive:boolean; continueOnWorkerFailure:boolean; taskMode:boolean; theme:'light'|'dark'|'system'};
const KEY='nyra.settings.v1';
export function defaults():Preferences {return {values:{},palette:{},compact:false,reducedMotion:true,automaticSources:true,adaptive:true,continueOnWorkerFailure:true,taskMode:true,theme:'light'};}
export function sanitize(raw:unknown):Preferences {
 const p=defaults(); if(!raw||typeof raw!=='object')return p;
 const r=raw as Partial<Preferences>;
 for(const field of numericSettings){const v=r.values?.[field.key];if(typeof v==='number'&&Number.isInteger(v)&&v>=field.min&&v<=field.max)p.values[field.key]=v;}
 for(const f of paletteSettings){const v=r.palette?.[f.key];if(typeof v==='string'&&/^#[0-9a-f]{6}$/i.test(v))p.palette[f.key]=v.toUpperCase();}
 for(const k of ['compact','reducedMotion','automaticSources','adaptive','continueOnWorkerFailure','taskMode'] as const){if(typeof r[k]==='boolean')p[k]=r[k];}
 if(r.theme==='light'||r.theme==='dark'||r.theme==='system')p.theme=r.theme;
 return p;
}
export function loadSettings():Preferences {try{const raw=localStorage.getItem(KEY);if(raw)return sanitize(JSON.parse(raw));const p=defaults();if(localStorage.getItem('theme')==='dark')p.theme='dark';return p;}catch{return defaults();}}
export function value(key:NumericKey,p=loadSettings()):number {const f=numericSettings.find(x=>x.key===key)!;return p.values[key]??f.auto;}
export function saveSettings(p:Preferences){const clean=sanitize(p);localStorage.setItem(KEY,JSON.stringify(clean));window.dispatchEvent(new Event('nyra-settings'));return clean;}
export function applyAppearance(p=loadSettings()) {const root=document.documentElement;root.dataset.theme=p.theme==='system'?(window.matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'):p.theme;root.dataset.density=p.compact?'compact':'comfortable';root.dataset.motion=p.reducedMotion?'reduced':'normal';for(const f of paletteSettings){const v=p.palette[f.key];if(v)root.style.setProperty(`--arctic-${f.key}`,v);else root.style.removeProperty(`--arctic-${f.key}`);}root.style.setProperty('--ui-size',`${value('fontSize',p)}px`);root.style.setProperty('--console-height',`${value('consoleHeight',p)}px`);root.style.setProperty('--bloom-strength',String(value('bloom',p)/100));}
// Timer reads the preference on every tick, so changes affect mounted views.
export function repeat(key:NumericKey,fn:()=>void):()=>void {let timer:ReturnType<typeof setTimeout>;let stopped=false;const tick=()=>{if(stopped)return;try{fn();}finally{timer=setTimeout(tick,value(key));}};timer=setTimeout(tick,value(key));return()=>{stopped=true;clearTimeout(timer);};}
