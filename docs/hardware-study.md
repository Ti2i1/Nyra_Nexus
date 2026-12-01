# Nexus auf X99 und RTX 2060 Super

## Auswahlkriterium

Die primäre Kennzahl ist **Anzahl integrierter und unabhängig geprüfter Git-Änderungen pro realer Betriebsstunde**. Daneben stehen die absolute Anzahl bestandener Aufgaben, die Erfolgsquote je Aufgabentyp und die Zahl vollständig bestandener Anwendungsaufgaben. Eine hohe Rate bei Parserreparaturen qualifiziert ein Modell für diese Arbeit. Eine Anwendungsfreigabe erfordert einen eigenen End-to-End-Abnahmetest.

Nexus liefert dafür zwei Werkzeuge. `nexus.hardware` misst reines llama.cpp auf demselben Betriebssystem wie der Inferenzserver. `nexus.campaign` misst die gesamte Entwicklungskette in Linux oder WSL2. Beide schreiben JSON und benötigen weder Codex noch eine externe KI-API.

Für den ersten X99-Piloten ist **Qwen3.5-4B Q4_K_M** die Referenz. **9B Q4_K_M** bleibt der direkte Vergleich unter denselben Prüfregeln. Falls 9B auf der RTX bei der nötigen Kontextgröße vollständig läuft oder anspruchsvollere Aufträge häufiger besteht, kann sich die Reihenfolge ändern. **gpt-oss-20b MXFP4** ist der erste größere Kandidat für einen getrennten Versuch mit Teil-Offload.

## Cloud-Messung am 1. Dezember 2026

Die Läufe verwenden lokal ausgeführtes llama.cpp `b12870` (`c2d2fc6a1`) auf einem Linux-Container mit AMD EPYC 9V74, einem CPU-Zeitbudget von zwei Kernen, 8 GiB cgroup-RAM und ohne GPU. Der synthetische Kurztest misst getrennt 128 Prompt- und 16 generierte Tokens bei leerem Präfix, zwei Wiederholungen und CPU-Layern. Die Werte sind Mediane. Der residente Prozessspeicher gehört zu `llama-bench`. Der JSON-Bericht enthält die GGUF-Hashes, llama.cpp-Argumente, Einzelmesswerte, Ereignisse und die beiden integrierten Diffs.

| Modell | CPU-Threads | Prompt in Token/s | Generierung in Token/s | Peak-RSS |
| --- | ---: | ---: | ---: | ---: |
| Qwen3.5-9B Q4_K_M | 1 | 16,04 | 3,24 | 5,46 GiB |
| Qwen3.5-9B Q4_K_M | 2 | 29,56 | 5,06 | 5,46 GiB |
| Qwen3.5-4B Q4_K_M | 2 | 47,23 | 8,24 | 2,72 GiB |
| Qwen3.5-4B Q3_K_M | 2 | 52,45 | 8,40 | 2,30 GiB |

Die Entwicklungskampagnen verwenden 8.192 Kontexttokens, Thinking-Budget 256, Temperatur 0, einen Slot, zwei CPU-Threads, `repair` mit JSON-Schema und einen Versuch pro Aufgabe. Das Aufgabenbudget war 900 Sekunden pro Lauf. Je Modellaufruf gelten 450 Sekunden, 3.072 Antworttokens und 18.000 Kontextzeichen für Nexus. Beide Rollen verwenden denselben geladenen Modellalias. Der Satz für diesen direkten Vergleich enthält zwei Reparaturen. Die Anwendungsaufgabe ist separat ausgewertet. [Früherer Anwendungsbenchmark](application-model-study.md)

| Modell | Dauerparser | Zeitfenster gesamt | Verifiziert | Verifizierte Aufgaben pro Stunde Laufzeit |
| --- | ---: | ---: | ---: | ---: |
| Qwen3.5-9B Q4_K_M | 217,0 s | 337,2 s | 1/2 | 10,68 |
| Qwen3.5-4B Q4_K_M | 131,7 s | 243,6 s | 1/2 | 14,78 |
| Qwen3.5-4B Q3_K_M | 63,6 s, abgewiesen | 142,3 s | 0/2 | 0,00 |

