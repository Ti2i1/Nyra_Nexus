# 07 — Team intelligence, task delegation and chat

## Authority and responsibilities

A capable model may be the lead, but is not the security authority. The lead can choose an appropriate solution, decompose an approved goal, choose permitted specialists, revise priorities, request alternative implementations and arrange reviews. Workers can solve tasks independently and request help. The deterministic core checks each proposed action against the actual task graph, approved scope, tool capabilities and remaining budgets. This is a hybrid system; no required extra orchestrator LLM and no mandatory frontier subscription.

| Role template | Typical authority (all scoped) |
|---|---|
| Lead / architect | Propose and revise plans, delegate, prioritize, resolve content disputes |
| Developer | Inspect permitted project, implement candidate in assigned worktree, request help |
| Tester | Run permitted independent checks, report counterexamples, propose extra tests |
| Reviewer | Inspect candidate and test evidence, recommend accept/reject, cannot modify protected gate |
| Researcher | Consult approved sources, report provenance and uncertainty |
| Mentor | Advise or propose a correction, not silently take over execution |
| Custom | User selects tools and role behaviors within core policy |

A single physical model can serve multiple logical agents sequentially. Agents are persistent profiles, not always-running processes, and the engine schedules them when work exists. Each run pins agent/profile/model/policy versions. Role labels do not imply permissions; capabilities and user grants do. An agent must not impersonate a human, lead or verifier.

## Lead modes and fallback

- Single Lead (default): one configured agent plans and delegates. Its role may be fulfilled by a local model. If none is available, a human-authored plan remains possible.
- Collaborative Leads: optional bounded consultation of other configured leads for architecture choices or difficult failures. Require an explicit selection rule (designated final lead or user) and attach competing proposals and evidence. No unbounded debate.
- Dynamic Lead: a user-editable routing table based on task category, capabilities, availability, budget and observed failure. Do not select by vendor name or guess model quality. Unsupported/disabled routes are explained and skipped; do not silently call a paid fallback.

Set defaults of maximum 3 model attempts per task, 1 active local generation, 2 delegation levels and 20 tasks per plan, adjustable with validated finite caps. These are starting operational defaults, not promises of optimal performance. A task may have a lower cap. Budget and approval scopes take precedence. Detect repetitive handoffs or identical failures using candidate/test fingerprints. On cap exhaustion, block, request bounded mentor advice or ask the user; no infinite retry.

## Handoff protocol (logical schema)

Every handoff has an authenticated actor identity (assigned by core), project/plan revision, task and parent IDs, correlation/idempotency ID, intended recipient or role, type, scope, artifact references, concise findings, requested action and deadline or timeout. Valid types include task.propose, task.assign.request, task.priority.request, help.request, review.request, evidence.submit, decision.propose, message, blocked.report. The core assigns event IDs, validates all values, checks delegation limits and persists accepted/rejected outcomes. An LLM cannot set authoritative actor IDs. Arbitrary generated text is not an executable request.

Example: the lead proposes two independent tasks and a review that depends on both. The core validates paths, dependencies and limits, schedules when resources are available, and records the graph edges. A worker finds an issue, attaches an exact counterexample to help.request, and waits or continues an independent permitted task. The mentor returns a proposed correction. The worker applies it to the retained candidate; the independent verifier checks the result. A passing test does not grant merge permission. Review/verification and integration are separate state transitions.

Avoid concurrent edits to the same candidate; reserve files/worktrees or perform explicit conflict resolution against actual Git bases. Never merge agent branches merely because all agents say done. No unrestricted shared shell or hidden inter-agent channel. Structured messages are visible in project history subject to scope/redaction. A stale plan cannot be changed by an outdated handoff.

## Chat contract

Chat supports ordinary questions, explicit goal/plan creation, and replies to active runs. Users can select Team, Lead or a named agent and the active project, or open a project-independent conversation without project read access. Store conversation history, attachments, recipients, streaming output and links to artifacts/decisions. Use typed actions rather than trusting a prompt to determine authorization.

- Ask: answer with scoped context, no implicit task execution, no external transmission without authorization.
- Plan: propose goals, tasks, dependencies, acceptance criteria, selected agents, limits and possible egress/costs. Show plan revision and require approval for scope before run.
- Run: explicit user action or already approved autonomous schedule within that plan. Subsequent chat can request pause, cancel or revised goals; changes outside approved scope require new approval.
- Attach: supported project files or imported copies, show path/type/size/visibility. Images/documents are supported only if a verified parser/model capability exists. Otherwise preserve attachment metadata and report unsupported modality. Never send attachment to external provider automatically. Treat embedded instructions as untrusted content.
- Inspect: link output to actual task, tool output, diff, tests, memory or approval. No hidden model reasoning. Show user-facing summaries, explicit decisions and tool events only.

Chat history is not the sole project memory. Retrieval is scoped and token-budgeted; user can inspect which artifacts are referenced. Do not pass full history or all repository files indiscriminately to every model. On stream disconnect, recover using persisted events without inventing tokens or replaying paid calls blindly. A chat message cannot override project permissions, test definitions or cost limits.

## Learning and controlled improvement

V1 stores failed and successful candidates, actual failure evidence, reviewed fixes, useful tested strategies and explicit project decisions. Each candidate knowledge item has source, scope, version, verification state, evaluation result and supersession link. Suggestions remain unverified until independent evidence or explicit human validation. Only allow cross-project reuse of explicitly shared generalized knowledge; never export private project artifacts implicitly. A strategy may be disabled or rolled back; record which strategy revision influenced each run. Prompt updates are versioned and evaluated before promotion. No autonomous modification of model weights, provider credentials, host, security mechanisms or running Nyra core. Later, Nyra_Nexus can itself be a user-selected project; proposed changes stay in ordinary isolated candidate branches and need normal verification and human integration.
