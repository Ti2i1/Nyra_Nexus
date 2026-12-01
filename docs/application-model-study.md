# Modellwahl für Anwendungsentwicklung

## Was der erste Vergleich gezeigt hat

| Damals tatsächlich ausgeführtes Modell | Grund für die Auswahl | Beobachtung |
| --- | --- | --- |
| Qwen3-4B-Instruct-2507 Q4_K_M | Die bisherige allgemeine Instruct-Variante als Vergleichspunkt | Verfehlte die Randfälle auch im Reparaturmodus. |
| Qwen2.5-Coder-3B-Instruct Q4_K_M | Ein sehr kleines spezialisiertes Codermodell für die Frage, ob Spezialisierung geringere Größe ausgleicht | JSON-Schema beseitigte einen Formatfehler im Parserlauf. Fachliche Tests scheiterten weiter. Qwen Research License. |
| Qwen2.5-Coder-7B-Instruct Q4_K_M | Größeres spezialisiertes Codermodell mit Apache-2.0-Lizenz und Gewichten, die für 8 GiB VRAM interessant sind | Nach Korrektur der Cloud-Speicherkonfiguration liefen beide Aufgaben. Die Tests wiesen die Kandidaten zurück. |
| Qwen3.5-4B Q4_K_M | Neuere Modellgeneration mit begrenztem Thinking für einen direkten kleinen Kandidaten | Integrierte den Dauerparser und bestand 162 zusätzliche Fälle. Die Intervallaufgabe blieb offen. |

