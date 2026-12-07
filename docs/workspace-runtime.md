# Update 09: workspace autonomy

## First run

Register an existing or new folder, including an empty folder. Enable Task engine, Candidate edit mode and Automatic project workspace. Existing templates retain their limits: apply global defaults or choose up to 24 tool actions per phase and 32 tasks per run. Start with one lead and optional workers. Approve eligible project source and candidate data for the configured provider destinations. A separate CLI usage approval is required for Codex. The original CLI login is used; there is no separate API key or quota bypass.

The core selects eligible UTF-8 files automatically (up to 256 files, 256 KiB each, 8 MiB total). Hidden paths, symbolic links, generated/vendor folders and sensitive-looking names are excluded. This is not a secret scanner: source content may still contain secrets. The scope is a snapshot, not an unrestricted filesystem. Legacy per-file selection remains optional. Empty source is valid.

Codex runs with its native CLI isolated from the real project, but its Nyra broker prompt now explicitly permits all offered Nyra tools. `stage_write` creates or replaces a full candidate file; existing files require a fresh read and concurrent stale revisions fail. Candidates support up to 64 changed files, 256 KiB changed text and bounded JSON/IPC transport. A run can save its candidate draft even after a task failure or cancellation. The original project is not automatically overwritten. The UI displays the separate local candidate folder when available. Review and integrate files yourself. Syntax checks alone do not prove build/runtime correctness.

`retry_task` and `withdraw_task` are lead supervision tools. A withdrawal does not satisfy dependencies. With Continue other workers enabled, the scheduler may enqueue one extra lead recovery review if the original task and call allowances permit it. Existing provider permission boundaries, stop control, and request quotas remain. There is no unlimited unattended runtime, automatic leader replacement, unrestricted host shell or automatic merge in this version.

## Experimental Docker command tool (optional)

Leave disabled for the first model acceptance run. To enable later, use a trusted locally installed Linux-container image, for example a Go development image matching the project. The installed local Docker engine must already be running. Nyra checks the engine and pins the image ID; it does not pull images or silently fall back to a host shell.

When enabled, agents can request `NYRA_TOOL {"name":"run_command","command":"go test ./..."}`. Every invocation copies the eligible source and current candidate into a new disposable container using a tar stream. The command runs inside that container, not through the host shell. No host directory is mounted. Nonroot execution, read-only root, temporary writable filesystems, dropped capabilities, no-new-privileges, resource limits and a three-minute command timeout are requested. Container cleanup is best effort. Docker and the trusted image remain part of the trust base. This setup is not independently security-certified.

Networking is off by default. Enabling it explicitly permits network access, potentially including the LAN and transmission of project data. Downloads and command-generated files exist only for that invocation and are not imported into the candidate. Keep source changes with Nyra edit tools; commands can perform builds, tests and dependency installation in the same invocation, subject to the image and network policy. A command exit code is a real observation, not independent proof of test coverage; codes 125–127 may indicate container startup or command failure.

## Validation and limitations

The new source candidate has automated non-database Go tests under the race detector using a temporary Go 1.23-compatible module and a blank SQLite import stub (no SQLite tests run). Model responses and container execution are simulated in fixtures; container arguments and archive contents are checked. Settings tests and extracted TypeScript component scripts are checked separately. Real Windows build, production SQLite, Svelte templates, live Codex/Atomic Chat calls and Docker execution remain unverified in this environment. No Windows executable is included.
