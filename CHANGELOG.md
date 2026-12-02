# Changelog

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
