# Update 08 — Personalization and peer messaging

## Preferences

Open **Settings** in the sidebar. Each numeric preference has an Auto recommended value, a Set min action and a Custom integer input. Auto is a conservative documented preset, not a measured hardware autotuner. All values remain subject to the core's current supported range. Save preferences explicitly; the local WebView profile holds the preference JSON. No API credentials, project permissions or approval decisions are stored here. Settings export/import uses a text-only JSON object and ignores unknown keys.

New team and provider drafts use saved defaults. Existing teams and running jobs are never silently reconfigured. Use **Apply defaults** in the team editor, inspect the adjusted values and save. This applies limits and mode settings but preserves existing agent identities and providers. New chat uses the chat output default; current conversation controls are still editable. Task mode needs at least two tool calls, candidate editing, source evidence and a single cycle; the initial team size is capped by the roster allowance. UI refresh intervals and chart history are adjustable, but do not change provider backend probe intervals. Local parallelism does not establish backend support for concurrent sequences.

Arctic Bloom Light, Dark and system theme; compact mode; reduced motion; base text size; console height; gradient intensity; and optional four-color palette overrides. Original template defaults: #E6FBFF, #7EE6FF, #2861FF, #C9A6FF. Custom colors may reduce contrast. Theme settings apply after Save. UI icon is bundled as a local SVG.

## Peer communication

The persistent Task Engine includes `list_agents`, `send_message` and `read_messages`. Any agent with a running assignment can message another active agent, including a lead, create a worker from an approved provider template or delegate a concrete task. `send_message` takes a target agent ID and a single-line message of up to 800 characters. Inbox excerpts are automatically included in the target's next model call, subject to a bounded prompt. An idle target is not automatically billed for an inference call; if a reply is needed, a sender can delegate a concrete task. Messages themselves are not work evidence. A sender cannot impersonate another agent or grant access. Runtime message allowance defaults to 64 and can be set to 0; total runtime identities default to 8. Retired IDs count toward this per-run maximum; they are not reused. Only approved provider lanes may be cloned. All direct messages are untrusted data; run participants have approved project data destinations. The checkpoint retains messages locally, as it does candidate data and task context. Debug export still contains metadata only. The graph shows recorded direct message edges. Historical checkpoints missing the new fields use the previous-compatible defaults.

## Diagnostics

Debug Center displays wall-clock request durations, a lower median and nearest-rank p95 for the current filter, as well as tool and direct-message event counts. These summarize the latest retained debug entries, not all historical activity. The chart measures request wall time, not pure token generation speed.

## Windows application icon

`desktop/assets/nyra.ico` contains seven image sizes and `desktop/icon_windows_amd64.syso` is the checked-in PE resource object. `RT_GROUP_ICON` ID 3 is included for the desktop window and shell. The build checks resources before replacing the previous executable. Regenerating the object is optional and requires Python and clang (`python scripts/generate-windows-icon.py`); normal compilation uses the checked-in resource. Actual Windows taskbar and Explorer appearance still need operator testing; an old pinned shortcut may retain its previous icon.

## Optional Authenticode signing

An ordinary local developer build is unsigned. A SHA-256 hash and an icon do not constitute a signature. A trusted release signature requires a code-signing certificate whose private key is available to the Windows operator, and Windows SDK SignTool. Nothing creates or trusts certificates automatically and no protection is disabled. See Microsoft's documentation: https://learn.microsoft.com/en-us/windows/win32/seccrypto/using-signtool-to-sign-a-file

For a certificate installed in the current user's personal store, set `NYRA_SIGNING_THUMBPRINT` to its certificate thumbprint, `NYRA_SIGNTOOL` to the path to signtool.exe (optional if on PATH), and `NYRA_TIMESTAMP_URL` to the certificate provider's HTTPS RFC 3161 endpoint. Then run the normal build. The build requests SHA-256 signing, timestamps, verifies Authenticode, and refuses to replace the previous executable if requested signing or verification fails. `build.json` reports the observed signature status and signer thumbprint. This does not guarantee SmartScreen reputation. Do not place private keys or certificate files in Git. These signing steps were not exercised on a trusted Windows certificate in the preparation environment.

## Remaining limits

No host shell or generated program execution, no independent runtime test verification, no unattended service, no dynamically promoted/deleted lead, no unlimited task queue or persistent verified learning across projects. Direct chat remains local HTTP only; remote/CLI team adapters retain their existing restrictions. Native sandbox, full Windows integration, live model tests, Linux editions and production signing are still acceptance gates.
