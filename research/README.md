# Research record

The repository preserves both successful and unsuccessful runs. The JSON files below are first-party experiment records. Original identifiers, metrics, errors and candidate diffs are retained. The hardware dataset replaces four host paths with portable examples. Files under `/project` and `/checks` refer to sandbox mounts. Loopback addresses are local test endpoints. The [manifest](results/manifest.json) records original and release checksums.

| Study | What ran | Records |
| --- | --- | --- |
| Early 4B | Real 4B inference on the Cloud CPU with parser and availability tasks | [Discussion](../docs/verification.md#reales-4b-experiment) · [Data](results/early-4b.json) |
| Model and workflow comparison | Fixed repair fixtures with small coding models and independent spot checks | [Discussion](../docs/local-models.md) · [Data](results/model-comparison.json) |
| Inventory application | Qwen3.5 4B and 9B on a multi-file application and staged attempts | [Discussion](../docs/application-model-study.md) · [Data](results/inventory-application.json) |
| Hardware and throughput | CPU prefill and generation measurements and short paired repair campaigns | [Discussion](../docs/hardware-study.md) · [Data](results/hardware-and-throughput.json) |
| Collaboration | Team and iterative solo control using one 4B model, including stopped runs | [Discussion](../docs/collective-study.md) · [Pilot checkpoint](results/collaboration-checkpoint.json) · [Data](results/collaboration.json) |
| Local mentor and handoff | Real 9B advice, a falsifying probe and 4B continuation from the original draft | [Discussion](../docs/hybrid.md#ergebnisse-des-mentorenversuchs) · [Data](results/local-mentor.json) |
| Portable console | Idle management and worker footprint, plus two real 4B project runs with different specifications | [Verification](../docs/verification.md#operator-console-and-portable-package-020) · [Data](results/console-runtime.json) |

Some detailed study notes are in German. Historical records use the original Nexus name. Historical source commit IDs identify the revisions used for those trials. The initial GitHub tree is a clean release checkpoint and carries the current code, fixtures, method notes and data. It does not import historical commits or generated state.

## Interpreting the evidence

- The early local measurements ran on Cloud CPUs. The target i7-5820K and RTX 2060 Super remain to be measured with the included harness.
- A successful repair is evidence for the specific contract and independently checked commit. Productivity estimates from short campaigns should not be extrapolated to sustained operation.
- Mocked provider tests are evidence for the broker's behavior and expected API shapes. Provider credentials, live billing and account quotas still need separate verification.
- Model identities, quantizations, command arguments, accepted hashes and artifacts are retained where measured. The [verification record](../docs/verification.md) and [installation guide](../docs/install.md) explain the execution environments and entry points.
