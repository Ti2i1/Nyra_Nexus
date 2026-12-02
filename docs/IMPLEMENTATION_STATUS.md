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
