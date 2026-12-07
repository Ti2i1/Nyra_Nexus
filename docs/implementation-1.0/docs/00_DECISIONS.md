# 00 — Decision register, revision 1.0

The [edition decision](../PRODUCT_ORDER.md#3-drei-eigenständige-editionen) extends B01 and B10 to an independent authenticated headless Linux server. Desktop editions keep private IPC and independent local operation.

**R** = explicit owner requirements from this design discussion. **B** = selected baseline default for implementation, not individually confirmed by the owner; adjustable where appropriate. **D** = delegated detail. **G** = non-negotiable safety/integrity gate. The owner requested a complete, flexible specification and implementation in the current folder. Routine B/D choices do not require a separate chat before coding. Material deviations from requirements or architecture must be documented and approved; continue unaffected work rather than stopping the whole project.

| ID | Type | Decision |
|---|---|---|
| R01 | R | Existing project in current workspace; continue and modify its actual files, preserve work/history; no unrelated rewrite or new repository. |
| R02 | R | Software development first. Open, modular design for future other tasks, not built now. |
| R03 | R | Highly customizable agents, providers, teams, roles, workflows, settings; no mandatory vendor or fixed team. |
| R04 | R | Local agents act independently; capable lead AIs can plan, decide content, delegate, prioritize and coordinate within approved scope. |
| R05 | R | Dashboard AND central Chat equal primary entry points; dockable workspaces, interactive graphs, real agent mini-terminals and state. |
| R06 | R | Exact Arctic Bloom source colors; restrained professional UI, no fantasy motifs. |
| R07 | R | Independent Windows/Linux desktop app; no separately opened browser, mandatory Python environment or WSL in final native workflow. |
| R08 | R | Real functionality and verified collaborative coding over mocked widgets; use current hardware and research results. |
| R09 | R | One coherent specification, implement actual changes; continuation uses same plan, not unrelated prompts. |
| B01 | B | Go core, Wails desktop/system WebView, Svelte + TypeScript, SQLite, Git; Cytoscape.js and uPlot if suitable. Reuse equivalent working native components if meeting contracts and documented; no needless migration. |
| B02 | B | Deterministic core, configurable AI lead(s), persistent agent identities and reusable team templates, structured handoffs. |
| B03 | B | Collaborative default; Manual and Autonomous profiles. Delegation allowed inside approved plan/budget; independent verification and user-approved merge/push. |
| B04 | B | Local-first, offline capable after prerequisites, no account, telemetry off; provider API costs off by default. |
| B05 | B | FTS + versioned artifacts, evidence-based memory; project isolation, explicit sharing of generalized verified strategies. |
| B06 | B | First actual adapter: local OpenAI-compatible. Other adapters for documented official OpenAI/Codex/Claude/Gemini and compatible formats; optional Bedrock etc. Entitlements/credentials verified, not assumed. |
| B07 | B | One local generation at a time initially; configurable slots, sharing a model service, fair queue and resource limits. |
| B08 | B | Arctic Bloom Light default, Dark also; English UI, localization-ready; configurable compact layouts, graph, terminal, chat. |
| B09 | B | Window close options: continue/pause/exit; desktop background mode is optional. Linux Server supports systemd startup and authenticated web access. Durable state, bounded logs, safe export/import. |
| B10 | B | Portable and installer targets for Windows, Linux packages; OS WebView requirements documented. Existing license unchanged. |
| B11 | B | First pilot disposable inventory/CRUD project or existing equivalent fixture; real calls, distinct roles, independent tests. |
| B12 | B | V1 includes basic custom workflow/task dependency editor and reusable team presets, not a full visual automation IDE. |
| B13 | B | V1 includes strategy proposals and tested memory reuse, not autonomous model training or live self-modification. |
| G01 | G | Core alone enforces permissions, costs, approvals and trusted verification. Default deny, no unisolated execution fallback. |
| G02 | G | No secret export, unauthorized external calls, data egress, paid requests, merge/push, destructive action or hidden persistence. |
| G03 | G | No fictional data or fabricated evidence; distinguish unavailable/not run, mock, built, launched, verified and integrated. |
| G04 | G | Preserve current checkout/user edits; safe local branch; no remote writes or publishing without explicit permission. |

Delegated: library versions, internal layout, implementation algorithms, IPC protocol transport details, schema migration details, responsive UI component choices, supported OS minima based on actual tests. Use measured evidence and small dependencies. Do not delegate away the actual product requirements. Product-level changes and fundamental stack changes require an ADR and approval.

Runtime settings are not developer permission: a selectable Autonomous profile does not authorize Codex itself to spend money or change the host. This package authorizes local implementation, not deployment or external services. Performance goals in acceptance are engineering targets, not already measured results.
