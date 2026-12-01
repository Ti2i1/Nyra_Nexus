# Nyra_Nexus unter WSL2 mit einem Windows-Modellserver

Nyra_Nexus, Git, SQLite und die Test-Sandbox laufen in WSL2. llama.cpp oder Atomic Chat läuft nativ unter Windows und nutzt dort die NVIDIA-GPU. Der einzige Zugriff von Nexus auf Windows ist die HTTP-Verbindung zum konfigurierten Modellserver. Die Testprozesse erhalten weiterhin kein Netzwerk.

Für den aktuellen Betriebspiloten enthält der [Modellvergleich](local-models.md) einen Startbefehl für Qwen3.5-4B. Die folgenden Netzwerk- und Sandbox-Schritte gelten für beide Modellgenerationen. Die [Hardware- und Durchsatzstudie](hardware-study.md) zeigt den Inferenzbenchmark in PowerShell und die Produktivitätsmessung in WSL2.

## 1. WSL2 und Nexus einrichten

Für eine Neuinstallation PowerShell mit Administratorrechten öffnen und WSL installieren.

```powershell
wsl.exe --install -d Ubuntu-24.04
```

Danach gegebenenfalls Windows neu starten und das Ubuntu-Benutzerkonto einrichten. Der Installationsbefehl setzt Windows 10 ab Version 2004 (Build 19041) oder Windows 11 voraus. Bei einer vorhandenen Installation WSL aktualisieren und die Distro-Version prüfen.

```powershell
wsl.exe --update
wsl.exe --list --verbose
```

