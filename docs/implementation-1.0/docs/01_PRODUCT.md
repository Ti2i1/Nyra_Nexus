# 01 — Product specification

The product has three independently runnable editions. Windows Desktop and Linux Desktop own their windows and local engines. Linux Server offers an authenticated web interface and systemd lifecycle on Debian and Ubuntu.

## Vision

Nyra_Nexus ist ein lokales, modellunabhängiges Kontrollzentrum für kooperative Softwareentwicklung. Der Nutzer steuert Ziele und Rechte; die Anwendung koordiniert Agenten, Werkzeuge, Daten und Qualitätssicherung. Ein echtes Arbeitsergebnis ist wichtiger als eine große Agentenzahl oder spektakuläre Diagramme.

Nicht verwechseln: Nyra_Nexus ist keine Netzwerkmanagementsoftware, kein eigener Frontier-Modelltrainer, kein bloßer Chat-Client und kein Ersatz für Git. Netzwerkmanagement kann ein erstes späteres Anwendungsprojekt sein. Keine fiktiven Fortschrittsprozente oder Produktivitätsgewinne aus Tokenzahlen ableiten.

## Nutzerablauf V1

1. Start: Engine-Status, lokale Systemdaten, vorhandene Projekte, verständlicher Setup-Assistent.
2. Provider: lokales Modell hinzufügen, Verbindung testen, Modell-ID ermitteln oder eingeben; optional externe Anbieter verbinden, Rechte und Budget festlegen.
3. Projekt: lokales Git-Repo öffnen oder ein neues initialisieren; Pfad, Branch, erlaubte Befehle, Teststrategie und Projektziele definieren. Dirty working tree anzeigen und unverändert lassen.
4. Team: Rollen aus Vorlagen erstellen, Modell und Tools zuweisen, Arbeitsbudget/Timeout/Retry einstellen. Validieren, ob das Team einen vollständigen Workflow leisten kann.
5. Ziel im zentralen Chat oder Workspace eingeben: konfigurierter Lead/Planer schlägt prüfbare Aufgaben und Abhängigkeiten vor. Nutzer genehmigt Plan und Ressourcen. Der Plan ist versioniert.
6. Run: isolierte Arbeitskopie, persistente Task-Queue, echte Toolaufrufe und Logausgabe. Agenten wechseln sich ab, arbeiten bei freier Ressource parallel oder warten sichtbar. Fehler werden mit konkretem Gegenbeispiel zurückgegeben.
7. Review: unabhängige Tests und Diff-Prüfung; fehlgeschlagene Kandidaten werden nicht als erfolgreich markiert. Nutzer sieht Belege und Blocker.
8. Übernahme: Nutzer genehmigt Merge in seinen Zielbranch und separat einen möglichen Push. Keine stillen Änderungen an externen Repositories.
9. Wiederaufnahme: Pause, Cancel, Neustart und Wiederherstellung ohne verlorene Aufgaben; Crash-Status transparent.

## Funktionslandkarte

| Bereich | V1-Funktion | Später, nicht Teil der ersten Abnahme |
|---|---|---|
| Overview | Projektzustand, Ressourcen-Zeitreihen, aktive Agenten, Blocker, letzte Ereignisse, Quick Actions | Mehrere Hosts im Dashboard |
| Chat | Team-/Einzelagenten-Chat, Anhänge, Planvorschau, Rückfragen, Korrekturen, verknüpfte Runs und Freigaben | Andere Aufgabenbereiche |
| Projects | Öffnen/Erstellen, Metadaten, Ziele, Branch, Regeln, Run-Historie, Archivieren/Export | Remote-Repo-Onboarding mit zusätzlichen Git-Integrationen |
| Workspace | Aufgabenliste/DAG, Plan, Diff-/Dateiansicht (read-only oder freigegebene Änderungen), Run-Steuerung | Vollständiger IDE-Codeeditor und Debugger |
| Agents | Dauerhafte Identitäten, CRUD, Rollen, Modelle, Tools, Budgets, Status, Zuordnung, Logs, Teamvorlagen | Community-Vorlagen/Marktplatz |
| Workflows | Editierbare Team-/Workflowprofile, Task-Abhängigkeiten, Routing- und Eskalationsregeln, Validierung | Vollständiger visueller Workflow-Designer |
| Network | Interaktiver Kommunikationsgraph, Agenten/Verbindungen, tatsächliche Ereignisse, Zoom/Filter/Inspector | Komplexer visueller Workflow-Designer |
| Providers | Universeller Dialog, sichere Authentifizierung, Modellliste/manual, Test, Duplikat/Deaktivierung, Limits | Zusätzliche Adapter und automatische Modellverwaltung |
| Tasks | Queue, Abhängigkeiten, Leases, Attempt-Historie, Artefakte, Review und Blocker | Wiederkehrende Job-Pläne |
| Terminals | Kleine Live-Panels je Agent, erweiterbare Logs, tatsächliche stdout/stderr/Events, Filter und Stop | Integrierte interaktive Nutzer-Shell nach Freigabe |
| Memory | Durchsuchbares Projekt-/Agenten-/Task-/Strategiewissen, Quellen, Verifikationsstatus, Version, manuelle Korrektur/Export; freigegebene Wiederverwendung | Semantische Suche nach Benchmark; Modelltraining |
| Git/Review | Branch/Commit, Diff, Testbelege, Worktrees, genehmigte Integration | Erweiterte Hosting-Provider-Automation |
| Analytics | Tokens, gemessene Zeiten, Kosten/Schätzungen, Ressourcen, Tests, Vergleich von Runs | Modell-Routing-Optimierung auf ausreichend Daten |
| Settings | Theme, App-Daten, Ressourcen, Credentials-Verweise, Rechte, Logs, Diagnose, Shutdown | Remote-Management, Enterprise-Rollen |

