# 05 — Acceptance and evidence

Test and record each edition independently. Windows acceptance includes double-click launch without development tools. Server acceptance includes headless install, authentication, systemd restart and safe network defaults. Measure ordinary UI response against 100 ms and record the full process tree. The 150 ms stress target below applies to ten active streams.

All target values are selected engineering budgets, not measured current performance. Measure baseline and report shortfalls. Report exact machine, OS, commit, configuration, commands, test counts, durations and failures. CI and screenshots alone do not prove functional or sandbox correctness.

## Release gates

| ID | Gate | Evidence |
|---|---|---|
| A01 | Desktop launch | Fresh Windows and Linux test environment; own window, no separate Python/browser launch, prerequisites documented; actual package launches. |
| A02 | Engine lifecycle | Connect, disconnect/reconnect, pause, background/exit, crash recovery; no duplicate run or merge. |
| A03 | Local inference | Actual configured local model returns real output; model ID, rate, errors and usage shown honestly. No mock substituted. |
| A04 | Provider manager | Add/edit/test/disable/duplicate/delete, invalid address/model/auth, no secret exposure, unknown usage handled. |
| A05 | Project integrity | Open/create repo, preserve dirty original, isolate candidate, show diff, approval binds integration, unauthorized push rejected. |
| A06 | Multi-agent workflow | At least two distinct roles using real local model calls plus independent verification. Ordered handoffs, role policies, retry or blocker and persisted attempts. One task reaches verified through genuine model work, not developer-prewritten answer. |
| A07 | Failure/retry | Controlled failed candidate, exact retained candidate + counterexample used on retry, no false verified, budget exhausted -> blocked. |
| A08 | Live UI | Actual node/edge events, miniature terminal output, resource charts, timestamps, state changes; offline/empty/missing metrics honest. |
| A09 | Memory | Store with provenance, search, distinguish verified/unverified, recover after restart, redact/export safely. |
| A10 | Native sandbox | Per-platform negative tests in security spec; all pass for supported execution backend. Unavailable platforms block execution. |
| A11 | Budget controls | Mock deterministic concurrency/uncertain-cost tests plus live local call; no paid call without consent; external adapter evidence separate. |
| A12 | Distribution | Reproducible CI build and actual package smoke tests, checksums, license notices, upgrade and rollback; platform gaps disclosed. |
| A13 | UI quality | Actual screenshots at target dimensions; focus, resize, DPI, legibility, empty/error states; no ornamental Arctic landscape. |
| A14 | Performance | Full app process tree measured on reference hardware or explicitly identified substitute, separate inference and tool processes. |

## Performance budgets (B, engineering targets)

- Desktop + core + WebView, idle with typical open project: target <=250 MiB RSS/private working set as appropriate to OS, stretch <=150 MiB. Record per-process metrics and total; OS definitions differ, no comparison of unlike numbers without note.
- Idle CPU: target <1% of whole-machine capacity over 60s after warm-up, without active inference/build. State denominator and sampling method.
- Warm launch to responsive UI: target <=3s; cold <=5s on reference machine with prerequisites installed, no model startup included.
- UI under 10 active agent event streams: p95 input-to-visible-response target <150ms, no unbounded memory growth; use synthetic stress separately from real workflow data.
- Telemetry ~1Hz, bounded retention; log streaming batching/virtualization. Test 60-minute simulated event workload and at least one real run; document disk and memory growth.
- Baseline local generation tokens/s and end-to-end verified task/time before and after orchestration overhead. No arbitrary claim that agent count improves productivity. Track prompt processing and generation separately when provider reports it.

These are budgets, not reasons to hide data or omit required safety features. If missed, give measured causes and a prioritized remediation plan; request approval for revised thresholds rather than silently relaxing.

## Benchmark protocol

Use a disposable local repo, known starting hash, versioned trusted criteria outside agent write scope, task and resource budgets, recorded model/quantization/context/provider config. Compare single-agent baseline and coordinated roles on same tasks if time/resources allow; disclose unequal budgets and nondeterminism. Use independent tests, not only agent-created tests. No benchmark-specific hardcoded answers. If cloud cannot access user hardware, ship a local test script plus precise instructions; mark not run until user result arrives.

## Evidence record template

```
Milestone / commit / branch:
Specification revision and approved decisions:
OS / hardware / runtime / model:
Commands and exact results:
Gate IDs passed / failed / unavailable / not run:
Real vs mocked tests:
Artifacts, screenshots, diff and logs (redacted):
Resource measurements and limitations:
Outstanding security risks, blockers and assumptions:
Migration / rollback:
Next eligible milestone / exact continuation task:
```

## Additional V1 gates (not optional)

| ID | Gate | Evidence |
|---|---|---|
| A15 | Chat | Team and individual addressing, scoped attachments, persistent conversation, linked plan/run, no implicit execution, approval flow and side-by-side dashboard layout. |
| A16 | Lead coordination | Actual lead proposes/delegates tasks; core validates scope, role, DAG, caps; local worker acts independently, requests help; denied escalation/privilege and repeated handoff tests; recorded events. Real local lead acceptable for live test; optional external live evidence distinct. |
| A17 | Customization | Create/clone/edit reusable agents, teams, workflow profiles; validate routing and overrides; export/import with no credentials, preview and schema migration, immutable active-run snapshot; local-only and hybrid presets work as appropriate. |
| A18 | Learning | Store a failed candidate, verified correction and strategy proposal with provenance, reuse only when allowed, test invalidation/rollback and cross-project denial; no auto-modification of permissions or live weights. |
| A19 | Continuity | Existing checkout/history/user files preserved, actual migration/rollback tested, durable implementation status, local pilot instructions and clean patch applicability when feasible. |

Gate status vocabulary: PASS (specific evidence), FAIL (executed, failed), BLOCKED (missing prerequisite or unsafe), NOT RUN (not executed), PARTIAL (subchecks incomplete). Mock tests may pass contract subchecks but never substitute for real inference, native isolation or live UI. Mandatory gate failure prevents V1 release, not independent development. External paid live checks require authorization; an adapter not live-verified must be labeled as such. A local-only installation must function without external credentials.
