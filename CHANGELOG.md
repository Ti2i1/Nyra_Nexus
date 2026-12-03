# Changelog

## Update 09.4 — Tool efficiency, provider fallback and debug export (source hotfix)

- Permit user-confirmed replacement of an existing debug report; write a complete temporary report before replacing the old file.
- Add `NYRA_TOOLS` batches of up to eight independent operations, with individual receipts, existing tool allowances, checkpointing and stop-on-error. Supply current task state, inbox and candidate file manifest automatically.
- Distinguish reported provider quota/rate limits, Windows CLI interruption, incomplete turns and stream errors without logging raw provider error text. Retry malformed local streams only within the configured retry allowance.
- In task mode, the existing continue-on-worker-failure option also permits switching an unavailable external-provider agent to an already approved local profile. Keep the logical agent, task IDs and existing candidate receipts. Pause that provider lane for the run; never retry the same Codex quota via another Codex profile. Without an approved fallback, preserve the draft/checkpoint.
- The original budget, project isolation, egress approvals and build/test gates remain unchanged. Actual provider availability, model usage of batches, native Windows dialog behavior and production SQLite checkpoint persistence require platform acceptance.

## Update 09.3 — Quiet Windows subprocesses (source hotfix)

- Route non-interactive Codex login and inference, Docker CLI, project Git and NVIDIA telemetry through a shared background command helper. Windows uses CREATE_NO_WINDOW and HideWindow; existing pipes, exit codes, environment and cancellation are preserved. Other platforms retain normal process behavior.
- Keep user-launched terminals and the existing desktop/core IPC unchanged. Add subprocess I/O, cancellation and Windows creation flag tests.

## Update 09.2 — Git project registry reliability (source hotfix)

- Increase the bounded timeout for local Git project initialization and root discovery from four to thirty seconds.
- Report Git timeouts, missing executables and process exit failures separately, retaining a bounded local stderr diagnostic.
- Preserve the existing Git environment isolation and all build test gates; add real Git registry subprocess and error classification tests.

## Update 09.1 — Codex login reliability (source hotfix)

- Cache confirmed ChatGPT CLI login for five minutes in memory, scoped to the executable and environment. Explicit discovery always refreshes.
- Retry transient login status process failures and timeouts once, without retrying paid inference. Distinguish auth failures, timeout, process exit and unknown status. Invalidate confirmation after failed CLI execution.
- Correlate sanitized login diagnostics with requests and allow explicit provider discovery sufficient IPC time. Existing candidate checkpoints remain compatible.

## Update 09 — Workspace autonomy and lead supervision (source candidate)

- Start empty registered folders without placeholder files; optional automatic workspace source selection and full initial task goal.
- Remove Codex broker read-only contradiction; offer actual Nyra candidate writes and delegation.
- Add revision-aware full-file writes, larger candidate and tool/task allowances, partial draft exports, lead retry/withdraw and one recovery review.
- Deduplicate unchanged provider health events.
- Optional experimental Docker command tool using an operator-selected installed Linux image, no host mounts, network off by default. Disposable command changes are not imported.
- See `docs/workspace-runtime.md` for limits and acceptance requirements.

## Update 08 — Settings, direct peer messages and Windows resources (source candidate)

- Local preferences with Auto/Minimum/Custom numeric controls, palette overrides, saved defaults, density, font/console sizing, reduced motion and preference import/export.
- Task-mode direct peer inboxes, `list_agents`, configurable message and runtime roster limits, persistent attribution and real communication edges.
- Filtered request-duration diagnostics, embedded Windows icon resources and optional verified Authenticode signing in the build.
- Windows build, true model runs and certificate-backed signing remain pending; no host command execution added. See `docs/settings-and-signing.md`.

## Update 07 — persistent task control plane (source candidate)

- Optional event-driven task queue: leads and workers delegate concrete assignments with dependencies, and ready work starts as provider slots become available. Dynamic worker cloning/retirement stays within the approved roster and budget.
- Record source-read, staged-edit, delegation and syntax-check receipts; reject unsupported completion claims, expose candidate diffs and repair actual Go/JSON syntax errors within the task allowance.
- Registry schema 5: persist candidate changes, task state and original request allowance; explicitly reauthorize and resume unfinished tasks after a stop/restart, if approved source and provider settings are unchanged.
- Task dependency graph, receipt inspector, checkpoint review and task-correlated diagnostics. No native command execution, runtime test verification, or unattended service. See `docs/task-engine-pilot.md`.

## 1.0 development

- Added the Windows desktop project registry, local provider profiles and schema 2 migration with rollback evidence.
- Consolidated the three-edition specification and introduced stable local application paths.

## 0.2.0 Operator console

- Added the local console, project setup, task controls, logs, model discovery and budgeted escalation flows.
- Added Linux and Windows launchers and a native portable build workflow. Linux retains the existing isolation boundary for development.
- Recorded the runtime decision and added tests for console authorization and managed worker lifecycle.

## 0.1.0 Research preview

First private source release under the Nyra_Nexus name.

