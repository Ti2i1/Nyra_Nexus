<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { desktop, type Project, type Provider, type TeamSpec, type TeamRun, type AgentSpec, type SystemSample, type RunSummary, type Proposal, type TeamSummary } from './core';
  let { connected, projects, active, requestedProject }: {connected:boolean;projects:Project[];active:boolean;requestedProject:string} = $props();
  let providers = $state<Provider[]>([]);
  let teams = $state<TeamSummary[]>([]);
  const agent = (i:number, id=''):AgentSpec => ({name:i===0?'Lead':`Agent ${i}`,providerId:id,role:i===0?'Lead':'Auto',prompt:''});
  const blank = (id=''):TeamSpec => ({id:'',name:'Development team',agents:Array.from({length:5},(_,i)=>agent(i,id)),maxTokens:8192,rounds:1,retries:1,toolCalls:2,continueOnWorkerFailure:true});
  let draft = $state<TeamSpec>(blank());
  let projectId = $state('');
  let goal = $state('');
  let context = $state('');
  let filesText = $state('');
  let approvedFiles=$derived(filesText.split(/\r?\n/).map(x=>x.trim()).filter(Boolean));
  let toolExtra=$derived(approvedFiles.length?(draft.toolCalls??0):0);
  let approve = $state(false);
 let approveCLI=$state(false);
  let run = $state<TeamRun>();
  let history = $state<RunSummary[]>([]);
  let archiveId = $state('');
  let archiveRun = $state<TeamRun>();
  let proposal = $state<Proposal>();
  let proposalNotice = $state('');
  let proposalRunId = '';
  let viewRun = $derived(archiveRun ?? run);
  let samples = $state<SystemSample[]>([]);
  let error = $state('');
  let notice = $state('');
  let busy = $state(false);
  let polling = false;
  let needSnapshot = true;
  let disposed = false;
  let selected = $state(0);
  let configure = $state(true);
  let confirmDelete = $state(false);
  let expanded = $state(false);
  let running = $derived(run?.status === 'running');
  let remote = $derived(draft.agents.some(a => providers.find(p=>p.id===a.providerId)?.endpoint.startsWith('https://')));
  let cli=$derived(draft.agents.some(a=>providers.find(p=>p.id===a.providerId)?.endpoint==='codex://local'));
  let cliCalls=$derived(draft.agents.reduce((n,a,i)=>n+(providers.find(p=>p.id===a.providerId)?.endpoint==='codex://local'?(i===0?2:draft.rounds)*(1+toolExtra):0),0));
 let maxCalls=$derived(draft.agents.reduce((n,a,i)=>{const ep=providers.find(p=>p.id===a.providerId)?.endpoint;return n+(i===0?2:draft.rounds)*(1+toolExtra+(ep?.startsWith('http://')?(draft.retries??0):0));},0));
  let current = $derived(samples.at(-1));
  let cpu = $derived(current?.cpu ?? null);
  let gpu = $derived(current?.gpus?.[0]);
  let ram = $derived(current?.ramTotal ? 100*current.ramUsed/current.ramTotal : null);
  const describe=(e:unknown)=>e instanceof Error?e.message:String(e);
  const bytes=(n:number)=>`${(n/1073741824).toFixed(1)} GiB`;
  $effect(()=>{JSON.stringify(draft);goal;context;projectId;filesText;untrack(()=>{approve=false;approveCLI=false;});});
  function edit(t:TeamSpec){draft={...JSON.parse(JSON.stringify(t)) as TeamSpec,toolCalls:t.toolCalls??2,retries:t.retries??1,continueOnWorkerFailure:t.continueOnWorkerFailure??false};approve=false;confirmDelete=false;configure=true;}
  async function load(){
    if(!connected)return;
    try {
      let all:Provider[]=[];let cursor='';
      for(let i=0;i<20;i++){const chunk=await desktop().Providers(cursor);all=all.concat(chunk);if(chunk.length<50)break;cursor=chunk.at(-1)!.id;}
      if(disposed)return;
      providers=all;teams=await desktop().Teams();history=await desktop().RunHistory();
      if(!draft.id&&draft.agents.every(a=>!a.providerId)) {if(teams.length)edit(await desktop().GetTeam(teams[0].id));else draft=blank(all.find(p=>p.enabled)?.id??'');}
    } catch(e){if(!disposed)error=describe(e);}
  }
  $effect(()=>{if(connected&&active){needSnapshot=true;void untrack(load);void untrack(poll);}});
  $effect(()=>{if(requestedProject)projectId=requestedProject;});
  async function poll(){
    if(!connected||polling||(!active&&!running))return;
    polling=true;
    try{const fetchRun=needSnapshot||running;needSnapshot=false;const [state,sample]=await Promise.all([fetchRun?desktop().TeamStatus():Promise.resolve(undefined),desktop().SystemSample()]);if(disposed)return;const previousStatus=run?.status;const previousID=run?.id;if(state)run=state.id?state:undefined;if(previousID!==run?.id||previousStatus!==run?.status){history=await desktop().RunHistory();}samples=[...samples,sample].slice(-60);if(selected>=(viewRun?.agents?.length??draft.agents.length))selected=0;}catch(e){needSnapshot=true;if(!disposed)error=describe(e);}finally{polling=false;}
  }
  onMount(()=>{void poll();const timer=setInterval(()=>void poll(),1200);return()=>{disposed=true;clearInterval(timer);};});
  async function save(){const saved=await desktop().SaveTeam($state.snapshot(draft));draft={...saved};teams=await desktop().Teams();return saved;}
  async function operation(fn:()=>Promise<void>){if(busy||!connected)return;busy=true;error='';notice='';try{await fn();}catch(e){error=describe(e);}finally{busy=false;}}
  async function start(){await operation(async()=>{if(!projectId||!goal.trim()||!approve)throw new Error('Choose a project, write a goal and approve data transfer.');const confirmed=approve;const confirmedCLI=approveCLI;const saved=await save();archiveRun=undefined;archiveId='';run=await desktop().StartTeam({teamId:saved.id,projectId,goal,context,approveEgress:confirmed,approveCLI:confirmedCLI,approvedFiles:[...approvedFiles]});approve=false;selected=0;configure=false;notice='Team run started. Responses are model proposals, not executed changes.';});}
  async function remove(){await operation(async()=>{await desktop().RemoveTeam(draft.id);teams=await desktop().Teams();draft=blank(providers.find(p=>p.enabled)?.id??'');confirmDelete=false;notice='Team template removed. Existing run history is retained.';});}
  function add(){if(draft.agents.length<8){let i=draft.agents.length;while(draft.agents.some(a=>a.name===`Agent ${i}`))i++;draft.agents=[...draft.agents,agent(i,providers.find(p=>p.enabled)?.id??'')];approve=false;}}
  function graphPoint(i:number,n:number){if(i===0)return {x:400,y:48};const count=n-1;return {x:90+620*(i-.5)/count,y:155+(count>4?(i%2)*30:0)};}
  let graphAgents=$derived(viewRun?.agents?.length?viewRun.agents:draft.agents.map((a,i)=>({name:a.name,provider:providers.find(p=>p.id===a.providerId)?.name??'No provider',model:'',role:i===0?'Lead':a.role||'Auto',status:'configured',output:'',error:'',calls:0,durationMs:0,metrics:undefined})));
  let edges=$derived((viewRun?.events??[]).filter(e=>e.kind==='handoff'&&e.from>=0&&e.to>=0&&e.from!==e.to));
  let uniqueEdges=$derived(edges.filter((e,i)=>edges.findIndex(x=>x.from===e.from&&x.to===e.to)===i));
  let activeAgent=$derived(viewRun?.agents?.findIndex(a=>a.status==='running')??-1);
  let totalDuration=$derived(viewRun?.agents?.reduce((a,b)=>a+b.durationMs,0)??0);
  function spark(which:'cpu'|'ram'|'gpu'){return samples.map((s,i)=>{const v=which==='gpu'?(s.gpus?.[0]?.util??null):which==='cpu'?s.cpu:s.ramTotal?100*s.ramUsed/s.ramTotal:null;return v===null?'':`${i*260/Math.max(1,samples.length-1)},${64-Math.min(100,Math.max(0,v))*0.6}`;}).filter(Boolean).join(' ');}
  async function selectHistory(id:string){if(id===run?.id)id='';archiveId=id;archiveRun=undefined;selected=0;if(!id)return;await operation(async()=>{archiveRun=await desktop().GetTeamRun(id);});}
  async function readProposal(id:string){proposalRunId=id;proposal=undefined;proposalNotice='';try{const p=await desktop().GetProposal(id);if(proposalRunId===id)proposal=p;}catch(e){if(proposalRunId===id)proposalNotice=describe(e);}}
  $effect(()=>{const id=viewRun?.id;const status=viewRun?.status;if(id&&status==='completed'&&connected){if(proposalRunId!==id)void untrack(()=>readProposal(id));}else{proposalRunId='';proposal=undefined;proposalNotice='';}});
  function eventName(i:number){return i<0?'Core':viewRun?.agents?.[i]?.name??'Agent';}
