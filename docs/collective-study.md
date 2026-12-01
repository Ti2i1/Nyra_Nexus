# Zusammenarbeit lokaler Agenten an einer Anwendung

Nexus untersucht an derselben Offline-Inventaranwendung, ob ein Team Arbeit besser verteilen und über mehrere Modellaufrufe hinweg zuverlässig zusammenführen kann. Der Ausgangsstand enthält Datenmodell, SQLite-Grundfunktionen und CLI. Fertigzustellen sind vier Methoden für validierte JSON-Snapshots, transaktionalen Import, Vorschau und Export. Frühere Läufe mit Qwen3.5-4B und 9B erreichten dabei 9 beziehungsweise 6 von 16 Akzeptanztests. Beide blieben vor der Integration stehen. [Früherer Anwendungstest](application-model-study.md)

## Vergleichsaufbau

Beide Varianten starten mit demselben Git-Commit, der vollständigen Aufgabenbeschreibung, 16 Akzeptanztests und einem zusätzlichen Release-Audit. Beide laufen mit demselben geladenen Qwen3.5-4B Q4_K_M und einem Server-Slot. Je Lauf stehen höchstens neun Modellaufrufe und 6.400 reservierte oder gemeldete Ausgabetokens zur Verfügung. Ein normaler Aufruf darf bis zu 1.400 Tokens generieren. Eine Planung hat einen Teildeckel von 900 Tokens. Bei unterbrochenen oder fehlgeschlagenen Aufrufen wird das reservierte Limit berechnet. Gemeldete Prompt-Tokens und Laufzeit werden separat aufgezeichnet. Sie können sich durch geteilten Kontext und Cache unterscheiden.

| Variante | Ablauf |
| --- | --- |
| Einzelagent | Ein fortgesetzter Entwickler erhält aktuellen Code, den Gesamtauftrag, Tests und die jüngste Ablehnung. Er kann die vier Funktionskörper in beliebigen Kombinationen bearbeiten. |
| Team | Der Planer bestimmt Teilziele, Reihenfolge und Abhängigkeiten für die vier vorhandenen Schnittstellen. Pro Auftrag arbeitet ein Spezialist an einem Funktionskörper. Weitere Aufrufe reparieren offene Probleme oder bearbeiten Integrationsfehler. |

Ein Spezialist erhält den Quelltext seines Moduls, der vom Plan genannten Vorgänger und der gemeinsam genutzten Schnittstellen. Bei einem zugewiesenen Paket beschränkt das lokale JSON-Schema die Antwort auf genau diese Funktion. Nexus validiert die Grenze vor jedem Git-Schreibvorgang erneut. Die vier bearbeitbaren Schnittstellen und die dazugehörigen Testgruppen stammen vom Betreiber. Ziel, Abhängigkeiten und Einteilung der Entwicklungsarbeit erzeugt das Modell. Eine abhängige Arbeit wird bereit, wenn die zugeordnete Testsuite der Vorgänger grün ist. Der Scheduler gibt bereiten, seltener versuchten Paketen Vorrang. Bleiben Integrationsprobleme oder widersprüchliche Abhängigkeiten zwischen Tests und Plan offen, kann die Integrationsrolle alle vier Körper bearbeiten.

### Gemeinsames Gedächtnis und Entscheidungen

SQLite speichert den Plan, die reservierten Aufrufe, Ablehnungen und akzeptierten Veränderungen. Der nächste Aufruf erhält den aktuellen Quellstand und beobachtete Testergebnisse. Teamrollen erhalten einen kurzen Übergabebericht mit den zuletzt veränderten Schnittstellen und neu bestandenen Tests. Die Programmentscheidung über die Annahme eines Entwurfs beruht auf den Tests. Ein Paket, das einen bereits grünen Test verliert, wird verworfen. Ein Paket darf ohne neue grüne Tests vorgemerkt werden, da erst spätere Änderungen seine Funktion im Verbund nachweisen können.

Die Entwürfe liegen in einer Git-Kette in einem eigenen Versuchsrepository. Für die Freigabe erstellt Nexus aus dem Entwurf einen Commit direkt über dem Ausgangsstand und wiederholt daran die komplette Akzeptanzsuite. Die separate Prüfsuite öffnet denselben Commit in einem neuen Worktree und prüft unter anderem die Datenbank gegen ein unabhängiges Zustandsorakel. Erst danach wird der Integrationsref per Compare-and-Swap fortgeschrieben. Die Prüfungen importieren den Kandidaten innerhalb der Sandbox. Sie liefern fachliche Evidenz für kooperative Kandidaten. Der reguläre Nexus-Worker verwendet weiterhin seinen eigenen Review- und Freigabeablauf.

Modellausgaben können nur Python-Funktionskörper in den erlaubten Schnittstellen ersetzen. Dateipfade, Checklisten, Sandbox, Laufzeitbegrenzungen und lokaler Provider liegen beim Betreiber. Die Sandbox verwendet weiterhin schreibgeschützte Mounts für Code und Tests, deaktiviertes Netzwerk sowie die vorhandenen Prozess- und Ressourcenlimits. Das Experiment verifiziert begrenzte Entwicklung in einem bestehenden Gerüst. Freie Projekterstellung, eigenständige Testautorschaft, mehrere parallele Modelle und längerfristige Wartung brauchen eigene Versuche.

## Änderungen nach dem Vorlauf

Im ersten Versuch schlug der Planer eine zyklische Abhängigkeit vor. Der Validator verhinderte einen Start. Ein bereits begonnener, unveränderter Folgeaufruf wurde abgebrochen. Nach einem Neustart erhielt der Planer die Ablehnung im Kontext und erzeugte einen gültigen Graphen. Der Graph behandelte Schreiben und Lesen als separate Pakete, ordnete die CLI hinter den beteiligten Schnittstellen ein und machte auch die Datenbankarbeit unnötig von den Snapshots abhängig.

