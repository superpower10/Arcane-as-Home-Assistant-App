# Arcane für Home Assistant

Installiert den [Arcane Manager](https://github.com/getarcaneapp/arcane) als Community-App auf Home Assistant OS. Unterstützt x86-64 (`amd64`) und ARM64 (`aarch64`).

## Installation

[![Repository zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fsuperpower10%2FArcane-as-Home-Assistant-App)

Der Button öffnet den Dialog zum Hinzufügen des Repositorys mit vorausgefüllter URL. 

Du kannst die Repository-URL auch manuell unter **Einstellungen → Apps → App installieren → ⋮ → Repositories** hinzufügen. Installiere **Arcane** und folge der [Einrichtung](arcane/DOCS.md). Der Supervisor baut das Image direkt auf dem Gerät.


## Arcane aktualisieren

1. Öffne [Arcane Releases](https://github.com/getarcaneapp/arcane/releases/latest).
2. Ändere in [`arcane/config.yaml`](arcane/config.yaml) die Zeile `version:` auf die neue Versionsnummer ohne führendes `v`. Übernimm die Änderung im Standardbranch deines Repositorys.
3. Aktualisiere die Ansicht im Home-Assistant-App-Store und installiere das angebotene Update. Falls es noch nicht angezeigt wird, lade den App-Store über dessen Menü neu.

Der Supervisor übergibt `version` beim Build als `BUILD_VERSION`. Der Dockerfile zieht damit `ghcr.io/getarcaneapp/manager:v<version>`. Derselbe Eintrag bestimmt die App-Version, die Home Assistant anzeigt. Die App-Daten werden beim Update weiterverwendet.
