# Update 07 — task control plane

## Start a real local pilot

1. Open a small disposable folder project. Create `example.go` containing `package demo` and `const Value = 1` on separate lines.
2. Start Atomic Chat and verify the provider and model with a real short chat. Use the existing saved credential.
3. Create or edit a team. Turn on **Task engine (dynamic delegation & saved checkpoints)**, select one or two leads and one or more approved worker profiles. One local slot is recommended on a single GPU. Task mode enables candidate editing and source evidence, and disables the old continuous proposal cycles.
4. Start with 6–8 tasks, 4–6 tools per assignment, 1–2 local retries, and 4096–8192 output tokens. Select and approve `example.go`. Approve the actual destinations (loopback gateways may forward). CLI/cloud usage is optional, not needed for this pilot.
5. Goal: `Change the constant Value in example.go from 1 to 2. Read the actual file; use stage_replace to create a candidate. Check candidate syntax. Delegate only if it helps. Do not claim runtime tests passed.`
6. Inspect **Task control plane**: tasks, dependencies, per-task receipt counts, actual candidate edits, static checks, tool requests and provider activity. A task without the required receipts is blocked; a model claiming success cannot create a test receipt. A lead may work alone.
7. On success inspect the changed-file folder or export the proposal. The original source must remain unchanged. Candidate syntax checks are not a build or runtime test.
8. For recovery, start a separate small run and stop it after an edit, before all assignments finish. Wait for the run to stop; close/reopen Nyra. Select the historical run and **Review saved checkpoint…**. Reapprove the displayed destinations and source paths. Resume unfinished tasks. The previous request count is included in the original allowance. If the approved source or a provider profile changed, start a new run instead. Checkpoint retention follows the existing 30-run history.
9. Export a debug report if the run fails. Include the run/task ID and the relevant UI screenshot. The metadata export is not the persisted candidate or full chat log.

## Tool contracts

The model may request one `NYRA_TOOL` JSON object per response. Existing source and staged-edit tools remain. `candidate_diff` returns the actual candidate difference and SHA-256; `list_tasks` returns the task ledger. `delegate_task` accepts an approved zero-based agent index, task kind (plan/inspect/edit/verify), objective, acceptance criterion and earlier task IDs as dependencies. `spawn_worker` clones an already approved profile into an unused runtime identity; `retire_worker` retires only an idle non-lead without unfinished tasks. Runtime workers are scoped to this run, not permanent new provider profiles. No new credentials, provider endpoints or permissions are granted by the model.

The queue starts dependency-ready assignments without a round barrier. A single agent cannot work on multiple tasks simultaneously. A failed dependency blocks dependents. Task receipts measure real actions, not correctness of the requested feature. Static Go/JSON parsing can request up to two repairs subject to the same budget. No model-supplied shell command or generated code is executed.

## Storage and current limits

Registry schema 5 migrates using the existing backup procedure. Checkpoints include selected paths, the approved-source content fingerprint, provider metadata, goal/context, task records and draft changed text. They do not include a provider credential field. Do not select secrets or paste credentials into goals/custom prompts; the source catalog is not a guaranteed secret filter. SQLite data is local, not universally encrypted. Resume requires fresh approval; it rejects changed source in the approved subset and changed provider metadata. Completed tasks are not replayed; unfinished tasks may be retried. The task/request allowance remains bounded across resume. The checkpoint is consumed transactionally when resumed. Candidate source paths are checked and writes remain confined to a new local data folder; no original-project writes or automatic Git promotion.

Up to eight runtime agent identities (including retired workers), 16 tasks, bounded tools and request allowance. The previous 20 KiB changed-text cap and approved snapshot limits remain. Existing round-based teams remain compatible; task mode is opt-in for saved teams. No automatic leader replacement, arbitrary host command execution, verified runtime tests, persistent cross-project strategy memory, full model router or background service. Continuous legacy proposals and the new task mode are separate modes.

## Validation

The provided Windows build script runs the actual project's frontend check/build, full Go test suite and Windows launch smoke test before replacing the executable. In the preparation environment 74 named internal test groups passed with Linux Go 1.23.2 and race detector, using a temporary local adapter to the system SQLite library (not the production modernc driver). The new tests cover registry reopen/resume, stale-source rejection, approval, budget preservation, parallel task dispatch, dynamic worker lifecycle, fabricated completion rejection and real syntax repair. HTTP responses are deterministic fixtures, not real models. Strict TypeScript checks of extracted component scripts against temporary declarations passed. The full Go 1.25 toolchain could not be downloaded, and Svelte dependencies were unavailable; the actual Windows build and live model tests remain pending.
