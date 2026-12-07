<script lang="ts">
  import { onMount } from 'svelte';
  import { desktop, type CoreEvent, type Health, type Project } from './core';
  import Providers from './Providers.svelte';
  import Chat from './Chat.svelte';
  import TeamWorkspace from './TeamWorkspace.svelte';
 import DebugCenter from './DebugCenter.svelte';
 import Settings from './Settings.svelte';
 import mark from '../../assets/nyra-mark.svg?no-inline';
 import {applyAppearance,loadSettings,saveSettings,repeat} from './settings';

  let page = $state<'dashboard' | 'projects' | 'providers' | 'chat' | 'team' | 'debug' | 'settings'>('dashboard');
  let selectedProvider = $state('');
  let requestedProject = $state('');
  let projectMode=$state('folder');
 let createNew=$derived(projectMode==='new-folder'||projectMode==='new-git');
  let health = $state<Health | undefined>();
  let error = $state('');
  let busy = $state(false);
  let projects = $state<Project[]>([]);
  let events = $state<CoreEvent[]>([]);
  let moreProjects = $state(false);
  let eventCursor = 0;
  let name = $state('');
  let root = $state('');
  let dark = $state(loadSettings().theme === 'dark');
  function appearance(){applyAppearance();dark=document.documentElement.dataset.theme==='dark';}
  function toggleTheme(){const p=loadSettings();p.theme=dark?'light':'dark';saveSettings(p);}

  function report(cause: unknown) {
    error = cause instanceof Error ? cause.message : String(cause);
  }

  async function loadProjects(append = false) {
    const after = append ? projects.at(-1)?.id ?? '' : '';
    const items = await desktop().Projects(after);
    moreProjects = items.length === 50;
    projects = append ? [...projects, ...items] : items;
  }

  async function replay() {
    const items = await desktop().Events(eventCursor);
    if (items.length) {
      eventCursor = items.at(-1)!.sequence;
      events = [...events, ...items].slice(-30);
    }
  }

  async function connect() {
    if (busy) return;
    busy = true;
    error = '';
    health = undefined;
    try {
      health = await desktop().Reconnect();
      await loadProjects();
      await replay();
    } catch (cause) {
      health = undefined;
      report(cause);
    } finally {
      busy = false;
    }
  }

  async function poll() {
    if (!health || busy) return;
    busy = true;
    try {
      await replay();
    } catch (cause) {
      health = undefined;
      report(cause);
    } finally {
      busy = false;
    }
  }

  async function register(event: SubmitEvent) {
    event.preventDefault();
    if (!health || busy) return;
    busy = true;
    error = '';
    try {
      if(projectMode==='new-git')await desktop().CreateProject(name,root);else if(projectMode==='git')await desktop().RegisterProject(name,root);else await desktop().FolderProject(name,root,projectMode==='new-folder');
      name = '';
      root = '';
      await loadProjects();
      await replay();
    } catch (cause) {
      report(cause);
    } finally {
      busy = false;
    }
  }

  async function nextPage() {
    if (!health || busy) return;
    busy = true;
    try {
      await loadProjects(true);
    } catch (cause) {
      report(cause);
    } finally {
      busy = false;
    }
  }

  onMount(() => {
    appearance(); window.addEventListener('nyra-settings',appearance);
    const mq=window.matchMedia('(prefers-color-scheme: dark)');mq.addEventListener('change',appearance);
    void connect();
    const stop = repeat('projectPollMs',()=>void poll());
    return () => {stop();window.removeEventListener('nyra-settings',appearance);mq.removeEventListener('change',appearance);};
  });
</script>

<header class="topbar">
  <div class="brand"><img class="app-mark" src={mark} alt=""/><span>Nyra_Nexus <small> / DEVELOPMENT WORKSPACE</small></span></div>
  <div class="connection">
    <span class:online={health} class="connection-dot" aria-hidden="true"></span>
    {health ? 'Core connected' : busy ? 'Connecting' : 'Core disconnected'}
    <button class="quiet" onclick={toggleTheme}>{dark ? 'Light theme' : 'Dark theme'}</button>
  </div>
</header>

