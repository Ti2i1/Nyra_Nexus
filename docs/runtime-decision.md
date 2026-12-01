# Runtime decision

## Keep the existing worker and separate the management application

The Python worker stays in place. The desktop console uses Python's HTTP and SQLite libraries, compact subprocess boundaries and static browser assets. A platform launcher changes how the interpreter is delivered. The existing worker, repository protocol, acceptance checks, review and recovery retain their interfaces.

The prior worker measured **17,700 KiB RSS** and **0.02 CPU-seconds over a ten-second idle sample** in the Linux Cloud environment. The sample had a completed reference project, no inference call, no GPU use and a two-CPU cgroup allocation. It measures the worker process and gives no comparison with a Rust or Go implementation. The browser and model server have separate budgets. The target Haswell/Turing computer still needs measurement.

In the portable Linux preview, the console used **34,276 KiB RSS** and **0.01 CPU-seconds**, and the idle worker used **30,024 KiB RSS** and **0.00 CPU-seconds** over a 10.002-second sample with four dashboard requests. The measurement used the completed reference lab on a two-CPU Cloud allocation. RSS figures are per process and can include shared pages. Chromium, Git operations and the model server were outside this sample. Run `python3 packaging/profile.py /path/to/portable/Nyra_Nexus` to repeat the measurement on Linux. [Measurement data](../research/results/console-runtime.json)

| Concern | Decision and trade-off |
| --- | --- |
| CPU and memory | Inference dominates active compute in the measured small-model studies. A blocking worker and adaptive polling already consume little while idle. Preserve locality and measure its wall time and working set before rewriting it. A browser tab does add a separate renderer cost. |
| Parallel agents | Most waits occur in external model requests, tests and subprocesses. Process isolation and admission control matter even when the language supports cheap tasks. Use one controlled worker on the initial single-GPU profile. Later measure memory and queue cost before allowing more independent slots. |
| Processes and safety | The critical boundary is the OS, protected Git refs and checked state transitions. Retain the Linux namespace, seccomp and resource-limit path. Windows process control, Job Objects or AppContainer alone do not establish parity with the Linux checks. An isolated Windows-backed execution boundary needs independent design and adversarial verification. |
| Windows and Linux | The console and discovery can be native on both systems. Development executes through the existing preflight-capable Linux/WSL2 backend. The boundary avoids sending unverified candidate programs to a native Windows process. |
| Distribution | For this preview, a portable folder with one executable is easier to inspect and update than a self-extracting one-file binary or a service installer. The latter options add temporary extraction, elevated setup or maintenance surfaces. Git and the Linux sandbox remain system dependencies. |
| Maintainability | Keep a small, testable control plane with no runtime PyPI dependencies and no frontend bundler. Use modules and configuration contracts that small models can inspect one task at a time. Existing model studies show that scoped edits and exact-commit evidence help. They do not prove a language-specific advantage for future coding models. |
| Future Rust or Go components | Go's process and concurrency APIs or Rust's memory-safety primitives can be useful for a measured scheduler, transport or isolation helper. Prototype that component independently once traces show a bottleneck or a platform requirement. Preserve wire semantics, storage migrations and failure recovery while comparing it. |

No equivalent full implementation was benchmarked in Rust or Go. Porting the current worker now would move the validation effort without proving that it improves model throughput, operator experience or sandboxing. A later migration should show a measurable benefit under comparable inference and test workloads, and pass the existing regression suite plus platform-specific boundary tests. [Go process API](https://pkg.go.dev/os/exec) · [Rust process API](https://doc.rust-lang.org/std/process/) · [Windows AppContainer](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation)

## Management boundary

The HTTP console binds to `127.0.0.1` and expects the launcher-provided bearer capability. The launcher places it in the URL fragment so it stays out of normal HTTP paths. The UI clears the fragment and keeps the capability in session storage. Mutations check the exact origin. The application allows only named operations and uses text rendering for repository and model output. Use it as an operator console on a trusted host.

The database remains the source of truth for task lifecycles, Git versions, reviews, provider accounting and memory. The console reads the actual records, supervises an owned worker and calls the existing approval and integration paths. The assets do not connect to external script or image services. [Console guide](console.md) · [Security policy](../SECURITY.md)