Für Ubuntu muss `VERSION 2` erscheinen. Eine vorhandene WSL1-Distro lässt sich mit `wsl.exe --set-version Ubuntu-24.04 2` konvertieren. Wenn WSL2 wegen fehlender Virtualisierung nicht startet, im UEFI die Virtualisierung sowie unter Windows die VM-Plattform prüfen. Den genauen Namen der installierten Distro in den folgenden Befehlen verwenden. [Microsoft WSL-Installation](https://learn.microsoft.com/windows/wsl/install)

In Ubuntu die Linux-Pakete installieren und die Arbeitsverzeichnisse anlegen.

```bash
sudo apt update
sudo apt install python3 git bubblewrap util-linux libseccomp2 curl iproute2
mkdir -p "$HOME/src" "$HOME/nexus-runs"
```

Das Repository nach `~/src/Nyra_Nexus` klonen. Alternativ das Quellarchiv in einen frischen Ordner mit dem Namen `Nyra_Nexus` entpacken und den Ordner mit `cp -a` nach `~/src/` kopieren. Die README und die Python-Konfiguration liegen im entpackten Ordner direkt nebeneinander. Nyra_Nexus, Arbeitsrepo, Prüfdateien und SQLite-Zustand gehören auf das Linux-Dateisystem der Distro. Das GGUF-Modell und der Windows-Inferenzserver bleiben unter Windows. Python-Pakete müssen für den Direktstart weder installiert noch aus dem Netz geladen werden.

Für die Nexus-Distro in `/etc/wsl.conf` die folgenden Einstellungen ergänzen oder die bestehende Sektion anpassen. Damit bleibt der Start von Windows-Programmen aus der Testumgebung auch außerhalb der üblichen Mount-Grenzen gesperrt. Die HTTP-Verbindung ist davon unabhängig.

```ini
[interop]
enabled=false
appendWindowsPath=false
```

Anschließend die Distro über PowerShell neu starten.

```powershell
wsl.exe --terminate Ubuntu-24.04
wsl.exe -d Ubuntu-24.04
```

Die folgenden Befehle prüfen in Ubuntu die Entwicklungs- und Testumgebung.

```bash
cd "$HOME/src/Nyra_Nexus"
python3 -m nexus demo "$HOME/nexus-runs/smoke-1"
python3 -m unittest discover -s tests -v
```

`run` prüft die Sandbox, bevor es einen Versuch reserviert. Bei einer fehlgeschlagenen Vorprüfung bleiben Aufgaben und Versuchszähler erhalten. Der Check startet dieselbe Bubblewrap-/Seccomp-Kette wie ein normaler Test und prüft getrennte PID- und Netzwerk-Namespaces, unterbundene Sockets und Prozesse, schreibgeschützte Verzeichnisse, begrenztes `/tmp` sowie die harten CPU-, Adressraum-, Datei- und Deskriptorlimits. Meldet der Check weiterhin aktiven Windows-Interop, `wsl.conf` kontrollieren und WSL mit `wsl.exe --shutdown` neu starten. Bei `Operation not permitted` WSL-Version und Kernel prüfen. Wenn die Distribution User-Namespaces über AppArmor einschränkt, das distributionsspezifische Bubblewrap-Profil prüfen. Nexus startet nur mit funktionierender Sandbox. [Microsoft WSL-Konfiguration](https://learn.microsoft.com/windows/wsl/wsl-config) · [Ubuntu Bubblewrap-Paket](https://packages.ubuntu.com/noble/bubblewrap)

## 2. Netzwerkmodus wählen

### A. Mirrored auf unterstütztem Windows 11

Auf Windows 11 ab 22H2 mit aktuellem WSL in `%USERPROFILE%\.wslconfig` den Eintrag ergänzen. `wsl.exe --shutdown` beendet alle laufenden WSL-Distros, damit der neue Modus beim nächsten Start greift.

```ini
[wsl2]
networkingMode=mirrored
```

In WSL muss `wslinfo --networking-mode` den Wert `mirrored` anzeigen. Den Windows-Server auf `127.0.0.1` binden und Nexus mit `--connection loopback` starten. Diese Variante benötigt für den Modellport keine NAT-Weiterleitung. Reserviert ein Linux-Prozess den verwendeten Port bereits, einen anderen freien Port wählen. [Microsoft WSL-Netzwerk](https://learn.microsoft.com/windows/wsl/networking)

### B. NAT, etwa auf Windows 10

`wslinfo --networking-mode` muss `nat` melden. Den Windows-Server ausschließlich an die IPv4-Adresse des virtuellen WSL-Adapters binden. Nexus verwendet in diesem Modus weiterhin eine Basis-URL mit `127.0.0.1` als Vorlage für Port und Pfad. `--connection wsl2-nat` ersetzt beim Aufruf nur den Host durch den privaten IPv4-Standardgateway von `eth0`. Bei einem anderen Netzwerkmodus, mehreren Gateways oder einem öffentlichen Gateway stoppt Nexus vor dem Request. [Microsoft WSL-Netzwerk](https://learn.microsoft.com/windows/wsl/networking)

Diese PowerShell-Befehle lesen die Adressen und die zugehörige Windows-Schnittstelle aus.

```powershell
$Distro = 'Ubuntu-24.04'
wsl.exe -d $Distro -- wslinfo --networking-mode
$Route = (wsl.exe -d $Distro -- ip -4 route show default dev eth0)
$Guest = (wsl.exe -d $Distro -- ip -4 -o addr show dev eth0 scope global)
$WslHost = ($Route -split '\s+')[2]
$WslGuest = (($Guest -split '\s+')[3] -split '/')[0]
$Adapter = (Get-NetIPAddress -IPAddress $WslHost -AddressFamily IPv4 -ErrorAction Stop).InterfaceAlias
$ListenHost = $WslHost
Write-Host "WSL-Adapter $Adapter, Windows $WslHost, Ubuntu $WslGuest"
```

Falls Windows den Zugriff blockiert, eine eingehende Regel für den tatsächlich verwendeten Port und die ermittelten Adressen anlegen. Der Befehl läuft in administrativer PowerShell mit den Variablen aus dem vorigen Block. `8080` ist der Port von llama.cpp. Bei der Atomic-Chat-Weiterleitung unten ist es `11337`.

```powershell
$Port = 8080
New-NetFirewallRule -DisplayName 'Nexus WSL2 Inferenz' -Direction Inbound -Action Allow `
  -Protocol TCP -InterfaceAlias $Adapter -LocalAddress $WslHost -LocalPort $Port -RemoteAddress $WslGuest
```

Nach einem WSL-Neustart können beide IP-Adressen wechseln. Nexus ermittelt das aktuelle Gateway neu. Serverbindung, Firewallregel und eine eventuelle Weiterleitung bei Bedarf mit den neuen Werten erneuern. [Microsoft New-NetFirewallRule](https://learn.microsoft.com/powershell/module/netsecurity/new-netfirewallrule)

## 3. Windows-Modellserver starten

### llama.cpp

Das Windows-x64-Paket für CUDA aus den llama.cpp-Releases zusammen mit den passenden CUDA-Runtime-DLLs desselben Releases entpacken. Für den Build `b12870` sind die CUDA-12.4-Pakete `llama-b12870-bin-win-cuda-12.4-x64.zip` und `cudart-llama-bin-win-cuda-12.4-x64.zip`. Den aktuellen NVIDIA-Treiber verwenden. Für den ersten Vergleich wurde **Qwen3-4B-Instruct-2507, GGUF Q4_K_M** verwendet. Das Modell vorab herunterladen. [llama.cpp Build b12870](https://github.com/ggml-org/llama.cpp/releases/tag/b12870) · [Modell und Quantisierungen](https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF)

Die folgenden Befehle im entpackten Serververzeichnis ausführen und den Modellpfad anpassen.

```powershell
# Im Mirrored-Modus:
$ListenHost = '127.0.0.1'
# Im NAT-Modus stattdessen den Wert $WslHost aus Abschnitt 2 verwenden.

.\llama-server.exe --model 'C:\Models\Qwen3-4B-Instruct-2507-Q4_K_M.gguf' `
  --alias nexus-qwen-4b --host $ListenHost --port 8080 --parallel 1 `
  --ctx-size 8192 --n-gpu-layers 99 --no-webui
```

Bei NAT zusätzlich lokale Authentifizierung über `--api-key-file` oder die vom installierten Server unterstützte Umgebungsvariable `LLAMA_API_KEY` einrichten. Den gleichen Schlüssel in WSL verdeckt einlesen und für Nexus exportieren.

```bash
read -rsp 'Lokaler Modellschlüssel: ' NEXUS_WSL_API_KEY
echo
export NEXUS_WSL_API_KEY
```

Beim Anlegen des Experiments in Abschnitt 4 dann `--api-key-env NEXUS_WSL_API_KEY` ergänzen. Die Konfiguration enthält den Variablennamen. Den Schlüssel vor weiteren Aufrufen in derselben Shell verfügbar halten. NAT verwendet HTTP auf dem privaten virtuellen Adapter.

Falls das Modell oder der KV-Cache nicht in den VRAM passt, GPU-Layer oder Kontextgröße reduzieren. Für einen 9B-Vergleich dasselbe Verfahren mit einer passenden Instruct-GGUF-Datei und eigenem Alias verwenden. Bei einer RTX 2060 Super sind nutzbarer VRAM, GPU-Offload und Latenz am Windows-Server zu messen. `nvidia-smi` in Windows zeigt die GPU-Belegung. WSL-Limits und Nexus-Testlimits greifen innerhalb der Linux-VM. [llama.cpp Server-Optionen](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)

### Atomic Chat

Atomic Chat unter Windows öffnen, ein lokales Instruct-Modell laden, unter **Settings → Local API Server** den API-Server starten und die Modell-ID dieser lokalen Instanz verwenden. Der Standardendpunkt ist `http://127.0.0.1:1337/v1`. Im Experiment `--provider openai-compatible --base-url http://127.0.0.1:1337/v1 --model MODELL-ID` verwenden. `--json-mode` erst zuschalten, wenn der installierte Server das Feld `response_format` unterstützt. [Atomic Chat](https://github.com/AtomicBot-ai/Atomic-Chat)

`curl.exe --noproxy "*" http://127.0.0.1:1337/v1/models` zeigt in Windows die vom Server gemeldeten IDs, sofern die installierte Version diesen Endpunkt anbietet.

Wenn Atomic Chat unter NAT nur auf Loopback lauscht, kann Windows einen zweiten, exakt an den WSL-Adapter gebundenen Port auf die lokale API weiterleiten. Für die Einrichtung administrative PowerShell und die bereits ermittelte Windows-Adresse verwenden.

```powershell
netsh interface portproxy add v4tov4 listenaddress=$WslHost listenport=11337 connectaddress=127.0.0.1 connectport=1337
```

Die Firewallregel aus Abschnitt 2 auf `11337` beschränken. Für dieses Profil `--connection wsl2-nat --base-url http://127.0.0.1:11337/v1` verwenden. Die Weiterleitung bei Bedarf mit `netsh interface portproxy delete v4tov4 listenaddress=$WslHost listenport=11337` entfernen. [Microsoft Portproxy](https://learn.microsoft.com/windows-server/networking/technologies/netsh/netsh-interface-portproxy)

## 4. Verbindung und echten Entwicklungslauf prüfen

In Ubuntu ein frisches Verzeichnis für jede Messung verwenden. Das Beispiel nimmt llama.cpp im Mirrored-Modus. Bei NAT `--connection wsl2-nat` und gegebenenfalls den Namen der Schlüsselvariable ergänzen. Beim Wechsel zu Atomic Chat die Optionen aus Abschnitt 3 übernehmen.

```bash
cd "$HOME/src/Nyra_Nexus"
run="$HOME/nexus-runs/qwen-4b-01"
python3 -m nexus experiment "$run" \
  --fixture duration --model nexus-qwen-4b --base-url http://127.0.0.1:8080/v1 --json-mode

python3 -m nexus --config "$run/nexus.toml" doctor
```

`doctor` prüft die Sandbox und sendet pro unterschiedlicher Modell-ID eine kurze Chat-Anfrage über genau denselben Transport wie der Worker. In NAT zeigt die Ausgabe die aufgelöste Windows-Adresse. Beide Teile sollen `"ok": true` melden. Bei `Connection refused` Serverbindung, Port und `wslinfo` prüfen. Bei Timeout zusätzlich Firewall, VPN und nach einem Neustart geänderte NAT-IP-Adressen prüfen. Bei HTTP 401 den lokalen Schlüssel prüfen. Bei HTTP 400 Modell-ID und Unterstützung für `--json-mode` prüfen. `doctor --sandbox-only` isoliert die Linux-Prüfung vom Server.

```bash
python3 -m nexus --config "$run/nexus.toml" run --drain
python3 -m nexus --config "$run/nexus.toml" experiment-result
python3 -m nexus --config "$run/nexus.toml" events --task 1
git -C "$run/repo" diff main refs/nexus/integration
```

Mit `--fixture duration` planen, implementieren und prüfen die Rollen einen Dauerparser gegen vier unabhängige Tests. `--fixture availability` stellt eine anspruchsvollere Aufgabe mit sieben Tests für Überlappungen, angrenzende und leere Intervalle, Fenstergrenzen und ungültige Daten. Beide Aufgaben verwenden echte Modellantworten und ein gemeinsames geladenes Modell für alle Rollen.

`experiment-result` zeigt Aufgabenstatus, Versuche, Prüf- und Modellereignisse, Zeit und gemeldete Tokens pro Rolle. Bei `status: "failed"` gibt das Journal die Fehler aus. Der Exitcode von `run --drain` beschreibt den Worker, das Feld `status` das Ergebnis der Entwicklungsaufgabe.

Für einen Vergleich zwischen Modellen oder Quantisierungen dieselbe Aufgabe in frischen Verzeichnissen wiederholen. Modellname, GGUF-SHA256, Serverversion, Kontext, GPU-Layer und JSON-Modus protokollieren. Der Ergebnisbericht enthält die Hashes der Aufgabenbeschreibung und der Prüfsuite. [Messwerte und offene Live-Prüfungen](verification.md)
