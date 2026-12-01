# Arcane für Home Assistant

Installiert den [Arcane Manager](https://github.com/getarcaneapp/arcane) als Community-App auf Home Assistant OS. Unterstützt x86-64 (`amd64`) und ARM64 (`aarch64`).

## Installation

[![Repository zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fsuperpower10%2FArcane-as-Home-Assistant-App)

Der Button öffnet den Dialog zum Hinzufügen des Repositorys mit vorausgefüllter URL. 

Du kannst die Repository-URL auch manuell unter **Einstellungen → Apps → App installieren → ⋮ → Repositories** hinzufügen. Installiere **Arcane** und folge der [Einrichtung](arcane/DOCS.md).

## Arcane aktualisieren

1. Öffne [Arcane Releases](https://github.com/getarcaneapp/arcane/releases/latest) und suche die neueste Versions-Nummer die du installieren willst.
2. Ändere in [`arcane/config.yaml`](arcane/config.yaml) die Zeile `version:` auf die neue Versionsnummer ohne führendes `v`. Übernimm die Änderung im Standardbranch deines Repositorys.
3. Aktualisiere die Ansicht im Home-Assistant-App-Store und installiere das angebotene Update. Falls es noch nicht angezeigt wird, lade den App-Store über dessen Menü neu.<br><br><br>

# English - Arcane for Home Assistant

Installs the [Arcane Manager](https://github.com/getarcaneapp/arcane) as a community add-on on Home Assistant OS. Supports x86-64 (`amd64`) and ARM64 (`aarch64`).

## Installation

[![Add repository to Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fsuperpower10%2FArcane-as-Home-Assistant-App)

This button opens the dialog to add the repository, with the URL pre-filled.

Alternatively, you can add the repository URL manually by going to **Settings → Add-ons → Add-on Store → ⋮ → Repositories**. Install **Arcane** and follow the [setup instructions](arcane/DOCS.md).

## Updating Arcane

1. Go to [Arcane Releases](https://github.com/getarcaneapp/arcane/releases/latest) and identify the latest version number you wish to install.
2. In [`arcane/config.yaml`](arcane/config.yaml), update the `version:` line to the new version number (omitting the leading `v`). Commit this change to the default branch of your repository.
3. Refresh the view in the Home Assistant Add-on Store and install the available update. If it does not appear, reload the Add-on Store via its menu.
