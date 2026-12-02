# 06 — Implementation sequence

Apply the [eight delivery priorities](../PRODUCT_ORDER.md#15-entwicklungsprioritäten) to the milestones below. Repository and Windows launch come first, followed by the native verified workflow, live workspace, memory and mentoring, Linux Server, Linux Desktop and final acceptance.

All milestones are within the requested local implementation scope. Work in dependency order, review evidence internally, and continue eligible work without requesting routine approval after every milestone. If an actual blocker affects a gate, report it and work on independent safe tasks. Never lower gates or claim completion. Specific security, cost, data, destructive, architecture-deviation and remote-write approvals remain mandatory.

| M | Scope | Deliverable / exit gate |
|---|---|---|
| M00 | Take over current checkout and audit | Actual baseline, feature matrix, tests, reuse/migration decisions, implementation status; no product code before baseline captured. |
| M01 | Foundation | Desktop/core, persistence, private IPC, lifecycle, migration, CI; A01/A02/A19 slice. |
| M02 | Real local workflow | Project, provider, agent/team/workflow configuration, local lead delegation and worker, task engine, isolated execution, independent verification, review; A03–A07/A10/A16/A17 slice. |
| M03 | Live workspace | Arctic Bloom, Dashboard + Chat, graph, terminals, actual resources and events, project/task UX; A08/A13/A15. |
| M04 | Memory and hybrid | Verified memory/strategies, context builder, external adapter contracts, budgets, lead modes and analytics; A09/A11/A16–A18. |
| M05 | Platform/release candidate | Native Windows/Linux execution, hardening, packages, migration/rollback, measured performance and full A01–A19 review. |
| M06 | Pilot | User hardware, genuine workflow, regression fixes and release readiness. Publication only separately authorized. |

A slice is done when integrated with prior components, tests and relevant negative tests pass, actual behavior is evidenced, docs and durable status updated, changes scoped and reproducible. A gate can be partial before the later milestone that completes it. No arbitrary architecture reset, no prototype presented as product. No automatic changes to main, remote, signing or publication. Record exact base and current commit; produce a git-format-patch if feasible and verify against a disposable clean checkout. Do not include user unrelated work.

Deferred: new hardware projects, multi-host cluster, desktop attachment to remote servers, model-weight training, autonomous modifications of the running core, plugin marketplace, full drag-and-drop automation IDE, mobile app, generalized non-coding domains, fully unattended merge/push. Preserve extension interfaces, not speculative half-implemented UI buttons.
