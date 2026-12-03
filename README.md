<div align="center">
  <img src="docs/assets/cover.svg" alt="Nyra_Nexus â€” hybrid AI orchestration for continuous software development" width="100%">
  <br>
  <a href="docs/install.md">Installation</a> Â·
  <a href="docs/architecture.md">Architecture</a> Â·
  <a href="research/README.md">Research</a> Â·
  <a href="SECURITY.md">Security</a> Â·
  <a href="ROADMAP.md">Roadmap</a>
</div>

# Nyra_Nexus

**[Proprietary source notice Â· All rights reserved](LICENSE)**

Nyra_Nexus is a local-first workbench for collaborative software development. Its Arctic Bloom desktop connects to a private Go core that stores registered folder/Git projects and provider profiles in SQLite.

> **Development candidate: personalization and peer communication (Update 08).** See [settings and signing](docs/settings-and-signing.md). The settings page controls recommended or custom limits and Arctic Bloom appearance; task agents can send direct messages and inspect the roster. The native desktop now offers multiple leads, adaptive workers, source-grounded candidate edits, a dependency queue, dynamic runtime worker lifecycle and resumable SQLite checkpoints. See [task engine pilot](docs/task-engine-pilot.md) for the actual scope and limitations. Native agent code execution and production Windows acceptance are still open.

## Try the Windows development build

In this development checkout, double-click **`releases/windows/Nyra_Nexus.exe`**. The application opens its own window, starts its core and initializes the registry. Windows needs WebView2; Git is optional for ordinary folder projects. Model discovery uses a separately configured loopback service. See the [build and installation guide](docs/native-desktop.md) and [verified capabilities](docs/IMPLEMENTATION_STATUS.md).

![Windows desktop showing a real project registration](docs/assets/windows-dashboard.jpg)

| Edition | Local build directory | Current evidence |
| --- | --- | --- |
| Windows Desktop | `releases/windows/` | Window launch, persistent projects, loopback provider metadata and registry upgrade/rollback tested. Native task execution pending. |
| Linux Server | `releases/linux-server/` | Planned headless Debian/Ubuntu application with authenticated web access and systemd. Package pending. |
| Linux Desktop | `releases/linux-desktop/` | Shared Wails/Svelte desktop source. Core tests ran in Ubuntu WSL2. Native GUI package and launch pending. |

The reference PC has a Core i7-5820K, 64 GB RAM and RTX 2060 Super. Minimum supported hardware is under evaluation. The Python research runtime remains available for local inference, sandboxed Linux workers and independent verification. Its features and measurements below describe the research distribution. [Research results](research/README.md) · [Contributor guide](CONTRIBUTING.md) · [Security](SECURITY.md)

## From a task to a checked commit

<img src="docs/assets/architecture.svg" alt="Local path: SQLite project journal, local worktree, sandbox tests and review, Git integration. Optional path: operator-approved packet, budgeted provider call, project handoff." width="100%">

- **Local development** runs through llama.cpp or a compatible local API. Planning, implementation, review and proposal roles can share one resident model. The repair workflow uses exact edits and can carry a prior candidate forward when its base commit still matches.
- **Project memory** keeps task history, decisions, failed checks and verified lessons in SQLite. Git stores the code and links each result to a commit. Later tasks can retrieve relevant lessons and continue from verified work.
- **Frontier assistance** uses an operator-previewed packet and a durable reservation for requests, tokens and estimated cost per provider and project. Claude and Gemini use official API adapters. Codex uses a separate optional report review through its official CLI, with at most one scheduled attempt per project in 24 hours.
- **Controlled integration** keeps candidate code in a detached worktree. Acceptance tests and review run before Nexus updates its integration ref. Research audits verify exact commits. The direct frontier patch workflow also runs its independent audit before promotion.

The default development loop runs locally. Each worker handles one model request at a time. This makes the initial deployment practical with a single model slot and lets the operator account for model changes, memory pressure and inference time. The Windows configuration can run inference on the host while the worker and test sandbox run under WSL2. [Architecture](docs/architecture.md) Â· [Hybrid operation](docs/hybrid.md) Â· [Windows and WSL2](docs/wsl2.md)

## Start the local console

Run the executable from an extracted portable archive. From source on Linux use `./launch.sh`. With Python 3.11 or newer on Windows use `Launch-Nyra_Nexus.cmd`. The launcher prints a private loopback session URL and opens it in your system browser.