Die frühere 4B-Empfehlung galt diesem kleinen Reparaturpiloten. Im ersten Vergleich lief kein 9B-Modell. Der neue Vergleich nimmt Qwen3.5-9B als direkten Kandidaten derselben Modellfamilie und Quantisierung auf. [Erster Modellvergleich](local-models.md) · [Qwen3.5-9B Modellkarte](https://huggingface.co/Qwen/Qwen3.5-9B)

## Neuer Benchmark

`catalog-app` ist eine vollständige Offline-Inventaranwendung nach Fertigstellung des getesteten Arbeitsauftrags. Der Ausgangsstand liefert 193 Codezeilen in sieben Python-Dateien, Datenmodell, SQLite-Schema, grundlegende Datenbankzugriffe und die bestehende CLI. Offene Arbeit sind vier Methoden in drei Dateien. Sie müssen zusammen JSON-Snapshots lesen und schreiben, vollständige Datenbanktransaktionen ausführen und die CLI-Befehle für Import, Export und Vorschau verbinden. Der Auftrag fordert kompatible Exporte, Unicode, Sortierung, Rollback bei Konflikten und einen unveränderten Datenbestand bei Vorschau und Fehlern. Die CLI-Prüfung ruft das Modul als Programmeinstieg auf und öffnet die SQLite-Datei für Folgebefehle erneut.

Gleicher Git-Ausgangsstand, Auftrag und gleiche 16 Akzeptanztests für beide Modelle. Beide starten mit zwei bestehenden Funktionenstests auf grün. Der erste Lauf mit Standard-unittest-Ausgabe brach in der Basisprüfung wegen zu vieler Fehler-Tracebacks ab. Ein kompakter Testreport behebt das, während das Sandbox-Ausgabelimit bei 24.000 Bytes liegt. Eine unabhängig geschriebene Referenzimplementierung, die nicht Teil des Modellkontexts war, bestand die 16 Tests und die zusätzliche Prüfsuite.

Der Vergleich verwendet llama.cpp `b12870` auf einer Linux-Cloud-CPU mit zwei Threads, 8 GiB Container-RAM und ohne GPU. Beide GGUF-Dateien verwenden Q4_K_M. Der Reparaturmodus liefert dieselben Textanker, das gleiche JSON-Schema und die gleichen Rollen. Beide Server laufen mit 8.192 Kontexttokens, Thinking-Budget 256, einem Slot und ohne CPU-Gewichtsrepacking. Ein Versuch, höchstens 4.096 Ausgabetokens pro Aufruf und 850 Sekunden Modellzeit. Der Akzeptanzsuite folgt eine getrennte Nachprüfung gegen ein Wörterbuch-Orakel mit 32 Datenbankfällen und einem ungültigen Import mit gültiger erster Zeile. Der Codex-Supervisor ist dabei abgeschaltet.

## Beobachtete Ergebnisse

Qwen3.5-4B lieferte Änderungen für alle vier Methoden in den drei geforderten Dateien. **9 von 16 Tests bestanden.** Alle drei End-to-End-Fälle scheiterten an einem erfundenen CLI-Attribut. Weitere Fehler betrafen Konflikte bei Vorschauen, den Austausch bestehender Datensätze sowie ungültiges UTF-8 und zusätzliche JSON-Felder. Nexus stoppte vor Modellreview und Integration. Die getrennte Prüfsuite bestätigte Fehler. Der Versuch dauerte 301 Sekunden, mit 2.689 Eingabe- und 1.867 Ausgabetokens laut lokalen Servermetriken.

Qwen3.5-9B änderte allein `snapshot.py`. **6 von 16 Tests bestanden.** Die Datenbank- und CLI-Methoden blieben offen und der Snapshotcode behandelte ungültiges UTF-8 falsch. Nexus stoppte vor Modellreview und Integration. Die getrennte Prüfsuite scheiterte ebenfalls. Der Versuch dauerte 280 Sekunden, mit derselben Eingabelänge und 800 Ausgabetokens. Er endete regulär innerhalb des Modell- und Tokenlimits. Die kürzere Zeit ging mit der geringeren gelieferten Arbeit einher.

Der beobachtete Prozessspeicher-Höchststand der CPU-Server lag bei etwa 3,16 GiB für 4B und 5,86 GiB für 9B. Die OOM-Zähler änderten sich in diesen beiden Läufen nicht. Das sind Linux-Prozesswerte für die CPU-Konfiguration und keine VRAM-Messwerte.

Ein zweiter Ansatz gab dem 9B-Modell drei manuell definierte, voneinander abhängige Aufgaben für Snapshot, Datenbankimport und CLI. Pro Stufe durfte es nur die zugehörige Datei bearbeiten. Der Betreiber legte kumulative Testmengen fest, die letzte Stufe hätte alle 16 Tests ausgeführt. Diese Läufe nutzten Thinking-Budget 128 und 2.048 Ausgabetokens pro Aufruf. Der erste Snapshot-Kandidat bestand 6 von 7 Tests, akzeptierte allerdings `true` als Versionsnummer. Nexus blockierte die beiden Folgeaufgaben. In einem weiteren Versuch mit dem unveränderten Modellentwurf und seinem echten Testfehler blieben nur 4 von 7 Tests grün. Der Versionsfehler blieb bestehen und valide Snapshots mit Assets wurden jetzt abgelehnt. Die Anwendungsfunktion wurde in keinem Modelllauf integriert.

Das 4B-Modell ist durch den früheren Nachweis ein Kandidat für eng umrissene Wartungsarbeit. Für eigenständige Anwendungsentwicklung gibt es nach diesen Läufen keinen qualifizierten Gewinner. Die 9B-Variante ist jetzt auf CPU ausführbar bestätigt. Ihre fachlichen Ergebnisse unterstreichen den Bedarf an unabhängigen Release-Tests und einer breiteren Modellauswahl.

## Größere Kandidaten auf 64 GB RAM

| Kandidat | Gewichte | Einordnung für den Testrechner |
| --- | ---: | --- |
| Qwen3.5-9B Q4_K_M | 5,29 GiB | Vergleich mit dem 4B derselben Generation. Auf der RTX hängt der vollständige Offload von Kontext, CUDA-Puffern und aktueller Belegung ab. [GGUF](https://huggingface.co/unsloth/Qwen3.5-9B-GGUF) |
| gpt-oss-20b MXFP4 | 11,28 GiB | Modell anderer Herkunft für einen unabhängigen Vergleich. Ein Teil der Gewichte muss auf der Zielhardware im RAM bleiben. [GGUF](https://huggingface.co/ggml-org/gpt-oss-20b-GGUF) |
| Qwen3.6-27B Q4_K_M | 15,66 GiB | Dichter Kandidat für umfangreichere Änderungen, plausibel mit Teil-Offload bei 64 GB Host-RAM. [Modellkarte](https://huggingface.co/Qwen/Qwen3.6-27B) · [GGUF](https://huggingface.co/unsloth/Qwen3.6-27B-GGUF) |
| Qwen3.6-35B-A3B UD-Q4_K_M | 20,62 GiB | MoE-Kandidat für Planung und größere Codeaufgaben. Die Gesamtgewichte brauchen RAM, auch wenn pro Token nur ein Teil aktiv ist. Expertentensoren lassen sich mit einem unterstützenden llama.cpp-Build gezielt auf der CPU halten. [Modellkarte](https://huggingface.co/Qwen/Qwen3.6-35B-A3B) · [GGUF](https://huggingface.co/unsloth/Qwen3.6-35B-A3B-GGUF) |
| Qwen3-Coder-Next Q4_K_M | 45,09 GiB | Späterer RAM-intensiver Versuch. Das Standardlimit von WSL2 auf dem 64-GB-Rechner liegt unter der Gewichtsgröße. Ein nativer Start mit gemessenem Speicherpuffer käme für eine praktische Prüfung in Frage. [GGUF](https://huggingface.co/Qwen/Qwen3-Coder-Next-GGUF/tree/main/Qwen3-Coder-Next-Q4_K_M) |

Die Zahlen sind GGUF-Dateigrößen, keine Peak-Speicherwerte. Hinzu kommen Kontext- und Laufzeitpuffer sowie das Betriebssystem. Der i7-5820K unterstützt AVX2, sechs Kerne und DDR4-2133 mit vier Speicherkanälen. Intel nennt bis zu 68 GB/s Speicherbandbreite. Das ist eine Spezifikation und keine gemessene Inferenzrate. Für größere Modelle lohnt sich daher ein einzelner Modellslot mit gemessenem GPU-/CPU-Offload. Die Modellqualität entscheidet zuerst. Zeit pro geprüfter Aufgabe und Speicherdruck entscheiden bei ähnlicher Qualität. [Intel Core i7-5820K](https://www.intel.com/content/www/us/en/products/sku/82932/intel-core-i75820k-processor-15m-cache-up-to-3-60-ghz/specifications.html)

Wenn der Server nativ unter Windows läuft, steht ihm der Windows-Arbeitsspeicher zur Verfügung. Beim Serverbetrieb in WSL2 spielt zusätzlich das VM-Speicherlimit eine Rolle. Microsoft dokumentiert aktuell 50 Prozent des Windows-RAM als Vorgabe. Beim Wechsel zu nativem Linux entfällt dieses VM-Limit. Den GPU-Headroom unter Last beobachten. llama.cpp kann bei aktuellen Builds mit `--n-gpu-layers auto --fit on --fit-target 1024` einen Zielpuffer berücksichtigen. Für MoE-Modelle bietet es `--cpu-moe` und `--n-cpu-moe N`. Diese Profile sind Vorschläge für Messungen auf der Zielhardware. [WSL-Speichergrenzen](https://learn.microsoft.com/windows/wsl/wsl-config) · [llama.cpp Serverparameter](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)

## Reproduktion

Mit lokalem llama.cpp, einer Kontextgröße von 8.192 Tokens und dem Namen des geladenen Modells. Windows-Netzwerk und Sandbox-Einrichtung folgen der [WSL2-Anleitung](wsl2.md).

Startprofil für Qwen3.5-9B auf Windows mit dem bereits eingerichteten `$ListenHost`. Das GPU-Profil ist auf der Zielhardware noch zu prüfen.

```powershell
.\llama-server.exe --model 'C:\Models\Qwen3.5-9B-Q4_K_M.gguf' `
  --alias nexus-local --host $ListenHost --port 8080 --parallel 1 --ctx-size 8192 `
  --n-gpu-layers auto --fit on --fit-target 1024 --batch-size 256 --ubatch-size 128 `
  --reasoning on --reasoning-format deepseek --reasoning-budget 256 --no-webui
```

Für die CPU-Konfiguration des Benchmarks `--n-gpu-layers 0 --no-repack --threads 2 --threads-batch 2` setzen.

```bash
run="$HOME/nexus-runs/catalog-9b"
python3 -m nexus experiment "$run" --fixture catalog-app --workflow repair \
  --model nexus-local --schema-mode --attempts 1 --max-tokens 4096 \
  --context-chars 20000 --model-seconds 850
python3 -m nexus --config "$run/nexus.toml" doctor
python3 -m nexus --config "$run/nexus.toml" run --drain
python3 -m nexus --config "$run/nexus.toml" experiment-result
python3 -m nexus --config "$run/nexus.toml" events --task 1
```

Der Anwendungsbenchmark misst die Fertigstellung eines vorhandenen Gerüsts. Die Planung einer Anwendung ab einem leeren Repository, Paketreleases und längerfristige Wartung brauchen eigene Prüfungen. Für einen belastbaren Vergleich mehrerer Größenklassen sind wiederholte Läufe über verschiedene Anwendungen mit identischen Prüf- und Ressourcenbudgets nötig.

Für die Auswahl im Dauerbetrieb zählt die Zahl der **integrierten und unabhängig nachgeprüften Aufgaben** pro Modell. Als zweite Messung kommen erfolgreiche Wiederholungen nach Testfehlern hinzu. Die Laufzeit dient als Vergleich, wenn die Ergebnisse fachlich gleichwertig sind. Ein Pilot für komplette Software braucht zusätzlich eine Vorgabe mit mehreren abhängigen Meilensteinen und eine gemeinsame Release-Prüfung. Das bestehende `submit --after ID` kann die Reihenfolge sichern. Die automatische Zerlegung und die Prüfung eines vollständigen Releases bleiben in diesem Benchmark offen.
