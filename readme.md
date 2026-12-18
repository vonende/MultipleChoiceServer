# mcs - multiple choice server

Die Software ist ein HTML-Server für einfache Onlinetests.

## Fragendatei
Die Fragen für den Test müssen in einer Textdatei vorliegen, welche die Endung `.txt` haben muss. Die Endung muss aber nicht explizit angegeben werden. Die Struktur der Textdatei wird in der Datei `Beispielfragen.txt` exemplarisch erklärt. 

## Ergebnisdatei
Die Ergebnisse werden in zwei Dateien ausgegeben. Einmal in einer einfach lesbaren Textdatei und in einer CSV-Datei.
Die erste Zeile der CSV-Datei enthält zu einem fiktiven Schülernamen "Aaallerbester" die Maximalpunktzahlen aller
Fragen. Um nicht versehentlich Daten zu verlieren, werden bereits bestehende Dateien nicht überschrieben, sondern die Daten angehängt.

## Start des Servers
Startet man das Programm ohne Parameter, so wird die Datei `Beispielfragen.txt` geladen und alle Ergebnisse in den Dateien `Ergebnisse.txt` und `Ergebnisse.csv` gesichert.

Möchte man beispielsweise die Datei "Test.txt" laden und die Ergebnisse in den Dateien `Testergebnisse.txt` und 
`Testergebnisse.csv` sichern, so hat man zwei Möglichkeiten, dies auf der Konsole zu tun:

Linux:
```bash
./mcv Test Testergebnisse
./mcv -in=Test -out=Testergebnisse
```
Windows:
```bash
./mcv.exe Test Testergebnisse
./mcv.exe -in=Test -out=Testergebnisse
```
Ohne die Flags "in" und "out" wird der erste Parameter immer als Fragendatei interpretiert.

## Fragen-Paket und E-Mail-Auswertung

Das Unterpaket `fragen` enthält den Parser für die Fragendatei sowie Funktionen für Text- und HTML-Auswertungen und den Versand über SMTP. Schüler melden sich zusätzlich mit ihrem Kürzel an; die Empfängeradresse wird aus `<Kürzel>@barnim-gym.de` gebildet.

Der Testserver versendet keine E-Mails. Dafür gibt es die eigene Lehrer-App `lehrer-mail`. Nach den Testabgaben schreibt der Server die strukturierten Daten standardmäßig in `Ergebnisse.jsonl` und die Punktdaten in `Ergebnisse.csv`. Beide Dateien erhalten für eine Abgabe denselben Zeitstempel; das Kürzel wird ebenfalls in beiden Dateien geführt.

Vor dem Versand:

1. Kopiere `mail.json.example` nach `mail.json` und trage SMTP-Zugangsdaten ein.
2. Passe bei Bedarf `fragen_datei` und `abgaben_datei` an.
3. Lege `mail.json` ins Verzeichnis der ausführbaren App (bei `go run` ins aktuelle Projektverzeichnis) und starte die App ohne Konfigurationsnamen:

```bash
go run ./lehrer-mail
```

Die Konfiguration wird automatisch gesucht. Dafür muss genau eine JSON-Konfigurationsdatei in diesem Verzeichnis liegen; Dateien mit der Endung `.json.example` werden ignoriert. Die Angabe `-config /pfad/datei.json` bleibt optional möglich.

Die Konfiguration enthält Serveradresse und Port (`addr`), SMTP-Host (`host`), optional Benutzername und Passwort, Absender (`from`), Format (`text` oder `html`) sowie die Pfade zu Fragen- und Abgabedatei. Relative Pfade werden relativ zur Konfigurationsdatei ausgewertet.

Vor dem E-Mail-Versand gleicht die Lehrer-App jeden JSON-Datensatz über Kürzel und Zeitstempel mit der CSV-Datei ab. Enthält die CSV für eine Frage eine Punktzahl, wird diese in den entsprechenden JSON-Antwortdatensatz übernommen. Ohne eindeutigen CSV-Abgleich wird kein Versand für diesen Datensatz durchgeführt.

Gültige Zeichen für Dateinamen und Pfade sind:

a-z A-Z 0-9 - _ / \ . ä Ä ö Ö ü Ü ß ( ) Space

Alle anderen Zeichen werden entfernt. Damit Klammern oder Leerzeichen in Dateinamen verwendet werden können, müssen Anführungszeichen verwendet werden. Beispiel:

Linux:
```bash
./mcv -in="Test Klasse 9a (neu)" -out="Testergebnisse Klasse 9a (neu)"
```
Windows:
```bash
./mcv.exe -in="Test Klasse 9a (neu)" -out="Testergebnisse Klasse 9a (neu)"
```
## Test im Browser aufrufen
Wurde das Programm gestartet, zeigt es auf der Konsole die IP-Adresse an, welche die Schüler dann im Browser aufrufen
müssen. Testet man das Programm auf demselben Rechner, kann statt der IP auch `localhost:8080` im Browser eingegeben werden.

## Server beenden
Der Server beendet sich nach zwei Stunden von allein, kann aber jederzeit mit Strg+c beendet werden.