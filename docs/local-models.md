# Lokale Modelle und Arbeitsabläufe für Nexus

Für den nächsten Betriebspiloten ist **Qwen3.5-4B Q4_K_M mit `repair` und JSON-Schema** die bevorzugte Kombination. Sie hat einen vollständigen Lauf mit Tests, Modellreview, Git-Integration und unabhängiger Nachprüfung gezeigt. `classic` deckt Aufgaben mit neuen Dateien und größeren Arbeitsabschnitten ab.

Der Vergleich auf dieser Seite betrifft kleine Reparaturen. Der [Anwendungsbenchmark](application-model-study.md) testet eine mehrschichtige Aufgabe und berücksichtigt größere Modelle mit CPU-Offload.

## Hypothesen und Versuch

1. Ein spezialisiertes Codermodell löst kleine Codekorrekturen eher als das bisherige Qwen3-4B-Instruct.
2. Ein reproduzierter Testfehler und überprüfbare Textänderungen genügen für eng umrissene Reparaturen. Ein eigener Planungsaufruf pro Versuch kostet Kontext und Zeit.
3. Ein zusätzlicher Modellreview liefert Hinweise, bleibt aber mit dem Entwickler korreliert, wenn beide dasselbe Modell verwenden. Geprüfte Randfälle und eine unabhängige Stichprobe müssen die Aussagekraft absichern.

Verglichen wurden eine fehlerhafte Dauerumrechnung und eine kleine Intervallbibliothek mit Grenzfehlern. Beide Aufgaben starten mit vorhandenem Python-Code. Ausgangscommits, Aufgabentexte und Prüfsuiten sind für dieselbe Aufgabe konstant. *Classic* ruft einen Planer auf und lässt den Entwickler vollständige Dateien liefern. *Repair* führt zuerst die unabhängige Prüfsuite am Ausgangscommit aus und erlaubt anschließend nur exakte Ersetzungen in übergebenen Dateien. Jeder Kandidat durchläuft dieselben Tests und denselben Modellreview, bevor der Integrationsref geändert werden kann.

Die Vergleichsläufe vom 1. Dezember 2026 verwenden llama.cpp Build `b12870` (`c2d2fc6a1`), Temperatur 0, serverseitiges JSON, 8.192 Kontexttokens, einen Slot, zwei CPU-Threads und höchstens 1.024 Ausgabetokens pro Aufruf. Pro Kombination war ein Entwicklungsversuch vorgesehen. Für Aussagen über andere Repositories fehlen größere, wiederholte Stichproben.

Mit `--schema-mode` kann ein kompatibler Server die Ausgabe für Reparatur und Review zusätzlich auf das erwartete JSON-Schema beschränken. Die lokale Validierung der Textanker und die Tests bleiben verpflichtend. Dieser Modus wird als gesonderte Variante gemessen.

## Beobachtete Ergebnisse

| Modell und Ablauf | Dauerparser | Intervalle |
| --- | --- | --- |
| Qwen3-4B, Classic | Testfehler | Zeitlimit unter Speicherdruck |
| Qwen3-4B, Repair | Testfehler | Testfehler |
| Qwen2.5-Coder-3B, Classic | Testfehler | Testfehler |
| Qwen2.5-Coder-3B, Repair | Pflichtfeld fehlte | Pflichtfeld fehlte |
| Qwen2.5-Coder-3B, Repair mit Schema | Testfehler | Ungetestet |
| Qwen2.5-Coder-7B, Repair mit Schema | Testfehler | Testfehler |
| Qwen3.5-4B, Repair mit Schema und Thinking-Budget 256 | Integriert und nachgeprüft | Ungültiger Edit-Vorschlag |

Beim 3B-Modell brachte das Schema den Dauerparser von der Formatreparatur bis in die Tests. Die Unicode-Fälle schlugen weiterhin fehl. Beim 4B-Modell benötigte `repair` für den Dauerparser 743 statt 1.649 gemeldete Tokens bis zum Testfehler. Beide Versuche verfehlten die Akzeptanzkriterien. Für erledigte Aufgaben ist damit noch kein Effizienzgewinn belegt.

Der Vergleich schließt zwei frühe 7B-Versuche wegen eines OOM-Abbruchs des CPU-Servers aus. Die Gewichte lagen im Linux-Shared-Memory und beim ersten Prompt entstand zusätzlicher Speicherbedarf. Mit `--no-repack --batch-size 256 --ubatch-size 128` liefen das Modell und der `doctor`-Aufruf stabil unter dem 8-GiB-Containerlimit. Der ursprüngliche 4B-Classic-Intervalllauf fiel während des großen Downloads auf rund ein Ausgabetoken pro Sekunde und erreichte das Zeitlimit. Beide Ursachen gehen getrennt in die Auswertung ein. Der 7B-Vergleich verwendet die Schema-Variante und geänderte CPU-Serverparameter, daher lässt sich der Einfluss der Parameterzahl allein aus der Tabelle nicht ablesen.