</script>

<div class="heading workspace-heading"><div><p class="eyebrow">NYRA / COLLABORATION STUDIO</p><h1>Agent workspace</h1><p class="muted">A real multi-model discussion, with bounded scheduling and traceable handoffs.</p></div><div class="toolbar"><button class="quiet" onclick={()=>{configure=!configure;}}>{configure?'Hide configuration':'Configure team'}</button><button class="quiet" onclick={()=>void load()} disabled={busy||!connected}>Refresh profiles</button>{#if running}<button class="stop" disabled={busy} onclick={()=>operation(async()=>{await desktop().CancelTeam();})}>■ Stop run</button>{/if}</div></div>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if notice}<p class="notice" role="status">{notice}</p>{/if}
<div class="workspace-metrics">
  <div class="metric"><span>Run state</span><strong class:running>{viewRun?.status??'Not started'}</strong><small>{viewRun?.teamName??'Configure your team'}{#if viewRun?.failedPhases} · {viewRun.failedPhases} failed phases{/if}</small></div>
  <div class="metric"><span>Team members</span><strong>{graphAgents.length}</strong><small>{activeAgent>=0?`${graphAgents[activeAgent].name} is responding`:'One inference slot'}</small></div>
  <div class="metric"><span>Model requests</span><strong>{viewRun?.calls??0}<small> / {viewRun?.maxCalls??maxCalls}</small></strong><small>Actual started calls</small></div>
  <div class="metric"><span>Model call time</span><strong>{(totalDuration/1000).toFixed(1)} <small>s</small></strong><small>Completed request durations</small></div>
</div>
<div class="history-bar"><label>Run history<select value={archiveId} disabled={busy} onchange={e=>void selectHistory(e.currentTarget.value)}><option value="">Current / latest run</option>{#each history as h}<option value={h.id}>{new Date(h.startedAt).toLocaleString()} · {h.teamName} · {h.status}</option>{/each}</select></label>{#if archiveRun}<p class="muted">Viewing archived run. The current run continues independently.</p>{/if}</div>
<div class="workbench" class:with-config={configure}>
  {#if configure}
  <section class="team-config"><h2>Team configuration</h2><label>Saved team<select value={draft.id} disabled={running||busy} onchange={e=>{const id=e.currentTarget.value;if(id)void operation(async()=>edit(await desktop().GetTeam(id)));else draft=blank(providers.find(p=>p.enabled)?.id??'');}}><option value="">New team</option>{#each teams as t}<option value={t.id}>{t.name}</option>{/each}</select></label>
    <label>Team name<input bind:value={draft.name} maxlength="90" disabled={running||busy}/></label>
    <div class="agent-configs">
    {#each draft.agents as a,i}
      <details open={i===0}><summary><span class="mini-node" class:lead={i===0}>{i===0?'L':i}</span>{a.name||`Agent ${i}`} <span class="muted">{i===0?'Lead':a.role||'Auto'}</span></summary>
      <div class="agent-form"><label>Name<input bind:value={a.name} maxlength="64" disabled={running||busy}/></label><label>Model / provider<select bind:value={a.providerId} disabled={running||busy}><option value="">Select provider</option>{#each providers as p}<option value={p.id} disabled={!p.enabled}>{p.name} · {p.model}</option>{/each}</select></label>
      {#if i>0}<label>Role<input bind:value={a.role} maxlength="80" placeholder="Auto" disabled={running||busy}/></label>{/if}<label>Instructions<textarea bind:value={a.prompt} maxlength="2000" rows="2" disabled={running||busy} placeholder="Optional special instructions"></textarea></label>
      {#if i>0}<button class="quiet" disabled={running||busy||draft.agents.length<=2} onclick={()=>{draft.agents=draft.agents.filter((_,index)=>index!==i);approve=false;}}>Remove agent</button>{/if}</div></details>
    {/each}
    </div>
    <label>Set all workers to one provider<select value="" disabled={running||busy} onchange={e=>{const id=e.currentTarget.value;if(id){for(let i=1;i<draft.agents.length;i++)draft.agents[i].providerId=id;approve=false;}}}><option value="">Choose worker provider</option>{#each providers.filter(p=>p.enabled) as p}<option value={p.id}>{p.name}</option>{/each}</select></label>
    <button class="quiet" onclick={add} disabled={running||busy||draft.agents.length>=8}>+ Add agent</button>
    <div class="limit-grid"><label>Output tokens / call<input type="number" min="128" max="32768" step="128" bind:value={draft.maxTokens} disabled={running||busy}/></label><label>Worker rounds<select bind:value={draft.rounds} disabled={running||busy}><option value={1}>1</option><option value={2}>2</option><option value={3}>3</option><option value={4}>4</option></select></label><label>Local retries / phase<select bind:value={draft.retries} disabled={running||busy}><option value={0}>0</option><option value={1}>1</option><option value={2}>2</option><option value={3}>3</option></select></label><label>Read tool calls / phase<select bind:value={draft.toolCalls} disabled={running||busy}><option value={0}>Off</option><option value={1}>1</option><option value={2}>2</option></select></label></div>
    <label class="consent"><input type="checkbox" bind:checked={draft.continueOnWorkerFailure} disabled={running||busy}/> Continue other workers after a retryable failure exhausts its budget (partial result; no source export).</label>
    <div class="toolbar"><button class="quiet" disabled={busy||running||!connected} onclick={()=>operation(async()=>{await save();notice='Team template saved.';})}>Save team</button><button class="quiet" disabled={busy||running||!draft.id} onclick={()=>{draft={...$state.snapshot(draft),id:'',name:`${draft.name} copy`};approve=false;}}>Duplicate</button>{#if draft.id}<button class="quiet" disabled={busy||running} onclick={()=>{confirmDelete=!confirmDelete;}}>Delete</button>{/if}</div>
    {#if confirmDelete}<p>Delete this saved template?</p><button class="stop" disabled={busy||running} onclick={remove}>Confirm delete</button>{/if}
    <hr/><h2>New development goal</h2><label>Project<select bind:value={projectId} disabled={running||busy}><option value="">Select project</option>{#each projects as p}<option value={p.id}>{p.name}</option>{/each}</select></label>
    <label>Goal<textarea bind:value={goal} maxlength="4000" rows="3" disabled={running||busy} placeholder="What should the team design or implement?"></textarea></label><label>Optional code / project context<textarea bind:value={context} maxlength="6000" rows="3" disabled={running||busy} placeholder="Paste only data you authorize the selected providers to see."></textarea></label>
    <label>Optional approved project files<textarea bind:value={filesText} rows="3" disabled={running||busy} placeholder="src/main.py&#10;README.md (one relative path per line)"></textarea></label><p class="muted">Only these explicitly selected text files are snapshotted. Agents can list, search and read approved files or line ranges. Up to 12 files, 6 KiB each, 48 KiB total. Review for secrets before approving; selected files may be sent to any team provider. No shell or writes.</p>
    <p class="muted">{maxCalls} requests maximum · {(maxCalls-cliCalls)*draft.maxTokens} requested HTTP output tokens maximum (not a billing guarantee). Local retries included. {cliCalls?`Up to ${cliCalls} separate Codex CLI turns (quota applies; token cap not enforced).`:"No Codex CLI turns in this team."} No automatic access outside the approved file snapshot or code execution.</p>
    <p class="muted">Destinations: {[...new Set(draft.agents.map(a=>providers.find(p=>p.id===a.providerId)?.endpoint??'Not configured'))].join(' · ')}</p>
    <label class="consent"><input type="checkbox" bind:checked={approve} disabled={running||busy}/> <span>I authorize sending this goal, context, selected file contents and responses to the selected endpoints, including possible local gateway forwarding. {remote?'External API cost may be incurred; exact billing is not known.':'A local gateway may forward data and incur charges.'}</span></label>
    {#if cli}<label class="consent"><input type="checkbox" bind:checked={approveCLI} disabled={running||busy}/><span>I authorize the installed Codex CLI to run in a temporary directory with its own read-only sandbox. It may use my ChatGPT quota; its sandbox and tool behavior are not independently certified by Nyra.</span></label>{/if}
    <button class="primary" disabled={busy||running||!connected||!goal.trim()||!projectId||!approve||(cli&&!approveCLI)||draft.agents.some(a=>!a.providerId)||(approvedFiles.length>0&&(!draft.toolCalls||approvedFiles.length>12))} onclick={start}>▶ Start team run</button>
  </section>
  {/if}
  <div class="workspace-main">
    <section class="network-panel"><div class="panel-title"><div><h2>Collaboration network</h2><p class="muted">{viewRun?'Recent recorded handoffs · click an agent to inspect':'Configured team preview · no communication yet'}</p></div><span class="status-pill">{edges.length} recent actual handoffs</span></div>
      <svg viewBox="0 0 800 248" class="network-svg" role="img" aria-label="Team network showing recorded handoffs" preserveAspectRatio="xMidYMid meet"><defs><pattern id="mesh" width="18" height="18" patternUnits="userSpaceOnUse"><circle cx="2" cy="2" r=".8" fill="var(--border)"/></pattern><marker id="arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" fill="var(--arctic-blue)"/></marker></defs><rect width="800" height="248" fill="url(#mesh)"/>
      {#each uniqueEdges as edge}<path d={`M${graphPoint(edge.from,graphAgents.length).x} ${graphPoint(edge.from,graphAgents.length).y+15} Q400 100 ${graphPoint(edge.to,graphAgents.length).x} ${graphPoint(edge.to,graphAgents.length).y-16}`} fill="none" stroke={edge.to===activeAgent?'var(--arctic-cyan)':'var(--arctic-blue)'} stroke-width={edge.to===activeAgent?2.5:1.2} opacity={edge.to===activeAgent?1:.6} marker-end="url(#arrow)"/>{/each}
      {#each graphAgents as a,i}{@const pos=graphPoint(i,graphAgents.length)}<g role="button" tabindex="0" aria-label={`Inspect ${a.name}`} onclick={()=>{selected=i;}} onkeydown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();selected=i;}}}><circle cx={pos.x} cy={pos.y} r={i===0?22:17} fill="var(--surface)" stroke={(a.status==='running'||a.status==='retrying')?'var(--arctic-cyan)':a.status==='failed'?'var(--error)':i===0?'var(--arctic-blue)':'var(--arctic-lilac)'} stroke-width={selected===i?3:2}/><text x={pos.x} y={pos.y+4} text-anchor="middle" font-size="12" font-weight="700" fill="var(--ink)">{i===0?'L':i}</text><text x={pos.x} y={pos.y+35} text-anchor="middle" font-size="11" fill="var(--ink)">{a.name.slice(0,14)}</text><text x={pos.x} y={pos.y+49} text-anchor="middle" font-size="9" fill="var(--muted)">{a.status}</text></g>{/each}
      </svg>
      <div class="network-select">{#each graphAgents as a,i}<button class="quiet" class:selected={selected===i} onclick={()=>{selected=i;}}>{a.name} <span class="muted">{a.role}</span></button>{/each}</div>
    </section>
    <div class="resource-grid"><section class="resource-card"><div class="panel-title"><h2>Host CPU</h2><strong>{cpu===null?'—':`${cpu.toFixed(1)}%`}</strong></div><svg viewBox="0 0 260 65" role="img" aria-label="CPU utilization history"><path d="M0 4H260M0 34H260M0 64H260" stroke="var(--border)" stroke-dasharray="3 4" fill="none"/><polyline points={spark('cpu')} stroke="var(--arctic-blue)" stroke-width="2" fill="none"/></svg><small class="muted">Measured host CPU · last 60 samples</small></section><section class="resource-card"><div class="panel-title"><h2>Host RAM</h2><strong>{ram===null?'—':`${ram.toFixed(1)}%`}</strong></div><svg viewBox="0 0 260 65" role="img" aria-label="Host memory history"><path d="M0 4H260M0 34H260M0 64H260" stroke="var(--border)" stroke-dasharray="3 4" fill="none"/><polyline points={spark('ram')} stroke="var(--arctic-lilac)" stroke-width="2" fill="none"/></svg><small class="muted">{current?.ramTotal?`${bytes(current.ramUsed)} / ${bytes(current.ramTotal)}`:'Awaiting host counters'}</small></section><section class="resource-card"><div class="panel-title"><h2>GPU {gpu?.index??''}</h2><strong>{gpu?`${gpu.util.toFixed(0)}%`:'—'}</strong></div><svg viewBox="0 0 260 65" role="img" aria-label="GPU utilization history"><path d="M0 4H260M0 34H260M0 64H260" stroke="var(--border)" stroke-dasharray="3 4" fill="none"/><polyline points={spark('gpu')} stroke="var(--arctic-cyan)" stroke-width="2" fill="none"/></svg><small class="muted">{gpu?`${gpu.name} · 5 s NVIDIA sample`:'NVIDIA telemetry unavailable'}</small></section><section class="resource-card"><h2>Runtime</h2><strong>{current?`${(current.coreHeap/1048576).toFixed(1)} MiB`:'—'}</strong><p class="muted">Go heap only (not whole app)</p><p class="muted">VRAM: {gpu?`${(gpu.usedMiB/1024).toFixed(1)} / ${(gpu.totalMiB/1024).toFixed(1)} GiB`:"Unavailable"}</p><p class="muted">Reported tokens: {viewRun?.usageCalls?`${viewRun.reportedTokens} (${viewRun.usageCalls}/${viewRun.calls} calls)`:'Unavailable'}</p></section></div>
    <section class="terminal-panel"><div class="panel-title"><div><h2>Agent consoles</h2><p class="muted">Actual model output and request status, not shell execution.</p></div><button class="quiet" onclick={()=>expanded=!expanded}>{expanded?'Compact':'Expand'}</button></div><div class="terminal-grid" class:expanded>
      {#each graphAgents as a,i}<div class="console" class:chosen={selected===i}><button class="console-bar" onclick={()=>{selected=i;}}><span><span class="indicator" class:working={a.status==='running'}></span> {a.name}</span><span>{a.status}</span></button><div class="console-meta">{a.provider} · {a.role} · {a.calls} calls{#if a.metrics?.finishReason} · {a.metrics.finishReason}{/if}{#if a.metrics?.usageReported} · {a.metrics.completionTokens} output tokens{/if}{#if a.status==='running'&&a.metrics?.reasoningBytes&&!a.metrics.visibleBytes} · reasoning received{/if}</div><pre>{a.output|| (a.status==='configured'?'No run started.':a.status==='queued'?'Waiting for scheduler…':'No response yet.')}</pre>{#if a.error}<p class="console-error">{a.error}</p>{/if}</div>{/each}
    </div></section>
    {#if viewRun}<section class="event-panel"><div class="panel-title"><h2>Message trace</h2><span class="status-pill">{viewRun.events?.length??0} events · {viewRun.toolActions??0} tool requests</span></div>{#if viewRun.eventsDropped}<p class="muted">{viewRun.eventsDropped} older trace events omitted to bound memory.</p>{/if}{#if viewRun.error}<p class="error">{viewRun.error}</p>{/if}{#if viewRun.status==='failed'||viewRun.status==='interrupted'||viewRun.status==='cancelled'||viewRun.status==='completed_with_errors'}<button class="quiet" disabled={running||busy} onclick={()=>{goal=viewRun?.goal??'';projectId=viewRun?.projectId??'';filesText='';configure=true;approve=false;approveCLI=false;}}>Prepare a new run (review context and budget)</button>{/if}<div class="event-list">{#each [...(viewRun.events??[])].reverse() as e (e.sequence)}<div class="event-row"><time>{new Date(e.at).toLocaleTimeString()}</time><strong>{eventName(e.from)} → {eventName(e.to)}</strong><span class="event-kind">{e.kind}</span><span>{e.text}</span></div>{/each}</div></section>{#if viewRun.report}<section><div class="panel-title"><h2>Lead synthesis</h2><span class="status-pill">{viewRun.status==='completed_with_errors'?'Partial · missing work':'Unverified proposal'}</span></div><pre class="report">{viewRun.report}</pre><p class="muted">No repository changes or independent tests were executed. Review every proposed file before using it.</p>
      {#if proposal}<h2>Proposed source files</h2><p>{proposal.summary}</p>{#each proposal.files as file}<details class="proposed-file"><summary>{file.path}</summary><pre class="report">{file.content}</pre></details>{/each}<button class="primary" disabled={busy} onclick={()=>operation(async()=>{const id=viewRun?.id;if(!id)throw new Error('No run selected');const saved=await desktop().ExportProposal(id);if(saved)notice=`Exported unverified files to ${saved}`;})}>Export source ZIP…</button><p class="muted">Creates a new archive only. Does not write to the project or run code.</p>{:else if proposalNotice}<p class="muted">No exportable file proposal: {proposalNotice}</p>{/if}</section>{/if}{/if}
  </div>
</div>
