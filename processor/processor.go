package processor

import (
	"baby-calendar/models"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
)

// LoadTimePeriods lädt die Zeitperioden aus der JSON-Datei
func LoadTimePeriods(filePath string) ([]models.TimePeriod, error) {
	// Datei lesen
	byteValue, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("Fehler beim Lesen der Datei: %w", err)
	}

	// JSON in ein Array von TimePeriod-Strukturen umwandeln
	var rawData [][]interface{}
	err = json.Unmarshal(byteValue, &rawData)
	if err != nil {
		return nil, fmt.Errorf("Fehler beim Unmarshalling des JSON: %w", err)
	}

	var periods []models.TimePeriod
	for _, raw := range rawData {
		period := models.TimePeriod{
			Categories: []string{}, // Stelle sicher, dass Categories immer initialisiert ist
		}

		// Die ersten 4 Elemente sind die Werte
		for i := 0; i < 4 && i < len(raw); i++ {
			if num, ok := raw[i].(float64); ok {
				period.Values[i] = int(num)
			}
		}

		// Das 5. Element ist die Kategorienliste
		if len(raw) > 4 {
			if cats, ok := raw[4].([]interface{}); ok {
				period.Categories = make([]string, len(cats))
				for i, cat := range cats {
					if str, ok := cat.(string); ok {
						period.Categories[i] = str
					}
				}
			}
		}

		// Das 6. Element ist der optionale Emoji
		period.Emoji = "✨"
		if len(raw) > 5 {
			if emoji, ok := raw[5].(string); ok {
				period.Emoji = emoji
			}
		}

		periods = append(periods, period)
	}

	return periods, nil
}

func FormatTimePeriod(years, months, weeks, days int) string {
	parts := []string{}

	// Jahre hinzufügen, wenn vorhanden
	if years > 0 {
		if years == 1 {
			parts = append(parts, "1 Jahr")
		} else {
			parts = append(parts, fmt.Sprintf("%d Jahre", years))
		}
	}

	// Monate hinzufügen, wenn vorhanden
	if months > 0 {
		if months == 1 {
			parts = append(parts, "1 Monat")
		} else {
			parts = append(parts, fmt.Sprintf("%d Monate", months))
		}
	}

	// Wochen hinzufügen, wenn vorhanden
	if weeks > 0 {
		if weeks == 1 {
			parts = append(parts, "1 Woche")
		} else {
			parts = append(parts, fmt.Sprintf("%d Wochen", weeks))
		}
	}

	// Tage hinzufügen, wenn vorhanden
	if days > 0 {
		if days == 1 {
			parts = append(parts, "1 Tag")
		} else {
			parts = append(parts, fmt.Sprintf("%d Tage", days))
		}
	}

	// Fall abfangen: Wenn alle Werte 0 sind
	if len(parts) == 0 {
		return "Geburtstag"
	}

	// Die Teile mit Kommas und "und" verbinden
	var result string

	switch len(parts) {
	case 1:
		result = parts[0]
	case 2:
		result = parts[0] + " und " + parts[1]
	default:
		// Bei mehr als 2 Teilen: Kommas zwischen allen außer den letzten beiden,
		// die durch "und" verbunden werden
		last := len(parts) - 1
		result = strings.Join(parts[:last], ", ") + " und " + parts[last]
	}

	return result
}

// daysBetween berechnet die Anzahl Kalendertage zwischen zwei Daten.
// Nicht über time.Duration, da diese bei ~292 Jahren überläuft
// (periods.json enthält Einträge bis weit über 1000 Jahre).
func daysBetween(t1, t2 time.Time) int {
	d1 := time.Date(t1.Year(), t1.Month(), t1.Day(), 0, 0, 0, 0, time.UTC)
	d2 := time.Date(t2.Year(), t2.Month(), t2.Day(), 0, 0, 0, 0, time.UTC)
	return int((d2.Unix() - d1.Unix()) / 86400)
}