Ein zusätzlicher 7B-Lauf zerlegte den Dauerparser manuell in Nullprüfung und ASCII-Prüfung. Für die erste Stufe stellte der Betreiber eine separate Prüfsuite bereit und legte den ASCII-Schritt als abhängige Aufgabe an. Versuch eins akzeptierte `0s`, `0m` und `0h`. Versuch zwei korrigierte die Einzelnull und führte eine Ausnahme für das ungültige `01s` ein. Die zweite Aufgabe blieb ohne Modellaufruf blockiert. Das zeigt, dass selbst eine sehr kleine Zerlegung Rückschritte erzeugen kann und dass die Abhängigkeit sie zuverlässig vor weiterer Bearbeitung abfängt.

Qwen3.5-4B reparierte den Dauerparser im ersten Versuch. Der Integrationscommit `f3625f3765cfd55902fad07e3a892aaef2b81581` bestand zusätzlich eine separate Prüfung mit 162 Eingabekombinationen und einer unabhängig formulierten Grammatik. Der Vergleich variiert Modell und Thinking gemeinsam. Der Beitrag des Thinkings und die Wirkung eines klassischen Ablaufs mit Qwen3.5 bleiben offen.

Beim Intervalllauf und in einer Wiederholung enthielten die Vorschläge neben einer wirklichen Änderung auch eine bytegleiche Ersetzung. Nexus prüft jetzt auch bei solchen Einträgen die Eindeutigkeit des Textankers und verlangt eine tatsächliche Änderung am Kandidaten. Beide aufgezeichneten Vorschläge scheiterten bei der erneuten Sandbox-Prüfung mit dieser Behandlung weiterhin am Zusammenführen direkt angrenzender Intervalle. Der ursprüngliche `doctor`-Aufruf mit 128 Tokens erreichte beim Thinking-Modell sein Limit. Mit dem angepassten Budget von höchstens 512 Tokens lieferte dasselbe Modell einen gültigen Bereitschaftscheck.

## Modelle für die vorhandene Hardware

