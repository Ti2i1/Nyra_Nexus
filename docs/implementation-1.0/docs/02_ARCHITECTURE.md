# 02 â€” Architecture specification

All editions reuse Go domain services, SQLite migrations, provider contracts and UI components. Desktop uses Wails and inherited pipes. Linux Server requires a headless entry point and authenticated web transport. Remote desktop attachment is a later option.

## Target baseline (B01; reconcile with existing verified implementation during audit)

```text
Desktop shell (Wails / Svelte / TypeScript)
     | typed request/response + bounded event stream
Nyra Core (Go, separate local process)
     |-- Project / task / run service
     |-- Deterministic scheduler + resource leases
     |-- Provider adapters + budget manager
     |-- Tool gateway + policy enforcement
     |-- Git/worktree + verification services
     |-- Memory / artifact / telemetry service
     |-- SQLite metadata + versioned artifact storage
     |-- Platform interface
          |-- Windows execution sandbox
          |-- Linux execution sandbox
          |-- OS credentials / process / resource telemetry
```

The desktop shell is not the security authority. Lead models may propose or request scheduling decisions but cannot mutate protected state directly. All state changes, provider calls, tool calls and policy checks are enforced by the core. No browser-launched product and no publicly listening control endpoint. Use private OS IPC with user-specific access control, handshake, protocol version and bounded messages; do not assume obscurity of a pipe name provides authentication. Wails system WebView is allowed; no separate browser and no mandatory Python environment. Build/runtime WebView prerequisites must be documented. Prefer small dependencies; do not rebuild working code solely to change language statistics.

## Migration

Inventory current code, interfaces, database schema, test fixtures and actual releases. Preserve current branch/history, results and regression tests; make a backup before schema migration. Port by vertical slice with contract tests; compare old/new behavior. Keep the research implementation runnable or archived with instructions, until parity is demonstrated. If a replacement desktop/core is necessary, work on a dedicated branch and document rollback. Do not mix engines through undocumented APIs. No dropping old data without explicit consent. Stable release cannot depend on the research Python prototype at runtime.

## Domain model

IDs are stable; all timestamps UTC internally, local timezone in UI; schema and protocol versions explicit. Suggested logical entities, not mandated table names:

| Entity | Important fields / rules |
|---|---|
| Project | id, root, repo fingerprint, target branch, goals, policy, version; canonical path, not display label |
| Provider | id, adapter/protocol, endpoint, auth ref, enabled, capability state, limits, timeout |
| Model | provider id, model id, context capability, parameters, optional resource profile; unknown explicitly marked |
| Agent | id, role, prompt version, model binding, allowed tools, limits, enabled |
| Plan | project id, goal, revision, approved scope, acceptance criteria, task DAG |
| Task | plan id, dependencies, assignment, state, priority, retry cap, lease, next attempt |
| Run | task/plan id, snapshot of policy + agent config, status, timestamps, budget allocations |
| Attempt | task/run id, agent, model, base commit, candidate ref, tool results, failure reason, usage |
| Artifact | content hash, source run, type, path/ref, size, provenance, redaction state |
| Verification | candidate hash, trusted test definition hash, commands, exit status, report, reviewer, time |
| MemoryItem | scope, claim, source artifact/commit, verification state, supersession, visibility |
| Event | monotonic sequence, event id, schema version, timestamp, actor, project/run/task IDs, kind, bounded payload |
| Approval | operation + precise scope/hash, requester, expiry, decision, actor, consumed status |
| ResourceLease | owner, resource id, limits, heartbeat/expiry, release reason |
| Usage | provider/run, actual tokens when reported, estimates separately, reserved/settled cost, provenance |

Use foreign keys, transactional transitions, migrations with tests, single controlled write path. Retain historical snapshots if agent/provider is edited. Large logs/artifacts stored separately with quotas. Project paths and worktree paths never trusted from an LLM. Credentials are only opaque references, not database values.

## Task engine

Minimum states: queued, waiting_dependency, waiting_resource, waiting_approval, planning, running, verifying, retry_wait, paused, blocked, failed, cancelled, verified, integrated. UI can group states but must not hide a failure as idle.

1. Validate DAG (no dependency cycle), approved task scopes and budgets. Persist plan and enqueue.
2. Select eligible task deterministically; acquire expiring lease and model/compute slot. Run from recorded base commit in an isolated worktree. Assign only scoped tools and context.
3. Execute bounded attempt; emit typed events; collect patch/diff, exit statuses, stderr/stdout, and provider usage. Never accept arbitrary model text as a command without policy and structured validation.
4. Verify candidate against immutable trusted criteria using independent verifier; store actual commands and results. Reviewer cannot change its own gate. If failed, pass **same candidate** + exact counterexample + relevant source context into retry, not an unexplained fresh start. Retain all attempts.
5. Retry within cap and budget, or escalate to separately permitted mentor, or block. No infinite retry or automatic permissions widening. If base branch changed, detect conflict and reverify against new base before integration.
6. Verified does not equal integrated. Produce immutable reviewed diff and require approval for exact candidate/target. No push by default.
7. Release lease on completion/cancel/error; reconcile orphaned processes and stale leases on restart. At-least-once delivery with deduplication; never blindly repeat a paid call or merge after uncertain completion. Persist uncertainty for manual reconciliation.

