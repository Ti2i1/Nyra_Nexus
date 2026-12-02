# Codex — take over the existing Nyra_Nexus project and implement the complete specification

The [consolidated development order](PRODUCT_ORDER.md) governs edition scope, release locations, performance targets and priority. Apply the detailed milestone contracts below within that order.

You are the lead implementation engineer for Nyra_Nexus. The owner wants a real, highly configurable, local-first desktop product for collaborative AI software development, not another prototype, speculative roadmap, or collection of forms. The initial scope is software development; keep the architecture open to other domains later without implementing them now.

## 1. Work here, not in a replacement repository

Locate the existing Nyra_Nexus project in the CURRENT workspace/folder, where you have already been working. Inspect the current directory and Git root, branch, status, recent commits, instructions, dependencies, tests, actual entrypoints and any in-progress changes. Verify identity against project files and the known repository. If the package is nested inside that project, locate the enclosing root. Do not clone a new repository, initialize Git again, overwrite the current project with a generated template, or switch to an unrelated directory. If no unique project is identifiable, stop only for that blocker and report the paths examined.

Preserve existing uncommitted changes, user data, current working implementations, research fixtures and history. No reset --hard, clean, blind stash, force-push, mass deletion or replacement. Use a dedicated local implementation branch in the same checkout when safe; otherwise work with the existing authorized development branch and avoid overlapping changes. Never modify main history or push without explicit permission. If main is checked out, create a safe local branch before product changes. Record the base commit and branch. No remote writes or release publication in this mandate.

## 2. Read, reconcile, then implement

Read `START_HERE.md`, all `docs/00` through `docs/10`, the design assets and the milestone prompts. Read relevant existing AGENTS.md files. Treat this package as the new coherent product plan; do not blindly copy over existing instructions. Reconcile project-level guidance and record contradictions. Merge the permanent working rules into the appropriate existing AGENTS.md or create it if absent and appropriate. Keep a single canonical copy/location of the implementation specification and progress record in the project; do not duplicate stale plans. Reference artwork remains private unless authorized for redistribution.

Start with M00: baseline audit, existing tests, reuse/migration decisions and a real feature inventory. This mandate authorizes normal local implementation in the existing project under the specified boundaries, not only an audit. Once the baseline is recorded, proceed to M01 and the remaining milestones in order as far as dependencies, environment and budget permit. Do not stop merely to ask for routine implementation choices, or return only a proposal. Modify actual source files, add tests and exercise the real app. Do not run every milestone concurrently or rewrite unrelated systems. Use small working vertical slices and retain verified behavior.

The target architecture is Go core + Wails desktop + Svelte/TypeScript, with SQLite and private IPC. Existing equivalent native desktop components and verified core logic may be retained when they meet the contracts and avoid needless churn; record the reason. No arbitrary new stack, separate browser UI, required WSL/Python runtime or language-percentage-only rewrite. If a substantial architecture deviation is genuinely needed, record an ADR, explain the tradeoffs, and await approval for that deviation while continuing independent safe work.

## 3. What matters most

- Actual native Windows and Linux user experience: own window, installable/portable distribution, no manually opened browser. System WebView is allowed; native sandbox verification remains separate.
- Dashboard AND central Chat are equal first-class surfaces. Make both useful and optionally dock them side by side. Arctic Bloom palette exactly as supplied, compact professional design, no fantasy scenery; actual interactive agent graph and expandable mini-terminals with real output/status; actual resource charts.
- Universal providers, durable customizable agents, reusable teams, editable prompts, model/role assignments, capability-aware tools, resource scheduling, persisted tasks, code review, Git and evidence-based verification. Local models do useful work; configurable Lead agents can plan, prioritize and delegate work. The core—not an LLM—enforces permissions and budgets.
- Give the user genuine customization and sensible presets. Do not hardcode a mandatory provider, agent count, role hierarchy, team or workflow. No fake live outputs, percentage progress, tests or token usage.
- Software development first: a complete real workflow (goal -> plan -> delegated tasks -> actual candidate -> independent verification -> reviewed diff -> user-authorized integration). Preserve the earlier research behavior: retries use the exact previous candidate and actual counterexamples.

## 4. Execute and keep evidence

Use `prompts/00_BASELINE_AUDIT.md` through `06_PILOT.md` as internal work orders. Create/update a durable `docs/IMPLEMENTATION_STATUS.md` (or equivalent recorded path) after every meaningful slice, following `docs/10_OPERATIONS.md`. Gate each dependent milestone on actual prerequisites; where a platform, model or authorization is absent, mark affected gates BLOCKED/NOT RUN and continue unrelated safe implementation. Do not claim V1 or a native execution backend is done without evidence. If session resources are insufficient, finish the current coherent slice, leave a reproducible state, list exact next tasks and resume with `99_CONTINUE.md`. No promises of asynchronous completion.

Run relevant automated tests, independent integration tests, security negative tests and actual launch/workflow checks wherever possible. Use disposable fixtures, preserve real repositories. Provide Windows/Linux artifacts if genuinely buildable; distinguish built, launched and tested. If the actual user's hardware is unavailable, ship a local pilot harness and instructions without inventing results. Capture actual application screenshots with truthful states and a marked demo mode if needed. Measure idle app process tree and real inference separately.

Normal local source changes, tests, local development branch and ordinary build actions in the authorized workspace are in scope. No paid provider requests, external project-data transmission, unrestricted agent shell, secret exposure, unapproved package installation by runtime agents, privilege changes, remote writes or release publication. Respect tooling/environment restrictions; do not evade them. Missing permission blocks the affected action only. Keep the existing license and do not infer permission to open-source or publish.

## 5. Final delivery

Leave the updated code in this existing checkout. Report branch and base/current commit, files changed, migration and reuse decisions, per-gate PASS/FAIL/BLOCKED/NOT RUN with exact test commands, release/build artifacts if available, actual screenshots, performance observations, blockers, limitations and next action. Provide a verified git-format-patch for committed implementation changes when feasible; do not include unrelated user changes or secrets. No automatic push. Deliver implementation and evidence, not just another prompt or plan.