Keine Navigation ohne benutzbaren Inhalt: zukünftige Bereiche dürfen ausgeblendet oder eindeutig als nicht verfügbar markiert werden. Kein Button, der Erfolg vortäuscht.

## Agenten und Rollen

- Orchestrator: deterministischer Dienst, validiert Pläne, plant Zustandsübergänge und erzwingt Rechte, kein LLM mit administrativer Autorität. Ein konfigurierter Lead entscheidet inhaltlich und delegiert innerhalb der genehmigten Grenzen.
- Planner/Architect: formuliert Aufgaben und überprüfbare Kriterien; darf keine Rechte erteilen.
- Developer: schreibt einen Kandidaten in einem isolierten, zugewiesenen Worktree.
- Tester: führt definierte Tests aus und darf zusätzliche unabhängige Prüfungen vorschlagen; Referenztests sind vor Manipulation geschützt.
- Reviewer: beurteilt Diff, Testbelege und Anforderungen; Integration wird separat genehmigt.
- Mentor/Researcher: optional, nur freigegebene Kontextdaten und Provider; Ratschläge sind Hypothesen, keine Beweise.

Mehrere Rollen können dasselbe lokale Modell nacheinander verwenden. Modelle sind austauschbar; Codex/Claude/Gemini sind optionale Provider, keine unersetzbaren fest verdrahteten Rollen. Jeder Agent besitzt Name, ID, Rolle, Prompt, Provider-/Modellbindung, Tool- und Pfadrechte, Retry- und Ressourcenlimits. Löschen laufender Agenten erfordert sicheren Stop; historische Runs behalten ihre Identität.

## Erster End-to-End-Beweis

Ein kleines Testprojekt mit unabhängig definierten Prüfkriterien wird vom lokalen Modell in einem begrenzten Run bearbeitet. Der Nutzer sieht echten Fortschritt, konkrete Fehlermeldungen, korrigierte Kandidaten und den finalen Diff. Ein ehrlicher Blocker ist zulässig; ein vollständig erfolgreicher Run muss jedoch mindestens einmal praktisch nachgewiesen werden, bevor V1 als arbeitsfähig gilt.

## Equal entry points and flexible operation

Dashboard and Chat are first-class navigation entries, not hidden tabs. A user can start with either; a saved split layout can show both. A new user can create a project and use a local-only preset without writing a config file. Chat distinguishes an ordinary question from a goal/plan and from an execution approval. A plain answer never silently starts tool actions. Chat can address the team, lead or a specific agent; attach supported files/images with explicit scope, show unsupported modalities honestly, and link messages to plans/tasks/artifacts.

Persistent agent profiles are reusable across projects, with per-project overrides and immutable run snapshots. Team templates store role bindings, workflow, limits and escalation rules; users can clone/export/import/edit them. No requirement to use a large paid model; a local lead or manual planning is valid. See 07 and 08 for coordination and configuration contracts. No fixed minimum number of installed agents for basic use; release still demonstrates multi-role collaboration.
