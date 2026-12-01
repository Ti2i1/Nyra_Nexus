# Prüfprotokoll

Codex Cloud, 30. November 2026. Linux 6.18.57 x86_64, Python 3.12.14 für den Worker, Python 3.13.5 in der Testumgebung, Git 2.56.1 und Bubblewrap 0.12.0.

| Prüfung | Beobachtung |
| --- | --- |
| `python3 -m unittest discover -s tests -v` | 16 Nexus-Tests bestanden. |
| Zwei frische Läufe mit `python3 -m nexus demo <neues-verzeichnis>` | Beide liefen bis zur Git-Übernahme und landeten beim selben Commit `5d8e9eda93e403a54df792e4b39d69c8ae03f46c`. Der Ausgangscommit war `f79098ddc8063f9ec05976293420aee801102537`. |
| Referenzsuite | Im ersten Kandidaten schlug die Stundenumrechnung fehl. Im zweiten Kandidaten bestanden alle vier Testmethoden einschließlich der Grenzwerte und ungültigen Eingaben. |
| Journal der Referenzaufgabe | Zwei Kandidaten, ein Wiederholungsversuch, eine Reviewfreigabe, eine Git-Übernahme, ein offener Folgeaufgabenvorschlag und sechs simulierte Modellaufrufe einschließlich des Proposers. |
| Neustart und Git | Testabdeckung für Unterbrechungen vor und nach dem Ref-Update, eine teilweise angelegte Arbeitskopie, eine konkurrierende Ref-Änderung und das Erschöpfen des Versuchslimits. |
| Isolierung | Tests für Pfadgrenzen, schreibgeschützte Mounts, fehlenden Zugriff auf Hostdatei und Hostumgebung, gesperrte Sockets und Prozesse sowie Laufzeit-, Adressraum- und Ausgabelimits. |
| Lokaler Provider | Ein Loopback-HTTP-Server bestätigt Request-Pfad, Modell-ID, JSON-Antwort und Tokenmetrik. HTTP-Weiterleitungen und nichtlokale Adressen wurden abgelehnt. |
| Supervisor | Deaktivierter Standard und die persistente 24-Stunden-Reservierung wurden mit einer CLI-Testattrappe geprüft. |
| Python-Paket | Ein Wheel wurde ohne Nexus-Laufzeitabhängigkeiten gebaut, installiert und aus einem Verzeichnis außerhalb des Checkouts mit der Demo geprüft. |

Die Modellentscheidungen der Demo stammen aus der deterministischen Fixture. Die Tests haben weder ein GGUF-Modell auf der RTX 2060 Super ausgeführt noch Ollama, Atomic Chat oder einen authentifizierten Codex-Aufruf gegen einen Live-Dienst geprüft. Die gemessenen Modellzeiten der Fixture eignen sich nicht für Rückschlüsse auf lokale Inferenzleistung.

```bash
python3 -m unittest discover -s tests -v
python3 -m nexus demo .nexus-demo/check-a
python3 -m nexus demo .nexus-demo/check-b
git -C .nexus-demo/check-a/repo rev-parse refs/nexus/integration
git -C .nexus-demo/check-b/repo rev-parse refs/nexus/integration
python3 -m nexus --config .nexus-demo/check-a/nexus.toml metrics
```

## WSL2-Erweiterung

Der Cloud-Host ist Linux ohne Windows oder WSL2. Die Tests für den neuen Transport prüfen die Auswertung von Kernelkennung, WSL-Netzwerkmodus und Gateway, die Ablehnung von öffentlichen oder mehrdeutigen Routen und das Verhalten bei Windows-Dateisystemen. Ein zusätzlicher Linux-Namespace-Versuch hat über die echte Routentabelle einen privaten IPv4-Endpunkt ermittelt und einen HTTP-Request dorthin ausgeführt. Nur die WSL2-Kennung und die Bestätigung des NAT-Modus waren dabei simuliert. Ein Loopback-HTTP-Test prüft Bearer-Header, JSON-Ausgabe und Tokenmetrik.

Alle 25 Nexus-Tests und die bisherige Simulationsdemo liefen erneut erfolgreich. Der Sandbox-Preflight wurde auf Linux mit Bubblewrap 0.12.0 und dem extrahierten Ubuntu-24.04-Paket 0.9.0 ausgeführt. Er prüfte dieselbe Bubblewrap-/Seccomp-/prlimit-Kette wie der Worker. Ein Regressionstest bestätigt, dass ein fehlgeschlagener Preflight keinen Aufgabenversuch verbraucht.

