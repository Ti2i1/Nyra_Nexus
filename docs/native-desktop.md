# Native desktop foundation

The Go/Wails desktop in `desktop/` opens its own system-WebView window. Its separate core process starts on demand and speaks versioned JSON over inherited stdin and stdout. The desktop controls those handles and uses no listening port. Protocol v1 has named methods for handshake, paginated project listing, registration and event replay. The 512 KiB frame limit applies in both directions. The desktop closes the pipe when it exits. Use **Reconnect core** to restart the core after a disconnect. SQLite commits the registry entry and its corresponding event together. Duplicate registration of the same Git root returns the existing entry.

The foundation provides registry and event operations. The dashboard reports execution as unavailable. Continue using the [existing console](console.md) and Linux-preflight worker for legacy tasks.

## Local provider profiles

The **Providers** page stores OpenAI-compatible loopback HTTP profiles. Enter the explicit port and `/v1` base path, then enter a model ID manually or use **Discover models**. Discovery makes one bounded `GET /v1/models` call. It rejects redirects, URL credentials, custom paths and non-loopback hosts. The UI shows the model IDs returned and the measured request duration. The profile stores a name, endpoint, model ID and enabled state. New profiles and duplicates start disabled. Generation, credentials and remote adapters are pending in the native core.

## Build from source

Use Go 1.25 or newer, Node 24, npm and Git. Windows launch uses the installed WebView2 Runtime. Ubuntu 24.04 builds need a C compiler, pkg-config, GTK 3 and WebKitGTK 4.1 development libraries. CI definitions are in [Native desktop foundation](../.github/workflows/native-desktop.yml). The [Wails installation guide](https://v2.wails.io/docs/v2.12.0/gettingstarted/installation/) covers system WebView dependencies.

From `desktop/frontend`:

```text
npm ci --no-audit --no-fund
npm run check
npm run build
```

From `desktop` on Windows:

```powershell
go test -tags production -v ./...
go build -tags production -ldflags "-H windowsgui" -o dist/Nyra_Nexus.exe .
.\dist\Nyra_Nexus.exe
```

From `desktop` on Linux:

```bash
go test -tags production,webkit2_41 -v ./...
go build -tags production,webkit2_41 -o dist/Nyra_Nexus .
./dist/Nyra_Nexus
```

## Verify the registry

1. Launch with `--data-dir` pointing to an absolute, private, disposable directory.
2. Select **Projects** and register the top-level path of a disposable local Git repository. The existing working tree is inspected with `git rev-parse`.
3. Return to **Dashboard** and confirm the registration appears in **Project activity**. Restart the app and confirm that the project and event still appear.
4. Try registering a directory outside a Git working tree. The form should report an error.

## Data and rollback

The default registry lives in `%LOCALAPPDATA%\Nyra_Nexus\desktop-v1` on Windows and `$XDG_DATA_HOME/nyra-nexus/desktop-v1` on Linux, falling back to `~/.local/share/nyra-nexus/desktop-v1`. Only one core can hold the registry lock. Close the app before copying the registry directory. Opening a schema 1 database creates an independent snapshot in `backups/registry-v1-*.sqlite3` before the transactional upgrade to schema 2. Unknown versions are rejected.

To run the previous desktop version against the pre-upgrade state, close the current app, copy the backup into a new private data directory as `registry.sqlite3`, and launch the previous desktop with `--data-dir` pointing there. The current schema 2 database remains available for returning to this version. The original Python console can still be started with its original data directory. Legacy `projects.json` and worker journals are outside the desktop migration. Import is pending.

## Local development builds

From PowerShell 7 on the Windows development host, run `./scripts/build-windows.ps1` from the repository root. The script builds the committed development candidate, runs frontend and Go checks, and stages the executable in `releases/windows/Nyra_Nexus.exe` with its local `build.json`. End users launch the executable directly.