<div class="shell">
  <nav aria-label="Workspace">
    <button class:active={page === 'dashboard'} aria-current={page === 'dashboard' ? 'page' : undefined}
      onclick={() => (page = 'dashboard')}><span aria-hidden="true">▦</span> Dashboard</button>
    <button class:active={page === 'projects'} aria-current={page === 'projects' ? 'page' : undefined}
      onclick={() => (page = 'projects')}><span aria-hidden="true">▱</span> Projects</button>
    <button class:active={page === 'providers'} aria-current={page === 'providers' ? 'page' : undefined}
      onclick={() => (page = 'providers')}><span aria-hidden="true">◈</span> Providers</button>
    <button class:active={page === 'chat'} aria-current={page === 'chat' ? 'page' : undefined} onclick={() => { selectedProvider = ''; page = 'chat'; }}><span aria-hidden="true">▤</span> Chat</button>
    <button class:active={page === 'team'} aria-current={page === 'team' ? 'page' : undefined} onclick={() => (page = 'team')}><span aria-hidden="true">⌘</span> Agent workspace</button>
    <button class:active={page==='debug'} onclick={()=>page='debug'}><span aria-hidden="true">&gt;_</span> Debug center</button>
    <button class:active={page==='settings'} onclick={()=>page='settings'}><span aria-hidden="true">⚙</span> Settings</button>
    <div class="nav-note">LOCAL WORKSPACE<br/><span>Model collaboration · no shell</span></div>
  </nav>

  <main>
    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}

    {#if page === 'dashboard'}
      <div class="heading">
        <h1>Dashboard</h1>
        <button class="quiet" disabled={busy} onclick={connect}>Reconnect core</button>
      </div>
      <div class="welcome">
        <div><p class="eyebrow">LOCAL-FIRST / DEVELOPMENT BUILD</p><h2>Bring your models into one workspace.</h2><p>Connect providers, create a team and follow real model collaboration. Native code execution remains gated.</p></div>
        <div class="toolbar"><button class="primary" onclick={() => (page = 'team')}>Open agent workspace →</button><button class="quiet" onclick={() => { selectedProvider = ''; page = 'chat'; }}>Model chat</button></div>
      </div>
      <details class="engine-details"><summary>Core diagnostics & project events</summary>
      <div class="dashboard">
        <section>
          <h2>Engine</h2>
          <dl>
            <dt>Connection</dt><dd>{health ? 'Connected' : 'Disconnected'}</dd>
            <dt>Protocol</dt><dd>{health?.protocolVersion ?? 'Unavailable'}</dd>
            <dt>Registry schema</dt><dd>{health?.schemaVersion ?? 'Unavailable'}</dd>
            <dt>Task execution</dt><dd class="muted">{health?.execution === 'unavailable' ? 'Unavailable in this build' : 'Unavailable'}</dd>
          </dl>
        </section>
        <section>
          <h2>Project activity</h2>
          {#if events.length}
            <ol>
              {#each [...events].reverse() as event (event.sequence)}
                <li>
                  <strong>{event.kind === 'project.registered' ? 'Project registered' : event.kind}</strong>
                  <span>{projects.find((item) => item.id === event.projectId)?.name ?? event.projectId}</span>
                  <time datetime={event.time}>{new Date(event.time).toLocaleString()}</time>
                </li>
              {/each}
            </ol>
          {:else}
            <p class="muted">{health ? 'No project activity yet.' : 'Connect to view activity.'}</p>
          {/if}
        </section>
      </div>
      </details>
    {:else if page === 'projects'}
      <div class="heading"><h1>Projects</h1></div>
      <div class="project-layout">
        <section>
          <h2>Registered projects</h2>
          {#if projects.length}
            <ol>
              {#each projects as project (project.id)}
                <li><strong>{project.name}</strong><code>{project.root}</code><button class="quiet" onclick={() => {requestedProject=project.id;page='team';}}>Open agent workspace</button></li>
              {/each}
            </ol>
            {#if moreProjects}
              <button class="quiet" disabled={!health || busy} onclick={nextPage}>Load more</button>
            {/if}
          {:else}
            <p class="muted">{health ? 'No projects registered.' : 'Connect to view projects.'}</p>
          {/if}
        </section>
        <section>
          <h2>Open or create a project</h2>
          <label>Project type<select bind:value={projectMode}><option value="folder">Existing folder (no Git required)</option><option value="new-folder">New empty folder</option><option value="git">Existing Git repository</option><option value="new-git">New Git repository</option></select></label>
          <form onsubmit={register}>
            <label>Project name <input bind:value={name} maxlength="90" required /></label>
            <label>{createNew ? 'Absolute path to new folder' : 'Existing folder path'} <input bind:value={root} maxlength="4096" required spellcheck="false" /></label>
            {#if !createNew}<button class="quiet" type="button" disabled={!health||busy} onclick={async()=>{try{const picked=await desktop().ChooseProjectFolder();if(picked)root=picked;}catch(cause){report(cause);}}}>Browse folder…</button>{/if}
            <button class="primary" type="submit" disabled={!health || busy}>{createNew ? 'Create project' : 'Register project'}</button>
          </form>
        </section>
      </div>
    {:else if page==='settings'}
      <Settings/>
    {:else if page==='debug'}
      <DebugCenter connected={!!health}/>
    {:else if page === 'providers'}
      <Providers connected={!!health} openChat={(id) => { selectedProvider = id; page = 'chat'; }} />
    {/if}
    <div hidden={page !== 'team' && page !== 'dashboard'}><TeamWorkspace connected={!!health} {projects} active={page === 'team' || page === 'dashboard'} {requestedProject}/></div>
    <div hidden={page !== 'chat'}><Chat connected={!!health} active={page === 'chat'} requestedProvider={selectedProvider} /></div>
  </main>
</div>
