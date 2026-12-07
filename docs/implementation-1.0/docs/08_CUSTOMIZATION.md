# 08 — Customization and extension contract

## Configuration philosophy

The product is open in behavior and extensible in architecture, not necessarily open-source. Preserve the existing license. Every normal configurable feature has a GUI and a reasonable default; advanced settings may be exposed via validated versioned import/export. Do not require manual edits to source or a JSON file for normal use. No vendor-locked team or fixed model ID. Never display editable parameters the adapter does not actually support without marking them unsupported. Every setting has validation, description, unit, default, effective source and effect on current/future runs. No silent defaults that override an explicit user choice.

### Configuration levels

Application defaults -> workspace settings -> project settings -> team/workflow profile -> agent settings -> run overrides. A lower scope can specialize behavior but cannot widen an inherited security policy or exceed a parent cap. Model/provider capability constraints and core hard limits remain enforced. Compute effective values and show inherited/overridden differences before run. A running task uses an immutable snapshot, including prompt, team, adapter, workflow, limits, candidate/base and approvals. Changes apply to new runs by default; pause/cancel and explicitly re-plan if needed. Emergency stop and revoked rights take effect immediately.

| Area | User-configurable fields and behaviors |
|---|---|
| Appearance | Light/dark/system selection, accent mode using Arctic Bloom defaults, font scale, density, reduced motion, sidebar, persisted layouts, terminal size, chart range |
| Project | Name/root/target branch, goal, acceptance criteria, permitted paths/tools, trusted test commands, dependencies, context scope, team, budget, retention |
| Providers | Preset/custom, protocol/endpoint/CLI path, credential method/reference, capabilities, model IDs, generation settings, timeouts, retries, rate/parallel/cost limits, approved data destinations |
| Models | Manual/discovered model ID, context and output cap, temperature/top-p/seed only when supported, optional quantization/runtime hints, capability overrides labeled user-specified |
| Agents | Name, description, role, prompt and revision, provider/model, context profile, tools, per-task resource limits, mentor, fallback, retry/time cap, assignment, enabled |
| Teams | Agent and role membership, lead mode, routing/delegation rules, resource shares, review policy, default workflow, reusable presets |
| Workflows | Task types, dependencies, allowed role bindings, routing rules, max iterations, escalation, verification and integration gates; validation and preview |
| Autonomy | Manual/Collaborative/Autonomous preset, run scope, permitted actions, pause on conditions, stop limits, working hours only if supported and enabled |
| Memory | Scope, retrieval filters, token caps, retention, shared generalized knowledge, promotion/rollback, export/delete |
| Resource use | Local model slots, tool CPU/RAM/process/disk caps, telemetry interval, output limit, idle policy, provider quotas; enforce supported limits, label unavailable |
| Data/operations | App-data location with migration, backups, logs, retention, diagnostics export, close behavior, explicit update/install policy |

## Templates

Ship editable templates, not hidden hardcoded workflows. Local Development (local lead + developer + tester/reviewer), Hybrid Development (user-selected external lead plus local roles, no provider implicitly enabled), Debugging (diagnosis, fix, verifier), and Custom. Allow create/clone/rename/archive, change role binding, and choose a different template per project. A default workflow includes plan, implement, verify, review and approval stages. A user can add a specialist or change task dependencies. Protected verification and user approval cannot be deleted in the name of customization. V1 basic editor can be structured lists/forms plus dependency graph preview; full node-based workflow authoring is later. Dragging a node on the live network graph changes layout only, not permissions or scheduling.

## Interchange and validation

Use a documented versioned format for agent, team, workflow and settings export/import. Store public config separately from credentials; exports contain no actual API keys, session tokens, environment secrets or private logs. On import validate schema, sizes, references, paths, provider endpoints, enum values, numeric limits and version. Preview diff, resolve ID collisions and missing provider/model bindings, then apply transactionally. Unknown/new fields are preserved only when safe and not interpreted as instructions. Reject unsupported mandatory fields. Templates imported from untrusted sources are disabled until reviewed, cannot activate tools/network/billing automatically, and cannot widen policies. Prompt text is data, never privileged instructions. Provide tests for invalid config, inheritance, roundtrip, migration and restart. An editable field must work end to end or be marked unavailable.

## Future extensibility boundaries

Use stable typed adapters for inference, tools, verifier, storage, telemetry and OS execution. Keep product-specific software workflow separate from generic task/event infrastructure. New domains can be added later without a full rewrite. No arbitrary plugin code loading or marketplace in V1; external tools require explicit capabilities and isolation. Prefer extension points with two real implementations/tests to speculative frameworks. Avoid a dependency per minor UI feature.
