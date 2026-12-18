package fragen

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	input := "!; Beispieltest; 10; zurück\n\nSINGLE; Farbe?;; Gelb; Grün; A=2 B=1\n\nTEXT; Erklärung; ; 4\n"
	test, err := Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	if test.Titel != "Beispieltest" || test.TestDauerMinuten != 10 || !test.Zurueck {
		t.Fatalf("unerwartete Einstellungen: %+v", test)
	}
	if len(test.Fragen) != 2 {
		t.Fatalf("Fragenanzahl: %d", len(test.Fragen))
	}
	if test.Fragen[0].Punkte != 2 {
		t.Fatalf("SINGLE-Punktzahl: %d", test.Fragen[0].Punkte)
	}
}

func TestUebersichten(t *testing.T) {
	test := TestDaten{Fragen: []Frage{{
		Typ: "SINGLE", Text: "Farbe?", Optionen: []string{"Gelb", "Grün"},
		Punktwerte: map[string]int{"A": 2, "B": 1}, Punkte: 2,
	}}}
	student := Student{Name: "Ada", Kurz: "ada"}
	antworten := []Antwort{{FrageIndex: 0, Gegeben: []string{"B"}, Punkte: 1}}

	text := TextUebersicht(test, student, antworten)
	if !strings.Contains(text, "Gegeben: B (Grün)") || !strings.Contains(text, "Richtig: A (Gelb)") {
		t.Fatalf("Textübersicht unerwartet: %s", text)
	}
	html := HTMLUebersicht(test, student, antworten)
	if !strings.Contains(html, "<html>") || !strings.Contains(html, "ada@barnim-gym.de") {
		t.Fatalf("HTML-Übersicht unerwartet: %s", html)
	}
}
