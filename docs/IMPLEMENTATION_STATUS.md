# Nyra_Nexus 1.0 implementation status

Updated 2026-12-02. Blueprint revision 1.0 lives in [implementation-1.0](implementation-1.0/START_HERE.md). The separately supplied Masterplan is a consolidated view of the same handoff. The reference JPEG stays with the original private handoff. The source palette and CSS seed are tracked.

## M00 · Baseline

The existing checkout is the Ti2i1/Nyra_Nexus repository. Its clean starting commit was `79c50809829e1d707ed1896eb6ca464464e46c37` on `main`. All 1.0 changes are on the local `development` branch created at that commit. The initial commits, proprietary license and pinned results under `research/results` remain intact.

| Area | Observed baseline |
| --- | --- |
| Entry points | `python -m nexus` and `python -m nexus.console --no-browser`. Portable launcher dispatches Python modules. |
| Desktop | Browser-based local UI served by `nexus/console.py`. Session capability, Host and Origin checks exist. There is no system-WebView shell or private desktop-to-core channel in this revision. |
| Persistence | `nexus/desktop.py` stores the operator's project registry in `projects.json` and owns child lifecycles. The worker stores tasks, leases and journal events in per-project SQLite. |
| Execution and Git | Linux preflight, worktrees, scoped changes, independent tests and prepared-commit recovery exist. Legacy verified integration advances an internal ref. Native Windows workers are gated off. Porting the workflow must keep those protections and introduce operator binding for the 1.0 target-branch integration. |
| Inference | Local OpenAI-compatible and llama.cpp support in the worker. Separate Claude, Gemini and Codex paths, with bounded hybrid accounting. No response was obtained on TCP port 1337 in the Windows baseline. |
| Collaboration | Task dependencies, role model overrides, hybrid handoffs, verified lessons and retry fixtures exist. Versioned configurable agents/teams and persistent central chat are absent. |
| Observability | Browser views expose worker logs, task history, diffs, and telemetry. A desktop Dashboard/Chat split, live communication graph and per-agent terminals are absent. |
| Distribution | Existing Linux source CI and Windows/Linux PyInstaller package workflow. Packaging does not change the browser-based UI. |

### Baseline evidence

- `python3 -m unittest discover -s tests -v` on Windows hit the Microsoft Store alias. `py -3.13 -m unittest discover -s tests -v` ran 11 discovered entries with 8 errors. Six Linux worker test modules could not import `fcntl`, and two console tests attempted Linux-only demo operations. The three Windows console, API and instance-lock checks passed.
- Running the full suite directly from the Windows-mounted checkout in WSL2 hit the existing Linux-filesystem guard. Repeating `python3 -m unittest discover -s tests -v` in a fresh Linux-filesystem archive of the base revision ran 48 tests with 2 failures and 14 errors. The worker preflight rejected active Windows executable interop, including in the console workflow and sandbox checks. `python3 -m nexus demo .nexus-demo/check` in a separate fresh Linux-filesystem archive hit the same interop guard.
- Existing research records describe prior environments and study revisions. They do not establish current native Windows isolation, model availability or new release performance.

### Decisions and continuation

Use the Go/Wails/Svelte baseline for the native control plane, in this repository. Preserve the Python CLI, browser console, research runtime and per-project state through parity testing. Keep new state isolated from the legacy registry and journals until a tested migration or import is available. The blueprint's reference to a prior private-pipe desktop does not match the starting commit.

## M01 · Native foundation

The desktop shell, separate pipe core and SQLite registry are implemented under `desktop/`. The core has a protocol handshake, bounded frames, a registry lock and named project/event operations. Registration validates a local Git root without editing the repository. Project insertion and its event commit together. The native registry lives separately from legacy project and task state, with schema version 1. Rollback uses the existing console and data path. See [native desktop](native-desktop.md) for builds and smoke checks.

