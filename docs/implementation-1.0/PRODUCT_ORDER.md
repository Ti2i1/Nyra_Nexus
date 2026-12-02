# NYRA_NEXUS – CONSOLIDATED DEVELOPMENT ORDER

## 1. Grundlegender Auftrag

Übernimm das bereits bestehende Nyra_Nexus-Projekt im aktuellen Arbeitsverzeichnis und setze dessen Entwicklung fort.

Lies zunächst den vollständigen Masterplan 1.0, sämtliche referenzierten Spezifikationen, die bisherigen Implementierungsberichte, die bestehende AGENTS.md beziehungsweise AGENTS_PROPOSED.md und den aktuellen Quellcode.

Dieser Auftrag ergänzt und korrigiert den bestehenden Masterplan. Bei Widersprüchen haben die nachfolgenden Anforderungen Vorrang.

Aktualisiere die betroffenen Spezifikationen direkt im Repository, sodass anschließend wieder eine einzige konsistente und verbindliche Entwicklungsgrundlage existiert.

Arbeite ausschließlich im bestehenden development-Branch. Erstelle weder ein neues Repository noch ein separates, unabhängiges Ersatzprojekt.

Bewahre die Git-Historie, funktionierende Implementierungen und sämtliche relevanten Forschungsergebnisse.

## 2. Produktvision

Nyra_Nexus soll eine hochwertige, ressourcenschonende und weitgehend individualisierbare Softwareplattform für die Zusammenarbeit verschiedener KI-Modelle und Agenten werden.

Der anfängliche Schwerpunkt liegt auf kollaborativer Softwareentwicklung. Die Architektur soll jedoch modular genug sein, um später weitere Anwendungsbereiche zu unterstützen.

Die Software soll kleine lokale Modelle mit leistungsfähigen externen Modellen wie Codex, Claude, Gemini und weiteren kompatiblen Anbietern verbinden.

Lokale Agenten sollen eigenständig arbeiten, kommunizieren, Aufgaben delegieren, Probleme lösen und Erfahrungen sammeln können. Größere Modelle dürfen die technische Leitung übernehmen, Aufgaben verteilen, Entscheidungen treffen, Entwicklungen überprüfen und kleinere Modelle unterstützen.

Rollen, Hierarchien, Modelle, Arbeitsabläufe, Berechtigungen und Eskalationsstrategien dürfen nicht unnötig fest einprogrammiert sein.

Der Nutzer soll das System weitgehend individuell konfigurieren können.

## 3. Drei eigenständige Editionen

Nyra_Nexus soll aus drei unabhängig voneinander lauffähigen Editionen bestehen.

### A. Nyra_Nexus Windows Desktop

Eine vollständige, eigenständige Windows-Anwendung.

Anforderungen:

- Start über eine einzige Nyra_Nexus.exe.
- Eigenständiges Desktop-Fenster.
- Automatischer Start sämtlicher interner Komponenten.
- Automatische Initialisierung der Datenbank.
- Automatische Verwaltung interner Backend-Prozesse.
- Native Windows-Prozessverwaltung.
- Native Windows-Hardwareerkennung.
- Native und überprüfte Agentenausführung.
- Optionaler Hintergrundbetrieb.
- Portable Distribution und Installer.
- Keine verpflichtende Abhängigkeit von Linux oder WSL.
- Keine manuell zu startenden Entwicklungsserver.
- Keine separat zu öffnende Browseroberfläche.
- Keine manuell zu installierenden Entwicklungswerkzeuge wie Go, Node.js oder Python.

Die Anwendung muss vollständig unabhängig von einer Linux-Serverinstallation funktionieren.

### B. Nyra_Nexus Linux Desktop

Eine eigenständige Linux-Desktop-Anwendung mit grundsätzlich demselben Funktionsumfang wie die Windows-Version.

Anforderungen:

- Eigenständiges Desktop-Fenster.
- Automatische Verwaltung aller internen Komponenten.
- Native Linux-Ausführungsumgebung.
- Native Hardware- und Ressourcenüberwachung.
- Geeignete portable Installationspakete.
- Unterstützung verbreiteter Linux-Desktop-Distributionen.
- Optionaler Hintergrundbetrieb.

### C. Nyra_Nexus Linux Server

Eine eigenständige Headless-Serveranwendung, insbesondere für Ubuntu Server und Debian.

