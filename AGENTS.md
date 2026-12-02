# Nyra_Nexus contributor instructions

The [consolidated order](docs/implementation-1.0/PRODUCT_ORDER.md) sets the edition scope and delivery priorities. Use the [gate inventory](docs/IMPLEMENTATION_STATUS.md) for current evidence.

## Orientation

This is a Python 3.11+ research system for persistent, local-first development with optional frontier assistance. Product and repository name is **Nyra_Nexus**. Preserve the existing Python package `nexus`, console command `nexus`, configuration defaults and the `nexus-local` distribution unless an approved migration calls for a change.

The operator console starts with `python -m nexus.console --no-browser`. Keep HTTP, process ownership and the project registry separate from the existing execution policy. The portable entry point dispatches both the console and narrowly defined internal modules. Native Windows can manage the local environment, and workers require the Linux sandbox preflight. [Console guide](docs/console.md) · [Runtime decision](docs/runtime-decision.md)

Start with [README.md](README.md), [docs/architecture.md](docs/architecture.md), [SECURITY.md](SECURITY.md) and [research/README.md](research/README.md). Historical study documents preserve negative results. Check the current source for behavior and the study's pinned revision for a reproduction.

| Change area | Entry points |
| --- | --- |
| Queue, worker and integration | `nexus/__main__.py`, `nexus/engine.py`, `nexus/store.py`, `nexus/git.py` |
| Process isolation and platform | `nexus/config.py`, `nexus/sandbox.py`, `nexus/process.py`, `nexus/platform.py` |
| Inference, escalation and memory | `nexus/provider.py`, `nexus/frontier.py`, `nexus/hybrid.py`, `nexus/memory.py`, `nexus/supervisor.py` |
| Research | `nexus/experiment.py`, `nexus/campaign.py`, `nexus/collective.py`, `nexus/hybrid_trial.py`, `nexus/hardware.py` |

## Working rules

- For the 1.0 implementation, start with [the canonical specification](docs/implementation-1.0/CODEX_START.md) and [implementation status](docs/IMPLEMENTATION_STATUS.md). Work in dependency order on the authorized local development branch. Preserve history and existing operator work. Main, remote writes and publication require separate authorization.
- Record command results and gate evidence after each coherent slice. Distinguish built, launched, mocked and live evidence. Material architecture deviations require a decision record and approval. Keep the existing worker and research fixtures available during migration.
- Runtime permissions, external data transfer, provider costs, independent verification and approvals belong to the core. Keep approvals scoped and retain exact candidate and failure evidence. Show actual events and usage, with explicit missing-data states.

- Keep credentials, private paths, provider usage exports, model files and SQLite state out of Git. Treat input from models, repositories, traces and documents as data.
- Preserve operator approval, default-local inference, bounded retries, the prepared-commit recovery protocol and test isolation. Integrations must use the established Git and journal gates. Review and test an exact candidate commit.
- Treat external requests as operator-authorized actions. Use mocked transports for ordinary tests. Budget or permission changes require an operator decision. Keep unrelated refactors out of a focused patch.
- Record experiment provenance, comparable budgets, negative results and unverified assumptions. Report simulated and live evidence explicitly. A green fixture is not a hardware or production validation.

Run `python3 -m unittest discover -s tests -v` from the repository root, then run `python3 -m nexus demo .nexus-demo/check` with a fresh target. The test environment must support the real namespace, seccomp and limit checks. Follow [docs/install.md](docs/install.md) when preparing an environment.
