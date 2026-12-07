# Arcane einrichten

1. Öffne den Tab **Konfiguration**. Erzeuge lokal einen Verschlüsselungsschlüssel mit `openssl rand -hex 32` und trage die Ausgabe als **Verschlüsselungsschlüssel** ein.
2. Setze ein eigenes **erstes Admin-Passwort** mit mindestens 16 Zeichen. Verwende Groß- und Kleinbuchstaben, Zahlen und Sonderzeichen. Speichere die Konfiguration. Für einen Reverse Proxy kannst du optional die tatsächliche Browser-Adresse als **Öffentliche URL** hinterlegen.
3. Deaktiviere auf der App-Infoseite den **Schutzmodus**, damit Home Assistant den Docker-Socket einbindet. Der Socket erlaubt Arcane, Docker auf dem Home-Assistant-Host zu verwalten. Verwende die HTTP-Weboberfläche im vertrauenswürdigen Netz und richte keine Internet-Portfreigabe dafür ein.
4. Starte die App und wähle **Weboberfläche öffnen**. Arcane öffnet sich innerhalb von Home Assistant. Melde dich als `arcane` mit dem in Schritt 2 gesetzten Passwort an. Unter **Steuerung** kannst du **In Seitenleiste anzeigen** aktivieren. Direkter Zugriff über `http://<IP-von-Home-Assistant>:3552` ist weiterhin möglich. Sollte Port 3552 schon belegt sein, ändere den Host-Port im Tab **Konfiguration**.

## Ingress-Test

Dieser Branch ist für einen Test mit Arcane 3.2.1 vorgesehen. Er hat dieselbe Versionsnummer wie die veröffentlichte App und erscheint daher nicht als Update. Nutze zum Testen eine separate Home-Assistant-Testinstallation mit diesem Branch als lokale App.

Arcane und Home Assistant behalten ihre eigenen Anmeldungen. Remote-Agenten verbinden sich weiterhin mit der direkten Manager-Adresse. Für den Keller-Agenten bleibt das die erreichbare Arcane-Adresse auf dem Home-Assistant-NUC mit dem freigegebenen Arcane-Port. Verwende für Agenten keine Ingress-URL.

Das Admin-Passwort aus der App-Konfiguration gilt für die Anlage des Kontos. Ändere das Passwort für ein vorhandenes Konto in Arcane. Bewahre den Verschlüsselungsschlüssel auf. Eine Änderung kann den Zugriff auf verschlüsselt gespeicherte Zugangsdaten unterbrechen.

## Daten und Updates

Arcane speichert seine SQLite-Datenbank und standardmäßig auch seine Compose-Projekte im persistenten App-Verzeichnis `/app/data`. Dieses Verzeichnis ist Teil der Home-Assistant-App-Sicherung. Container-Volumes außerhalb des App-Verzeichnisses haben eigene Sicherungen.

Installiere Updates der App über Home Assistant. Home Assistant verwaltet auch Core, Supervisor und die anderen Apps auf demselben Docker-Host. Änderungen an diesen Containern führst du über Home Assistant aus.

## Fehlerbehebung

- **Kein Zugriff auf Docker.** Prüfe den Schutzmodus und starte die App neu. Der Supervisor stellt den Socket für diese App unter `/run/docker.sock` bereit.
- **Anmeldung schlägt beim ersten Start fehl.** Prüfe im App-Protokoll, ob Arcane das gewählte Passwort akzeptiert hat. Nach einer Korrektur in der Konfiguration starte die App erneut.
- **Die Weboberfläche öffnet sich nicht.** Vergleiche den Zugriff über Home Assistant mit dem direkten Aufruf per IP-Adresse und Host-Port. Prüfe anschließend das App-Protokoll.