- PASS · Frontend installation with a lockfile, `npm run check` (0 errors, 0 warnings), `npm run build` on Windows with Node 26.13.0.
- PASS · `go test -tags production -v ./...` on Windows with Go 1.25.14. The tests cover the registry lock, real Git root registration and duplicate handling, future-schema rejection, IPC checks and replay after a forced child-process crash.
- PASS · `go build -tags production -ldflags "-H windowsgui" -o dist/Nyra_Nexus.exe .`. The built executable opened its own Windows WebView2 window. An operator-created disposable repository was registered through the UI. Its persisted event was displayed after using **Reconnect core**. The local screenshot is `desktop/dist/windows-m01-dashboard.jpg`.
- Linux desktop build and launch are BLOCKED locally by the missing Linux GTK/WebKit development toolchain. The Windows/Linux build workflow has been added and has not run.
- A01/A02/A19 remain PARTIAL. The native core is restricted to registry work, with no task execution, and the original workflow remains in the legacy app. Legacy registry import, upgrade tests, fresh package launches and native execution still require evidence. A03–A18 are not accepted.

Next: continue with the M02 local provider and project configuration surfaces independently of the sandbox gate. For real workflow verification use a native Linux test host or an Ubuntu WSL environment already configured according to [WSL2 prerequisites](wsl2.md). Native Windows execution requires an independently validated isolation backend.

## M02 · Local provider configuration

The desktop now has a persistent provider editor with add, edit, duplicate, enable, disable and remove. It supports manually entered model IDs and explicit OpenAI-compatible loopback discovery. The core normalizes loopback addresses, rejects remote and credential-bearing URLs, enforces a response limit and timeout, and refuses redirects. The editor sends no project context. Native task generation and scheduling remain gated.

