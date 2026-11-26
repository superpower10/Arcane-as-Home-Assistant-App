# Arcane für Home Assistant

Installiert den [Arcane Manager](https://github.com/getarcaneapp/arcane) als Community-App auf Home Assistant OS. Unterstützt x86-64 (`amd64`) und ARM64 (`aarch64`).

## Projekt auf GitHub hochladen

Ein leeres GitHub-Repository erstellen und den **Inhalt** dieses Ordners hochladen. `repository.yaml` gehört auf dieselbe Ebene wie `arcane/`. Wenn du Git verwendest, führe im entpackten Projektordner diese Befehle aus und ersetze den Repository-Link durch deinen eigenen.

```sh
git init -b main
git add .
git commit -m "Add Arcane app for Home Assistant"
git remote add origin https://github.com/DEIN-NAME/arcane-home-assistant.git
git push -u origin main
```

Füge danach die URL deines erreichbaren Repositorys unter **Einstellungen → Apps → App installieren → ⋮ → Repositories** hinzu. Installiere **Arcane** und folge der [Einrichtung](arcane/DOCS.md). Der Supervisor baut das Image direkt auf dem Gerät.

## Arcane aktualisieren

1. Öffne [Arcane Releases](https://github.com/getarcaneapp/arcane/releases/latest).
2. Ändere in [`arcane/config.yaml`](arcane/config.yaml) die Zeile `version:` auf die neue Versionsnummer ohne führendes `v`. Übernimm die Änderung im Standardbranch deines Repositorys.
3. Aktualisiere die Ansicht im Home-Assistant-App-Store und installiere das angebotene Update. Falls es noch nicht angezeigt wird, lade den App-Store über dessen Menü neu.

Der Supervisor übergibt `version` beim Build als `BUILD_VERSION`. Der Dockerfile zieht damit `ghcr.io/getarcaneapp/manager:v<version>`. Derselbe Eintrag bestimmt die App-Version, die Home Assistant anzeigt. Die App-Daten werden beim Update weiterverwendet.

GitHub Actions prüft den Image-Build für beide Architekturen. Der Workflow veröffentlicht keine Images und ist für die Installation auf Home Assistant nicht erforderlich.

- [Arcane-Installation](https://getarcane.app/docs/get-started/installation)
- [Home Assistant App-Builds](https://contributors.home-assistant.io/apps/guides/dockerfile/)
- [Pi-hole-Beispiel](https://github.com/casperklein/homeassistant-addons/tree/master/pi-hole)