Die veröffentlichte x86-Konfiguration des Microsoft-WSL-Kernels 6.6 enthält User-, PID-, IPC-, UTS- und Netzwerk-Namespaces, Seccomp-Filter, tmpfs und AppArmor. Die aktiven Laufzeitregeln der jeweiligen Distro prüft der Preflight vor Ort. [Microsoft WSL-Kernelkonfiguration](https://github.com/microsoft/WSL2-Linux-Kernel/blob/linux-msft-wsl-6.6.y/arch/x86/configs/config-wsl)

### Reales 4B-Experiment

Verwendet wurde Qwen3-4B-Instruct-2507 in Q4_K_M von Unsloth, Modellrevision `a06e946bb6b655725eafa393f4a9745d460374c9`. Der GGUF-SHA256 war `3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597`. llama.cpp Build `b12870` (`c2d2fc6a1`) lief in der Cloud mit zwei CPU-Threads, 8192 Kontexttokens, einem Slot und ohne GPU. Alle Rollen verwendeten dasselbe Modell mit Temperatur 0 und serverseitigem JSON-Modus. [Modellrevision](https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/tree/a06e946bb6b655725eafa393f4a9745d460374c9) · [llama.cpp Build](https://github.com/ggml-org/llama.cpp/releases/tag/b12870)

Die Aufgabe beginnt am Commit `5112515446b7c24b9eb840e9ae01295e4d56ebec`. Die sieben Akzeptanztests lagen außerhalb des Repositories und hatten den SHA256 `218588b79d686000db73432e5f7170b9437d1b89637eb8f9e15971f4ca00d1ef`.

Der erste Lauf erreichte nach 597,809 Sekunden das Limit von drei Versuchen. Jeder Kandidat scheiterte an vier Prüffällen rund um leere oder direkt angrenzende Intervalle. Der Integrationsref blieb am Ausgangscommit. Der Server meldete für sechs Rollenaufrufe 8.887 Gesamttokens. Das ursprüngliche Feedback kürzte lange Testausgaben auf ihr Ende. Daraufhin wurde das Feedback um mehrere konkrete Assertions und einen optionalen Diff des vorherigen Kandidaten ergänzt. Die Entwicklerrolle bekam außerdem eine klarere Vorgabe zum Vorrang der Aufgabenbeschreibung.

Der Vergleichslauf mit diesen Änderungen scheiterte ebenfalls in drei Versuchen an denselben Randfällen. Die sechs Rollenaufrufe verbrauchten laut Server zusammen 10.153 Tokens. Keiner der sechs Intervallkandidaten passierte die Teststufe. Die späteren Messungen teilten zeitweise einen Ein-Slot-Server. Ihre Gesamtlaufzeiten enthalten entsprechend Wartezeit.

Mit dem ursprünglichen Auftrag für den kleineren Dauerparser scheiterten drei Kandidaten jeweils an `0s`. Die zweite und dritte Planung erkannten den Fehler, die erzeugten Implementierungen akzeptierten den Wert weiterhin. Für die freigegebene Benchmark-Variante beschreibt die Aufgabe die zulässige erste ASCII-Ziffer der Zahl von 1 bis 9 und nennt `0s` ausdrücklich als Fehlerfall. Das Ausgangsrepository und die Tests blieben für diesen Vergleich identisch.

Mit der präziseren Beschreibung bestand Kandidat `11ff5baa47a5959089667e2c3f89f0bc68754e6a` alle vier damaligen Prüfmethoden, erhielt die Modellfreigabe und wurde in seinem Experiment-Repository integriert. Eine zusätzliche Prüfung zeigte, dass der Kandidat über `str.isdigit()` auch nicht-ASCII-Ziffern annahm. Der Reviewer hatte diese Vertragsverletzung übersehen. Die ausgelieferte Prüfsuite enthält jetzt zwei konkrete Regressionseingaben dafür. Beide weisen den früheren Kandidaten in der Sandbox zurück.

Die abschließende Gegenprobe verwendete die ausgelieferte Aufgabenbeschreibung und Prüfsuite mit einem Versuch. Der generierte Kandidat `b18c1683897440f5edd8d52c29abde80577d0cb0` akzeptierte zwei Nicht-ASCII-Eingaben und eine zehnstellige Zahl. Nexus stoppte ihn vor Review und Integration. Die Gegenprobe dauerte 115,411 Sekunden bei 1.778 gemeldeten Tokens. Die Befunde gelten für dieses quantisierte 4B-Modell und die aufgezeichneten Aufträge. Sie zeigen, dass der Workflow mit realer Inferenz läuft und dass dieses Modell weder die Intervallaufgabe noch die vollständige Parser-Spezifikation zuverlässig löste.

### Auf dem Windows-Testrechner noch live zu prüfen

| Komponente | Ausstehender Nachweis |
| --- | --- |
| WSL2 Mirrored | Windows-Loopback von Ubuntu erreichen und eine reale Chat-Completions-Anfrage mit `doctor` abschließen. |
| WSL2 NAT | Erkennung durch `wslinfo`, Gateway auf `eth0`, Windows-Adapterbindung und Firewall auf dem tatsächlichen Rechner. Nach einem Neustart auch den Umgang mit geänderten Adressen prüfen. |
| WSL2-Sandbox | `doctor --sandbox-only` und die Tests unter dem installierten Microsoft-Kernel und der Ubuntu-Version ausführen. Dazu gehört die Prüfung des deaktivierten Windows-Interops sowie der wirksamen CPU-, Adressraum- und Dateilimits. |
| Atomic Chat | Windows-Server mit der gewählten Modell-ID, optionalen JSON-Modus und gegebenenfalls localhost-Weiterleitung über `netsh` verifizieren. |
| Windows-GPU und weitere Modelle | Tatsächlicher CUDA-Offload, VRAM, Durchsatz und Stabilität der RTX 2060 Super. Ein 9B-Modell wurde in diesem Durchgang nicht ausgeführt. |
| Supervisor | Der authentifizierte Codex-Aufruf gegen einen Live-Dienst bleibt ungeprüft. Der Benchmark lässt den Supervisor ausgeschaltet. |

[Installations- und Startanleitung für WSL2](wsl2.md)

## Hardware- und Produktivitätsbenchmark vom 1. Dezember 2026

36 automatisierte Tests unter Python 3.12.14, Git 2.56.1 und Bubblewrap 0.12.0 bestanden. Das gebaute Wheel enthält beide Benchmark-Module und alle drei separaten Prüfsuiten. Der Audit-Test prüft den exakten Integrationscommit und verwirft den unvollständigen Ausgangsstand. Drei echte Modellkonfigurationen erzeugten sechs Entwicklungsläufe in eigenen Repositories. Zwei Parser-Commits bestanden die zusätzliche Nachprüfung.

Ein echter llama.cpp-Lauf mit 64 bereits verarbeiteten Tokens bestätigte das Präfixprofil. Der CPU-Build meldete bei einer angeforderten GPU-Schicht einen positiven Offload-Zähler und wies alle 33 Schichten der CPU zu. Der korrigierte Benchmark markierte dieses Profil als fehlgeschlagen und erfasste den CPU-Vergleich im selben JSON-Bericht. Die Windows- und CUDA-Prüfungen auf der Zielhardware stehen aus. [Hardware- und Durchsatzstudie](hardware-study.md)


## Zusammenarbeit und Hybrid-Broker vom 1. Dezember 2026

43 automatisierte Tests bestanden. Das Wheel enthält beide neuen Workflows, die Adapter und das gemeinsame Gedächtnis. Getestet wurden unter anderem der Wiederanlauf nach einem unterbrochenen Inferenzaufruf, das Ablehnen von Regressionen und wiederholten Eingaben, die persistente Anbieterreservierung, HTTP-429-Verhalten sowie die unabhängige Prüfung eines simulierten Fremdpatches.

Reale lokale Inferenz wurde für den Team- und Einzelagentvergleich sowie für den 4B/9B-Mentorenversuch ausgeführt. Die Intervallreparatur in der Fortsetzungsvariante erreichte eine unabhängig geprüfte Git-Integration. Die Claude- und Gemini-Pfade wurden mit simulierten Antworten geprüft. Live-Authentifizierung, Abrechnung und Kontoquoten dieser Dienste sowie der Betrieb auf dem X99-Rechner stehen aus. [Zusammenarbeitsstudie](collective-study.md) · [Hybrid-Broker und Mentorenversuch](hybrid.md)

## Nyra_Nexus source release verification

A fresh extraction of the source archive was built into a wheel with build isolation and installed into an empty virtual environment. The installed package ran from a directory outside the source tree. Its metadata confirmed zero Python runtime dependencies. The wheel includes the proprietary license notice and third-party notices.

| Check | Result |
| --- | --- |
| Source and installed-package suites on Python 3.12.14 | All 43 tests passed |
| Source suite with the system Python 3.13 | All 43 tests passed |
| Offline wheel installation | `pip install --no-index --no-deps` succeeded in the fresh runtime environment |
| Reference CLI and sandbox preflight | Deliberate failure, retry and integration reproduced `5d8e9eda93e403a54df792e4b39d69c8ae03f46c`. Sandbox preflight passed. |
| Packaged modules | Hybrid board ran against the demo state and the hardware benchmark exposed its CLI help. |
| Research data and presentation | Dataset hashes and relative links matched. The vector artwork was rendered locally. |
| CI workflow | The workflow passed local `actionlint`. The GitHub-hosted run is pending the first upload. |

The archive verification used Linux 6.18.64 x86-64, Git 2.56.1 and Bubblewrap 0.12.0. It did not repeat the historical real-model experiments. Target hardware, a live WSL2 deployment and authenticated commercial providers remain unverified. [Installation](install.md) · [Research datasets](../research/README.md)

## Operator console and portable package 0.2.0

The December 1, 2026 run used a Linux x86-64 Cloud machine. The container had a two-CPU quota. The tests and live inference reused the real Git and Linux sandbox integrations.

| Check | Result |
| --- | --- |
| Regression suite | 48 tests passed under CPython 3.12 and Debian CPython 3.13, including the original 43. The five console tests cover API authorization, real worktree checks and review with the reference provider, pause and restart, single-instance protection, Windows refusal and opt-in external dispatch. |
| Fresh source archive | The archived source built an isolated wheel, installed offline and passed the suite from outside the checkout. The installed CLI repeated the reference task, sandbox preflight and hybrid board. |
| Fresh Linux portable folder | The bundled runtime started from an empty directory, returned real overview data and shut down. The local package started an operator-selected llama.cpp process and a real 4B model, discovered its model ID, and stopped that process. Starting it without confirmation was rejected. |
| Chromium | Verified desktop and narrow viewport layout, reference lab, separate repository and trusted-check registration, model configuration and safety preflight. The browser displayed the verified commit's diff. Reloading the portable app recovered the project. Resume, pause and controlled shutdown were checked with the recovered state. An already-running model proposal delayed the initial pause beyond the browser test's 15-second deadline and subsequently drained. |
| Idle profile | The console used 34,276 KiB RSS and the worker 30,024 KiB RSS. The console used 0.01 CPU-seconds and the worker 0.00 CPU-seconds in 10.002 seconds with four overview requests. The browser and inference server were outside this sample. |
| Static validation | The Actions workflow passed `actionlint`; the browser JavaScript passed `node --check`. Native Windows package jobs are configured for GitHub Actions and await a hosted run. |

### First real development project through the console

Both trials used Qwen3.5-4B Q4_K_M under llama.cpp `b12870`, CPU-only, two threads, 8,192 context tokens, one slot and a 256-token thinking budget. The project was seeded from `nexus/benchmarks/duration-repair/src`, with the unpacked `nexus/reference/checks` copied to a trusted directory outside the repository. The console used `repair` with constrained responses. The initial objective was the `duration-repair` description in `nexus.experiment.FIXTURES`. The focused variant added `re.fullmatch` with the explicit ASCII pattern `([1-9][0-9]{0,8})([smh])`, banned `isdigit` and the Unicode `\d` class, and required the existing public API and suffix factors.

| Trial | Outcome |
| --- | --- |
| Original objective | Three attempts in 214.174 seconds. Two candidates failed trusted tests and one edit was rejected. No integration occurred. The worker requested help. |
| Focused objective | The first patch failed because it omitted `import re`. The second passed trusted tests and model review and was integrated in 247.621 seconds. A separate grammar audit passed on the exact commit `0db695edc3397bf330756064ba7c4ab27bf990c8`. |

The clock starts at task submission and stops at completion or failure. Each trial used a fresh repository. The two runs demonstrate project setup, iteration and independent verification under local inference. They provide no repeatability estimate for autonomous development of a full application. An earlier portable candidate built with a Cloud-specific Python failed to start its inference helper because of a certificate path dependency. The shipped Linux build uses Debian system Python and passed the live provider checks. [Measurements and model identity](../research/results/console-runtime.json) · [Runtime decision](runtime-decision.md)

The target i7-5820K and RTX 2060 Super, native Windows execution of the launcher, live WSL2 networking and authenticated Codex, Claude and Gemini remain unverified in this release. Native Windows candidate execution remains disabled. The reference lab uses a deterministic provider. The regression suite exercises external provider integrations with test doubles. [Console guide](console.md) · [WSL2 setup](wsl2.md)
