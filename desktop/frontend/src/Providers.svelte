<script lang="ts">
  import { untrack } from 'svelte';
 import {value} from './settings';
 import ProviderHealth from './ProviderHealth.svelte';
  import { desktop, type Provider, type ProviderCheck, type CredentialStatus } from './core';

  let { connected, openChat }: { connected: boolean; openChat: (id: string) => void } = $props();
  const empty = (): Provider => ({ id: '', name: '', endpoint: '', model: '', enabled: false, thinking:'',reportUsage:false,timeoutSeconds:value('providerTimeout') });
  let profiles = $state<Provider[]>([]);
  let more = $state(false);
  let draft = $state(empty());
  let checking = $state<ProviderCheck>();
  let busy = $state(false);
  let error = $state('');
  let apiKey = $state('');
  let credential = $state<CredentialStatus>();
  let remember = $state(true);
  let savedEndpoint = $state('');
  async function refreshCredential(id:string){credential=undefined;if(!id)return;try{const status=await desktop().CredentialStatus(id);if(draft.id===id){credential=status;remember=status.configured?status.remembered:status.supported;}}catch(cause){if(draft.id===id)error=String(cause);}}
  let notice = $state('');
  let confirmRemoval = $state(false);

  function edit(profile = empty(), copy = false) {
    draft = copy ? { ...profile, id: '', name: '', enabled: false } : { ...profile };
    checking = undefined;
    apiKey = '';
    notice = '';
    confirmRemoval = false;
    error = '';
    savedEndpoint=draft.endpoint;remember=true;void refreshCredential(draft.id);
  }

  async function load(append = false) {
    const items = await desktop().Providers(append ? profiles.at(-1)?.id ?? '' : '');
    more = items.length === 50;
    profiles = append ? [...profiles, ...items] : items;
  }

  async function operation(work: () => Promise<void>) {
    if (!connected || busy) return;
    busy = true;
    error = '';
    notice = '';
    try {
      await work();
    } catch (cause) {
      error = cause instanceof Error ? cause.message : String(cause);
    } finally {
      busy = false;
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    await operation(async () => {
      const key = apiKey;
      const saved = await desktop().SaveProvider($state.snapshot(draft));
      draft = { ...saved };
      await load();
      if (key) { const status=await desktop().CredentialStatus(saved.id); await desktop().ConfigureCredential(saved.id,key,remember&&status.supported); }
      apiKey='';savedEndpoint=saved.endpoint;await refreshCredential(saved.id);
      notice = credential?.configured ? 'Profile saved. Stored key is used automatically for connection tests.' : 'Profile saved.';
    });
  }

  async function remove() {
    await operation(async () => {
      await desktop().RemoveProvider(draft.id);
      edit();
      await load();
    });
  }

  async function discover() {
    checking = undefined;
    await operation(async () => {
      checking = await desktop().DiscoverProvider({ endpoint: draft.endpoint, key: apiKey, id: draft.id });
    });
  }

  $effect(() => {
    if (connected) void untrack(() => operation(load));
  });
</script>

<div class="heading">
  <h1>Providers</h1>
  <button class="quiet" onclick={() => edit()} disabled={!connected || busy}>New profile</button>
</div>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if notice}<p class="notice" role="status">{notice}</p>{/if}