Anforderungen:

- Keine grafische Desktop-Umgebung erforderlich.
- Bedienung über ein hochwertiges Webinterface.
- Unterstützung von systemd.
- Automatischer Programmstart.
- Dauerhafter Hintergrundbetrieb.
- Kontrolliertes Herunterfahren und Neustarten.
- Sichere Authentifizierung und abgesicherter Fernzugriff.
- Standardmäßig keine ungeschützte Veröffentlichung im Netzwerk.
- Vollständige Agenten-, Projekt- und Provider-Verwaltung.
- Unterstützung lokaler und externer KI-Modelle.

Langfristig soll es optional möglich sein, eine Desktop-Anwendung mit einer entfernten Nyra_Nexus-Serverinstallation zu verbinden. Dies ist keine Voraussetzung für den eigenständigen Betrieb der Desktop-Editionen.

## 4. Gemeinsame Softwarearchitektur

Entwickle keine drei vollständig voneinander unabhängigen Codebasen.

Verwende möglichst viele gemeinsame Komponenten:

- Go-Core.
- Datenmodelle.
- SQLite-Datenbankarchitektur.
- Agenten-Orchestrierung.
- Provider-Schnittstellen.
- Aufgabenverwaltung.
- Kommunikationssystem.
- Gedächtnisarchitektur.
- Workflow-System.
- Git-Integration.
- Ressourcenverwaltung.
- Designsystem.
- Wiederverwendbare UI-Komponenten.

Betriebssystemspezifische Komponenten sollen über klar definierte Schnittstellen getrennt werden.

Dies betrifft insbesondere Sandbox, Prozessverwaltung, Hardwareerkennung, IPC, Credential Storage und Distribution.

Die bestehende Wails-, Svelte- und TypeScript-Grundlage darf weiterverwendet werden.

Webtechnologien innerhalb einer eigenständigen Desktop-Anwendung sind grundsätzlich akzeptabel. Entscheidend ist, dass die Software als eigenständige Anwendung funktioniert und nicht auf einen separat geöffneten Browser angewiesen ist.

Ein erneuter vollständiger Technologiewechsel ist nicht gewünscht, sofern keine nachgewiesenen technischen Probleme diesen erforderlich machen.

## 5. Vollständiger Ein-Datei-Start

Die Windows-Version muss besonders unkompliziert nutzbar sein.

Der Nutzer soll Nyra_Nexus.exe per Doppelklick öffnen können. Anschließend muss die Software alle benötigten internen Prozesse automatisch starten.

Falls zusätzliche mitgelieferte Komponenten notwendig sind, müssen diese automatisch gefunden, initialisiert und verwaltet werden. Der Nutzer soll keine weiteren Programme manuell starten müssen.

Implementiere:

- Zuverlässige Startsequenz.
- Prozessüberwachung.
- Automatische Initialisierung.
- Verständliche Fehlerdiagnose.
- Kontrolliertes Beenden.
- Optionale Wiederherstellung nach Prozessabbrüchen.
- Optionalen Hintergrundbetrieb.
- Vermeidung unbeabsichtigter doppelter Instanzen.
- Erhalt bestehender Daten und Einstellungen.
- Sichere Datenbankmigrationen.

Externe Provider und bewusst separat betriebene Modellserver bleiben frei konfigurierbar.

Integrierte Modellserver sollen, soweit unterstützt, direkt über Nyra_Nexus verwaltet werden können.

Notwendige Systemabhängigkeiten müssen entweder mitgeliefert oder benutzerfreundlich erkannt und eingerichtet werden.

## 6. Repository vollständig bereinigen

Die bisherige Repository-Struktur ist unübersichtlich und erschwert das Auffinden der eigentlichen Software.

Führe deshalb eine vollständige Bestandsaufnahme und professionelle Neuorganisation durch.

Eine mögliche Zielstruktur ist:

```text
Nyra_Nexus/
├── .github/
├── apps/
│   ├── desktop/
│   └── server/
├── core/
├── frontend/
├── internal/
├── providers/
├── design/
├── docs/
├── research/
├── tests/
├── scripts/
├── releases/
│   ├── windows/
│   ├── linux-desktop/
│   └── linux-server/
├── README.md
├── AGENTS.md
├── CHANGELOG.md
├── LICENSE
└── .gitignore
```

