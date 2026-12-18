package fragen

import (
	"fmt"
	"html"
	"strings"
)

type Antwort struct {
	FrageIndex int
	Gegeben    []string
	Text       string
	Punkte     int
}

type Student struct {
	Name string
	Kurz string
}

func (s Student) EMailAdresse() string {
	return strings.TrimSpace(s.Kurz) + "@barnim-gym.de"
}

func RichtigeAntworten(frage Frage) []string {
	if strings.EqualFold(frage.Typ, "TEXT") {
		return nil
	}
	if strings.EqualFold(frage.Typ, "SINGLE") {
		max := 0
		found := false
		for i := 0; i < len(frage.Optionen); i++ {
			key := string(rune('A' + i))
			value := frage.Punktwerte[key]
			if value > max || (!found && value > 0) {
				max = value
				found = true
			}
		}
		var result []string
		if found {
			for i := 0; i < len(frage.Optionen); i++ {
				key := string(rune('A' + i))
				if frage.Punktwerte[key] == max {
					result = append(result, key)
				}
			}
		}
		return result
	}
	var result []string
	for i := 0; i < len(frage.Optionen); i++ {
		key := string(rune('A' + i))
		if frage.Punktwerte[key] > 0 {
			result = append(result, key)
		}
	}
	return result
}

func antwortMitText(frage Frage, buchstaben []string) []string {
	result := make([]string, 0, len(buchstaben))
	for _, buchstabe := range buchstaben {
		buchstabe = strings.TrimSpace(strings.ToUpper(buchstabe))
		if buchstabe == "" {
			continue
		}
		if len(buchstabe) == 1 {
			index := int(buchstabe[0] - 'A')
			if index >= 0 && index < len(frage.Optionen) {
				result = append(result, fmt.Sprintf("%s (%s)", buchstabe, frage.Optionen[index]))
				continue
			}
		}
		result = append(result, buchstabe)
	}
	return result
}

func TextUebersicht(test TestDaten, student Student, antworten []Antwort) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Auswertung für %s (%s)\n", student.Name, student.EMailAdresse())
	for i, frage := range test.Fragen {
		var given string
		for _, answer := range antworten {
			if answer.FrageIndex == i {
				given = answer.Text
				if len(answer.Gegeben) > 0 {
					given = strings.Join(antwortMitText(frage, answer.Gegeben), ", ")
				}
			}
		}
		if given == "" {
			given = "(keine)"
		}
		correct := strings.Join(antwortMitText(frage, RichtigeAntworten(frage)), ", ")
		if correct == "" {
			correct = "(keine Musterantwort hinterlegt)"
		}
		points := 0
		for _, answer := range antworten {
			if answer.FrageIndex == i {
				points = answer.Punkte
			}
		}
		fmt.Fprintf(&b, "\nFrage %d: %s\nGegeben: %s\nRichtig: %s\nBewertung: %d / %d Punkte\n", i+1, frage.Text, given, correct, points, frage.Punkte)
	}
	return b.String()
}

func HTMLUebersicht(test TestDaten, student Student, antworten []Antwort) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<h1>Auswertung für %s</h1>", html.EscapeString(student.Name))
	fmt.Fprintf(&b, "<p>%s</p>", html.EscapeString(student.EMailAdresse()))
	for i, frage := range test.Fragen {
		given := "(keine)"
		points := 0
		for _, answer := range antworten {
			if answer.FrageIndex == i {
				if len(answer.Gegeben) > 0 {
					given = strings.Join(antwortMitText(frage, answer.Gegeben), ", ")
				} else if answer.Text != "" {
					given = answer.Text
				}
				points = answer.Punkte
			}
		}
		correct := strings.Join(antwortMitText(frage, RichtigeAntworten(frage)), ", ")
		if correct == "" {
			correct = "keine Musterantwort hinterlegt"
		}
		fmt.Fprintf(&b, "<section><h2>Frage %d</h2><p>%s</p><p><strong>Gegeben:</strong> %s</p><p><strong>Richtig:</strong> %s</p><p><strong>Bewertung:</strong> %d / %d Punkte</p></section>",
			i+1, html.EscapeString(frage.Text), html.EscapeString(given), html.EscapeString(correct), points, frage.Punkte)
	}
	return "<!doctype html><html><body>" + b.String() + "</body></html>"
}
