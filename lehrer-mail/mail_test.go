package main

import (
	"os"
	"path/filepath"
	"testing"

	"MultipleChoiceServer/fragen"
)

func TestFindeEinzigeJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "einstellungen.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mail.json.example"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	config, err := findeEinzigeJSON(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(config) != "einstellungen.json" {
		t.Fatalf("unerwartete Konfigurationsdatei: %s", config)
	}
}

func TestFindeEinzigeJSONMehrere(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.json", "b.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := findeEinzigeJSON(dir); err == nil {
		t.Fatal("mehrere Konfigurationsdateien müssen einen Fehler ergeben")
	}
}

func TestAbgeglicheneAbgaben(t *testing.T) {
	dir := t.TempDir()
	csvFile := filepath.Join(dir, "Ergebnisse.csv")
	csvData := "Ada; ada; 127.0.0.1; 2026-12-18 12:00:00; 2026-12-18 12:01:00; 1s; 7;\n"
	if err := os.WriteFile(csvFile, []byte(csvData), 0600); err != nil {
		t.Fatal(err)
	}
	abgaben := []Abgabe{{
		Name: "Ada", Kurz: "ada", Zeitstempel: "2026-12-18 12:01:00",
		Antworten: []fragen.Antwort{{FrageIndex: 0, Punkte: 2}},
	}}
	result, err := abgeglicheneAbgaben(abgaben, csvFile)
	if err != nil {
		t.Fatal(err)
	}
	if result[0].Antworten[0].Punkte != 7 {
		t.Fatalf("Punkte nicht übernommen: %d", result[0].Antworten[0].Punkte)
	}
}