Diese Struktur ist eine Orientierung. Passe sie sinnvoll an die tatsächlich vorhandene Implementierung an.

Anforderungen:

- Entferne nachweislich überflüssige Dateien.
- Identifiziere und konsolidiere doppelte Dokumentationen.
- Entferne veraltete und widersprüchliche Entwicklungsanweisungen.
- Trenne produktiven Code, Forschungsprojekte, Tests, Dokumentation und generierte Dateien.
- Erhalte sämtliche relevanten Forschungsergebnisse.
- Bewahre funktionierende ältere Implementierungen, solange sie noch benötigt werden.
- Aktualisiere Importpfade und Build-Skripte.
- Aktualisiere sämtliche betroffenen Tests.
- Bereinige die GitHub-Actions-Workflows.
- Überarbeite die .gitignore.
- Verhindere die Aufnahme von Zugangsdaten, Modellgewichten, privaten Datenbanken, Build-Caches und temporären Dateien in Git.
- Vermeide unnötige Verschachtelung und redundante Verzeichnisse.
- Bewahre die vollständige Git-Historie.
- Führe keinen Force-Push durch.

Verändere oder lösche keine privaten Nutzerdaten oder ungesicherten Projektänderungen.

## 7. Eindeutige Speicherorte für fertige Anwendungen

Der Nutzer muss jederzeit wissen, wo die aktuelle ausführbare Anwendung liegt.

Verwende dauerhaft folgende lokale Release-Verzeichnisse:

```text
releases/windows/
releases/linux-desktop/
releases/linux-server/
```

Die aktuelle Windows-Anwendung muss insbesondere unter folgendem Pfad auffindbar sein:

```text
releases/windows/Nyra_Nexus.exe
```

Erstelle nach jedem relevanten Entwicklungsmeilenstein einen neuen, tatsächlich startbaren Windows-Entwicklungsbuild.

Der Nutzer soll den Fortschritt praktisch testen können, ohne die Software selbst kompilieren zu müssen.

Dokumentiere zu jedem Build:

- Versionsnummer.
- Git-Commit.
- Implementierte Funktionen.
- Bekannte Einschränkungen.
- Testergebnisse.
- Unterstützte Plattformen.
- SHA-256-Prüfsumme.

Generierte Binärdateien sollen nicht unnötig Bestandteil der Git-Historie werden.

Bereite GitHub Releases und automatisierte Release-Builds für alle drei Editionen vor. Veröffentliche Releases jedoch nicht eigenständig ohne Freigabe.

## 8. Performance und Lightweight-Anforderungen

Nyra_Nexus soll auch auf älterer Consumer-Hardware zuverlässig funktionieren.

Unsere aktuelle Referenzplattform besteht aus:

- Intel Core i7-5820K.
- 6 CPU-Kerne und 12 Threads.
- AVX2-Unterstützung.
- 64 GB DDR4-2133.
- NVIDIA RTX 2060 Super.
- 8 GB VRAM.
- Windows.

Die Anwendung soll möglichst wenig Ressourcen beanspruchen, damit die verfügbaren Ressourcen hauptsächlich für KI-Inferenz und eigentliche Entwicklungsaufgaben verwendet werden können.

Auf der Referenzhardware wurden bei anderen Chromium-basierten Anwendungen bereits mehrsekündige Oberflächenhänger beobachtet. Berücksichtige deshalb insbesondere mögliche Rendering- und IPC-Engpässe.

Angestrebte Performance-Ziele:

- Gesamter RAM-Verbrauch im Leerlauf unter 250 MB.
- Optimales RAM-Ziel unter 150 MB, sofern praktisch erreichbar.
- CPU-Auslastung im Leerlauf unter 1 Prozent.
- Warme Startzeit unter 3 Sekunden.
- Kalte Startzeit unter 5 Sekunden.
- Normale UI-Reaktionszeit unter 100 Millisekunden.
- Keine mehrsekündigen UI-Blockaden.
- Weiterhin responsive Bedienung während KI-Inferenz.
- Keine unbegrenzt wachsenden Terminalpuffer.
- Keine unnötig häufigen vollständigen UI-Neuberechnungen.
- Keine unkontrollierten Hintergrundprozesse.

