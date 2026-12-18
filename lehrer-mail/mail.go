package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"MultipleChoiceServer/fragen"
)

type Konfiguration struct {
	Addr         string `json:"addr"`
	Host         string `json:"host"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	From         string `json:"from"`
	Format       string `json:"format"`
	FragenDatei  string `json:"fragen_datei"`
	AbgabenDatei string `json:"abgaben_datei"`
	CsvDatei     string `json:"csv_datei"`
}

type Abgabe struct {
	Name        string           `json:"name"`
	Kurz        string           `json:"kurz"`
	Zeitstempel string           `json:"Zeitstempel"`
	Antworten   []fragen.Antwort `json:"antworten"`
}

func main() {
	configFile := flag.String("config", "", "optionale Konfigurationsdatei")
	flag.Parse()

	resolvedConfig, err := findeKonfiguration(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Konfigurationfehler: %v\n", err)
		os.Exit(1)
	}
	config, err := ladeKonfiguration(resolvedConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Konfigurationfehler: %v\n", err)
		os.Exit(1)
	}
	configDir := filepath.Dir(resolvedConfig)
	config.FragenDatei = absolutePath(configDir, config.FragenDatei)
	config.AbgabenDatei = absolutePath(configDir, config.AbgabenDatei)
	if config.CsvDatei == "" {
		config.CsvDatei = strings.TrimSuffix(config.AbgabenDatei, filepath.Ext(config.AbgabenDatei)) + ".csv"
	} else {
		config.CsvDatei = absolutePath(configDir, config.CsvDatei)
	}
	test, err := fragen.ParseDatei(config.FragenDatei)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fragendatei konnte nicht gelesen werden: %v\n", err)
		os.Exit(1)
	}
	abgaben, err := ladeAbgaben(config.AbgabenDatei)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Abgaben konnten nicht gelesen werden: %v\n", err)
		os.Exit(1)
	}
	abgaben, err = abgeglicheneAbgaben(abgaben, config.CsvDatei)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Abgleich fehlgeschlagen: %v\n", err)
		os.Exit(1)
	}
	if err := schreibeAbgaben(config.AbgabenDatei, abgaben); err != nil {
		fmt.Fprintf(os.Stderr, "Abgeglichene JSON-Daten konnten nicht geschrieben werden: %v\n", err)
		os.Exit(1)
	}
	mailConfig := fragen.MailConfig{
		Addr: config.Addr, Host: config.Host, Username: config.Username,
		Password: config.Password, From: config.From,
	}
	for _, abgabe := range abgaben {
		student := fragen.Student{Name: abgabe.Name, Kurz: abgabe.Kurz}
		subject := "Auswertung " + test.Titel
		var sendErr error
		if strings.EqualFold(config.Format, "html") {
			sendErr = mailConfig.SendHTML(subject, student, fragen.HTMLUebersicht(*test, student, abgabe.Antworten))
		} else {
			sendErr = mailConfig.SendText(subject, student, fragen.TextUebersicht(*test, student, abgabe.Antworten))
		}
		if sendErr != nil {
			fmt.Fprintf(os.Stderr, "Fehler für %s: %v\n", abgabe.Name, sendErr)
			continue
		}
		fmt.Printf("Auswertung gesendet an %s\n", student.EMailAdresse())
	}
}

func findeKonfiguration(explicit string) (string, error) {
	if explicit != "" {
		path, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		return path, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	appDir := filepath.Dir(executable)
	if config, err := findeEinzigeJSON(appDir); err == nil {
		return config, nil
	}

	workDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if workDir != appDir {
		if config, err := findeEinzigeJSON(workDir); err == nil {
			return config, nil
		}
	}
	return "", fmt.Errorf("keine eindeutige JSON-Konfigurationsdatei in %s gefunden", appDir)
}

func findeEinzigeJSON(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var configs []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".json.example") {
			continue
		}
		configs = append(configs, filepath.Join(dir, entry.Name()))
	}
	if len(configs) != 1 {
		return "", fmt.Errorf("gefunden: %d", len(configs))
	}
	return configs[0], nil
}

func absolutePath(base, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(base, path)
}

func ladeKonfiguration(filename string) (Konfiguration, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Konfiguration{}, err
	}
	var config Konfiguration
	if err := json.Unmarshal(data, &config); err != nil {
		return Konfiguration{}, err
	}
	if config.Addr == "" || config.Host == "" || config.From == "" || config.FragenDatei == "" || config.AbgabenDatei == "" {
		return Konfiguration{}, fmt.Errorf("addr, host, from, fragen_datei und abgaben_datei sind Pflichtfelder")
	}
	if config.Format == "" {
		config.Format = "text"
	}
	return config, nil
}

func ladeAbgaben(filename string) ([]Abgabe, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var abgaben []Abgabe
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var abgabe Abgabe
		if err := json.Unmarshal(scanner.Bytes(), &abgabe); err != nil {
			return nil, err
		}
		abgaben = append(abgaben, abgabe)
	}
	return abgaben, scanner.Err()
}

func abgeglicheneAbgaben(abgaben []Abgabe, csvFilename string) ([]Abgabe, error) {
	f, err := os.Open(csvFilename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = ';'
	reader.TrimLeadingSpace = true
	var rows [][]string
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}

	for i := range abgaben {
		if abgaben[i].Zeitstempel == "" {
			return nil, fmt.Errorf("JSON-Datensatz %d hat keinen Zeitstempel", i+1)
		}
		var matched []string
		for _, row := range rows {
			if len(row) > 4 && strings.TrimSpace(row[0]) != "Aaallerbeste" &&
				strings.TrimSpace(row[1]) == strings.TrimSpace(abgaben[i].Kurz) &&
				strings.TrimSpace(row[4]) == strings.TrimSpace(abgaben[i].Zeitstempel) {
				matched = row
				break
			}
		}
		if matched == nil {
			return nil, fmt.Errorf("kein CSV-Datensatz für Kürzel %q und Zeitstempel %q", abgaben[i].Kurz, abgaben[i].Zeitstempel)
		}
		for j := range abgaben[i].Antworten {
			field := 6 + j
			if field >= len(matched) {
				break
			}
			value := strings.TrimSpace(matched[field])
			if value == "" {
				continue
			}
			punkte, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("ungültige CSV-Punktzahl %q", value)
			}
			abgaben[i].Antworten[j].Punkte = punkte
		}
	}
	return abgaben, nil
}

func schreibeAbgaben(filename string, abgaben []Abgabe) error {
	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(f)
	for _, abgabe := range abgaben {
		if err := encoder.Encode(abgabe); err != nil {
			f.Close()
			return err
		}
	}
	return f.Close()
}
