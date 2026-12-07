# Nyra_Nexus — Implementation package 1.0

Read the [consolidated development order](PRODUCT_ORDER.md) first. It extends revision 1.0 to Windows Desktop, Linux Server and Linux Desktop.

**Date:** 2026-12-02 · **Purpose:** implementation, not another brainstorming round.

## Für den Nutzer

1. ZIP in den **bereits vorhandenen Nyra_Nexus-Projektordner** entpacken. Es entsteht `Nyra_Nexus_Implementation_1.0/`. Kein neues Repository erstellen, keine bestehenden Projektdateien überschreiben.
2. In Codex den bisherigen Nyra_Nexus-Workspace öffnen, in dem der aktuelle Quellcode liegt. Nicht einen leeren Ordner öffnen.
3. `CODEX_START.md` aus diesem Paket als einmaligen Auftrag übergeben (oder Codex auf die Datei verweisen). Die anderen Prompts sind interne Meilensteine, nicht acht neue Einzelaufträge.
4. Codex soll die bestehende Anwendung auditieren, weiterentwickeln, tatsächliche Dateien ändern, Tests ausführen und einen fortschreibbaren Status hinterlassen. Die gesamte freigegebene Entwicklungsarbeit kann über mehrere Codex-Sitzungen fortgesetzt werden. Externe Kosten, Datenfreigaben, destruktive Änderungen und Veröffentlichung benötigen separat die jeweilige Erlaubnis.
5. Falls eine Sitzung endet, `prompts/99_CONTINUE.md` verwenden. Nicht wieder von vorne beginnen.

**Copy/paste:** `Lies Nyra_Nexus_Implementation_1.0/CODEX_START.md und führe den vollständigen Auftrag in diesem bestehenden Projektordner aus. Arbeite die Meilensteine in Reihenfolge ab und dokumentiere den tatsächlichen Stand.`

## Contract

`docs/00_DECISIONS.md` distinguishes explicit product requirements, selected engineering defaults and delegated details. Defaults are the implementation baseline, not a claim that the owner individually approved every library. Read all documents together; security invariants outrank convenience. Existing stricter repository instructions remain applicable. If actual repository facts make a chosen architecture untenable, preserve the current working code, document the conflict and continue with unaffected work; do not silently substitute a browser app or create a competing project.

| File | Purpose |
|---|---|
| `CODEX_START.md` | Single implementation mandate |
| [AGENTS.md](../../AGENTS.md) | Repository contributor instructions |
| `docs/00_DECISIONS.md` | Requirements and defaults |
| `docs/01_PRODUCT.md` | User journeys and complete V1 scope |
| `docs/02_ARCHITECTURE.md` | Core, persistence, execution, providers and integration |
| `docs/03_DESIGN.md` | Arctic Bloom UI and interactions |
| `docs/04_SECURITY.md` | Trust boundaries, autonomy and cost controls |
| `docs/05_ACCEPTANCE.md` | Evidence-based release gates |
| `docs/06_ROADMAP.md` | Dependency-aware execution order |
| `docs/07_AGENT_COLLABORATION.md` | Team intelligence and chat protocol |
| `docs/08_CUSTOMIZATION.md` | Configuration, profiles, extensibility |
| `docs/09_UI_CONTRACT.md` | Screen-by-screen interaction requirements |
| `docs/10_OPERATIONS.md` | Repository takeover, migration, continuity, delivery |
| `design/` | Exact palette, CSS seed tokens and supplied visual reference |
| `prompts/00_...`–`06_...` | Internal implementation work orders |
| `prompts/99_CONTINUE.md` | Resume in subsequent sessions |

## Known starting context — verify, do not assume

Existing repository: https://github.com/Ti2i1/Nyra_Nexus. Earlier work included Python research, SQLite, Git worktrees, provider broker, and a screenshot of a desktop UI with a private process pipe. Current code, branch, dependencies and capabilities are not independently audited by this package. The actual checkout is the source of truth for implementation status. Reference machine: i7-5820K, 64 GB DDR4-2133, RTX 2060 Super 8 GB. Existing local endpoint example: Atomic Chat `http://127.0.0.1:1337/v1`; verify configuration and model availability before use. No new hardware is required for the initial milestone.

The included Arctic Bloom reference is for private design guidance; use the palette and abstract gradient, not the poster or its branding as application art. Do not commit or redistribute reference artwork publicly without checking rights.