// addYearsMonthsClamped addiert Jahre und Monate, ohne in den Folgemonat überzulaufen:
// 31.01. + 1 Monat = 28./29.02. (statt 03.03. wie bei time.AddDate),
// 29.02. + 1 Jahr = 28.02. (vgl. § 188 Abs. 3 BGB)
func addYearsMonthsClamped(t time.Time, years, months int) time.Time {
	firstOfTarget := time.Date(t.Year()+years, t.Month()+time.Month(months), 1, 0, 0, 0, 0, t.Location())
	lastDay := firstOfTarget.AddDate(0, 1, -1).Day()
	day := min(t.Day(), lastDay)
	return time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day,
		t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

func checkOverlapInCategories(exclude, list []string) bool {
	for _, item := range exclude {
		if slices.Contains(list, item) {
			return true
		}
	}
	return false
}

func filterResultsAbove100(results []models.ResultEntry, birth time.Time, excludedCategories []string) []models.ResultEntry {
	// Überprüfe, ob "above-100" in den ausgeschlossenen Kategorien ist
	excludeAbove100 := slices.Contains(excludedCategories, "above-100")

	if !excludeAbove100 {
		return results
	}
	hundredYearsAfterBirth := birth.AddDate(100, 0, 2)

	// Filtere die Ergebnisse
	filteredResults := make([]models.ResultEntry, 0)
	for _, result := range results {
		// Füge nur Ergebnisse hinzu, die vor birth+100 Jahren liegen
		if result.ResultDate.Before(hundredYearsAfterBirth) {
			filteredResults = append(filteredResults, result)
		}
	}

	return filteredResults
}

// CalculateResults berechnet die Ergebnisdaten basierend auf den Zeitperioden und dem aktuellen Datum.
// Ist onlyCategories nicht leer, werden nur Perioden mit mindestens einer dieser Kategorien berücksichtigt
// (Positivfilter, da viele Perioden gar keine Kategorie haben und sich so nicht ausschließen lassen).
func CalculateResults(timePeriods []models.TimePeriod, birth time.Time, excludedCategories, onlyCategories []string) []models.ResultEntry {
	var results []models.ResultEntry
	for _, period := range timePeriods {
		if checkOverlapInCategories(excludedCategories, period.Categories) {
			continue
		}
		if len(onlyCategories) > 0 && !checkOverlapInCategories(onlyCategories, period.Categories) {
			continue
		}

		// Zugriff auf die Werte
		values := period.Values
		year := values[0]
		month := values[1]
		week := values[2]
		day := values[3]

		// Addieren der Zeitwerte zum aktuellen Datum
		resultDate := addYearsMonthsClamped(birth, year, month).
			AddDate(0, 0, day+week*7) // Wochen in Tage umrechnen

		// Ergebnis speichern
		result := models.ResultEntry{
			OriginalValues:      period,
			ResultDate:          resultDate,
			FormattedDate:       resultDate.Format("02.01.2006"),
			ResultId:            fmt.Sprintf("%d-%d-%d-%d", year, month, week, day),
			FormattedTimePeriod: FormatTimePeriod(year, month, week, day),
			DaysBetween:         daysBetween(birth, resultDate),
			Emoji:               period.Emoji,
			Categories:          period.Categories,
		}
		results = append(results, result)
	}
	results = filterResultsAbove100(results, birth, excludedCategories)

	sort.SliceStable(results, func(i, j int) bool {
		return results[i].DaysBetween < results[j].DaysBetween
	})
	return results
}

// CalculateResultsForPersons berechnet die Einträge aller Personen und führt sie
// nach Datum sortiert zusammen. Bei mehreren Personen wird die ResultId um den
// Personenschlüssel ergänzt, damit IDs (und damit iCal-UIDs) eindeutig bleiben.
// Bei genau einer Person bleiben die IDs unverändert, damit bestehende Abos stabil bleiben.
func CalculateResultsForPersons(timePeriods []models.TimePeriod, persons []models.Person, excludedCategories, onlyCategories []string) []models.ResultEntry {
	multiple := len(persons) > 1
	var all []models.ResultEntry
	for _, person := range persons {
		results := CalculateResults(timePeriods, person.Birth, excludedCategories, onlyCategories)
		for i := range results {
			results[i].Person = person
			if multiple {
				results[i].ResultId = results[i].ResultId + "-" + person.Key()
			}
		}
		all = append(all, results...)
	}
	if multiple {
		sort.SliceStable(all, func(i, j int) bool {
			return all[i].ResultDate.Before(all[j].ResultDate)
		})
	}
	return all
}
