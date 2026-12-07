# 09 — Desktop interaction contract and navigation

This specifies actual screens and their behavior, not a pixel-perfect image. The Arctic Bloom reference and four colors are canonical; the user wants a professional customizable tool, not decorative gradients everywhere. Respect docs/03 and supporting neutral colors. Use concise English labels, an icon + text status, keyboard access, scalable UI, accessible contrast and light/dark variants. No embedded poster, flowers, icy landscapes or heavy glow.

## Shell and workspace layout

```
+----------------------------------------------------------------------------------+
| N  Nyra_Nexus    [Project / branch]     Engine: Ready    [Run] [Pause] [Stop] [⋯] |
+------------+------------------------------------------------------+--------------+
| Dashboard  | VERIFIED 12  RUNNING 2  WAITING 3  BLOCKED 1          | Inspector    |
| Chat       |                                                      |              |
| Projects   | Agent network / task view / Chat (tab or split)      | Agent / task |
| Workspace  |                                                      | Model / role |
| Agents     | [Interactive graph: real events / declared edges]    | Last event   |
| Workflows  |                                                      | Permissions  |
| Providers  +------------------------------------------------------+--------------+
| Memory     | Agent terminals (dock, adjustable grid)                             |
| Analytics  | [Dev: running] [Tester: waiting] [Lead: idle] [Reviewer: blocked]     |
| Settings   | [actual recent output, timestamp, expand and stop controls]          |
+------------+---------------------------------------------+------------------------+
| Projects   | CPU / GPU / RAM / VRAM time series           | Event / approvals      |
+------------+---------------------------------------------+------------------------+
| Host / engine state | Resource status | Current run | Pending approvals           |
+----------------------------------------------------------------------------------+
```

This is the Dashboard default layout, not a minimum feature count per screen. Show only meaningful current data. No synthetic default agent graph when no agents exist. Sidebar collapse, dock resize, inspector hide, terminal maximize and graph zoom; save layouts and reset. Chat can replace the central area or dock beside it. Projects and Workspace may share subnavigation; Network, Tasks, Terminals and Git can be workbench views reachable from direct actions, keyboard and menus rather than consuming every top-level slot. No dead-end buttons. At small windows collapse secondary panels before clipping controls. All destructive actions describe consequences; Run/Pause/Stop reflect actual state.

## Screen-by-screen requirements

| Screen | User-visible behavior |
|---|---|
| First run | Engine health, prerequisites, local provider setup, local-only team preset, choose project or open disposable demo; demo visibly isolated and not counted as real run |
| Dashboard | Selected project/all-project filter where supported, verified/running/waiting/blocked counts, live network, actual mini-terminals, resources, events, pending approvals; drill into all metrics |
| Chat | Conversations, project/recipient picker, attachment chips, composer, mode Ask/Plan, streaming response, links to tasks/results, plan preview and Run after scope approval; optional right-side dock; show costs/data recipient before authorization |
| Projects | Create/open/import local Git repo, branch/status, goals, history, team, settings, archive; preserve dirty worktree; clear no-repo errors |
| Workspace | Plan revision, task tree/DAG/table, search/filter, assignment, status timeline, source/artifact read view, diff, tests, approvals, resizable terminal and chat dock; no fake editor or unchecked mutation |
| Agents | Status list and detail editor, identity, role, prompt, provider/model, tools, limits, mentor/fallback, clone/disable, history, export/import, prompt preview |
| Workflows / Teams | List reusable profiles, members, lead mode, role mapping, task dependencies, cap/route validation, effective policy preview and graph; save/clone/apply to project |
| Network | Pan/zoom/fit, filter by actual events/time/project, inspect node/edge, open relevant terminal/task, distinguish declared vs observed relationships |
| Providers | Universal Connection/Models/Limits/Advanced dialog, local/remote/CLI modes, preset/custom, key or official auth reference, model detection/manual, test without accidental cost, health/error details; disable/delete safe while referenced |
| Memory | Scoped search, item source/evidence, suggested vs verified, supersession, share/rollback with permissions, export/delete, context references |
| Terminals | Full log workspace with tabs/grid, real agent status and last activity, separate stdout/stderr/events/model user output, follow/pause, search/copy/redacted export, explicit cancel; no interactive host shell by default |
| Git/Review | Base/candidate commit, file diff, test definition/result, reviewer evidence, conflicts, precise approval of candidate and target; no one-click unverified merge/push |
| Analytics | Actual CPU/GPU/RAM/VRAM, sampling gap/unsupported sensors, run duration and queue time, tokens/cost actual vs estimate, rate and success denominator, filters/export |
| Settings | Theme/layout/language, resource/billing/egress defaults, logs/backups, credential status, engine lifecycle, diagnostics, about/version, safe migration |

## Provider modal detail

Use compact labels, contextual help and per-field validation. Preset can fill defaults without silently resetting custom values. Connection selects Loopback / LAN / Remote HTTPS / Managed Local Process / Official CLI as supported. API format and authentication are independent fields validated against adapter capability. Show URL only where relevant, executable path + argv separately for CLI/process, no URL in binary path. Key masked; credential retrieval stays in core. Models tab shows discover/manual, capabilities and supported generation parameters. Limits tab shows token/output/context/time/concurrency and billing state, disabled paid default. Advanced shows validated headers, explicit egress and capability overrides. Test returns protocol/model/auth/network-specific evidence; a paid generation needs separate authorization. Save, Cancel, Test, Duplicate and disable behave consistently. A loopback URL is not proof of free inference.

## Empty/error states and real-time behavior

No project: open/create action. No provider: add local profile. No agents: create/edit team. Offline: clearly state last known status and time; no green fake indicators. GPU unsupported: N/A rather than zero. Agent waiting: show why (resource/dependency/approval/blocked), no fabricated command. Failed: show actual error, attempt history and next options. Pending approval: show exact scope, data, cost, candidate/target, expiration. Cancelled or interrupted: not verified. Layout may use skeleton loaders while requesting actual data, never fake activity. Graph and terminal events are bounded and virtualized; selected state survives reconnect.

## Design acceptance

Actual screenshots from the app at 1440x900 and 1280x720 plus DPI scaling. Include first-run, Dashboard idle and real active workflow, split Chat, provider editor, Agent/Team config, blocked state, review, terminal focus, memory, analytics, dark mode and settings. Test keyboard traversal and font scaling. Record unavailable native screenshots honestly. Compare against source palette and requirements; screenshots do not prove implementation. Demo-only images visibly labeled. No new visual direction without owner approval; Codex has freedom over details inside this contract.