Beide Q4-Modelle reparierten den Parser. Sie scheiterten bei der Intervallaufgabe an denselben drei Akzeptanztests. Die Kandidaten behandelten einige leere Intervalle, ließen aber Randfälle bei direkt angrenzenden Intervallen und bei der vollständigen Validierung offen. 4B Q4 lag in diesem Satz durch die kürzere Laufzeit vorn. 4B Q3 sparte rund 427 MiB gemessenen Arbeitssatz. Die Generierung lag im Kurztest rund zwei Prozent über Q4, bei zwei Wiederholungen und überlappenden Messwerten. Der Q3-Parser behandelte Nicht-ASCII-Ziffern korrekt, akzeptierte weiterhin `0s` und `01s`. Der Q3-Intervallkandidat behob die Validierung, scheiterte weiterhin an direkt angrenzenden Intervallen. Im früheren Anwendungsbenchmark waren 9/16 Tests für 4B Q4 und 6/16 für 9B Q4 grün. Beide erreichten dort keine Integration. Die kleinen Zeitfenster lassen weder einen stabilen Langzeitdurchsatz noch eine Modellwahl für vollständige Anwendungen erkennen.

## Messstatus auf dem Zielrechner

Live-Messergebnisse auf dem i7-5820K und der RTX 2060 Super stehen aus. Das gilt auch für den aktiven Speichermodus, native Windows-Telemetrie, CUDA- und MoE-Offload, die WSL2-Verbindung und den Entwicklungslauf unter WSL2. Die Tabelle im nächsten Abschnitt enthält daraus abgeleitete Testprioritäten.

## Was aus der Hardware folgt

