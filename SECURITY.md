# Security policy

## System and scope

Nyra_Nexus is an operator-controlled Linux or WSL2 worker. The relevant surfaces are the task queue and SQLite journal, managed Git repositories, sandbox test runner, local inference connection and optional Claude, Gemini and Codex paths. The current source archive is a private research preview. Security fixes are tracked on the repository's main branch.

## Trust boundaries

- The operator controls the host, configuration files, provider credentials, model server, protected state directory, trusted checks and access to Git refs.
- Model responses, candidate source, task text and material imported into prompts are untrusted. Task proposals, model approval and a successful test run grant no authority to alter project policy or send data externally.
- Candidate code runs within the Linux sandbox. Providers and the optional Codex subprocess operate outside that candidate sandbox. Their service and credential access depend on operator configuration and their own execution boundaries.
- Keep the managed repository, trusted checks, private state and Nyra_Nexus installation disjoint. Under WSL2, keep the worker, Git project, state and checks on the Linux filesystem and disable Windows executable interoperability for the worker distribution.

## Security invariants

- Model-generated changes stay within operator-approved paths. Git promotion uses a checked commit and compares the expected integration ref before updating it.
- Tests use read-only project and check mounts, a limited temporary filesystem and a minimal environment. Namespaces, seccomp and resource limits deny candidate networking and subprocess creation and bound CPU, wall time, memory, output and file sizes. A failed preflight prevents normal worker processing.
- Local inference is limited to loopback or the validated WSL2 NAT gateway. Secrets are resolved by the operator's configured environment. The direct broker accepts a previewed payload fingerprint, reserves quota before dispatch, and attaches authentication only to the official endpoint.
- Journal recovery must preserve budgets, distinguish prepared from completed work, and avoid reusing a stale review after the base changes. Provider notes remain advisory until the applicable approval or verification path completes.

## Reporting vulnerabilities privately

Use the repository's private vulnerability reporting feature if available, or the private contact channel supplied by the repository administrator. Keep security details out of public issues and pull requests. Include the affected commit, runtime and configuration, the observed impact, and the smallest sanitized reproduction or evidence. Exclude credentials, private prompts, client files and unrelated data.

Prioritize issues that cross a trust boundary, expose credentials or operator data, bypass budgets or approvals, alter protected state or refs, or let a candidate escape the intended test environment. Include the conditions that make the issue reachable. Provider outages and failed model reasoning are operational research observations unless they cause a security control to fail.

## Known limitations

Independent research suites run separately from the acceptance suite and may import candidate code into the same process as the checks. They establish functional evidence for cooperative candidates. Deliberately hostile code needs a separate verifier process and a stronger isolation boundary. The worker's resource checks cover candidate tests. Limit model-server resources at deployment.

The optional Codex CLI path belongs to the operator trust domain. Its read-only execution option governs writes. The CLI must be trusted with the files and data its deployment can read. The broker's project-local estimates must be paired with external account limits where those limits matter. [Architecture](docs/architecture.md) · [Hybrid operation](docs/hybrid.md)


## Local console

The management server binds to numeric loopback. Its per-launch bearer capability is required for API access. Host and origin checks restrict browser access, and policy files and provider credentials remain operator-owned. Keep the launch URL private. Do not mount the console behind a public proxy. The browser renders model and repository output as text. Native Windows management does not execute development candidates. [Console guide](docs/console.md)
