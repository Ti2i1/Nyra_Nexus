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
