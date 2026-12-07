# 04 — Security, autonomy and costs

Server transport requires authenticated access, controlled shutdown and safe network defaults. Native Windows candidate execution requires independent filesystem, network and process containment evidence. The worker must refuse execution until those checks pass.

## Trust model

User controls trusted project policy and approvals. Core enforces authority. Agents, model text, repository files, tool outputs, fetched documents and generated code are untrusted. A generated patch, a successful test or an instruction embedded in a repository cannot change application privileges. A model provider is an external data recipient even if a local proxy is used.

## Permissions

Default deny. Scope permissions by project, agent, task, path, operation and time. Agent write only assigned isolated worktree; reads limited to approved roots. Separate tool execution from broker and UI. Canonicalize paths and enforce containment at execution time; test symlinks, Windows reparse points, traversal, junctions and TOCTOU considerations. Do not expose home directories, credential stores, SSH keys, environment secrets or other project data. Sanitize env and argv; no uncontrolled shell interpolation. No automatic elevation, persistence, host configuration, network access, package installs or git push.

Approval must be user-visible, specific to operation and data/target, scoped to candidate or configuration hash, expires, and cannot be granted by agent text. Changing scopes or target invalidates approval. Independent integration gate must run even for trusted external mentors. Emergency stop cancels owned processes and prevents new scheduling. Record user decisions and blocked attempts without secrets.

## Execution isolation

Implement a platform interface for policy preflight, start, stream, terminate entire owned process tree, collect outputs and cleanup. Time, memory, process count, output and disk limits. Network denied unless separately approved and technically enforced. Do not treat Git worktrees, process IDs, a temp directory, job objects alone, or environment cleanup as a security sandbox.

Windows: evaluate an actual restricted-token/AppContainer approach plus appropriate process/resource management and filesystem/network restrictions; verify viability for required Git/build tools, child processes and IPC. Linux: preserve validated isolation if available; evaluate namespaces, filesystem restrictions, cgroups and seccomp as appropriate to supported kernels and privilege model. These are candidate technologies, not proof of isolation. Define supported OS versions after audit. If prerequisites are absent or a negative test fails, execution backend is unavailable. WSL may be an explicit transition for existing tested workflow, never masquerade as native Windows execution. No fallback to unisolated execution.

## Provider and credential safety

OS credential store (Windows Credential Manager; Linux supported secret service or an explicitly designed safe alternative), references only in config/SQLite. If secure storage unavailable, do not silently save plaintext; permit session-only key if implemented. No key in logs, screenshots, CLI argv, exported bundles, crash reports, prompt text or environment inherited by agents. Redact structured and raw output, document limits of redaction. Scope credentials to provider and destination. Network requests require approved destination, TLS for remote by default, redirect handling and request timeouts; protect broker from unintended internal endpoint access. Remote provider egress shows which project data will leave machine. Default local-only; respect provider terms and official authentication flows.

## Budgets

Paid usage off by default. Per-call, per-run, per-project and per-provider token/cost caps, concurrency and rate controls. Reserve conservative estimated maximum cost before request where pricing/caps are known; settle actual when reported. Track pending, reserved, actual and uncertain separately. Parallel requests must not overspend the same budget. If exact maximum cost cannot be bounded, block automatic paid call or require explicit user approval acknowledging uncertainty. Unknown usage is unknown, not zero. CLI/subscription usage shown separately; no assumption that subscription grants unlimited API usage or a measurable reset. No automated bypass of provider limits. Cancelled or timed-out calls can still be billed; reconcile conservatively. No real paid provider testing without authorization.

## Integrity, logs and recovery

Git base/candidate refs and test definitions hashed. Verifier uses trusted fixtures outside agent write scope. Detect changed test criteria, binary additions, unexpected dependencies and unsafe paths. Never mark verified based solely on a model saying “done.” Preserve dirty worktrees and user files. Export must be opt-in, redact credentials and avoid unnecessary source/terminal content. Keep bounded logs and versioned backups. No default external telemetry. Audit logs include actions, actor, target, result and timestamps, not hidden model reasoning. Archive/purge should show consequences. Explicitly document residual risks (malicious code, dependencies, denial of service, model errors, provider trust).

## Negative tests required

Attempt file access outside worktree via absolute/relative paths, symlink/reparse, unapproved writes, credential read, denied network, unexpected child process, runaway resource use, cancellation of descendant, process crash/restart, unauthorized merge/push, expired or changed approval, malicious prompt from repo, raw terminal escape, provider redirects, log secret leakage, budget concurrency and uncertain request settlement. Tests are controlled and harmless on a disposable fixture; no tests against real user files or production networks. Report pass/fail/unavailable per OS. Failure blocks the affected feature, not only a warning in the UI.

## Configurable autonomy and lead authority

Manual, Collaborative and Autonomous are preset policies, not levels of host privilege. Users can narrow or edit safe settings; no profile can disable mandatory isolation, budget/egress enforcement, independent verification or approval for protected actions. Lead models may select roles, prioritize, delegate, request revisions and recommend re-planning only within the approved plan, bounded depth/count and effective policy. They cannot grant rights to each other or approve their own merge, spend or egress. Agent memory and imported configuration are untrusted; proposals to change prompts/strategies require versioned validation and controlled promotion. Changes to live prompts/config do not silently mutate active run snapshots.

A model's suggestion to modify Nyra_Nexus itself is treated as ordinary code in a separate candidate worktree; never replace the running core, policy or verifier automatically. Runtime agents cannot alter trusted tests or the system's security controls. Distinguish the developer implementing this spec from runtime agents; the former follows its own environment permissions and must not evade restrictions. For chat attachments, reject path traversal/oversize/unsupported formats, use scoped references and explicit external disclosure. Never route a conversation or attachments to an external provider merely because a lead asks. Audit and show denied actions without leaking sensitive content.
