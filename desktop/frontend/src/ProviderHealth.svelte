<script lang="ts">
 import {repeat} from './settings';
 import {onMount} from 'svelte';
 import {desktop,type Provider,type ProviderStatus} from './core';
 let {providers,connected,active=true}:{providers:Provider[];connected:boolean;active?:boolean}=$props();
 let statuses=$state<ProviderStatus[]>([]);let error=$state('');let polling=false;let disposed=false;
 async function refresh(){if(!connected||!active||polling||disposed||!providers.length)return;polling=true;try{const next=await desktop().ProviderStatuses(providers.slice(0,32).map(p=>p.id));if(!disposed){statuses=next;error='';}}catch(e){if(!disposed)error=String(e);}finally{polling=false;}}
 onMount(()=>{void refresh();const stop=repeat('providerPollMs',()=>void refresh());return()=>{disposed=true;stop();};});
 function statusFor(id:string){return statuses.find(s=>s.id===id);}
 function label(p:Provider,s?:ProviderStatus){if(!p.enabled)return 'Disabled';if(s?.active)return `${s.active} active`;if(s?.state==='ready')return 'Model listed';if(s?.state==='login detected')return 'Login detected';return s?.state==='unknown'||!s?'Not checked':s.state;}
</script>
<section class="provider-health"><div class="panel-title"><div><h2>Provider availability</h2><p class="muted">Actual local metadata checks and inference outcomes. Cloud/CLI are checked only on explicit action or inference.</p></div><button class="quiet" disabled={!connected} onclick={refresh}>Refresh</button></div>
 {#if error}<p class="muted">{error}</p>{/if}
 <div class="provider-tiles">
 {#each providers.slice(0,32) as p (p.id)}{@const s=statusFor(p.id)}
 <article class="provider-tile"><div class="panel-title"><strong>{p.name}</strong><span class="health-badge" class:good={p.enabled&&(s?.state==='ready'||s?.state==='login detected'||(s?.active??0)>0)} class:bad={p.enabled&&(s?.state==='auth required'||s?.state==='unavailable')}><span class="health-dot"></span>{label(p,s)}</span></div><div class="muted model-name">{p.model}</div>
 <div class="provider-data"><span>Metadata</span><strong>{s?.checkedAt?`${s.latencyMs} ms · ${new Date(s.checkedAt).toLocaleTimeString()}`:'—'}</strong><span>Last inference</span><strong>{s?.inferenceAt?`${s.lastInference} · ${s.lastCallMs} ms`:'Not observed'}</strong></div>
 <div class="provider-bar" title="Observed successful / failed requests">{#if s?.calls}<span style:width={`${100*s.successes/s.calls}%`}></span><i style:width={`${100*s.errors/s.calls}%`}></i>{/if}</div><small class="muted">{s?.calls??0} requests · {s?.errors??0} failed · {s?.active??0} active</small></article>
 {:else}<p class="muted">Add a provider to monitor it.</p>{/each}</div>
 {#if providers.length>32}<small class="muted">Showing first 32 profiles.</small>{/if}
</section>