The console shows detected models and actual hardware readings, manages projects and worker controls, and displays checked Git diffs, journals and quota reservations. On Linux and WSL2, **Run workflow lab** verifies the pipeline with real Git and sandbox checks. Native Windows provides management and inference setup. Development execution still requires the Linux sandbox. [Console and upgrade guide](docs/console.md) Â· [Technology decision](docs/runtime-decision.md)

Version 0.2.0 uses Python for the worker and local control plane. The browser interface uses static HTML, CSS and JavaScript. Portable packages bundle the Python runtime. The current footprint measurements cover an idle Linux worker and control plane. They exclude the browser and do not compare a Rust or Go implementation. [Measurement data](research/results/console-runtime.json)

## Run the reference workflow

On Linux or WSL2, install Python 3.11 or newer, Git, Bubblewrap, libseccomp and util-linux. The installation guide covers the required namespace permissions and verified environment. From the extracted repository root run:

~~~bash
python3 -m venv .venv
.venv/bin/python -m pip install .
.venv/bin/nexus demo .nexus-demo/first-run
.venv/bin/nexus --config .nexus-demo/first-run/nexus.toml report
~~~

The reference provider produces a deliberate test failure. Nexus records it, retries the task, verifies the revised code and integrates the approved commit into `refs/nexus/integration`. The demo runs without model weights, an API key or a GPU. To connect a real model or configure a project, use the [installation and operation guide](docs/install.md).

## Evidence and status

| Capability | Status | What the evidence covers |
| --- | --- | --- |
| Persistent queue, bounded retries, sandboxed tests and Git recovery | **Implemented and tested** | Simulated reference runs exercise a real test failure, retry and Git integration. Restart tests cover interrupted promotion. |
| Local model development on Linux | **Measured with real inference** | Qwen3.5 4B and 9B executed real code tasks on a two-thread Cloud CPU. In a short paired repair campaign, each Q4 variant produced one of two independently verified results. |
| Collaboration and mentorship | **Experimental** | Both inventory application workflows ended at 2 of 16 acceptance tests. The solo arm was stopped after repeated output truncation. An interval repair completed with a carried-forward Git draft and a tested counterexample. It passed 7 acceptance tests and an independent 500-case suite. |
| Claude and Gemini, plus the Codex review interface | **Implemented and exercised with simulations** | Adapter shapes, quota behavior and workflow integration have automated coverage. Authenticated calls and billing have not been verified. |
| Broad project autonomy and target-machine deployment | **Planned or pending measurement** | The RTX 2060 Super, live WSL2 deployment and long-running multi-project operation remain to be verified. The network-management application is a future reference project. |

In the mentor experiment, forwarding an unchecked 9B suggestion reduced the number of passing tests from five to three. Continuing from the exact earlier draft with a tested correction produced the independently verified result. That finding motivates the design of the handoff and memory layer. Source data, including unsuccessful trials and the limits of each comparison, is part of this repository. [Research index and datasets](research/README.md)

## Operate within the trust boundary

Keep the managed repository, trusted checks, private state and writable paths separate. The sandbox mounts code and checks read-only, limits process resources and denies candidate network access. The local model endpoint and operator control plane belong to the trusted side. Review gates and in-process audits provide useful evidence for cooperative candidates. See the security policy for the boundaries of that evidence, especially when testing deliberately hostile code. [Security policy](SECURITY.md) Â· [Example configurations](docs/install.md#configure-a-project)

## Project direction

The next priority is a reproducible path from local development through a narrowly scoped escalation to an independently verified release. Longer studies will test cost per verified task, reuse of successful lessons, and release reliability on the target hardware. The network-management reference project will start with an offline inventory and proceed through separate, testable milestones. [Roadmap](ROADMAP.md) Â· [Contributor guide](CONTRIBUTING.md) Â· [Instructions for AI contributors](AGENTS.md)

### Update 04 source candidate

The collaboration pilot now includes request-correlated Debug center diagnostics, optional recovery from exhausted local retryable worker failures, a hard model-call budget guard, and literal search / line-range tools over explicitly approved source snapshots. See [the current gate inventory](docs/IMPLEMENTATION_STATUS.md) and [the pilot instructions](docs/local-team-pilot.md). Native execution and full release acceptance are still open.

### Adaptive runtime pilot (Update 05)

See [adaptive-campaign-pilot.md](docs/adaptive-campaign-pilot.md) for the current source candidate, optional worker selection, parallel provider lanes, continuous proposal cycles, provider health and source selection. Native execution and full release verification remain open.
