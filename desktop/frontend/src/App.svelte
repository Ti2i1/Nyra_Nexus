<script lang="ts">
  import { onMount } from 'svelte';
  import { desktop, type CoreEvent, type Health, type Project } from './core';
  import Providers from './Providers.svelte';

  let page = $state<'dashboard' | 'projects' | 'providers'>('dashboard');
  let health = $state<Health | undefined>();
  let error = $state('');
  let busy = $state(false);
  let projects = $state<Project[]>([]);
  let events = $state<CoreEvent[]>([]);
  let moreProjects = $state(false);
  let eventCursor = 0;
  let name = $state('');
  let root = $state('');
  let dark = $state(localStorage.getItem('theme') === 'dark');

  $effect(() => {
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    localStorage.setItem('theme', dark ? 'dark' : 'light');
  });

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
      await desktop().RegisterProject(name, root);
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
    void connect();
    const timer = window.setInterval(() => void poll(), 2000);
    return () => window.clearInterval(timer);
  });
</script>

<header class="topbar">
  <div class="brand"><span class="mark" aria-hidden="true">N</span>Nyra_Nexus</div>
  <div class="connection">
    <span class:online={health} class="connection-dot" aria-hidden="true"></span>
    {health ? 'Core connected' : busy ? 'Connecting' : 'Core disconnected'}
    <button class="quiet" onclick={() => (dark = !dark)}>{dark ? 'Light theme' : 'Dark theme'}</button>
  </div>
</header>

<div class="shell">
  <nav aria-label="Workspace">
    <button class:active={page === 'dashboard'} aria-current={page === 'dashboard' ? 'page' : undefined}
      onclick={() => (page = 'dashboard')}>Dashboard</button>
    <button class:active={page === 'projects'} aria-current={page === 'projects' ? 'page' : undefined}
      onclick={() => (page = 'projects')}>Projects</button>
    <button class:active={page === 'providers'} aria-current={page === 'providers' ? 'page' : undefined}
      onclick={() => (page = 'providers')}>Providers</button>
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
    {:else if page === 'projects'}
      <div class="heading"><h1>Projects</h1></div>
      <div class="project-layout">
        <section>
          <h2>Registered repositories</h2>
          {#if projects.length}
            <ol>
              {#each projects as project (project.id)}
                <li><strong>{project.name}</strong><code>{project.root}</code></li>
              {/each}
            </ol>
            {#if moreProjects}
              <button class="quiet" disabled={!health || busy} onclick={nextPage}>Load more</button>
            {/if}
          {:else}
            <p class="muted">{health ? 'No repositories registered.' : 'Connect to view repositories.'}</p>
          {/if}
        </section>
        <section>
          <h2>Register a local repository</h2>
          <form onsubmit={register}>
            <label>Project name <input bind:value={name} maxlength="90" required /></label>
            <label>Git repository path <input bind:value={root} maxlength="4096" required spellcheck="false" /></label>
            <button class="primary" type="submit" disabled={!health || busy}>Register project</button>
          </form>
        </section>
      </div>
    {:else}
      <Providers connected={!!health} />
    {/if}
  </main>
</div>
