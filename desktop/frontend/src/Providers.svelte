<script lang="ts">
  import { untrack } from 'svelte';
  import { desktop, type Provider, type ProviderCheck } from './core';

  let { connected }: { connected: boolean } = $props();
  const empty = (): Provider => ({ id: '', name: '', endpoint: '', model: '', enabled: false });
  let profiles = $state<Provider[]>([]);
  let more = $state(false);
  let draft = $state(empty());
  let checking = $state<ProviderCheck>();
  let busy = $state(false);
  let error = $state('');
  let confirmRemoval = $state(false);

  function edit(profile = empty(), copy = false) {
    draft = copy ? { ...profile, id: '', name: '', enabled: false } : { ...profile };
    checking = undefined;
    confirmRemoval = false;
    error = '';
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
      const saved = await desktop().SaveProvider(draft);
      edit(saved);
      await load();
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
      checking = await desktop().CheckProvider(draft.endpoint);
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

<div class="project-layout">
  <section>
    <h2>Local provider profiles</h2>
    {#if profiles.length}
      <ol>
        {#each profiles as profile (profile.id)}
          <li>
            <div class="profile-heading">
              <strong>{profile.name}</strong>
              <span class="muted">{profile.enabled ? 'Enabled' : 'Disabled'}</span>
            </div>
            <code>{profile.endpoint}</code>
            <span>{profile.model}</span>
            <div class="actions">
              <button class="quiet" disabled={!connected || busy} onclick={() => edit(profile)}>Edit</button>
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
    <h2>{draft.id ? 'Edit profile' : 'New local profile'}</h2>
    <p class="muted details">OpenAI-compatible HTTP on loopback. Model discovery sends a GET request to the configured endpoint.</p>
    <form onsubmit={save}>
      <fieldset disabled={!connected || busy}>
        <label>Profile name <input bind:value={draft.name} maxlength="90" required /></label>
        <label>Base URL
          <input bind:value={draft.endpoint} oninput={() => (checking = undefined)}
            placeholder="http://127.0.0.1:8080/v1" maxlength="300" required spellcheck="false" />
        </label>
        <button class="quiet" type="button" disabled={!draft.endpoint} onclick={discover}>Discover models</button>
        {#if checking}
          <p role="status">{checking.models.length} models reported · {checking.durationMs} ms</p>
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