Diese Werte sind Entwicklungsziele. Miss die tatsächlichen Ergebnisse und dokumentiere Abweichungen.

Berücksichtige bei der Messung sämtliche Nyra_Nexus-Prozesse einschließlich der WebView-Prozesse. Modellgewichte und aktive Compilerprozesse werden separat ausgewiesen.

Implementiere ereignisbasierte Aktualisierungen, begrenzte Log-Puffer, effiziente IPC-Kommunikation, Backpressure und konfigurierbare Ressourcenlimits.

Graphen, Terminals und Monitoring dürfen die Benutzeroberfläche nicht blockieren.

Unterstütze bei Bedarf einen ressourcenschonenden Darstellungsmodus ohne aufwendige Animationen und Effekte.

## 9. Arctic-Bloom-Design

Bewahre die originale Arctic-Bloom-Designreferenz aus dem Masterplan.

Verwende die vorhandenen Design-Tokens und die ursprüngliche Farbpalette:

- Arctic Ice: #E6FBFF
- Arctic Cyan: #7EE6FF
- Arctic Blue: #2861FF
- Arctic Lilac: #C9A6FF

Entwickle eine moderne, hochwertige und professionelle Entwicklungsumgebung.

Die Oberfläche soll nicht wie ein generisches Administrationsformular, eine gewöhnliche Website oder eine Ansammlung überdimensionierter Dashboard-Karten wirken.

Besonders wichtig sind:

- Kompakte, sinnvoll genutzte Arbeitsbereiche.
- Klare visuelle Hierarchie.
- Einheitliche Typografie.
- Professionelle Bedienelemente.
- Skalierbare und verschiebbare Panels.
- Speichermöglichkeiten für individuelle Fensterlayouts.
- Arctic Bloom Light und Dark Mode.
- Dezente, funktionale Animationen.
- Hohe Lesbarkeit.
- Konsistente Gestaltung aller drei Editionen.

Verwende keine unnötigen Fantasy-Hintergründe, Blumen, Eislandschaften oder übermäßigen Leuchteffekte.

Die originale Designreferenz dient insbesondere als Grundlage für Farbgebung und visuelle Identität. Entwickle ein für Nyra_Nexus geeignetes, eigenständiges Bedienkonzept.

## 10. Dashboard und zentraler Chat

Dashboard und Chat sind gleichwertige Hauptbestandteile der Software.

Das Dashboard zeigt:

- Aktuelle Agentenaktivitäten.
- Agentenstatus.
- Interaktives Agentennetzwerk.
- Kommunikation zwischen Agenten.
- Laufende Entwicklungsaufgaben.
- Projektfortschritte.
- CPU-, GPU-, RAM- und VRAM-Auslastung.
- Tokenverbrauch.
- Provider-Verfügbarkeit.
- Kosten und Budgets.
- Fehlgeschlagene Aufgaben.
- Aktuelle Testergebnisse.
- Live-Terminals.

Der zentrale Chat ermöglicht:

- Kommunikation mit dem gesamten KI-Team.
- Kommunikation mit einzelnen Agenten.
- Formulierung neuer Entwicklungsziele.
- Diskussion von Projektentscheidungen.
- Genehmigung von Entwicklungsplänen.
- Eingreifen in laufende Arbeitsabläufe.
- Hinzufügen von Dateien und Projektkontext.
- Nachvollziehbare Darstellung von Ergebnissen.

Dashboard und Chat sollen gleichzeitig geöffnet werden können.

## 11. Agenten, Provider und Individualisierung

Implementiere den vollständigen Funktionsumfang des bestehenden Masterplans.

Der Nutzer muss insbesondere folgende Eigenschaften individuell konfigurieren können:

- Agentenidentitäten.
- Modelle.
- Provider.
- Systemprompts.
- Rollen.
- Teams.
- Hierarchien.
- Werkzeuge.
- Berechtigungen.
- Kontextbudgets.
- Ressourcenlimits.
- API-Budgets.
- Wiederholungsgrenzen.
- Eskalationsstrategien.
- Fallback-Modelle.
- Autonomie.
- Gedächtnis.
- Kommunikationsregeln.
- Arbeitsabläufe.

Agenten und Teams sollen gespeichert, dupliziert, wiederverwendet, importiert und exportiert werden können. Zugangsdaten dürfen nicht standardmäßig Bestandteil solcher Exporte sein.

