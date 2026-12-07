# Update 05 — Adaptive agent pool and continuous proposal cycles

This is a source candidate on Update 04, not a tested Windows binary. Build using the existing release script. All model outputs remain unverified proposals. The earlier team logs contained invented file names and invented test results; do not apply those proposals to the real project.

## Start a real-source pilot

1. Start Atomic Chat and verify the saved provider key. `Thinking: Off` can reduce reasoning overhead if your server honors the option; request SSE usage when supported. Keep the existing 600 s timeout. The Provider availability panel shows local model metadata status separately from inference outcomes. It does not generate paid health-check calls.
2. In Agent workspace choose a project and **Find source files**. Review the filenames and contents. Select only relevant source files, e.g. README.md, desktop/go.mod, a concrete Go source file and its test file. Do not include secrets or unrelated project data. Select suggested is a starting point, not a confidentiality filter. Enable Require actual source evidence, four read calls/phase, and a specific goal. Empty new-project brainstorming can explicitly turn the requirement off.
3. Set adaptive scheduling on; parallel calls 4, local slots 1 (safe starting point for one RTX 2060 Super). Four workers are available, not compulsory. If all use a single local lane, they remain serial and exchange prior results directly. Independent remote lanes overlap when approved. For local parallel testing, first configure the server to support concurrent sequences, then compare slots 1 and 2; monitor VRAM and aggregate output rate. Do not assume more concurrent requests increase GPU throughput.
4. First do a single cycle. Watch Provider availability, actual active and peak requests, resource graphs, worker status and message trace. If a valid lead selection chooses `WORKERS: none`, no worker requests should be made. A malformed selection falls back to the approved team. Lead output uses the actual selected source snapshot and is labeled unverified.
5. For a sustained experiment enable Continuous proposal cycles and choose 2–3 cycles. Explicitly approve the repeated-call count. Zero is until stopped (loopback only); even local gateways can forward or incur charges. Stops on exact repeated/empty reports or failures, not on semantic completion. Every cycle uses the initial snapshot and a bounded previous proposal. No code is written, tests executed, or new project context refreshed. Closing or reconnecting the core interrupts the run. Stop remains available while the app runs.
6. Export a debug report after one cycle. Include provider metadata status and any atomic server finish reason/timing. Debug export contains request metadata, not raw prompts, credentials or model reasoning.

## Suggested comparison

Use the same project files and goal, same model and thinking mode. Compare adaptive lead-only versus a team, then slots 1 and 2 if server support/VRAM allow. Compare wall time, completed requests, reported output tokens, actual usefulness of source-grounded proposals and failure rate. The output rate metric is reported completion tokens divided by measured call time for reported calls. History points are completion bursts, not raw decoding throughput. Host CPU/RAM/GPU/VRAM are actual samples; unsupported data stays unavailable.

## Open gates

Full Windows build and actual Qwen/Codex execution. Source-changing tools, verified native sandbox, test execution, autonomous repair, persistent dynamic agent creation/deletion, dependency-aware DAG scheduling, multi-project scheduling, background service, crash-resume and independent acceptance remain open. No V1 claim.