- Persistent local worker with task dependencies, recovery, bounded retries and deterministic reference fixtures.
- Classic and exact-edit repair workflows, sandboxed checks, review gates and Git integration.
- Loopback and WSL2 NAT local transport, optional Codex CLI reviews and a native Windows/Linux llama.cpp hardware benchmark.
- Hybrid broker for operator-previewed Claude and Gemini requests, durable budget reservations, checked patch adoption and verified lesson retrieval.
- Research fixtures, independently audited local results and negative team, solo and mentor outcomes with machine-readable evidence.
- Installation, target-hardware notes, an automated Linux CI workflow and project policies.

The Python package and console names carry forward from development. Live provider authentication and billing, the target RTX 2060 Super and WSL2 deployment still require verification. [Verification record](docs/verification.md) · [Research](research/README.md)

### Unreleased team pilot (source candidate)

- Authenticated local model chat; editable 2–8-member teams with configurable lead/worker profiles, automatic suggested roles and bounded real-response handoffs.
- Dashboard collaboration graph, model-output consoles, run history, CPU/RAM and optional NVIDIA telemetry; explicit source proposal ZIP export and new Git project initialization.
- Source fixture tests only; native Windows launch/build, live-model tests, paid-provider verification, safe native execution and full release gates are pending. See `docs/local-team-pilot.md`.

## Update 03 — runtime reliability and approved read tools (source candidate)

- Preserve and optionally protect provider credentials with Windows DPAPI; test discovery using the saved key. Registry schema 4 migrates with backup.
- Stream local chat, capture first delta, finish reason and optional reported token usage; never treat truncated or reasoning-only output as a successful answer.
- Configure local thinking/usage options, timeout, 128–32768 team output tokens, 1–4 rounds, and 0–3 retry attempts per phase. Local retryable failures retry with a concise-answer prompt. No automatic external paid retries.
- Add normal folder projects without Git and a metadata-only Debug center with JSON export.
- Add experimental, explicitly approved Codex CLI mentor via installed standalone executable and existing ChatGPT login; native tool use is not certified and is not enabled by this adapter.
- Add operator-approved file snapshots and two model-requested tools (`list_files`, `read_file`), with bounded calls and tool traces. No arbitrary filesystem operations, shell, writes or automatic Git integration.
- Full native Windows acceptance is pending. See docs/local-team-pilot.md and IMPLEMENTATION_STATUS.md for evidence and limits.

## Update 04 — diagnostics and worker recovery (source candidate)

- Add a hard model-call budget guard and optional continuation after a local retryable worker failure. Report missing assignments to the lead and label the result `completed_with_errors`; partial runs are not exportable as complete source proposals. Authentication, permissions, cancellation and lead failures still stop the run.
- Extend the approved snapshot tools with literal case-insensitive search and line-range reads. No arbitrary filesystem operations, writes or shell.
- Correlate debug events with run/request IDs, ordered sequence numbers, HTTP response-header latency and start/finish metadata. Add live pause, filters, request inspection, visible event/failure/retry counts and a versioned metadata-only JSON report.
- Add an eight-request deterministic HTTP fixture reproducing the operator's 1024-token reasoning-only failure, retry, four worker contributions, snapshot search, and synthesis. No real model or native sandbox acceptance is claimed.

## Update 05 — adaptive scheduling and observable campaigns (source candidate)

- Allow a lead-only team and adaptive worker selection from the operator-approved pool. Unused workers remain idle. Independent provider lanes can overlap; configurable global/local slots, one local slot by default. Preserve sequential handoffs for single-lane teams. A malformed lead selection falls back to the approved pool.
- Optional continuous proposal cycles with per-cycle call caps, cancellation and exact-repeat detection; no overall cycle limit is available only for explicitly approved loopback HTTP profiles. External API/CLI campaigns require a finite number of cycles. No background service or resume after closing the core; no source writes or test execution.
- Add source catalog, reviewable source selection, larger read-only snapshots, actual source excerpts and explicit evidence labels. Do not equate model assertions with independently verified results.
- Add asynchronous local provider metadata checks, separate real inference counters, VRAM and active-call/request/output-rate charts, and concrete disabled-start reasons.
- Accept clean SSE EOF after an explicit valid terminal finish reason; still reject incomplete and length-truncated answers. Preserve diagnostic metrics for incomplete streams. Full native and live-model validation pending.

## Update 06 — co-leads and source-grounded candidate editing (source candidate)

- Allow multiple configurable co-leads. They plan independently within the provider-lane concurrency limits; the first lead integrates the result. Shared worker requests are deduplicated and unneeded workers stay idle.
- Automatically discover eligible files in a registered project and suggest a reviewable selection based on the goal. The core automatically supplies task-relevant snippets in candidate-edit mode. Model-requested tools run without individual user confirmations inside the approved snapshot.
- Add `stage_replace`, `stage_create` and `check_candidate` to an explicit single-cycle candidate mode. Edits use a current-file read receipt, unique exact-match replacement, revision checks and size/path validation. Only actual tool-produced edits may be exported. Valid completed candidates are materialized as changed files in a new local application-data folder; the registered project is not overwritten.
- Add measured read/edit/automatic-context counts, multi-lead graph nodes and trace events. Go/JSON syntax checks are not compilation or runtime test results. No general shell, native execution sandbox or automatic source integration is provided.
- See `docs/local-team-pilot.md` for limits and acceptance requirements.
