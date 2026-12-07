# Arcane einrichten

1. Öffne den Tab **Konfiguration**. Erzeuge lokal einen Verschlüsselungsschlüssel mit `openssl rand -hex 32` und trage die Ausgabe als **Verschlüsselungsschlüssel** ein.
2. Setze ein eigenes **erstes Admin-Passwort** mit mindestens 16 Zeichen. Verwende Groß- und Kleinbuchstaben, Zahlen und Sonderzeichen. Speichere die Konfiguration. Für einen Reverse Proxy kannst du optional die tatsächliche Browser-Adresse als **Öffentliche URL** hinterlegen.
3. Deaktiviere auf der App-Infoseite den **Schutzmodus**, damit Home Assistant den Docker-Socket einbindet. Der Socket erlaubt Arcane, Docker auf dem Home-Assistant-Host zu verwalten. Verwende die HTTP-Weboberfläche im vertrauenswürdigen Netz und richte keine Internet-Portfreigabe dafür ein.
4. Starte die App, wähle **Weboberfläche öffnen** und klicke auf **Open Arcane**. Die Arcane-Oberfläche öffnet sich in einem eigenen Tab. Melde dich als `arcane` mit dem in Schritt 2 gesetzten Passwort an. Die direkte Adresse ist `http://<IP-von-Home-Assistant>:3552`. Sollte Port 3552 schon belegt sein, ändere den Host-Port im Tab **Konfiguration**.

Aktiviere auf der App-Infoseite unter **Steuerung** den Schalter **In Seitenleiste anzeigen**, um **Arcane** an die Home-Assistant-Seitenleiste zu heften. Die Verknüpfung verwendet die konfigurierte **Öffentliche URL** oder den freigegebenen Arcane-Port. Die Zieladresse muss vom Browser aus erreichbar sein.

Das Admin-Passwort aus der App-Konfiguration gilt für die Anlage des Kontos. Ändere das Passwort für ein vorhandenes Konto in Arcane. Bewahre den Verschlüsselungsschlüssel auf. Eine Änderung kann den Zugriff auf verschlüsselt gespeicherte Zugangsdaten unterbrechen.

## Daten und Updates

Arcane speichert seine SQLite-Datenbank und standardmäßig auch seine Compose-Projekte im persistenten App-Verzeichnis `/app/data`. Dieses Verzeichnis ist Teil der Home-Assistant-App-Sicherung. Container-Volumes außerhalb des App-Verzeichnisses haben eigene Sicherungen.

Installiere Updates der App über Home Assistant. Home Assistant verwaltet auch Core, Supervisor und die anderen Apps auf demselben Docker-Host. Änderungen an diesen Containern führst du über Home Assistant aus.

## Fehlerbehebung

- **Kein Zugriff auf Docker.** Prüfe den Schutzmodus und starte die App neu. Der Supervisor stellt den Socket für diese App unter `/run/docker.sock` bereit.
- **Anmeldung schlägt beim ersten Start fehl.** Prüfe im App-Protokoll, ob Arcane das gewählte Passwort akzeptiert hat. Nach einer Korrektur in der Konfiguration starte die App erneut.
- **Die Weboberfläche öffnet sich nicht.** Prüfe die öffentliche URL oder die IP-Adresse und den Host-Port sowie das App-Protokoll.