Kein bestimmter KI-Anbieter darf zwingend für die Verwendung der Software erforderlich sein.

Die Anwendung muss auch ausschließlich mit lokalen Modellen funktionieren können.

## 12. Echte Zusammenarbeit und tatsächliche Funktionalität

Konzentriere dich nicht ausschließlich auf weitere Oberflächen, Formulare und Konfigurationsdialoge.

Die wichtigste funktionale Anforderung ist ein tatsächlich funktionierender Mehragenten-Entwicklungsworkflow.

Dieser muss insbesondere ermöglichen:

- Ein bestehendes Projekt registrieren.
- Ein Entwicklungsziel formulieren.
- Geeignete Agenten auswählen.
- Einen Entwicklungsplan erstellen.
- Aufgaben verteilen.
- Agenten eigenständig arbeiten lassen.
- Änderungen isoliert vornehmen.
- Testergebnisse erfassen.
- Fehler analysieren.
- Verbesserte Lösungsversuche durchführen.
- Bei Bedarf einen Mentor anfragen.
- Ergebnisse unabhängig überprüfen.
- Den exakten überprüften Git-Kandidaten zur Integration freigeben.

Verwende die bisherigen Forschungsergebnisse über kleine lokale Modelle, insbesondere den Umgang mit konkreten Gegenbeispielen, vorherigen Lösungsversuchen und unabhängigen Tests.

Verwende echte Modellantworten und echte Arbeitsergebnisse.

Mocks sind für automatisierte Tests zulässig, dürfen jedoch nicht als Nachweis eines funktionierenden realen Modellworkflows ausgegeben werden.

## 13. Native Windows-Ausführung und Sicherheit

Die bisherige Abhängigkeit von WSL bei der Worker-Ausführung ist für die endgültige Windows-Version nicht akzeptabel.

Entwickle eine geeignete native Windows-Ausführungsumgebung.

Berücksichtige insbesondere:

- Isolierte Arbeitsverzeichnisse.
- Prozess- und Ressourcenlimits.
- Kontrollierten Dateizugriff.
- Kontrollierten Netzwerkzugriff.
- Sichere Verwaltung von Zugangsdaten.
- Nachvollziehbare Tool-Ausführung.
- Prozessüberwachung.
- Kontrolliertes Beenden.
- Schutz anderer Projekte und Nutzerdaten.
- Unabhängige Verifikation von Arbeitsergebnissen.

Bestehende Sicherheitsmechanismen dürfen nicht deaktiviert oder umgangen werden, nur damit Tests erfolgreich erscheinen.

Wenn eine sichere native Ausführung noch nicht gewährleistet werden kann, muss die Anwendung dies eindeutig anzeigen und die entsprechende unüberwachte Ausführung verweigern.

WSL darf höchstens als freiwillige Entwicklungs- oder Übergangslösung bestehen bleiben.

## 14. GitHub und Projektdokumentation

Überarbeite das Repository zu einem professionellen Softwareprojekt.

Erstelle eine hochwertige englischsprachige README mit:

- Produktbeschreibung.
- Arctic-Bloom-Identität.
- Screenshots tatsächlicher Builds.
- Download- und Installationsanleitung.
- Erklärung aller drei Editionen.
- Übersicht des Funktionsumfangs.
- Architekturübersicht.
- Hardwareanforderungen.
- Sicherheitskonzept.
- Entwicklungsstatus.
- Bekannten Einschränkungen.
- Beitrags- und Entwicklungsinformationen.
- Lizenzinformationen.

Verlinke relevante Dokumentationen eindeutig.

Erstelle eine zentrale AGENTS.md, welche zukünftige Entwicklungsagenten auf die verbindlichen Spezifikationen, Architekturentscheidungen und Abnahmekriterien verweist.

Pflege einen nachvollziehbaren Implementierungsstatus, eine Roadmap und einen Changelog.

## 15. Entwicklungsprioritäten

Arbeite die folgenden Prioritäten in sinnvoller Reihenfolge ab:

### Priorität 1

Repository-Bereinigung, Konsolidierung aller Spezifikationen und eindeutige Build-Struktur.

### Priorität 2

Zuverlässiger Windows-Desktop-Start und Bereitstellung einer leicht auffindbaren Nyra_Nexus.exe.

### Priorität 3