<ProviderHealth providers={profiles} {connected}/>
<div class="project-layout">
  <section>
    <h2>Provider profiles</h2>
    {#if profiles.length}
      <ol>
        {#each profiles as profile (profile.id)}
          <li>
            <div class="profile-heading">
              <strong>{profile.name}</strong>
              <span class="muted">{profile.enabled ? 'Enabled · not a connection test' : 'Disabled'}</span>
            </div>
            <code>{profile.endpoint}</code>
            <span>{profile.model}</span>
            <div class="actions">
              <button class="quiet" disabled={!connected || busy} onclick={() => edit(profile)}>Edit</button>
              <button class="primary" disabled={!connected || busy || !profile.enabled || !profile.endpoint.startsWith("http://")} onclick={() => openChat(profile.id)}>Open chat</button>
              <button class="quiet" disabled={!connected || busy} onclick={() => edit(profile, true)}>Duplicate</button>
            </div>
          </li>
        {/each}
      </ol>
      {#if more}
        <button class="quiet" disabled={!connected || busy} onclick={() => operation(() => load(true))}>Load more</button>
      {/if}
    {:else}
      <p class="muted">{connected ? 'No provider profiles yet.' : 'Connect to view providers.'}</p>
    {/if}
  </section>

  <section>
    <h2>{draft.id ? 'Edit profile' : 'New provider profile'}</h2>
    <p class="muted details">Local OpenAI-compatible endpoints or approved HTTPS APIs. Windows keys can be protected using DPAPI. Remote APIs and experimental Codex CLI are available only in explicitly approved team runs.</p>
    <form onsubmit={save}>
      <fieldset disabled={!connected || busy}>
        <label>Quick setup<select value="" onchange={(e) => {const preset=e.currentTarget.value;if(preset){draft.endpoint=preset;checking=undefined;apiKey='';draft.thinking='';draft.reportUsage=preset==='http://127.0.0.1:1337/v1';if(preset==='codex://local')draft.model='default';}}}><option value="">Custom / existing</option><option value="http://127.0.0.1:1337/v1">Atomic Chat</option><option value="http://127.0.0.1:11434/v1">Ollama</option><option value="http://127.0.0.1:8080/v1">llama.cpp / gateway</option><option value="codex://local">Codex CLI (ChatGPT login)</option><option value="https://api.openai.com/v1">OpenAI API</option><option value="https://api.anthropic.com/v1">Claude API</option><option value="https://generativelanguage.googleapis.com/v1beta/openai">Gemini API</option><option value="https://api.x.ai/v1">Grok API</option></select></label>
        <label>Profile name <input bind:value={draft.name} maxlength="90" required /></label>
        <label>Base URL
          <input bind:value={draft.endpoint} oninput={() => {checking=undefined;apiKey='';draft.thinking='';draft.reportUsage=false;}}
            placeholder="http://127.0.0.1:8080/v1" maxlength="300" required spellcheck="false" />
        </label>
        {#if draft.endpoint!=='codex://local'}<label>API key (optional)
          <input type="password" bind:value={apiKey} maxlength="4096" autocomplete="off" placeholder={credential?.configured&&draft.endpoint===savedEndpoint?'Key configured · leave blank to keep':'Enter API key'} oninput={() => (checking = undefined)} />
        </label>
        <p class="muted">{credential?.configured&&draft.endpoint===savedEndpoint?(credential.remembered?'Key saved (Windows protected)':'Key configured for this session'):'No confirmed key for this endpoint'}. Leave blank to keep the current key. Tests use saved credentials.</p>
        <label class="checkbox"><input type="checkbox" bind:checked={remember} disabled={credential?.supported===false}/> Remember new key securely on Windows</label>
        {#if draft.id}<button type="button" class="quiet" onclick={() => operation(async () => { await desktop().ConfigureCredential(draft.id, '',false); apiKey = ''; checking = undefined; await refreshCredential(draft.id);notice = 'Stored key cleared.'; })}>Clear stored key</button>{/if}{:else}<p class="notice">Uses the installed official CLI and existing ChatGPT login. Nyra broker mode: all offered Nyra editing, delegation and review tools are available. Native CLI access stays read-only and is not independently sandbox-certified. Tests check login only, no model call. CLI usage is not controlled by the token limit.</p>{/if}
        <button class="quiet" type="button" disabled={!draft.endpoint} onclick={discover}>Test connection / discover models</button>
        {#if checking}
          <p role="status">{draft.endpoint==='codex://local'?'ChatGPT login detected (not an inference test)':`${checking.models.length} models reported`} · {checking.durationMs} ms</p>
          {#if checking.models.length}
            <label>Discovered models
              <select value="" onchange={(event) => { if (event.currentTarget.value) draft.model = event.currentTarget.value; }}>
                <option value="">Select a model</option>
                {#each checking.models as model (model)}<option value={model}>{model}</option>{/each}
              </select>
            </label>
          {/if}
        {/if}
        <label>Model ID <input bind:value={draft.model} maxlength="240" required spellcheck="false" /></label>
        <details><summary>Inference settings</summary>{#if draft.endpoint.startsWith('http://')}<label>Thinking (llama.cpp-compatible, optional)<select bind:value={draft.thinking}><option value="">Server default</option><option value="off">Off · request fast final answer</option><option value="on">On · request reasoning</option></select></label><p class="muted">Sent as chat_template_kwargs.enable_thinking; support depends on the server and model. No change to Atomic Chat configuration.</p><label class="checkbox"><input type="checkbox" bind:checked={draft.reportUsage}/> Request token usage in SSE stream</label><p class="muted">Turn off if your gateway rejects stream_options.</p>{/if}<label>Timeout per request (seconds)<input type="number" min="30" max="1800" step="1" bind:value={draft.timeoutSeconds} required/></label></details>
 <label class="checkbox"><input type="checkbox" bind:checked={draft.enabled} /> Enable profile</label>
        <div class="actions">
          <button class="primary" type="submit">Save profile</button>
          {#if draft.id && !confirmRemoval}
            <button type="button" class="quiet" onclick={() => (confirmRemoval = true)}>Remove profile</button>
          {/if}
        </div>
        {#if confirmRemoval}
          <p>Remove the saved profile for <strong>{draft.name}</strong>?</p>
          <div class="actions">
            <button type="button" class="quiet" onclick={remove}>Remove</button>
            <button type="button" class="quiet" onclick={() => (confirmRemoval = false)}>Cancel</button>
          </div>
        {/if}
      </fieldset>
    </form>
  </section>
</div>

<style>
  fieldset { display: grid; gap: 12px; min-width: 0; border: 0; padding: 0; margin: 0; }
  select { min-width: 0; font: inherit; color: var(--ink); background: var(--surface); padding: 7px; border: 1px solid var(--border); border-radius: 6px; }
  fieldset > .quiet { justify-self: start; }
  .details { margin-bottom: 14px; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; }
  .profile-heading { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px; }
  .checkbox { display: flex; align-items: center; }
</style>
