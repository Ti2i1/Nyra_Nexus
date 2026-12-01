# Architecture

Nyra_Nexus has a local control plane. SQLite records what work is authorized and what happened. Git carries exact source states. An operator owns model credentials, resource limits, allowed paths and the definition of a passing test. Models supply proposals and advice.

<img src="assets/architecture.svg" alt="The local development path and the optional provider escalation path" width="100%">

## Task lifecycle

1. `store.py` persists submitted tasks, approvals, prerequisites, attempts and events in SQLite using WAL. Each state directory is private, associated with one project, and protected by a worker lock. The queue checks dependency status and the worker confirms the prerequisite commit is an ancestor of the active base.
2. `engine.py` claims an eligible task, creates a detached worktree from the integration ref and builds a bounded context. The classic workflow plans and proposes complete files. The repair workflow first reproduces a failing baseline and accepts up to eight exact replacements in visible source. A previous candidate can seed the retry when its base still matches.
3. `git.py` validates path permissions, rejects unsafe traversal, symbolic links and filters, and creates a candidate with a known parent. The worker tests that worktree through `sandbox.py`. The review role sees the diff from the recorded base and the acceptance results.
4. Approval writes a durable prepared integration intent. Git then compares the expected integration ref before advancing it. The journal records completion after the ref update. A restart can finish or recognize a prepared update. A changed base invalidates the old review. An interrupted attempt consumes the configured attempt budget.
5. The worker continues with queued work. In idle periods it may create a proposal if the operator enabled proposals. Proposals require approval. Exhausting local attempts records a help-needed signal in the journal.

## Boundaries and configuration

| Surface | Implementation | Operational boundary |
| --- | --- | --- |
| Operator configuration | `config.py` | Read at startup into settings. Keep configuration, source, check mounts and state separate. |
| Candidate execution | `sandbox.py`, `process.py` | Read-only mounts for code and checks, bounded temporary filesystem, separate namespaces, blocked network and child processes, and explicit resource limits. |
| Local inference | `provider.py`, `platform.py`, `doctor.py` | One in-flight request per worker. Loopback or validated WSL2 NAT. Bounded context, response and wall time. Backend owns model loading and compute placement. |
| Hybrid assistance | `hybrid.py`, `frontier.py` | An operator previews a bounded packet and approves its fingerprint. Quota is reserved before dispatch. Routes are disabled unless explicitly enabled. |
| Supervisor | `supervisor.py` | Optional official Codex CLI in its own work directory with read-only execution settings and a durable scheduled quota. The CLI remains in the operator trust domain. |

The broker records accepted packet hashes, actual usage when reported, failed attempts, and rate-limit cooldowns. Approved advice is tagged as unverified. External task drafts enter the proposal queue. For a direct external patch, the nominated task, worktree, trusted checks, independent audit and local review all apply before ref promotion. The broker and the test runner have distinct credential and network boundaries. [Security policy](../SECURITY.md) · [Hybrid operation](hybrid.md)

## Project memory and evidence

The journal records test failures, prior candidates, model errors, source changes, review outcomes, operator decisions and usage. A compact subset goes into local prompts. Verified lesson retrieval in `memory.py` ties an operator-assessed explanation to an advice packet, the exact integrated commit and the independent suite hash. It uses scoped lexical matching. The `nexus.hybrid board` command exposes project context to authorized operators and collaborators.

Recording that a commit passed is stronger evidence than recording that a model approved it. Independent checks run against the exact integrated or proposed commit. Existing audits can import candidate code into the verifier's own interpreter, so the audit demonstrates functional behavior for cooperative candidates. An evaluation designed for antagonistic candidates needs a separate verification process and protocol.

## Research entry points

`experiment.py` seeds fixed development fixtures. `campaign.py` runs real-model workflows and counts independently verified results under a time budget. `hardware.py` measures inference profiles on Linux or Windows. `collective.py` compares a delegation workflow against an iterative solo model on a fixed application. `hybrid_trial.py` compares different handoffs on the same interval repair and preserves negative evidence. Experimental modes use their own workspaces. [Research index](../research/README.md)

## Deployment envelope

This preview uses a single worker per project state and a single candidate at a time. It relies on an installed Git and Linux sandbox and currently supports tests that can run with read-only code and without child processes. External provider budgets are enforced per project and route, with provider account limits managed separately. Deployments remain responsible for inference process resource limits, backup and retention. Target-machine validation, long-running operations and multi-project scheduling are tracked in the [roadmap](../ROADMAP.md).
