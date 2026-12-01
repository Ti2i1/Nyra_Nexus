# Contributing to Nyra_Nexus

Contributions are handled in the private repository by authorized collaborators. Coordinate scope in a private issue or with the repository administrator before opening a focused pull request. Confirm that you have permission to contribute the code, data and assets you include. Provide the origin and license of any third-party material. The [proprietary source notice](LICENSE) is the default for this release. Any broader grant or contributor agreement requires a separate decision by the applicable rights holders.

## Development workflow

1. Read the [installation guide](docs/install.md), [architecture](docs/architecture.md) and [security policy](SECURITY.md).
2. Make changes in a branch or isolated worktree. Keep config, credentials, experiment state and downloaded model artifacts outside tracked source.
3. Run `python3 -m unittest discover -s tests -v` and the reference demo in a fresh directory. Include results and any platform or provider checks still pending.
4. Describe which behavior changed and which boundary or workflow it affects. For research changes, include a fixed fixture, limitations and the evidence format.

Provider tests should use local fixtures or mocks by default. Label optional live calls and obtain operator authorization for the exact data and destination. Treat model-produced code as a proposal that requires the same tests and review as other changes. The [AI contributor guide](AGENTS.md) records the same expectations.

Use the private reporting route in [SECURITY.md](SECURITY.md) for suspected vulnerabilities.