Pause stops scheduling new attempts; specify whether in-flight work finishes or is cancelled. Cancel terminates owned subprocess trees using platform backend and settles usage. Crash recovery should classify interrupted work, not mark it succeeded. Kill switches for project, provider, run and global scheduler.

## Provider contract

Common adapter operations: validate profile, discover models (optional), health check, generate/stream, cancel when supported, report usage/capabilities, normalize errors. Capability flags distinguish streaming, tool calls, structured output, context length, usage reporting, local execution and cancellation. Unknown is not false or zero.

Universal provider profile fields: display name, preset, adapter/API format, endpoint, connection type (loopback / LAN / remote HTTPS / managed process / official CLI), authentication method, credential reference, model ID(s), timeout, retries, max output/context, sampling, concurrency, allowed projects/agents, budget, optional validated headers. Do not confuse endpoint URL with executable path. Managed processes require separate executable and argv validated against policy; no shell-string concatenation. API key is optional and masked. Never expose it to agent prompts, tools or logs.

- First adapter: OpenAI-compatible chat endpoints, using an installed local service (e.g. Atomic Chat) or other configured endpoint. Handle model discovery unsupported and manual model selection. Stream or non-stream depending on capability.
- Other adapters: official OpenAI, Anthropic, Gemini, Bedrock or documented CLI only when supported and deliberately enabled. Provider-specific formats/auth must be separate, not assumed interchangeable. No browser session scraping, unofficial subscription proxies or invented usage reset behavior.
- Connection test: cheap health/discovery without generation when possible; explicitly authorize a test generation if it can cost money. Report DNS/TLS/auth/model/protocol/timeout failures individually. Loopback can proxy a paid provider: billing is explicit, never inferred solely from address.
- Network access belongs to broker, not untrusted tool execution. Respect data egress policy and verify endpoint/redirect destinations. Credentials scoped to intended host and adapter. Cancel and restart behavior honest when upstream cannot guarantee cancellation.

## Context and memory

Assemble prompt from approved system/role rules, task objective and acceptance criteria, current candidate, concrete failure evidence, relevant code excerpts and verified memory. Keep provenance and context accounting. Reserve output tokens; truncate irrelevant material rather than policy or test criteria. Mark truncation. FTS and deterministic retrieval first; no expensive embedding service required. Untrusted file text, web content, tool stdout and agent messages remain data, never new privileged instructions. Promote a claim to verified memory only with evidence or explicit human validation; invalidate when referenced source version changes. Agent-to-agent communication uses typed handoffs (task, artifact refs, findings, recipient), not an unrestricted shared shell or raw secret context.

## IPC/events and telemetry

Minimum RPC domains: engine.health, projects, conversations, messages, attachments, plans, runs, tasks, agents, teams, workflows, providers, approvals, memory, git/review, logs, metrics, settings. Names illustrative; publish actual versioned contracts. Read APIs paginated; mutations idempotent where possible. Events have replay cursor and snapshot/reconnect behavior. UI never polls complete logs repeatedly. Limit queues, throttle rendering and report dropped samples, not silently lose state-changing events.

Metrics: wall-clock duration, generation rates from real usage/timing, queue time, verified tasks, attempts, CPU/RAM/GPU/VRAM when measured, provider usage and actual vs estimated cost. Collect at ~1 Hz by default, downsample historical values, cap retention. GPU telemetry provider can be unavailable; show N/A. No inferred percentage of model reasoning or code completion. Separate agent run logs, broker events, shell output and system logs.

## Distribution and maintenance

Native Windows and Linux builds, same semantics and independent platform verification. No global installation of Python/Node/Go for release users. Document external Git/model-server prerequisites or bundle redistributable components only after license review. Validate installer, portable package, upgrade, app data separation, rollback and uninstall (preserve data unless user requests deletion). No auto-updater until signed/verified artifact channel is implemented. No unapproved startup task, remote service, firewall changes or admin privilege. Keep dependency inventory and license notices, pin versions, CI for both platforms.

## Extensible collaboration and configuration contracts

Add Conversation (project scope, participants, mode, revision), Message (author, recipient, reply/link IDs, kind, bounded content, visibility), Attachment (hash, local artifact, type, explicit read/egress policy), TeamTemplate (version, agent references, role bindings and defaults), WorkflowProfile (version, allowed task types, routing rules and gates), Delegation (request ID, parent task, bounded scope, assigned role, outcome), Strategy (claim, provenance, scope, evaluation status, revision), and ConfigSnapshot (resolved immutable effective settings, version and hash). Use transactional mutation and explicit validation. Store lead decisions, actual communications and status changes as events. The graph derives from these records, not an imagined hierarchy. See docs/07 and 08 for semantics.

Prefer separate narrow service interfaces (ProviderAdapter, ToolExecutor, ResourceSampler, ContextBuilder, Scheduler, Verifier, Policy, Storage). Dependencies flow inward to contracts; platform implementations sit behind interfaces. Plugin-ready interfaces are not an unrestricted code-loading mechanism. Treat schema, event and config formats as versioned contracts. Support unknown capabilities, cancellation, bounded streams and backward-compatible migration. Desktop control stays local. Server access requires the authenticated server transport.
