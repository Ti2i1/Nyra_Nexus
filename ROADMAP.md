# Roadmap

The [current delivery sequence](docs/implementation-1.0/docs/06_ROADMAP.md) governs the three editions. The table below records the earlier research roadmap.

Nyra_Nexus advances through measured, reproducible milestones. The current preview works on small operator-prepared projects. Each milestone has an observable outcome.

| Milestone | Work | Evidence required |
| --- | --- | --- |
| Research preview | Persistent worker, local provider, Git and sandbox gates, hybrid broker, research fixtures | Reinstall from archive, run the full suite and reference workflow |
| Operator console | Guided project registration, local inference setup, worker lifecycle, checked diffs and persistent status | Start from an empty data directory and verify a prompted repair in an isolated project from a portable Linux installation |
| Native Windows validation | Test the packaged control plane and Windows-to-WSL provider paths on a real PC. Evaluate a separately isolated Windows worker before enabling execution. | Pass the same authority, resource, filesystem, network and process tests on each supported development backend |
| Target machine | Compare 4B and 9B on the i7-5820K and RTX 2060 Super. Measure CUDA offload, context limits, WSL2 stability and thermal behavior. | Record the actual platform, peak VRAM and independently verified tasks per unit of time |
| Verified handoffs | Compare retries that reuse a tested partial commit, scoped mentor calls and direct frontier patches under matched budgets | Run several tasks, record negative cases, measure the value and cost of reused lessons |
| Limited live frontier pilot | Verify official API authentication, retry behavior and quota telemetry with approved packets. Keep providers disabled by default. | Match provider-reported use to local reservations, test explicit rejection cases and review data shared |
| Sustainable operation | Add backup and recovery exercises, retention controls, versioned storage migrations and operator visibility into stalled work | Demonstrate a long run, forced restart, recovery and replay of the exact prior state |
| Reference network application | Build offline device inventory and snapshot import first. Add read-only monitoring, topology, explicitly authorized SSH and a client viewer in separately tested increments. | Independent release checks for each increment and an operator-owned lab for real device access |
| Multi-project orchestration | Evaluate shared quotas, placement and resource scheduling, and separated validation for hostile inputs | Prove boundary enforcement and measure useful throughput before combining hardware or sharing authority |

The project is privately distributed in the initial phase. A later source-release decision depends on ownership, dependency review and observed operational readiness. [Licensing decision](docs/licensing.md)
