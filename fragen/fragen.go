package fragen

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Frage struct {
	ID         int
	Typ        string
	Text       string
	Bild       string
	Optionen   []string
	Punktwerte map[string]int
	Punkte     int
}

type TestDaten struct {
	Titel            string
	TestDauerMinuten int
	Zurueck          bool
	Fragen           []Frage
}

func ParseDatei(filename string) (*TestDaten, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return Parse(string(data))
}

func Parse(input string) (*TestDaten, error) {
	test := &TestDaten{Titel: "Test", TestDauerMinuten: 10}
	blocks := frageBlocks(input)

	for blockIndex, block := range blocks {
		parts := splitFields(block)
		if len(parts) == 0 {
			continue
		}
		if strings.HasPrefix(strings.ToUpper(parts[0]), "!") {
			if len(parts) < 3 {
				return nil, fmt.Errorf("ungültige Testeinstellungen in Abschnitt %d", blockIndex+1)
			}
			test.Titel = strings.TrimSpace(parts[1])
			dauer, err := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err != nil || dauer <= 0 {
				return nil, fmt.Errorf("ungültige Testdauer in Abschnitt %d", blockIndex+1)
			}
			test.TestDauerMinuten = dauer
			if len(parts) >= 4 {
				z := strings.ToLower(strings.TrimSpace(parts[3]))
				test.Zurueck = z == "zurück" || z == "zurueck"
			}
			continue
		}

		if len(parts) < 4 {
			return nil, fmt.Errorf("zu wenig Felder in Abschnitt %d", blockIndex+1)
		}
		typ := strings.ToUpper(strings.TrimSpace(parts[0]))
		scoreField := strings.TrimSpace(parts[len(parts)-1])
		frage := Frage{ID: len(test.Fragen), Typ: typ, Text: strings.TrimSpace(parts[1]), Bild: strings.TrimSpace(parts[2])}

		switch typ {
		case "SINGLE", "MULTI":
			for _, option := range parts[3 : len(parts)-1] {
				frage.Optionen = append(frage.Optionen, strings.TrimSpace(option))
			}
			frage.Punktwerte = ParsePunktwerte(len(frage.Optionen), scoreField)
			if typ == "SINGLE" {
				for _, value := range frage.Punktwerte {
					if value > frage.Punkte {
						frage.Punkte = value
					}
				}
			} else if max, ok := frage.Punktwerte["MAX"]; ok {
				frage.Punkte = max
			} else {
				for key, value := range frage.Punktwerte {
					if key != "MAX" && value > 0 {
						frage.Punkte += value
					}
				}
			}
		case "TEXT":
			punkte, err := strconv.Atoi(scoreField)
			if err != nil {
				return nil, fmt.Errorf("ungültige Punktzahl für TEXT-Frage in Abschnitt %d", blockIndex+1)
			}
			frage.Punkte = punkte
		default:
			return nil, fmt.Errorf("unbekannter Fragetyp %q in Abschnitt %d", typ, blockIndex+1)
		}
		test.Fragen = append(test.Fragen, frage)
	}
	return test, nil
}

func frageBlocks(input string) []string {
	var cleaned []string
	for _, line := range strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		cleaned = append(cleaned, line)
	}

	var blocks []string
	var current []string
	for _, line := range strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.TrimSpace(line) == "" {
			if len(current) > 0 {
				blocks = append(blocks, strings.Join(current, "\n"))
				current = nil
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		blocks = append(blocks, strings.Join(current, "\n"))
	}
	_ = cleaned
	return blocks
}

func splitFields(input string) []string {
	var fields []string
	var field strings.Builder
	escaped := false
	for _, r := range input {
		if r == '\\' && !escaped {
			escaped = true
			continue
		}
		if r == ';' && !escaped {
			fields = append(fields, strings.TrimSpace(field.String()))
			field.Reset()
			escaped = false
			continue
		}
		field.WriteRune(r)
		escaped = false
	}
	fields = append(fields, strings.TrimSpace(field.String()))
	return fields
}

func ParsePunktwerte(count int, input string) map[string]int {
	result := make(map[string]int)
	re := regexp.MustCompile(`([A-Za-z]+)\s*=\s*(-?\d+)`)
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		value, err := strconv.Atoi(match[2])
		if err == nil {
			result[strings.ToUpper(match[1])] = value
		}
	}
	for i := 0; i < count; i++ {
		key := string(rune('A' + i))
		if _, ok := result[key]; !ok {
			result[key] = 0
		}
	}
	return result
}
