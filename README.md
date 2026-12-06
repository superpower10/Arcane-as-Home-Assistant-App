# Arcane für Home Assistant

Installiert den [Arcane Manager](https://github.com/getarcaneapp/arcane) als Community-App auf Home Assistant OS. Unterstützt x86-64 (`amd64`) und ARM64 (`aarch64`).

## Installation

[![Repository zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fsuperpower10%2FArcane-as-Home-Assistant-App)

Der Button öffnet den Dialog zum Hinzufügen des Repositorys mit vorausgefüllter URL. 

Du kannst die Repository-URL auch manuell unter **Einstellungen → Apps → App installieren → ⋮ → Repositories** hinzufügen. Installiere **Arcane** und folge der [Einrichtung](arcane/DOCS.md).

## Arcane aktualisieren

GitHub Actions prüft alle sechs Stunden auf stabile [Arcane-Releases](https://github.com/getarcaneapp/arcane/releases/latest). Ein Update passt die App-Version in [`arcane/config.yaml`](arcane/config.yaml) und die Arcane-Image-Version im [`arcane/Dockerfile`](arcane/Dockerfile) an und veröffentlicht ein GitHub-Release.

Arcane 3.2.0 entspricht App 1.0.0. Beispiele: Arcane 3.2.1 → App 1.0.1, Arcane 3.3.0 → App 1.1.0, Arcane 4.0.0 → App 2.0.0.

Aktualisiere den Home-Assistant-App-Store und installiere das angebotene Update.<br><br><br>

# English - Arcane for Home Assistant

Installs the [Arcane Manager](https://github.com/getarcaneapp/arcane) as a community add-on on Home Assistant OS. Supports x86-64 (`amd64`) and ARM64 (`aarch64`).

## Installation

[![Add repository to Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fsuperpower10%2FArcane-as-Home-Assistant-App)

This button opens the dialog to add the repository, with the URL pre-filled.

Alternatively, you can add the repository URL manually by going to **Settings → Add-ons → Add-on Store → ⋮ → Repositories**. Install **Arcane** and follow the [setup instructions](arcane/DOCS.md).

## Updating Arcane

GitHub Actions checks for stable [Arcane releases](https://github.com/getarcaneapp/arcane/releases/latest) every six hours. An update changes the app version in [`arcane/config.yaml`](arcane/config.yaml) and the Arcane image version in [`arcane/Dockerfile`](arcane/Dockerfile), then publishes a GitHub release.

Arcane 3.2.0 maps to app 1.0.0. Examples: Arcane 3.2.1 → app 1.0.1, Arcane 3.3.0 → app 1.1.0, Arcane 4.0.0 → app 2.0.0.

Refresh the Home Assistant App Store and install the available update.
