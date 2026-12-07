<script lang="ts">
  import { onDestroy, untrack, tick } from 'svelte';
  import {value} from './settings';
  import { desktop, type Provider, type ChatMessage, type ChatState } from './core';

  let { connected, active, requestedProvider }: { connected: boolean; active: boolean; requestedProvider: string } = $props();
  let providers = $state<Provider[]>([]);
  let providerId = $state('');
  let messages = $state<ChatMessage[]>([]);
  let draft = $state('');
  let maxTokens = $state<number | undefined>(value('chatTokens'));
  let busy = $state(false);
  let error = $state('');
  let job = $state<ChatState>();
  let scrollBox: HTMLDivElement | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let destroyed = false;
  let loadVersion = 0;
  const describe = (cause: unknown) => cause instanceof Error ? cause.message : String(cause);

  async function loadProviders(preferred: string) {
    const version = ++loadVersion;
    try {
      let all: Provider[] = [];
      let after = '';
      for (let i = 0; i < 20; i++) {
        const page = await desktop().Providers(after);
        all = all.concat(page);
        if (page.length < 50) break;
        after = page.at(-1)!.id;
      }
      if (destroyed || version !== loadVersion) return;
      providers = all.filter((p) => p.enabled && p.endpoint.startsWith("http://"));
      if (busy) return;
      const next = providers.some((p) => p.id === preferred) ? preferred : providers.some((p) => p.id === providerId) ? providerId : providers[0]?.id ?? '';
      if (next !== providerId) { providerId = next; messages = []; job = undefined; }
    } catch (cause) { if (!destroyed && version === loadVersion) error = describe(cause); }
  }
  $effect(() => {
    if (connected && active) {
      const preferred = requestedProvider;
      void untrack(() => loadProviders(preferred));
    }
  });

  async function bottom() { await tick(); if (scrollBox) scrollBox.scrollTop = scrollBox.scrollHeight; }
  async function poll(id: string) {
    if (destroyed) return;
    try {
      job = await desktop().ChatStatus(id);
      if (destroyed) return;
      if (job.status === 'running') { void bottom(); timer = setTimeout(() => void poll(id), value('chatPollMs')); return; }
      if (job.status === 'completed') messages = [...messages, {role: 'assistant', content: job.content}];
      else {
        draft = messages.at(-1)?.content ?? '';
        messages = messages.slice(0, -1);
        error = job.status === 'cancelled' ? 'Request cancelled. You can resend your message.' : job.error;
      }
      busy = false;
      void bottom();
    } catch (cause) { error = describe(cause); draft = messages.at(-1)?.content ?? ''; messages = messages.slice(0,-1); busy = false; }
  }
  async function send(event: SubmitEvent) {
    event.preventDefault();
    if (!connected || !providerId || busy || !draft.trim()) return;
    if (maxTokens === undefined || !Number.isInteger(maxTokens) || maxTokens < 1 || maxTokens > 32768) { error = 'Enter an output limit between 1 and 32768 tokens.'; return; }
    error = ''; busy = true; job = undefined;
    const text = draft.trim();
    messages = [...messages, { role: 'user', content: text }]; draft = '';
    void bottom();
    try {
      job = await desktop().StartChat({providerId, messages: $state.snapshot(messages), maxTokens});
      if (destroyed) { await desktop().CancelChat(job.id).catch(() => {}); return; }
      void poll(job.id);
    } catch (cause) { error = describe(cause); draft = text; messages = messages.slice(0,-1); busy = false; }
  }
  async function stop() {
    if (!job || !busy) return;
    try { await desktop().CancelChat(job.id); } catch (cause) { error = describe(cause); }
  }
  onDestroy(() => { destroyed = true; clearTimeout(timer); if (busy && job) void desktop().CancelChat(job.id).catch(() => {}); });
</script>

<div class="heading"><div><p class="eyebrow">MODEL PLAYGROUND</p><h1>Chat</h1></div><button class="quiet" disabled={busy} onclick={() => { messages = []; job = undefined; error = ''; draft = ''; maxTokens=value('chatTokens'); }}>New conversation</button></div>
<div class="chat-layout">
  <section class="chat-pane">
    <div class="chat-head"><div><strong>{providers.find(p => p.id === providerId)?.name ?? 'No enabled provider'}</strong><p class="muted">Direct model conversation · local endpoint only</p></div><span class="status-pill">{busy ? 'Generating…' : connected ? 'Ready to send' : 'Disconnected'}</span></div>
    <div class="chat-scroll" bind:this={scrollBox} aria-live="polite">
      {#if messages.length === 0}<div class="chat-empty"><div class="chat-symbol">N</div><h2>Start a conversation</h2><p>Choose an enabled provider and send a message. The response comes directly from your local model.</p></div>{/if}
      {#each messages as message}
        <article class:user={message.role === 'user'} class="message"><strong>{message.role === 'user' ? 'You' : 'Model'}</strong><div>{message.content}</div></article>
      {/each}
      {#if busy}{#if job?.content}<article class="message"><strong>Model · streaming</strong><div>{job.content}</div></article>{:else}<p class="muted" role="status">{job?.metrics?.reasoningBytes?`Model is reasoning · ${job.metrics.reasoningBytes} bytes received (not displayed)`:'Waiting for a final-answer token…'}</p>{/if}{/if}
    </div>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <form class="composer" onsubmit={send}>
      <label class="visually-hidden" for="chat-input">Message</label>
      <textarea id="chat-input" bind:value={draft} maxlength="12000" placeholder="Ask your local model…" rows="3" disabled={busy || !connected || !providerId}></textarea>
      <div class="composer-actions"><small class="muted">Text only · no file tools · session history · local gateways may forward requests</small>{#if busy}<button class="quiet" type="button" disabled={!job} onclick={stop}>Cancel</button>{:else}<button class="primary" type="submit" disabled={!connected || !providerId || !draft.trim()}>Send message ↑</button>{/if}</div>
    </form>
  </section>
  <section class="chat-inspector">
    <h2>Connection</h2>
    <label>Provider<select bind:value={providerId} disabled={busy} onchange={() => { messages = []; job = undefined; error = ''; }}><option value="">Select provider</option>{#each providers as p (p.id)}<option value={p.id}>{p.name}</option>{/each}</select></label>
    <p class="muted">{providers.find(p => p.id === providerId)?.model ?? 'Add and enable a provider first.'}</p>
    <button class="quiet" disabled={busy} onclick={()=>maxTokens=value('chatTokens')}>Use default output limit</button><label>Maximum output tokens<input type="number" min="1" max="32768" step="1" bind:value={maxTokens} disabled={busy} /></label>
    <hr/><h2>Last request</h2>
    <dl><dt>Status</dt><dd>{job?.status ?? 'Not sent'}</dd><dt>Duration</dt><dd>{job && job.status !== 'running' ? `${(job.durationMs / 1000).toFixed(1)} s` : '—'}</dd></dl>
    {#if job?.metrics}<dl><dt>Finish reason</dt><dd>{job.metrics.finishReason||'—'}</dd><dt>First delta</dt><dd>{job.metrics.hasFirstDelta?`${job.metrics.firstDeltaMs} ms`:'—'}</dd><dt>Output tokens</dt><dd>{job.metrics.usageReported?job.metrics.completionTokens:'Not reported'}</dd><dt>Reasoning bytes</dt><dd>{job.metrics.reasoningBytes||'—'}</dd></dl>{/if}<p class="muted">This is a direct model chat, not a coding agent. Tool execution remains disabled until its sandbox passes verification.</p>
  </section>
</div>
