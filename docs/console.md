# Start the Nyra_Nexus console

Nyra_Nexus runs a native local launcher and uses the system browser as its interface. It does not expose a hosted service. The browser session, projects, worker processes and model logs remain on your machine.

## Linux

1. Extract the Linux x86-64 portable archive to a directory on your Linux filesystem. Keep the executable and its `_internal` directory together. Run `./Nyra_Nexus`. From source, run `./launch.sh` with Python 3.11 or newer instead.
2. Open the browser URL printed by the launcher if the browser did not open. Keep that session URL private.
3. In the console select **Run workflow lab**. This creates a fresh reference project and exercises real Git, sandbox, tests and review using the deterministic reference provider.

To run development workers install Git, Bubblewrap, libseccomp and util-linux with your distribution's system package manager and provide `/usr/bin/python3` for the supplied check runner. For Debian or Ubuntu use `sudo apt install git bubblewrap libseccomp2 util-linux python3`. The console checks availability. A worker runs the full preflight before claiming work. [Linux requirements and diagnostics](install.md)

The local release build targets x86-64 and uses Debian 13 system Python. Older Linux distributions require a build from a compatible image or the source launcher.

## Windows

From a source archive with Python 3.11 or newer installed, double-click **Launch-Nyra_Nexus.cmd**. A Windows portable build produced by the package workflow starts with **Nyra_Nexus.exe**. The native console displays hardware information, discovers local model APIs and can start an installed llama.cpp executable with an existing GGUF file.

To enable a development worker today, run the Linux launcher inside an installed, preflight-capable WSL2 distribution. Put the source and Git projects in its Linux filesystem. Use `./launch.sh --no-browser` and open the printed loopback address in the Windows browser when localhost forwarding is available. Model inference can remain native on the Windows host. Configure WSL2 Mirrored or validated NAT as appropriate. These Windows paths need live target verification. The worker refuses to execute candidate code natively on Windows until a suitable isolation backend exists. [WSL2 networking and sandbox setup](wsl2.md)

## Connect models and create a project

- **Inference** discovers advertised model IDs from a small set of known loopback endpoints. Use **Query a custom loopback URL** if the server is on a different port. Discovery does not download weights or assume the server has a working completions API.
- **Start installed llama.cpp** launches only a user-selected binary and existing GGUF after explicit confirmation. The console records its options and logs. Adjust the GPU layers and context to fit your hardware. Start Atomic Chat, Ollama or compatible servers using their own applications and select their endpoint in the project editor. Externally started servers keep their own lifecycle.
- **Add project** accepts a local Git repository and a separate directory of trusted unittest checks. Select a base Git ref, restrict writable subpaths and choose the model. The same setup can register a previously configured project without replacing its files or database.
- **Safety checks** runs the actual Linux sandbox preflight. There is a separate option to probe the configured local model. **Queue goal** adds objectives, acceptance criteria and optional existing task dependencies. **Start** activates the project worker. The console uses one worker at a time to preserve inference resources.
- **Pause** and **Stop** let the active attempt or model call finish before stopping the worker. With CPU-only inference this can take longer than a dashboard refresh. **Resume** uses the same Git ref, task queue and journal. Selected local-only workers can autostart on the next console launch. The journal and worker log show activity. Task diffs are read from recorded Git commits.
- **Memory** displays handoffs and recorded decisions and can search independently verified lessons. **Models & limits** displays role assignments and execution boundaries. Local model settings can be edited while a console-managed worker is stopped. Existing external project configs stay under operator ownership.
- **Escalations** edits Claude and Gemini routes, tracks project-local quota reservations and previews the exact payload. Dispatch requires explicit approval and uses the official adapter. Advice can be attached to a queued task. Provider-suggested tasks enter the approval queue. Advanced verified-patch and lesson operations remain available through the existing hybrid CLI. [Hybrid operation and provider behavior](hybrid.md)

The console checks whether the documented environment variables exist and keeps their values out of the browser. Obtain Claude and Gemini credentials through the providers' official interfaces. Configure `NEXUS_ANTHROPIC_API_KEY` or `NEXUS_GEMINI_API_KEY` in the operator's process environment. Codex requires its installed official CLI and separately configured login. Its scheduled path is disabled by default and requires explicit confirmation per start when enabled in a project's configuration. No package installation, large model download, external sign-in or paid request is automatically performed.

## Shut down, back up and update

Use **Shut down console** to drain owned workers. The launcher waits for their current attempts and then stops any local llama.cpp process it started. Closing the browser alone leaves the console running. The worker's lease also stops it at an attempt boundary if the console process disappears. An abrupt termination can leave an independently started or owned inference server running. Check the process and port before restarting it.

The default persistent location is `$XDG_DATA_HOME/nyra-nexus` or `~/.local/share/nyra-nexus` on Linux and `%LOCALAPPDATA%\Nyra_Nexus` on Windows. Set a different location with `--data-dir`. Back up that data directory and any external project repo and state paths while workers are stopped. To update, stop the console, extract the new package into a new directory, and start it using the same data location. Program files and state have separate lifecycles. Build or download changes require the operator. [Security policy](../SECURITY.md)