| Modell | GGUF Q4_K_M | FP16-KV bei 8.192 Tokens | Lizenz des geprüften Artefakts |
| --- | ---: | ---: | --- |
| Qwen2.5-Coder-3B-Instruct | 1,96 GiB | ca. 288 MiB | Qwen Research License, Auswertung und Forschung ohne kommerzielle Nutzung. [Modell und Lizenz](https://huggingface.co/Qwen/Qwen2.5-Coder-3B-Instruct-GGUF) |
| Qwen3-4B-Instruct-2507 | 2,33 GiB | ca. 1.152 MiB | Apache 2.0. [Modell](https://huggingface.co/Qwen/Qwen3-4B-Instruct-2507) · [GGUF](https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF) |
| Qwen2.5-Coder-7B-Instruct | 4,36 GiB | ca. 448 MiB | Apache 2.0. [Modell und Lizenz](https://huggingface.co/Qwen/Qwen2.5-Coder-7B-Instruct-GGUF) |
| Qwen3.5-4B | 2,55 GiB | Hybridarchitektur, hier nicht separat vermessen | Apache 2.0. [Modell](https://huggingface.co/Qwen/Qwen3.5-4B) · [GGUF](https://huggingface.co/unsloth/Qwen3.5-4B-GGUF) |

Die KV-Werte sind Rechnungen aus Layerzahl, KV-Köpfen, Kopfdimension und zwei Bytes je Wert für Key und Value. Sie beschreiben einen einzelnen Slot. Zum Gewicht- und KV-Speicher kommen CUDA-Rechenpuffer, Desktop- und Treiberbelegung. Auf der RTX 2060 Super sind 4.096 Kontexttokens und ein Slot ein sinnvoller Ausgangspunkt für die erste Messung. Bei Platzmangel können Schichten in den Arbeitsspeicher ausgelagert werden. Der i7-5820K und DDR4-2133 bestimmen dabei die tatsächliche Latenz. Windows- und GPU-Durchsatz sind auf der Zielhardware noch zu messen. [NVIDIA RTX 2060 Super](https://www.nvidia.com/en-gb/geforce/graphics-cards/rtx-2060-super/) · [llama.cpp Serverparameter](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)

Qwen3-Coder-Next hat 80 Milliarden Gesamtparameter bei drei Milliarden aktiven Parametern pro Token. Die aktiven Parameter beschreiben den Rechenaufwand, während der Speicher für die Gewichte von der Gesamtgröße abhängt. Für 8 GiB VRAM ist ein kleineres Modell der praktische Startpunkt. [Qwen3-Coder-Next](https://huggingface.co/Qwen/Qwen3-Coder-Next-GGUF)

## Architekturentscheidung

Nexus bekommt einen Ablauf für kleine, überprüfbare Reparaturen. Der Betreiber legt die Prüfsuite und die erlaubten Pfade fest. Ein Modell bearbeitet die Fehler, ein eigener Aufruf prüft den vollständigen Diff. Das Modell kann vorhandene Dateien mittels eindeutiger Textanker bearbeiten. Eine fehlende oder mehrdeutige Fundstelle verwirft den Vorschlag. Bei einer Wiederholung kann Nexus den letzten Kandidaten desselben Git-Basisstands wieder als Kontext und Ausgangstext verwenden. Tests und Review prüfen stets den vollständigen neuen Kandidaten.

Die 30 automatisierten Nexus-Tests decken unter anderem den Wiederanlauf mit einer vorbereiteten Reparatur, abgeschirmte Tests, begrenzte Edit-Vorschläge und die Freigabe und Blockierung abhängiger Aufgaben ab. Die bisherige Simulationsdemo führt den Reparatur- und Git-Ablauf weiter vollständig aus.

Für neue Dateien steht `classic` weiter zur Verfügung. Für größere Vorhaben ist die Zielstruktur ein Plan mit einzelnen Arbeitspaketen, die jeweils einen überprüfbaren Vertrag haben. Die Aufgabenwarteschlange kann mit `submit --after ID` bereits Abhängigkeiten abbilden. Sie startet eine Folgeaufgabe erst, wenn der vorausgesetzte Commit integriert und im aktuellen Git-Verlauf enthalten ist. Scheitert ein Vorgänger, blockiert Nexus auch transitive Folgeaufgaben. Die automatische Zerlegung großer Vorhaben und ihr Nutzen sind noch offen.

Der Ein-Slot-Modellserver hält nur das benötigte Modell geladen. SQLite und Git tragen den dauerhaften Zustand. Sandbox, Ressourcenlimits und Integrationsregeln liegen außerhalb der Modellentscheidungen. Der Codex-Supervisor blieb bei den Vergleichsläufen abgeschaltet. Ein getrennter Reviewer mit einem anderen Modell und ein vom Kandidatenprozess getrennter Testtreiber sind eigenständige spätere Experimente. Ein ähnliches, bewusst begrenztes Reparaturverfahren wurde mit Agentless untersucht. [Agentless](https://arxiv.org/abs/2407.01489)

## Reproduktion

Mit dem gewünschten lokal gestarteten Modellserver und dessen Alias. Für Windows stehen die Netzwerkeinstellungen in der [WSL2-Anleitung](wsl2.md).

Für den Windows-Piloten eignet sich der folgende Startbefehl nach dem GGUF-Download. `$ListenHost` stammt aus der WSL2-Anleitung. Die Cloud-Vergleichsläufe verwendeten 8.192 Kontexttokens und CPU-Inferenz.

```powershell
.\llama-server.exe --model 'C:\Models\Qwen3.5-4B-Q4_K_M.gguf' `
  --alias nexus-local --host $ListenHost --port 8080 --parallel 1 --ctx-size 4096 `
  --n-gpu-layers 99 --batch-size 256 --ubatch-size 128 --reasoning on `
  --reasoning-format deepseek --reasoning-budget 256 --no-webui
```

```bash
run="$HOME/nexus-runs/repair-model-a"
python3 -m nexus experiment "$run" --fixture duration-repair --workflow repair \
  --model nexus-local --schema-mode --attempts 1 --max-tokens 1024
python3 -m nexus --config "$run/nexus.toml" doctor
python3 -m nexus --config "$run/nexus.toml" run --drain
python3 -m nexus --config "$run/nexus.toml" experiment-result
```

Zum Vergleich ein neues Laufverzeichnis und `--workflow classic` verwenden. `--fixture availability-repair` wählt die Intervallaufgabe. Das Ergebnis enthält den Basiscommit, die Hashes von Auftrag und Prüfsuite, Rollen- und Tokenmetriken sowie den Integrationsstatus. Für bestehende Projekte wählt `[workflow] mode = "repair"` den Reparaturmodus. Der Ausgangsstand braucht einen fehlschlagenden Test. Projekte ohne Angabe verwenden weiterhin `classic`.
