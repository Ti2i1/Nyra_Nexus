# 03 — Arctic Bloom design system

## Visual direction

Reference: Palakonweb, “Arctic Bloom” palette supplied by user. Use colors and abstract gradient character, not the reference poster itself as product artwork. No snow, glaciers, flowers, fantasy ornaments or excessive glow. Do not copy other applications. A technical workbench, not a marketing dashboard or a wall of oversized cards. Generated dashboard concepts are exploratory, not pixel-perfect acceptance targets; no screenshot element implies a working feature.

### Exact source palette

| Token | Hex | Role |
|---|---|---|
| arctic-ice | `#E6FBFF` | Light accent/surface tint |
| arctic-cyan | `#7EE6FF` | Selection, flow accents, secondary chart |
| arctic-blue | `#2861FF` | Primary accent, links, focus |
| arctic-lilac | `#C9A6FF` | Secondary accents, review/network/chart |

Suggested supporting tokens (not part of source): light canvas `#F5F7FC`, surface `#FFFFFF`, ink `#16243B`, muted `#53647D`, border `#D8E1ED`; dark canvas `#101522`, surface `#182131`, ink `#E9EFFA`, muted `#A6B4C9`, border `#34445A`. Semantic success/warning/error distinct from brand colors, include icons and text. Verify WCAG AA contrast for normal and small labels (especially text on cyan/lilac). Blue fill with white text only where contrast passes; use dark ink on pastel backgrounds. Gradients mainly in header/active accent and optional graph background, never obscure terminals, text or charts. No runtime heavy blur or expensive animations. Light as default; dark variant uses same accents with contrast-adjusted semantic values.

### Layout and interaction

Desktop-first, default target 1440×900, functional at 1280×720 and tested with Windows 125%/150% DPI. Resizable panels, collapsible sidebar, keyboard navigation, shortcuts, persisted panel layout. 4/8px spacing scale, modest corner radii (6–10px), 13–14px base text, compact toolbars, 20–24px titles. System fonts or properly licensed bundled typeface; monospace for logs. All controls have hover, focus, disabled, busy and error states. No infinite scrolling without virtualized lists or pagination. Follow OS window controls and keyboard conventions.

## Primary screen: workspace operations center

```text
+--------------------------------------------------------------------------+
| N  Nyra_Nexus | Project / branch    Engine online   Run  Pause  Stop     |
+------------+-----------------------------------------+-------------------+
| Dashboard  | Task status strip: verified / running / blocked / budget   |
| Chat       +-----------------------------------------+-------------------+
| Projects   | Agent communication graph              | Agent inspector   |
| Workspace  | [real nodes, task/event edges]          | Status / task     |
| Providers  | pan / zoom / filter / focus / legend    | Model / last event|
| Memory     |                                         | Tools / limits    |
| Analytics  +-----------------------------------------+-------------------+
| Settings   | Live agent terminals (dock, 2–3 columns; resize / expand)    |
|            | Dev-01  RUNNING | Tester WAITING | Reviewer IDLE             |
| Projects   | > go test ...   | > waiting ...  | > last review ...         |
| ...        +-----------------------------------------+-------------------+
|            | CPU / GPU / RAM / VRAM time series      | Event timeline    |
+------------+-----------------------------------------+-------------------+
| local engine / selected host / errors / resource state                   |
+--------------------------------------------------------------------------+
```

This layout is a design contract, not an exact screenshot. Keep the graph central; terminal dock is a functional area, not little decorative status cards. Users may switch to a terminal-focused view. Inspector can collapse. Navigation groups may combine screens, but all V1 capabilities must remain discoverable. Avoid repeated labels and duplicate global metrics.

## Agent graph

Nodes: orchestrator, configured agents, optionally task/resource nodes as filter. Compact label, role, provider/model, state icon and last activity. Edges: actual communication/handoff events or declared dependencies, distinguish with legend; do not draw fictitious links. Historical edges fade or use explicit time filter; deterministic layout by role or actual task dependency, user can drag and restore. Selecting node opens inspector and relevant terminal. Selecting edge shows event metadata and redacted handoff. No animation without event activity. Zoom, pan, fit, search, project/run/time filter; accessible tabular alternative.

## Mini-terminals

Each shows agent name, real status (running, waiting, paused, blocked, failed, idle, disconnected), task, last output timestamp, elapsed time when known and 3–10 lines of recent real events/output. Distinguish tool stdout/stderr from provider response and orchestration event using labels. No fabricated `compiling...` when model is merely waiting. No hidden model chain-of-thought; show available actions, user-facing summaries, explicit handoffs and tool output. Full terminal can expand/dock, search, select/copy, filter, pause auto-scroll, export redacted logs, stop relevant run with confirmation. Render untrusted output as text, strip unsafe control sequences. If no output, show honest empty state.

## Other screen contracts

- **Projects/Workspace:** list + detail, open/create wizard, branch and working tree, goal editor, plan/task table or DAG, approvals, test results, diff inspector. The main action is Run approved plan, not merely send a chat.
- **Agents:** searchable list with current status, edit panel, role templates, provider/model assignment, tool policy, limits, task history, clone/disable/delete with safe handling of active runs.
- **Providers:** list shows connection type, health timestamp, models, budget, enable state. Universal editor with tabs Connection, Models, Limits/Advanced. Preset changes applicable fields only; no destructive silent resets. Test action displays meaningful result; save disabled on invalid config or credential reference. Distinguish API address from executable path. Mask keys; change/delete separately. No “free” assumption.
- **Memory:** searchable, scope and verification filters, source link to artifact/commit, edit/supersede/export, deletion impact visible. Verified vs suggested clearly distinguished.
- **Analytics:** actual time series for CPU, GPU, RAM, VRAM; per-provider token/cost tables, run duration and verification success rate with denominator; time ranges and missing data indication. No smoothed fictional points, no misleading extrapolated percentages.
- **Settings:** theme, data location, engine lifecycle, resource limits, security and provider policy, diagnostics, export/backup, version and build info. Risky changes need confirmation and explicit effects.

## UI release evidence

Capture screenshots from the actual running application for overview idle + active, provider setup/test, agent config, live terminal, task failure and verified review, analytics and settings. Mark mock data visibly in demo mode and never mix with real events. Verify no overflow at target resolutions, navigation, keyboard focus, readable logs, disabled states, offline mode and empty states. Use reference screenshot only to evaluate direction; actual screenshots determine release acceptance.

## Chat and customization additions

Dashboard and Chat have equally prominent navigation and can be docked side by side. Chat is a functional control surface, with conversation list, project/recipient picker, message stream, composer, attachment controls, plan preview, run/event links and scope-aware approval cards. Never equate sending a message with consenting to a risky action. Keep user-facing output separate from tool logs. Saved layouts (Dashboard, Chat, Workspace, Terminal focus) and optional visibility of panels are user settings. See `09_UI_CONTRACT.md` for detailed layout contracts. Use `../design/arctic-bloom.tokens.json` and `../design/arctic-bloom.css` as a seed for actual theme implementation; neither is application code yet. Validate contrast, do not use pastel labels on white without a dark text treatment.