Der i7-5820K hat sechs physische Kerne, zwölf Threads, AVX2/FMA, 15 MB L3 und vier DDR4-2133-Kanäle. Der theoretische Maximalwert liegt bei 68,3 GB/s im Quad-Channel und bei rechnerisch 34,1 GB/s im Dual-Channel. Die tatsächlich aktive Kanalzahl ist offen. Unter Windows lässt sich der Kanalmodus mit CPU-Z oder HWiNFO prüfen. DIMM-Belegung und empfohlene Slots anhand des X99S-SLI-Plus-Handbuchs abgleichen. Unter Linux kann `sudo dmidecode -t memory` die belegten Steckplätze zeigen. Die Steckplatzanzahl allein bestimmt den aktiven Kanalmodus nicht. Die RTX 2060 Super bietet rund 448 GB/s theoretische lokale Speicherbandbreite. CPU und GPU teilen sich diesen Speicherpfad nicht. [Intel i7-5820K](https://www.intel.com/content/www/us/en/products/sku/82932/intel-core-i75820k-processor-15m-cache-up-to-3-60-ghz/specifications.html) · [MSI X99S SLI Plus](https://www.msi.com/Motherboard/X99S-SLI-PLUS/support#manual) · [NVIDIA RTX 2060 Super](https://www.nvidia.com/en-gb/geforce/graphics-cards/rtx-2060-super/)

Für ein dichtes Modell lässt sich die Größenordnung eines Bandbreitenlimits beim Generieren veranschaulichen. Die Rechnung teilt theoretische **CPU**-Speicherbandbreite durch das GGUF-Dateivolumen und nimmt idealisierend an, dass ungefähr diese Menge an Gewichten pro generiertem Token aus dem RAM gelesen wird. Das ergibt für Qwen3.5-4B Q4_K_M bei 2,74 GB ungefähr 25 bzw. 12 Token/s für vier bzw. zwei Kanäle. Für 9B Q4_K_M bei 5,68 GB sind es ungefähr 12 bzw. 6 und für 27B Q4_K_M bei 16,74 GB ungefähr 4 bzw. 2. Die Rechnung lässt Rechenzeit, Kontext, Laufzeitdaten, Unterschiede zwischen Datei- und Tensorgröße sowie Datentransfers weg. Sie ist eine idealisierte Abschätzung für CPU-Decode und keine Vorhersage für die Zielhardware. Bei Teil-Offload zählt die auf CPU-Seite pro Token gelesene Gewichtsmenge. Prefill verarbeitet mehrere Tokens zusammen und folgt dieser Rechnung nicht. [4B GGUF](https://huggingface.co/unsloth/Qwen3.5-4B-GGUF) · [9B GGUF](https://huggingface.co/unsloth/Qwen3.5-9B-GGUF) · [27B GGUF](https://huggingface.co/unsloth/Qwen3.5-27B-GGUF)

| Reihenfolge für den Zielrechner | Kandidat | Zu prüfende Hypothese |
| --- | --- | --- |
| 1 | Qwen3.5-4B Q4_K_M und Q3_K_M | Möglichst viel Arbeit auf der GPU halten. Q3 spart rund 427 MiB Gewichte. Es lohnt sich, wenn ein tatsächlich nutzbares Kontextprofil entsteht und die geprüfte Erfolgsquote erhalten bleibt. |
| 2 | Qwen3.5-9B Q4_K_M, ggf. Q3_K_M | Vollständigen und teilweisen Offload vergleichen. 5,29 GiB Q4-Gewichte allein sagen wenig über die Belegung bei langem Kontext, Desktopbetrieb und Lastspitzen aus. Q3 kann hier eine Schwelle beim Offload verändern. |
| 3 | gpt-oss-20b MXFP4 | Ein schlankerer MoE-Versuch mit anderer Modellfamilie. Die 11,28 GiB Gewichte übersteigen den GPU-Speicher. Anzahl und Platzierung der CPU-Expertenschichten separat messen und das für gpt-oss passende Chat-Template verwenden. [Modellkarte](https://huggingface.co/openai/gpt-oss-20b) · [GGUF](https://huggingface.co/ggml-org/gpt-oss-20b-GGUF) |
| 4 | Qwen3.5-35B-A3B Q3_K_M oder ein neueres vergleichbares MoE | 15,23 GiB Q3-Gewichte. Rund 3B aktive Parameter können Decode erleichtern. RAM-Zugriffe auf aktive Experten, gemeinsam genutzte Gewichte und CPU/GPU-Transfers entscheiden über die reale Geschwindigkeit. [Modellkarte](https://huggingface.co/Qwen/Qwen3.5-35B-A3B) · [GGUF](https://huggingface.co/unsloth/Qwen3.5-35B-A3B-GGUF) |
| 5 | Dichtes 27B Q4_K_M | 15,59 GiB Gewichte. Aufgrund des erwarteten CPU-Anteils erst messen, wenn eine anspruchsvolle Aufgabe eine plausible Verbesserung bei der Erfolgsquote erwarten lässt. |

MoE ist eine Hypothese über das Verhältnis zwischen Rechenlast, Speicherbewegung und Qualität. Der Quotient aus aktiven und gesamten Parametern reicht für keine verlässliche Durchsatzprognose. Die Einordnung der größeren Kandidaten in der Tabelle beruht auf ihren Spezifikationen.

## Hardwarebenchmark auf dem Windows-Rechner

1. Python 3.11 oder neuer für Windows und einen Windows-x64-CUDA-Build von llama.cpp mit passenden Runtime-DLLs installieren. Der Cloud-Lauf nutzte `b12870` (`c2d2fc6a1`). Das gewünschte GGUF herunterladen, aus dem Nexus-Quellordner starten und den Modellserver während dieser Messung beenden. Im Report Modell-Hashes, llama.cpp-Build, CUDA-Backend und Treiberversion kontrollieren. [WSL2-Installation und Windows-Pakete](wsl2.md) · [llama.cpp b12870](https://github.com/ggml-org/llama.cpp/releases/tag/b12870)
2. In nativer PowerShell messen. `--environment target` kennzeichnet die Herkunft des Reports. Die Befehle entfalten die Kombinationen aus Threads, Offload und Präfixlänge. Zuerst ein kurzes Raster laufen lassen, dann zwei sinnvolle Konfigurationen mit längeren Prompts und mehr Wiederholungen prüfen.

```powershell
$Bench = 'C:\llama.cpp\llama-bench.exe'
$Model = 'C:\Models\Qwen3.5-4B-Q4_K_M.gguf'

py -3 -m nexus.hardware --environment target --bench $Bench --model $Model `
  --output x99-4b-q4-short.json --threads 6,12 --gpu-layers 0,16,all `
  --prompt-tokens 512 --generation-tokens 128 --repetitions 3 --sample-seconds 0.5

py -3 -m nexus.hardware --environment target --bench $Bench --model $Model `
  --output x99-4b-q4-context.json --threads 6 --gpu-layers 16,all --depth 0,2048 `
  --prompt-tokens 1536 --generation-tokens 128 --repetitions 5 --sample-seconds 0.5
```

Für 9B dieselben Einstellungen und eigene Dateinamen verwenden. `all` fordert 999 GPU-Schichten an. Die Gerätezuordnung steht unter `assigned_layers_by_device`. `gpu_offload_confirmed` verlangt eine von llama.cpp erkannte GPU und die Zuweisung mindestens einer Schicht an ein anderes Gerät als die CPU. Das Feld `offloaded_and_total_layers` übernimmt den Zähler aus dem llama.cpp-Log. Die CPU-Gegenprobe reproduzierte in Build `b12870` einen positiven Zähler bei reiner CPU-Zuweisung. Für ein MoE-Modell ergänzend etwa `--gpu-layers 16,all --cpu-moe 0,8,16` wählen. `--cpu-moe N` hält die Expertentensoren der ersten N einschlägigen Schichten auf CPU; die genauen Schicht- und Tensor-Offloads stehen im llama.cpp-Build und hängen vom Modell ab. Ein Profil, das mit OOM oder unbekanntem Offload endet, bleibt als fehlgeschlagene Messung im Report. Weitere Profile laufen anschließend. `--repack` kann separat getestet werden. Mehr Threads, größere Batches und Repacking sind jeweils eigene Messvariablen. [llama-bench-Parameter b12870](https://github.com/ggml-org/llama.cpp/tree/b12870/tools/llama-bench)

Unter nativem Linux laufen dieselben Argumente mit `python3`, dem Linux-Programm `llama-bench` und Linux-Pfaden. Wenn Windows das Modell ausführt, den Hardwarebenchmark in Windows laufen lassen. Natives PowerShell erfasst auf diesem Weg GPU-Belegung und Windows-Prozessspeicher. `Get-Command nvidia-smi` prüft, ob die GPU-Telemetrie in der Shell verfügbar ist.

Der Report unterscheidet:

- **Prompt-Verarbeitung** und **Generierung** in Token/s mit Rohwerten, Median und Streuung. `--depth` testet dieselben Operationen nach einem befüllten Kontextpräfix. Der Payload ist synthetisch und misst weder Chat-Time-to-first-token noch Modellqualität.
- **RAM** als Spitzen-Arbeitssatz des Prozesses, verfügbarer Host-RAM bei Start und beobachtetes Minimum. Linux meldet RSS/HWM sowie bei cgroup v2 auch Containerverbrauch. Hostwerte können auf einem geteilten System die anderen Prozesse enthalten. GGUF-Hashing liest die Dateien vor der Messung ein, daher können die Dateien im Betriebssystemcache liegen.
- **VRAM** als Gerätebelegung zu Beginn und höchster beobachteter Wert je GPU, inklusive Windows-Desktop und anderer Prozesse. Treiberfelder können fehlen. Ein leerer VRAM-Eintrag bedeutet fehlende Messung, auch wenn llama.cpp GPU-Offload meldet. Bei knappen Profilen zusätzlich im Windows-Task-Manager dedizierten und gemeinsam genutzten GPU-Speicher prüfen. Wenn Messwerte eng zusammenliegen, denselben Test mit `--no-gpu-sampling` wiederholen, um den Einfluss der Abfragen auf CPU-Zeit zu prüfen. [NVIDIA SMI](https://docs.nvidia.com/deploy/nvidia-smi/) · [Windows-Arbeitssatz](https://learn.microsoft.com/windows/win32/api/psapi/ns-psapi-process_memory_counters)
- **Laufzeit pro Profil** enthält den Prozessstart und die Messreihen. Reserve im späteren Server mit der tatsächlich gewählten Kontextgröße, Batchgröße und Slotzahl separat prüfen. Bench-Prefill und belegte Präfixtokens bilden die langlebigen Serverpuffer nur näherungsweise ab.

## Produktivität mit derselben Konfiguration prüfen

Die WSL2-Anleitung richtet den Windows-Server und den Sandbox-Preflight ein. Zuerst mit je **einem** Server-Slot und einem geladenen Modell arbeiten. Gewichte, Serverkommando, Hardwarebericht, Modellalias und Commit des Nexus-Checkouts zusammen ablegen. Dann in WSL im Nexus-Quellordner starten. Beispiel für Mirrored Networking mit dem Alias `nexus-local`. Bei NAT die dort dokumentierte private Bindung und `--connection wsl2-nat` sowie gegebenenfalls `--api-key-env NEXUS_WSL_API_KEY` ergänzen. [WSL2-Netzwerk und Sandbox](wsl2.md)

```powershell
# $ListenHost vorab nach der WSL2-Anleitung setzen.
# $GpuLayers und $ModelThreads aus einem stabilen Profil des Hardwarebenchmarks übernehmen.
$GpuLayers = 999
$ModelThreads = 6
.\llama-server.exe --model $Model --alias nexus-local --host $ListenHost --port 8080 `
  --ctx-size 8192 --parallel 1 --n-gpu-layers $GpuLayers --threads $ModelThreads `
  --threads-batch $ModelThreads --batch-size 256 --ubatch-size 128 --no-repack `
  --reasoning on --reasoning-format deepseek --reasoning-budget 256 --no-webui
```

```bash
python3 -m nexus.campaign "$HOME/nexus-runs/x99-4b-q4-01" \
  --model nexus-local --budget-seconds 3600 --attempts 2 \
  --max-tokens 4096 --context-chars 20000 --model-seconds 850 \
  --fixture duration-repair --fixture availability-repair --fixture catalog-app
```

Den gleichen Auftragssatz für die Vergleiche verwenden und die Reihenfolge über mehrere Starts wechseln. Die kurzen Aufgaben prüfen Wartung. `catalog-app` prüft die Fertigstellung einer vorhandenen SQLite-Anwendung über mehrere Dateien, Transaktionen und die CLI. Eine Aussage über vollständige Entwicklung ab leerem Repository erfordert danach unterschiedliche Anwendungsprojekte mit abhängigen Meilensteinen und separatem Release-Test. Die Kampagne schreibt in eigene Versuch-Repositories. Nach der internen Integration prüft sie deren exakten Commit in einem neuen Worktree und mountet die unabhängigen Checks schreibgeschützt. Nur diese nachgelagerte Sandbox erhält die Auditdateien. Die Prüfungen importieren den Testkandidaten im selben Python-Prozess. Die Ergebnisse sind fachliche Checks für kooperative Kandidaten. Eine Prüfaussage gegenüber manipulativen Kandidaten erfordert eine getrennte Prozessgrenze zwischen Kandidat und Prüforakel.

Die Uhr startet mit Anlage der ersten Aufgabe bei bereits bereitem Modellserver. Fehlversuche, Reparaturen, Review, Test und unabhängige Nachprüfung zählen zur Laufzeit. Beim Budgetende wird keine weitere Aufgabe begonnen. Eine laufende Aufgabe endet unter den vorhandenen Versuchslimits, und ein nach Frist geprüfter Commit zählt nicht zum Zähler. Der Nenner bleibt die tatsächlich verstrichene Zeit. `results.json` enthält beide Werte, Aufgaben ohne Start, abgelaufene Aufgaben und Ergebnisse je Commit. Kurze Kampagnenraten gelten nur für das gemessene Zeitfenster. Für eine belastbare Entscheidung zuerst mindestens drei Zeitfenster je Konfiguration vergleichen und Aufgabenart, Ausgangscommit, Versionsstand und Reihenfolge protokollieren.

## Architektur für den nächsten Versuch

Ein kleiner residenter Entwickler und ein separater Review-Aufruf über denselben Modellslot nutzen die knappe GPU in Serie. Der Review liefert eine zweite Sicht auf den Diff. Die unabhängige Prüfsuite liefert die entscheidende zusätzliche Evidenz. Für bekannte Fehler startet `repair` bei einem reproduzierbaren Testfehler. Für neue Komponenten steht `classic` mit einem Planungsaufruf zur Verfügung. Beide laufen unter denselben vom Betreiber verwalteten Grenzen.

Ein größeres Modell als Eskalationsstufe ist ein Folgeexperiment. Zuerst jedes Modell allein auf der gleichen Aufgabensuite messen. Danach zwei begrenzte Varianten testen. Die erste gibt demselben Modell die konkret weiterhin fehlschlagenden Prüffälle für einen zweiten Versuch. Die zweite übergibt nach einem inhaltlichen Testfehler einmal an ein größeres Modell. Vergleichsarme sind klein allein, groß allein und diese Eskalation. Gleich große Aufgabenbudgets und getrennte Ergebnisse für Reparatur- und Release-Aufgaben verhindern, dass schnelle Kleinaufgaben die Auswahl dominieren. Wartezeit für das Freigeben und Laden von Modellen in die Routinguhr einrechnen. Die aktuelle Kampagne betreibt je Lauf einen Modellalias. Der Betreiber legt Schreibrechte und Ressourcenlimits fest.