Der erste Entwickleraufruf überschritt anschließend seinen zugewiesenen Bereich. Nexus lehnte den Vorschlag ab. Der Vorlauf wurde eingestellt. Für den eigentlichen Paarvergleich starteten beide Varianten aus frischen Repositories. Das Team erhielt jetzt ein fallbezogenes Antwortschema, einen expliziten Paketauftrag und einen kleineren Quellausschnitt pro Paket. Die Quelle und die Tests der Anwendung änderten sich bei diesen Anpassungen nicht. Die Verlaufsdaten des Vorlaufs werden separat ausgewiesen.

## Ergebnis des Paarvergleichs

Der Git-Ausgangsstand und beide Akzeptanzdateien waren bytegleich. Die gemessenen Varianten entsprechen Commit `56d3728`. Das Team erhielt beim ersten Planungsaufruf einen noch warmen Server-Slot aus dem Vorlauf. Die Zeiten sind Cloud-Laufzeiten.

| Variante | Akzeptanztests am besten Entwurf | Freigabe | Modellaufrufe und Verbrauch |
| --- | ---: | --- | --- |
| Team | 2 von 16 | Keine. Die zwei Tests waren schon am Ausgangsstand grün. | 9 abgeschlossene Aufrufe, 2.532 Ausgabetokens, 20.975 gemeldete Prompt-Tokens |
| Einzelagent | 2 von 16 | Keine. Es kam kein verwertbarer Patch an. | 2 Aufrufe an der Ausgabelänge von je 1.400 Tokens, ein dritter Aufruf mit unverändertem Stand abgebrochen |

Das Team legte drei Git-Entwürfe an. Das Lesepaket enthielt erneut eine Definition von `read_snapshot` innerhalb der öffentlichen Funktion und führte diese Definition nicht aus. Das Schreibpaket verwendete die bestehende JSON-Schnittstelle, konnte den gemeinsamen Roundtrip-Test mit dem fehlerhaften Lesepaket aber nicht bestehen. Weil beide Snapshot-Arbeiten laut Plan vor der Datenbank liegen sollten, bekam die Datenbankarbeit keinen eigenen Aufruf. Wiederholte Antworten ließen den Code danach unverändert. Der Einzelagent stieß bei einer größeren Antwort in beiden vollständigen Aufrufen an dieselbe Grenze. Der dritte Aufruf bestand nach Serverprotokoll aus demselben Prompt und wurde gestoppt. Er ist mit seiner Reservierung verzeichnet, sodass für den Einzelagenten keine vollständige Ausschöpfung des Vergleichsbudgets vorliegt.

Der Versuch zeigt eine Schwäche der Aufteilung. Eine überflüssige Abhängigkeit kann einen Fehler in einem kleinen Paket zur Blockade der gesamten Arbeit machen. Der Prototyp meldet verschachtelte Ersatzdefinitionen jetzt beim Einreichen, bittet nach einem Ausgabelimit um eine kleinere Änderung und stoppt die Wiederholung identischer abgeschlossener Aufrufe. Diese Korrekturen sind separat getestet. Ein neuer vollständiger Anwendungslauf damit steht aus. Eine sinnvolle nächste Variante lässt eine Integrationsrolle blockierte Pakete neu zuschneiden, sobald einzelne Tests keinen weiteren Fortschritt zeigen.

## Reproduktion

Die Läufe verwenden llama.cpp `b12870` (`c2d2fc6a1`) auf der Cloud-CPU mit einer Quote von zwei Kernen und ohne GPU. Das GGUF stammt aus `unsloth/Qwen3.5-4B-GGUF`, Revision `e87f176479d0855a907a41277aca2f8ee7a09523`, SHA256 `00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4`. Der Server hat 12.288 Kontexttokens, Thinking aus und einen Slot. Für Windows/WSL gilt die bestehende Betriebsanleitung. [Hardware- und WSL2-Anleitung](hardware-study.md)

```bash
llama-server --model /pfad/Qwen3.5-4B-Q4_K_M.gguf --alias local-4b \
  --ctx-size 12288 --n-gpu-layers 0 --threads 2 --threads-batch 2 --parallel 1 \
  --no-repack --batch-size 256 --ubatch-size 128 --reasoning off --no-webui \
  --host 127.0.0.1 --port 18137
```

```bash
python3 -m nexus.collective ./team-run --mode team --base-url http://127.0.0.1:18137/v1 > team.json
python3 -m nexus.collective ./solo-run --mode solo --base-url http://127.0.0.1:18137/v1 > solo.json
```

Jeder Lauf braucht ein eigenes, neues Verzeichnis. Nach einer Unterbrechung denselben Befehl für das vorhandene Verzeichnis mit `--resume` starten. Ein laufender Aufruf zählt dann mit seiner vollen Reservierung. Bereits aufgezeichnete Entwürfe und Testergebnisse werden wiederverwendet. Der JSON-Bericht enthält den Graphen, jeden Aufruf und die Freigabeentscheidung. Ein laufender Versuch lässt sich über `python3 -m nexus --config team-run/nexus.toml events --task 1` verfolgen.

Der neuere Broker verwendet dieselben Git- und Prüfgates für Modellvorschläge aus anderen Quellen. Der Mentorenversuch untersucht separat, ob eine eng begrenzte Diagnose mit überprüfbaren Beobachtungen mehr zur Behebung beiträgt als weitere Bearbeitungsrollen. [Hybride Arbeit und Mentorenversuch](hybrid.md)