SQLite schema 2 adds provider profiles. The 1-to-2 upgrade first snapshots schema 1 under `backups/`, then applies the migration transactionally. A test opens the pre-upgrade backup and reads its original project. Legacy state remains separately usable. [Backup and rollback](native-desktop.md#data-and-rollback)

Windows validation with Go 1.25.14 and Node 26.13.0 passed `go test -tags production -v ./...`, `npm run check` and `npm run build`. The real Git and SQLite tests use disposable state. Provider contract tests use loopback fixtures, covering actual GET behavior, malformed and oversized responses, credential-bearing input, redirects and stale saves, with no live model generation.

The Windows production-tag executable `desktop/dist/Nyra_Nexus-m02.exe` was built and launched against the M01 disposable registry. The original project and event were shown after schema 2 migration, and a schema 1 backup was present on disk. A manually started local HTTP fixture returned a model ID to the native provider editor. The resulting saved and disabled profile is captured in `desktop/dist/windows-m02-provider.jpg`. The fixture is labeled as a mock. The Windows executable's SHA-256 is `7311b38fd2a9bc4bfb61802b40a65925dc91037354eecce8db1d6f9a54162bfa`.

- PASS · Rollback with the previous Windows core. A copy of the pre-upgrade backup was placed in a fresh directory as `registry.sqlite3`. The M01 executable's pipe handshake returned schema 1 and replayed the original project and event. The separate schema 2 registry still held the disabled provider profile. The original untracked file in the disposable Git repository retained its bytes.
- PASS · Go core and pipe tests in Ubuntu WSL2. Cross-compiled `./internal/core` and `./internal/peer` with `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c` and executed both test binaries with `-test.v` on the WSL Linux filesystem. The first run exposed four tests using fixture directories that failed the Unix privacy check. The fixtures now use private state subdirectories, and the complete rerun passed. This run covers registry, protocol and loopback discovery. It does not validate the native Linux GUI or isolation backend.

## Release gate inventory

| Gate | State | Evidence or open requirement |
| --- | --- | --- |
| A01 | PARTIAL | Windows executable opened in its own window. Fresh package and Linux desktop launches pending. |
| A02 | PARTIAL | Pipe handshake, reconnect, single core per registry and crash replay under test. Task pause and background lifecycle pending. |
| A03 | NOT RUN | No live local generation evidence. |
| A04 | PARTIAL | Loopback HTTP profiles and metadata checks. Credential store and other adapters pending. |
| A05 | PARTIAL | Read-only registration of a dirty Git root. Native candidate/target approval and isolation pending. |
| A06 | BLOCKED | No validated native worker and no observed live local model endpoint on the checked port. |
| A07 | BLOCKED | Earlier retry fixtures retained. Current WSL preflight refuses worker execution. |
| A08 | PARTIAL | Actual project events and core status. Graph, logs and telemetry UI pending. |
| A09 | NOT RUN | Legacy research and lessons retained. Native memory pending. |
| A10 | BLOCKED | Existing Linux guard rejects Windows executable interop in this WSL environment. Native Windows isolation pending. |
| A11 | NOT RUN | Native generation and accounting pending. |
| A12 | PARTIAL | Windows development executable built. CI workflows, installers and Linux desktop artifacts unverified. |
| A13 | PARTIAL | Actual Windows Dashboard screenshot, light/dark theme controls. Required screen and DPI coverage pending. |
| A14 | PARTIAL | One idle Windows point sample. Startup, sustained CPU/latency, storage and inference measurement pending. |
| A15 | NOT RUN | Persistent Chat, attachments and plan linkage pending. |
| A16 | BLOCKED | Native lead, task scope and independently verified delegation pending a usable execution path. |
| A17 | PARTIAL | Reusable native provider profiles. Agents, teams, workflows and interchange pending. |
| A18 | NOT RUN | Native evidence and strategy store pending. |
| A19 | PARTIAL | History preserved, status tracked, schema 2 upgrade and rollback to the M01 core exercised. Legacy registry import and full pilot pending. |

### Windows resource observation

The test host reported an Intel Core i7-5820K, 68,617,482,240 bytes of physical RAM and an NVIDIA RTX 2060 SUPER. One point sample of the M01 desktop with a registered fixture had **91.6 MiB private working set** in the sum of the application, core and six WebView2 processes. Source was `Win32_PerfFormattedData_PerfProc_Process.WorkingSetPrivate`, with process membership derived by parent process ID. This sample excludes inference and tools. Sustained idle CPU, startup, concurrent event load and local inference throughput were not sampled.

### Exact continuation

Implement native project branch/status and editable team/plan snapshots before connecting a worker. Use versioned app-owned state and preserve the original repo, process boundaries and prepared-commit recovery. Add operator approval bound to the exact candidate and target. Exercise the existing fixtures on native Linux or on a WSL2 instance that passes the documented preflight. Use the existing inventory fixture and a confirmed local provider for the live pilot. The next UI slices are scoped Chat, then real worker and telemetry events as their data sources become available.

## Consolidated order · edition layout and Windows staging

The current edition contract is recorded in the canonical specification. Windows builds go to `releases/windows/Nyra_Nexus.exe` with a local manifest. The Linux Server and Linux Desktop directories reserve their respective installation artifacts. The existing Go module stays in `desktop/` until the headless entry point needs shared package visibility. The Python research implementation retains its historical locations and package interfaces.

Windows development build 6be0e7e passed frontend type checking, production bundling, the Go tests and the launch smoke test. The smoke used a fresh registry and a PATH restricted to Windows System32. It observed the main window and SQLite file, verified that a second launch exited successfully, then closed the original window normally. The stable artifact and exact SHA-256 are in releases/windows/build.json. This host has WebView2 installed. Clean-machine installation and background operation remain open.

On the Linux filesystem in Ubuntu WSL2, the legacy Python suite ran 48 tests with two failures and fourteen errors. The fresh demo stopped at the Windows executable interop guard. TCP probes on the four configured discovery ports (8080, 1337, 11434 and 1234) found no listener. Native Windows containment and a real local multi-agent workflow remain open. Linux Server and Linux Desktop packaging and launch also require further work.

## Focused provider-to-chat candidate (prepared against 16cb644; pending native acceptance)

- Authenticated loopback discovery and direct text-only `POST /v1/chat/completions` are implemented in source. HTTP 401/403 is reported without exposing response bodies. Redirects and external endpoints remain forbidden. No schema migration is necessary.
- Optional Bearer credentials are held only in core memory, tied to the exact saved endpoint, never returned by the profile list. Restart/reconnect clears them. Editing an endpoint or removing a profile invalidates its key. OS-backed credential persistence remains open.
- Generation runs outside the sequential pipe dispatcher, with a single bounded in-flight request, a five-minute deadline, cancellation and status polling. Conversation history remains in the UI session; no tool calls, agent execution or file transfer. Non-streaming completion only. The model chat and small Arctic Bloom UI adjustments are a focused product slice, not the completed workspace.
- Standalone standard-library transport tests (Go 1.23.2, named files `inference.go inference_test.go`): five test groups passed using local HTTP fixtures. These are not live-model tests. Full Go 1.25, SQLite/pipe tests, Wails build, Svelte checks, Windows launch and Atomic Chat end-to-end validation are pending; the preparation environment could not fetch its required toolchain/dependencies.
- Acceptance: on Windows build the committed candidate using `scripts/build-windows.ps1`, edit the existing local profile and enter the operator's own local API key, test discovery, save, open chat, receive a real answer, send a follow-up, cancel a long generation, switch pages during generation and confirm the registry still responds. Do not mark the real model gate passed until these tests succeed. Native agent isolation remains unavailable and all previous gates stay in force.


## Team collaboration pilot candidate — source update 02

This update includes the previous local-chat candidate. Its scope is an end-to-end **text collaboration and file-proposal pilot**, not native autonomous coding execution. It does not supersede the full product order.

- Schema 3 adds saved teams and bounded run snapshots. Agents have names, provider/model, preferred role and custom instructions. Default is one lead plus four workers; 2–8 total, 1–2 worker rounds, one active model call. The lead supplies a plan, workers choose/refine roles and receive actual excerpts of preceding outputs; the lead synthesizes. The deterministic core limits all calls and records the actual handoffs. No model can change permissions, destinations, budgets or run schedule. This is not a dynamic task DAG or unrestricted agent delegation.
- Local HTTP profiles support authenticated discovery, direct chat and team calls. Team-only remote adapters target fixed HTTPS destinations for OpenAI Responses, xAI Responses, Claude Messages and Gemini OpenAI compatibility; no arbitrary remote endpoints, ambient proxy, redirects or CLI authentication. The operator explicitly approves each bounded run and the shown destinations, including possible local forwarding; remote prices/actual token accounting are not available. No paid calls were made. API keys are session-only. OpenAI API keys are distinct from Codex subscriptions. Model capability/availability may vary.
- New Git project creation is an explicit user action and accepts only a nonexistent directory with an existing parent. Existing projects are registered read-only; a native folder picker is exposed. Context is entered manually; no automatic repository reads or model filesystem/tools. Chat remains session-only.
- Dashboard/Agent workspace contains real status, recorded handoff graph, per-agent output consoles, live local SSE deltas where supported, bounded request counters and duration, CPU/RAM samples, optional NVIDIA driver GPU/VRAM data, run history, and lead report. Host metrics are not app-wide process metrics. Missing readings are shown as unavailable. Historical runs are retained in the private registry (latest 30); after a restart an unfinished run is marked interrupted, not replayed. Snapshots are saved after completed/failed model calls, not every token.
- A completed lead response may be a bounded JSON source proposal. Paths are validated for portable relative names, traversal, reserved Windows devices, duplicate paths and file/directory conflicts. The user can preview and explicitly export a new ZIP; no automatic write into the repository, execution, test claims, checkout, commit or merge. Native sandbox, exact Git candidate verification, dynamic task graph, durable project/strategy memory, subscription CLI bridges, complete cost controls and Linux packages remain open.
- Arctic Bloom tokens preserved. Windows Wails, Svelte, Go, and private pipe architecture preserved. No new dependencies introduced.

Evidence: 17 named Go test groups (plus discovery subtests) passed with `-race` in a temporary Go 1.23 module copy of the core. Only the unavailable SQLite driver blank import was omitted; the selected tests use standard-library HTTP fixtures or pure functions, not the database. Full Go 1.25/SQLite/Wails integration, Windows GPU and GUI, Svelte build/check, and live Atomic Chat/remote model validation remain unverified. A new SQLite persistence / HTTP fixture integration test is included for the local build, but was not run here. `npm ci --offline` failed because required packages are not cached; the sandbox cannot resolve public dependency hosts. See [local-team-pilot.md](local-team-pilot.md) for reproduction and limitations.

Additional checks: strict TypeScript checking of extracted component scripts against temporary Svelte rune/type shims passed (not template compilation); schema 1→2→3 SQL preserved a test project in Python sqlite3 (not the Go driver); Windows-target compilation of telemetry-only standard-library files passed (no Windows execution).

## Update 03 — runtime reliability and read-only project tool candidate

New source work on top of Update 02. Operator screenshots show Update 02 Windows chat completed with a real Qwen answer and real CPU/RAM/GPU telemetry; the first lead stopped after 1024 output tokens, finish reason `length`. Update 03 is a proposed remedy, not yet a live-model success.

- Registry schema 4 adds optional Windows user-scoped DPAPI encrypted provider credentials and local inference options, with migration backup. Discovery uses a saved credential for the exact endpoint and UI distinguishes configured from blank. Keys can be cleared; Linux persistence is not provided. Windows runtime verification is pending.
- Local chat requests streaming, reports first delta, finish reason and provider usage where present; truncated/empty final answers are not accepted. Team retries are bounded, local-only, and recorded. Configure 1–4 rounds, 0–3 retries, up to 32768 requested output tokens and provider timeout. Byte limits remain. Debug center exports bounded request metadata, not raw prompts, credentials or reasoning text.
- Explicit ordinary folder projects are supported without Git. Optional operator-approved source snapshots enable model-requested `list_files` and `read_file`. Model paths are map keys only. Tool attempts and results are visible; calls consume the shown budget. The snapshot is not a native execution sandbox. No model file writes, shell, tests or Git changes.
- Experimental Codex CLI text mentor uses an installed standalone CLI with confirmed ChatGPT login, read-only sandbox requested, no project directory passed, explicit operator authorization. Login and event parser are not evidence of working CLI inference or independently verified containment. Other subscription CLI adapters remain open.
- A03 (direct local model) has Update 02 operator evidence; full multi-agent acceptance remains open. A04/A08/A15/A17 are partial, A06/A10/A16 remain blocked for verified native execution. A19 schema 4 migration, A12 Windows candidate and both Linux packages still require native evidence. No V1 acceptance claimed.
- Validation in preparation: standard-library fixture/race tests in a temporary Go 1.23.2 module, omitting only the unavailable SQLite driver import; no real models or database operations in selected tests. Full Go 1.25/SQLite/Wails/frontend/Windows build is pending. See [local-team-pilot.md](local-team-pilot.md).

## Update 04 — recovery, diagnostics, additional read tools

- Retain the Update 03 source candidate and security gates. Add optional continuation when a retryable worker phase exhausts its approved budget; failed assignments are explicitly identified in the final synthesis, and the status is `completed_with_errors`, not a successful complete proposal. No automatic external paid retries, and authentication/permission errors and lead failures still stop the run. A hard request-count guard enforces the approved cap. Old team configurations default to strict failure behavior; new UI templates offer continuation enabled, configurable before authorization.
- Add `search_files` and `read_lines` to the operator-approved snapshot tool protocol. Case-insensitive literal search returns at most 12 line matches; line reads accept 1–100 existing lines; results and calls are bounded. No actual file writes or program execution. Tool continuations and corrective retries retain snapshot tool results within the existing context cap.
- Debug events include chronological sequence, run and request IDs, response-header latency, run boundaries and persistence failures. UI filters, pause, request drill-down and metadata-only versioned export help isolate errors. Retain the last 300 events; not a durable system log. Export includes build revision if available, platform and schema, but not raw model prompts, output, headers, API keys or reasoning.
- Validation: 35 named standard-library core test groups (plus subtests) passed with Go 1.23.2 and race detector in a temporary module with the unavailable SQLite driver blank import removed. The new real-loopback HTTP fixture used deterministic responses (8 requests), not Qwen. Extracted TypeScript component scripts passed strict checking against Svelte rune/type shims. Full Go 1.25, Svelte templates, SQLite/IPC, DPAPI, actual CLI, Windows executable and live model acceptance remain open. The attempted peer integration test without the SQLite driver failed at its child handshake; this is not a native integration pass. Full Go test could not start because the toolchain was too old; npm offline installation failed on missing cached zimmerframe. No native execution, Linux packaging or V1 gate is closed by this update.

## Update 05 — adaptive scheduling, source grounding and monitoring

The operator supplied a real five-member discussion trace from Update 04. Roles and handoffs were generated, but one worker failed with `model stream ended without completion`, workers confused their identities, and some invented FastAPI/Redis files and asserted test passes without independent execution. These are negative quality results, not coding acceptance.

The Update 05 source candidate introduces optional lead-only/adaptive execution, independent provider lanes, global and local concurrency settings, and explicit continuous proposal cycles. It retains the earlier task and security boundaries. The lead can activate or leave idle any preconfigured worker; dynamic creation or deletion of persistent agent profiles, arbitrary peer task spawning, leader election, verified shell execution and automatic source changes remain open. The continuous mode is not a service, and an app/core restart interrupts it. Only explicitly authorized loopback HTTP teams may use zero (no overall cycle cap); a loopback gateway may forward or charge. Finite cycles and explicit CLI/egress approval are required for cloud/CLI runs. Stop on exact repeat, cancellation or failure, not a claim of semantic convergence.

The source catalog returns eligible filenames locally and requires reviewed selection. Up to 64 ordinary text files, 256 KiB each, 2 MiB total; agents receive small approved excerpts and may request bounded read-only tools. Context is immutable per run; there is no write, shell, test or commit capability. This is not a security guarantee that source files contain no secrets. Provider monitor reports metadata and actual inference separately, probes loopback profiles asynchronously at most once per 30 s when inference is idle, and does not send automatic external probes. Charts use actual samples; output-rate history is a completion-reported burst measure, not live model decoding speed.

Validation here: 46 named core test groups passed with race detector in a temporary Go 1.23 module with a blank SQLite shim solely for compilation; nine database/pipe integration tests excluded. No real LLM calls. Strict TypeScript checks of extracted component scripts against temporary Svelte type/rune shims passed; no Svelte template or Windows build verification. Full Go test could not start because project requires Go 1.25; offline npm install failed on uncached dependencies. No release gate claimed closed.

## Update 06 — source candidate, multi-lead and candidate edits

Co-lead selection, independent dispatch, automatic source selection/excerpts, guarded staged edits, and real changed-file export are implemented in source. Evidence is derived from actual tool results; syntax checking does not constitute a real test. Project source remains read-only. Candidate mode materializes completed changed files into a separate private local folder, not a full checkout. The Go fixture/race tests and extracted TypeScript script checks passed; native builds, full database integration, actual LLM tool behavior, sandboxed execution and exact candidate integration gates remain open. See `docs/local-team-pilot.md`.


## Update 07 — persistent task control plane (source candidate)

Optional task scheduling replaces the mandatory round barrier for opted-in teams. The Core schedules dependency-ready tasks, supports peer delegation and runtime worker cloning/retirement within eight identities and a 1–16 task allowance, and shares local/remote provider lanes. Multiple leads can work independently. Task receipts distinguish actual reads, edits, syntax checks and delegation from free-form model assertions; they are not semantic acceptance tests. Syntax failures can trigger at most two repair tasks within the original allowance. Candidate files remain separate from the original project.

Schema 5 adds local task checkpoints with transactional snapshots, approved source fingerprint, provider configuration, task state, and changed text. Resume explicitly reauthorizes data transfer, rejects changed approved source/provider settings, retains completed tasks and consumes the original request allowance. Credentials are not stored in checkpoint fields; approved context, candidate text and summaries are persisted locally. This is not a secret scanner or a complete snapshot of the whole project. Historical runs are retained in the existing 30-run history.

Validation: 74 internal Go test groups passed with race detector under Go 1.23.2 Linux in a temporary module using a small test-only adapter to the host SQLite C library instead of modernc.org/sqlite. This includes actual local SQL transactions, close/reopen and resume with deterministic HTTP responses, and the private-pipe peer crash/reconnect fixture. The production module and driver were not modified. Extracted component scripts passed strict TypeScript checking against temporary declarations; Svelte template compilation, Windows packaging, native isolation and live-model testing remain open. No V1 acceptance or independent runtime test claim. See [task engine pilot](task-engine-pilot.md).

## Update 08 · settings and direct communication source candidate

Implemented local preference controls, runtime roster and message limits, peer inboxes, actual communication edges, request duration diagnostics, Windows icon resources and optional certificate-based signing. The preparation environment passed 66 selected non-database Core tests with race detection, using a temporary blank import stub for unavailable modernc SQLite (no DB tests ran), strict extracted TypeScript script checks, preference logic tests and a byte-exact check of 7 icon resources in a minimal cross-linked PE. Go 1.25, the production SQLite driver, Svelte dependencies and Windows are unavailable here. No full app build or signature was produced; the new Windows build script will run normal checks, validate the icon and record actual signature status. No native execution gate is relaxed. See [settings and signing](settings-and-signing.md).
