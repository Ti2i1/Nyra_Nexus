# Installation and operation

Nyra_Nexus runs the worker and test sandbox on Linux or WSL2. Its hardware benchmark also runs natively on Windows with Python and a suitable llama.cpp build. Runtime names are `nexus` for the CLI and import package, and `nexus-local` for the Python distribution.

## Linux prerequisites

Install Python 3.11 or newer, Git 2.36 or newer, Bubblewrap with `--disable-userns` and `--size`, libseccomp 2 and `prlimit` from util-linux. The kernel must allow the namespace configuration used by Bubblewrap. The preflight uses the actual test launcher and checks mounts, blocked syscalls, namespace separation and limits.

On Debian or Ubuntu with packages that meet those versions:

~~~bash
sudo apt update
sudo apt install python3 python3-venv git bubblewrap libseccomp2 util-linux
bwrap --version
bwrap --help
~~~

On systems that restrict unprivileged user namespaces, follow the distribution's guidance for allowing its packaged Bubblewrap executable. The worker refuses to run tests when the preflight fails. Run the worker as an ordinary user. Do not remove the sandbox flags to get past a failed check. [Ubuntu AppArmor and user namespace notes](https://documentation.ubuntu.com/release-notes/24.04/)

## Install from source and run the reference demo

From the repository or extracted source archive:

~~~bash
python3 -m venv .venv
.venv/bin/python -m pip install .
.venv/bin/nexus demo .nexus-demo/first-run
.venv/bin/nexus --config .nexus-demo/first-run/nexus.toml doctor --sandbox-only
.venv/bin/nexus --config .nexus-demo/first-run/nexus.toml events --task 1
git -C .nexus-demo/first-run/repo log --oneline refs/nexus/integration
~~~

Build isolation may download setuptools. Nyra_Nexus has no Python runtime dependency outside the standard library. For an offline build, use a build environment with setuptools 77 or newer and wheel already installed, then run `python -m pip wheel --no-build-isolation --no-deps --wheel-dir dist .`. Install that wheel with `python -m pip install --no-index --no-deps dist/*.whl` in the runtime environment.

Use a new demo directory for each run. The state, worktrees, checks and fixture project are generated locally. The first candidate fails the hours conversion. The second passes and is integrated into the separate ref. This sequence tests orchestration with a deterministic provider.

## Configure a project

1. Place an operator-owned configuration file next to the managed Git repository, private state directory and independent check directory. Copy [nexus.example.toml](nexus.example.toml) to that location and set the paths and `base_ref`. The four paths, including the Nyra_Nexus installation, must satisfy the separation rules in the [security policy](../SECURITY.md).
2. Set `writable` to specific source subpaths. Set a trusted test command. Test code sees the candidate at `/project` and the checks at `/checks`. The runner supports direct in-process tests, such as Python unittest. Tests that require subprocesses, sockets or a writable project tree need a different operator-owned execution boundary.
3. Start your local model server. The server owns model, CUDA or CPU placement, context, slots and memory. Use the same model alias in its configuration and Nyra_Nexus. Enable structured response settings only if the server advertises support.

Example llama.cpp server invocation for a local GGUF you obtained separately:

~~~bash
llama-server -m /path/to/coder.Q4_K_M.gguf --alias nexus-local \
  --host 127.0.0.1 --port 8080 --parallel 1 --ctx-size 8192
~~~

Then operate the worker from the virtual environment:

~~~bash
source .venv/bin/activate
nexus --config /path/to/nexus.toml doctor
nexus --config /path/to/nexus.toml submit "Document the output format" "Add the missing output example."
nexus --config /path/to/nexus.toml run --drain
nexus --config /path/to/nexus.toml report
nexus --config /path/to/nexus.toml metrics
~~~

`run` stays in the queue loop, `run --once` handles at most one eligible attempt, and `run --drain` finishes queued work and exits. Stop the worker and use the same operator configuration to restart or recover it. The working branch and the Nexus integration ref have separate lifecycles. Review the integrated changes before selecting them for another branch or deployment.

For an OpenAI-compatible local server, set `provider = "openai-compatible"` and its loopback `/v1` base URL. Model placement differs by server. Start with one slot and measure your setup using the [hardware study](hardware-study.md). For external help, start with the disabled [hybrid policy example](hybrid.example.toml) and the [hybrid operation guide](hybrid.md).

## Windows and WSL2

Install the worker, Git, the private state and checks in the Linux filesystem of a WSL2 distribution. Inference may run on the Windows host. The dedicated setup guide covers disabling Windows executable interoperability, Mirrored and NAT networking, native llama.cpp, Atomic Chat, and the worker's preflight checks. Native Windows support is limited to the hardware benchmark. [WSL2 installation and connection modes](wsl2.md)

## Developer verification

~~~bash
.venv/bin/python -m unittest discover -s tests -v
~~~

The suite uses real Linux sandboxing and Git. It uses simulated or loopback inference where model behavior is under test. The tests need neither commercial provider credentials nor downloaded GGUFs. [Verification record](verification.md) · [CI workflow](../.github/workflows/ci.yml)
