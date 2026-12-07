# 10 — Repository takeover, continuity and delivery

Stage local applications under releases/windows/, releases/linux-server/ and releases/linux-desktop/. The current Windows build is releases/windows/Nyra_Nexus.exe. Attach the source commit, version, checksum, platform, test evidence and limitations to each build. Publication requires separate operator approval.

## Takeover checklist

1. Identify current working directory, repository root, remote identity, branch, exact base commit and dirty/untracked files. Do not use any command that destroys or hides user edits. Treat unrelated workspace data as out of scope. Use read-only inspection until baseline recorded. Do not clone a separate project or use a new template directory. Work in the existing project. If another agent is actively editing overlapping files, coordinate or report conflict, do not overwrite.
2. Locate existing AGENTS.md, build system, desktop and backend entrypoints, runtime dependencies, persistence schema, provider code, isolation backend, tests/benchmarks, docs, CI, packaging and user-facing UI. Inventory real/stub/absent/inaccessible by feature and platform. Check actual launch if possible. Record known working code before migration. Respect licenses.
3. Set a safe local branch if needed and permitted. Preserve dirty changes and avoid conflicting edits; do not blindly stash/reset/rebase. A local Git commit includes only implementation changes. No push, main modification or published release. If a local branch cannot be safely created, record and use an authorized existing development branch or block overlapping work.
4. Identify canonical blueprint path and status file in existing documentation. Reconcile AGENTS rules without overwriting existing constraints. Do not accidentally commit private reference image or credentials. Existing tests/fixtures are retained. Add ADRs for significant decisions (context, alternatives, evidence, chosen approach, consequences, rollback).
5. Migrate by vertical slice. Preserve persistent data and versioned backups, dry-run migration on disposable copies, verify rollback and data compatibility. No deleting the last working implementation before parity. Research Python may remain in an archive/development tools, but final app does not require user Python setup. Equivalent existing native implementation is acceptable if meeting requirements and documented, not a reason to change product goals.

## Progress ledger (create in actual repository)

Use a durable `docs/IMPLEMENTATION_STATUS.md` or another recorded canonical path. Maintain version and last update. For each slice:

```
Blueprint revision / canonical path:
Current milestone / subtask:
Git root / branch / base / current commit (or dirty diff):
Existing behavior retained:
Changes (files / rationale):
Tests (commands / OS / runtime / actual output or references):
Gates (PASS / FAIL / BLOCKED / NOT RUN / PARTIAL):
Live model / mocked contract / platform limitations:
Migration / rollback / data safety:
Evidence artifacts, screenshots, logs (redacted):
Open issues (severity, dependent features, exact prerequisite):
Next eligible task and exact reproducible steps:
```

A session ending is not a milestone passing. Before ending, leave a coherent recoverable state, update status and document remaining work. On resume, inspect actual diff and tests, reconcile status with reality; do not rely on an earlier agent's unsupported completion claim. Do not re-implement completed slices unnecessarily. Work on safe independent tasks when a platform gate is blocked, but keep the release gate incomplete. A failed gate does not authorize bypass or fabricated data.

## Test environment and dependencies

Use existing authorized tools and packages, pin versions, document prerequisites and licenses. Developer-side dependency installation follows actual workspace permissions; no automatic installation or privileged host changes by runtime agents. Offline or inaccessible downloads are blockers only for affected builds. Use temporary/disposable fixtures, trusted test definitions, no real production or personal data in tests. Real paid calls and external project-data disclosure require separate explicit authorization. Report not run rather than substituting a mock. For Windows tests from Linux, distinguish cross-compilation, CI, real execution and native sandbox validation. Supply precise local commands when environment cannot execute them.

## Deliverables

Actual code changes in current checkout, build scripts and documented run instructions, test and regression evidence, native artifacts for platforms actually built, checksums when artifacts exist, screenshots from running app, dependency notices, migration/backup/rollback, known gaps and local pilot guide. If generating a patch, record base and commit range, produce git format-patch for only own commits and test applying it to a disposable clean checkout. Do not bundle unrelated user files, secrets or copyrighted third-party reference artwork without permission. No remote writes or release publishing. No invented binaries or URLs. A genuine partial result with a precise continuation record is preferable to a fake V1.
