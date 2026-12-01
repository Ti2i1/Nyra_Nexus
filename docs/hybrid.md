# Lokale Entwicklung mit gezielter Unterstützung

Nexus nutzt für die laufende Arbeit weiterhin den lokalen Worker. Wenn ein Auftrag nach den begrenzten Versuchen scheitert, enthält sein Journal einen Hilfehinweis. Die Begründung und die zuletzt beobachteten Fehler sind lokal abrufbar. Ein verifiziertes, relevantes Projektwissen fließt bereits in den lokalen Aufruf ein. So steht ein Erfolg aus früheren Aufträgen auch dann zur Verfügung, wenn ein anderes Modell die Arbeit übernimmt.

Codex übernimmt Architektur, technische Leitung und gezielte Hilfe über dieselben lokalen Artefakte. Die bestehende offizielle Codex-CLI-Schnittstelle bleibt optional und reserviert höchstens einen geplanten Bericht pro 24 Stunden und Projekt. Für Claude und Gemini verwendet der neue Broker die offiziellen Messages- und GenerateContent-APIs. Diese Schnittstellen verwenden eigene API-Kontingente und gegebenenfalls API-Abrechnung. Die Limits eines Chat- oder CLI-Abos werden vom Broker weder ausgelesen noch übertragen. Provider und tatsächliche Tarife werden beim Betreiber festgelegt. [Claude Messages](https://platform.claude.com/docs/en/api/messages/create) · [Claude-Limits](https://platform.claude.com/docs/en/api/rate-limits) · [Gemini GenerateContent](https://ai.google.dev/api/generate-content) · [Gemini-Limits](https://ai.google.dev/gemini-api/docs/rate-limits)

## Was verbindlich ist

| Artefakt | Bedeutung |
| --- | --- |
| Auftrag, Git-Ref und Prüfergebnis | Die überprüfbaren Fakten des Projekts |
| Vorschlag eines Modells | Hinweise, Aufgabenentwürfe oder vollständige Quelldateien, zunächst unverifiziert |
| Auftrag mit Übergabe | Ein ausgewählter Vorschlag gelangt als Hinweis in den lokalen Entwicklerkontext |
| Verifizierte Erkenntnis | Betreiberbestätigte Erkenntnis mit Bezug auf den Vorschlag, den Git-Commit und den Hash der unabhängigen Prüfsuite |

SQLite speichert diese Übergaben und Verbrauchsereignisse im bestehenden Projektjournal. Git trägt den tatsächlichen Codezustand. Die Suche wählt eine kleine Anzahl passender Erkenntnisse über explizite Begriffe im Auftrag. Ähnliche Probleme sollen zuerst von bewährten Hinweisen profitieren. Telemetrie über die tatsächliche Einsparung pro Erkenntnis braucht weitere Wiederholungen.

`python3 -m nexus.hybrid --config nexus.toml board 'intervall'` erzeugt einen lokalen Überblick über offene Aufgaben, Entscheide, Hilfsbedarf und passende Erkenntnisse. `decision '…'` hält eine betriebliche Architekturentscheidung fest. Diese Übersicht können Codex und andere berechtigte Teilnehmer unabhängig vom Modell lesen. Der Export an einen Anbieter verwendet den separat überprüften Hilfetext.

Ein Modellvorschlag kann einen Folgeauftrag anlegen, der in Nexus als Freigabevorschlag erscheint. Ein externer Quellvorschlag kann für eine ausdrücklich zugewiesene Aufgabe in einem Worktree getestet werden. Akzeptanztests, unabhängige Tests und lokaler Review müssen für denselben Git-Commit erfolgreich sein. Erst dann kann der normale Integrationsref per Compare-and-Swap fortgeschrieben werden. Der direkte Patchpfad verwendet im Prototyp die mitgelieferten, separat ausgeführten Prüffälle. Planen, Koordinieren und auf früheren Entscheidungen aufbauen funktioniert über textbasierte Vorschläge und das gemeinsame lokale Journal. Automatische mehrstufige Anbieterketten sind noch nicht erprobt.

## Hilfe vorbereiten und budgetieren

Die Beispielkonfiguration enthält deaktivierte Routen. Der Betreiber legt die Konfiguration außerhalb von Projektcode und Prüfdateien ab und trägt die tatsächlichen API-Modell-IDs, Preise und zugeteilten Teilkontingente ein. Zugangsschlüssel stehen in den benannten Umgebungsvariablen. Sie gehören weder ins TOML noch ins Projektgedächtnis. [Beispielkonfiguration](hybrid.example.toml)

```bash
python3 -m nexus.hybrid --config nexus.toml prepare 1 'Welche Randfälle fehlen im Intervall-Code?'
python3 -m nexus.hybrid --config nexus.toml --policy /pfad/hybrid.toml dispatch ABGELESENER_SHA256
```

Der erste Befehl erzeugt ausschließlich eine lokale Vorschau. Die Frage ist standardmäßig der gesamte projektspezifische Inhalt. `--share-task` ergänzt Titel, Auftrag und eine begrenzte Fehlerskizze. `--share-memory` nimmt höchstens zwei gefundene verifizierte Hinweise hinzu. Die Freigabe per Fingerabdruck bindet die Textfassung. Quell- und Projektdateien werden nur im Umfang der manuell eingegebenen Frage übertragen. Der Broker hat keine Modell-Tools im API-Aufruf. Die Entwickler-Sandbox bleibt vom Versandweg getrennt.

Die Routing-Priorität gilt zwischen aktivierten, verfügbaren Routen. Ein Betreiber kann die Route auch per `--provider` festlegen. Der Broker reserviert vor dem Aufruf atomar Projektkontingent für Zeitfenster, Aufrufzahl, Tokens und kalkulierte Kosten. Ein identischer Auftrag an einen Anbieter zählt als einmaliger Versandversuch. Ein Absturz, Timeout oder HTTP-Fehler kann den Verbrauch nicht rückgängig machen. Bei einer gültigen Antwort ersetzen gemeldete Tokens die Reservierung. Bei HTTP 429 wird die Anbieterroute pausiert. Derselbe Versand springt bei Fehlern auf keine andere Route.

Budgets sind pro Nexus-Projekt und Anbieter auf ein rollierendes 24-Stunden-Fenster begrenzt. Bei mehreren Projekten müssen Betreiber das gemeinsame externe Kontingent aufteilen. Die berechneten Kosten beruhen auf den eingetragenen Preisen und der gemeldeten Nutzung. Sie ersetzen weder Anbietermessung noch Konto-Spend-Limits. Das Kontingent umfasst derzeit keine anderen Anwendungen, Organisationen oder CLI-Aufrufe.

## Übergaben und verifiziertes Wissen

```bash
python3 -m nexus.hybrid --config nexus.toml propose ABGELESENER_SHA256
python3 -m nexus.hybrid --config nexus.toml handoff ABGELESENER_SHA256 2
python3 -m nexus --config nexus.toml run --drain
python3 -m nexus.hybrid --config nexus.toml learn ABGELESENER_SHA256 2 \
  --fixture availability-repair --scope 'availability half-open interval' \
  --lesson 'Validierung von leeren und umgedrehten Intervallen getrennt behandeln.'
python3 -m nexus.hybrid --config nexus.toml memory 'availability interval'
```

`handoff` setzt voraus, dass Auftrag 2 bereits zur Bearbeitung ansteht. Ein Vorschlag aus `propose` wird über das übliche `nexus approve` freigegeben. Falls die Antwort vollständige Quelldateien enthält, kann ein Betreiber nach Übergabe `apply SHA AUFTRAG --fixture availability-repair` für den geprüften Patchpfad statt des normalen Worker-Laufs wählen. `learn` führt die unabhängige Prüfung am integrierten Commit erneut aus. Ein Eintrag bestätigt die fachliche Evidenz des verknüpften Commits und hält die Betreiberbewertung des Hinweises fest. Er belegt für sich keine kausale Wirkung.

## Etappen für das Netzwerkmanagementprojekt

Als erster unabhängiger Auftrag bietet sich eine lokale, fixture-basierte Geräteinventarisierung mit persistiertem Modell und prüfbaren Importen an. Darauf können lesendes Monitoring, die Darstellung einer Topologie, SSH mit explizit registrierten Zielgeräten und Host-Key-Prüfung sowie ein Client Viewer folgen. Jeder Baustein bekommt eigene Verträge und unabhängige Release-Prüfungen. Die Labortests der Software bleiben in isolierten Projekten. Integrationstests mit echten Geräten brauchen ein separates Betreiber-Labor und explizite Gerätezugriffsrechte. Dieser Forschungsstand enthält die Infrastruktur, die diese Arbeit begleiten soll.

## Messaufbau für einen lokalen Mentor

Beide Entwicklerläufe verwenden Qwen3.5-4B Q4_K_M und denselben Ausgangsstand von `availability-repair`. Je Lauf steht dem Entwickler ein Versuch mit höchstens 1.700 Ausgabetokens zur Verfügung. Derselbe Modellserver übernimmt den lokalen Reviewer, sobald die Akzeptanztests grün sind. Das lokale Qwen3.5-9B Q4_K_M erhält den Fehlerbericht des ersten Laufs, den Vertrag und die unveränderte Ausgangsdatei. Es gibt eine kurze Diagnose. Der kleinere Entwickler erhält diese beim Neustart aus dem Projektjournal. Der Mentor-Aufruf ist zusätzlicher Rechenaufwand und wird separat erfasst.

Mit lokalem llama.cpp, einem Slot und CPU-Inferenz in der Cloud. Beide Modelle werden nacheinander geladen. Für den 4B-Server gelten die Parameter aus der Zusammenarbeitsstudie. Beim Mentor wird das Modell Qwen3.5-9B Q4_K_M unter dem Alias `local-9b` geladen. Der geprüfte 9B-SHA256 ist `03b74727a860a56338e042c4420bb3f04b2fec5734175f4cb9fa853daf52b7e8`. [Cloud-Parameter und 4B-GGUF](collective-study.md) · [9B-GGUF](https://huggingface.co/unsloth/Qwen3.5-9B-GGUF)

```bash
# Lokaler llama.cpp-Server mit Alias local-4b und Port 18137
python3 -m nexus.hybrid_trial baseline ./mentor-study
# Server wechseln und das 9B-Modell als local-9b auf demselben Port laden
python3 -m nexus.hybrid_trial mentor ./mentor-study
# Die konkrete Ein-Zeilen-Hypothese des aufgezeichneten Mentors in der Sandbox testen
python3 -m nexus.hybrid_trial probe ./mentor-study
# Den ersten Server wieder mit demselben 4B-Modell starten
python3 -m nexus.hybrid_trial guided ./mentor-study
python3 -m nexus.hybrid_trial evidence ./mentor-study
python3 -m nexus.hybrid_trial continue ./mentor-study
```

Der lokale Versuch benutzt den Broker zur Übergabe der zuvor aufgezeichneten 9B-Antwort. Er benötigt keine Zugangsdaten zu Claude, Gemini oder Codex. Die getrennten Anbieter-Tests verwenden simulierte Antworten für Rate Limit, Antwortformat, Patch und verifizierte Speicherung. Die produktive Authentifizierung und Abrechnung der externen Dienste wurden hier nicht live geprüft.


## Ergebnisse des Mentorenversuchs

Der lokale 4B-Entwickler bestand zunächst fünf der sieben Tests. Angrenzende Intervalle wurden bereits korrekt zusammengeführt. Zwei Tests für leere Intervalle scheiterten. Das 9B-Modell identifizierte leere Intervalle als Problem und empfahl, nur `start >= end` durch `start > end` zu ersetzen. Seine Annahme war, dass der restliche Code leere Intervalle automatisch aussortiert. Die Sandbox-Gegenprobe an genau dieser Änderung wies vier Fehler nach. Der Hinweis wurde daher als unverifizierte Herkunftsinformation behandelt.

| Weitere Variante mit demselben 4B-Modell | Akzeptanztests | Lokalzeit inklusive eventuellem Review | Ergebnis |
| --- | ---: | ---: | --- |
| Ausgangslauf ohne Mentor | 5/7 | 50,5 s | Entwurf mit zwei verbleibenden Fehlern |
| Unveränderte Nachricht des 9B-Mentors, frischer Start | 3/7 | 38,1 s | Vier fehlgeschlagene Tests |
| Geprüftes Gegenbeispiel, frischer Start | 5/7 | 44,4 s | Zwei fehlgeschlagene Tests |
| Exakter früherer Entwurf plus Gegenbeispiel und zwei verbleibende Fehler | 7/7 | 110,6 s | Lokaler Review, Integration und unabhängige Prüfung erfolgreich |

Der zusätzliche Mentor-Aufruf dauerte 91,4 Sekunden und erzeugte 302 Tokens. Modellwechsel und Gewichtsdownloads sind in den Tabellenzeiten ausgenommen. Der übernommene Ausgangsentwurf der Fortsetzung hatte den Git-Hash `ac7b6f3c186b9d58e05097e960d8e9135be58acf`. Nexus integrierte anschließend `e2895e2ea978ce4e2b2860ce5ce1e44b194c2390`. Die unabhängige Suite prüfte 500 reproduzierbar erzeugte Intervallfälle. Sie bestand. Nexus speicherte den fachlich überprüften Hinweis und fand ihn für einen späteren verwandten Auftrag wieder. Die Wirkung dieses gespeicherten Hinweises auf die Laufzeit des Folgeauftrags wurde nicht gemessen.

Die erfolgreiche Variante kombiniert den vorhandenen Entwurf, beobachtete Fehler und das Ergebnis der Gegenprobe. Der Versuch trennt die Beiträge dieser Änderungen nicht. Der Befund spricht dafür, Hilfe auf den konkreten Git-Stand und die verbleibenden Fehler zu begrenzen. Eine größere Modellantwort allein kann einen brauchbaren lokalen Entwurf verschlechtern.