Tatsächlich funktionierende native Windows-Agentenausführung, lokale Provider und vollständiger Mehragenten-Workflow.

### Priorität 4

Zentraler Chat, Arctic-Bloom-Dashboard, Live-Terminals, interaktive Graphen und Ressourcenüberwachung.

### Priorität 5

Gemeinsames Gedächtnis, externe Provider, Mentoring, flexible Teams und weiterführende Individualisierung.

### Priorität 6

Linux-Server-Edition mit abgesichertem Webinterface und vollständigem Kernfunktionsumfang.

### Priorität 7

Linux-Desktop-Edition mit eigenständiger Desktop-Anwendung.

### Priorität 8

Umfassende Tests, Performance-Optimierung, Installation, Distribution und V1-Abnahme.

Verwende weiterhin die detaillierten Meilensteine und Abnahmekriterien des Masterplans. Aktualisiere diese entsprechend der neuen Plattformarchitektur.

Die Prioritäten bestimmen die Entwicklungsreihenfolge, nicht den endgültigen Funktionsumfang.

## 16. Testanforderungen

Überprüfe sämtliche implementierten Funktionen praktisch.

Führe geeignete Unit-, Integrations-, End-to-End-, Sicherheits- und Performance-Tests durch.

Teste insbesondere:

- Start der Windows-Anwendung ohne Entwicklungswerkzeuge.
- Automatische Initialisierung des Backends.
- Wiederherstellung gespeicherter Projekte.
- Echte Verbindung zu einem lokalen KI-Modell.
- Tatsächliche Agentenkommunikation.
- Vollständigen Entwicklungsworkflow.
- Sichere Agentenausführung.
- Git-Integration.
- Verhalten bei Prozessabbrüchen.
- Verhalten bei nicht erreichbaren Providern.
- Verhalten bei ausgeschöpften Budgets.
- Responsivität unter hoher Ressourcenlast.
- Längeren Dauerbetrieb.
- Native Builds aller unterstützten Editionen.

Dokumentiere fehlgeschlagene Tests und nicht überprüfbare Anforderungen ehrlich.

Markiere keinen Meilenstein als abgeschlossen, wenn wesentliche Abnahmekriterien fehlen.

## 17. Arbeitsweise

Arbeite eigenständig und zielgerichtet weiter.

Du musst nicht nach jedem Meilenstein erneut auf meine Freigabe warten, solange du innerhalb der festgelegten Anforderungen, Budgets und Berechtigungen arbeitest.

Triff sinnvolle technische Detailentscheidungen selbst. Verändere jedoch nicht eigenständig die grundlegende Produktvision, die Plattformarchitektur oder verbindliche Sicherheitsanforderungen.

Erstelle regelmäßig nachvollziehbare Git-Commits.

Dokumentiere dauerhaft:

- Abgeschlossene Arbeiten.
- Geänderte Dateien.
- Getroffene Architekturentscheidungen.
- Testergebnisse.
- Bekannte Probleme.
- Offene Anforderungen.
- Nächste Entwicklungsschritte.
- Speicherorte aktueller Builds.

Sollte deine Arbeit durch Nutzungs- oder Sitzungslimits unterbrochen werden, muss die nächste Sitzung anhand der Dokumentation unmittelbar weiterarbeiten können.

Führe keine automatische Zusammenführung mit main durch und veröffentliche keine Änderungen oder Releases ohne entsprechende Freigabe.

## 18. Erwartetes Ergebnis

Ich möchte keine weitere reine Konzeptphase, keinen weiteren isolierten Prototyp und keine lediglich optisch funktionierende Demonstration.

Ich möchte eine tatsächliche, eigenständige, hochwertige und benutzbare Software entwickeln.

Der bestehende Masterplan bleibt die Grundlage des vollständigen Funktionsumfangs.

Konsolidiere zunächst alle Anforderungen dieses Auftrags mit den vorhandenen Projektdateien. Bereinige anschließend das Repository und setze die Entwicklung entsprechend den definierten Prioritäten fort.

Stelle insbesondere sicher, dass ich die jeweils aktuelle Windows-Version einfach unter folgendem Pfad öffnen und praktisch ausprobieren kann:

releases/windows/Nyra_Nexus.exe

Beginne jetzt mit der Umsetzung im bestehenden Projektverzeichnis.