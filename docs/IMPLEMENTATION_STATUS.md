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
- Ubuntu under WSL2 started with Python 3.14.4, Git and Bubblewrap. The full suite and the fresh demo with mandatory sandbox preflight were started. Results are pending.
- Existing research records describe prior environments and study revisions. They do not establish current native Windows isolation, model availability or new release performance.

### Decisions and continuation

Use the Go/Wails/Svelte baseline for the native control plane, in this repository. Preserve the Python CLI, browser console, research runtime and per-project state through parity testing. Keep new state isolated from the legacy registry and journals until a tested migration or import is available. The blueprint's reference to a prior private-pipe desktop does not match the starting commit.

Next eligible M01 slice: implement a native shell, a separate Go core connected through inherited pipes and a versioned SQLite project registry. Exercise a real project round trip with disposable Git fixtures. A01/A02/A19 are PARTIAL or NOT RUN until the platform and migration checks are recorded. A03–A18 await their respective slices. No package or release is claimed.
