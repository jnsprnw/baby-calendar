package output

import (
	"baby-calendar/display"
	"baby-calendar/models"
	"fmt"
	"net/http"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// Hilfsfunktion zum Setzen des Content-Type Headers
func SetContentTypeByFormat(w http.ResponseWriter, format string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	case "ical":
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=\"calendar.ics\"")
	}
}

func getID(resultID string, birthDate time.Time, version string) string {
	return fmt.Sprintf("%s-%s-%s", resultID, birthDate.Format("20060102"), version)
}

// CalendarName liefert den Kalendernamen, z. B. "Emil Kalender" oder "Emil, Mia & Ida Kalender"
func CalendarName(persons []models.Person) string {
	var names []string
	for _, p := range persons {
		if p.Name != "" {
			names = append(names, p.Name)
		}
	}
	switch len(names) {
	case 0:
		return "Baby Kalender"
	case 1:
		return fmt.Sprintf("%s Kalender", names[0])
	default:
		last := len(names) - 1
		return fmt.Sprintf("%s & %s Kalender", strings.Join(names[:last], ", "), names[last])
	}
}

// Hilfsfunktion zur Generierung von iCalendar-Daten
func GenerateICalendar(results []models.ResultEntry, persons []models.Person, version string, includeEmoji bool) ([]byte, error) {
	cal := ics.NewCalendar()
	cal.SetProductId(fmt.Sprintf("-//Baby Calendar//Go Implementation %s//DE", version)) // PRODID
	cal.SetVersion("2.0")                                                                // VERSION
	cal.SetCalscale("GREGORIAN")                                                         // CALSCALE

	// Benutzerdefinierte Eigenschaften hinzufügen
	cal.SetXWRCalName(CalendarName(persons))
	cal.SetXWRCalDesc(fmt.Sprintf("Auf Basis einer URL generierter Kalender mit %d besonderen Jahrestagen", len(results)))

	cal.SetMethod(ics.MethodPublish)

	// Für jedes Ergebnis einen Event erstellen
	for _, result := range results {
		name, birthDate := result.Person.Name, result.Person.Birth
		event := cal.AddEvent(getID(result.ResultId, birthDate, version))

		// Berechne das Datum für dieses Ereignis basierend auf der Periode
		eventDate := result.ResultDate // birthDate.AddDate(0, 0, result.DayOffset)

		// Setze Event-Eigenschaften
		event.SetCreatedTime(time.Now())
		event.SetDtStampTime(time.Now())
		event.SetModifiedAt(time.Now())

		// Ganztägiges Ereignis: genau ein DTSTART und DTEND mit VALUE=DATE (RFC 5545)
		event.SetAllDayStartAt(eventDate)
		event.SetAllDayEndAt(eventDate.AddDate(0, 0, 1))
		event.SetSummary(display.GetSummary(name, result.FormattedTimePeriod, includeEmoji, result.Emoji))
		event.SetDescription(display.GetDescription(name, result.DaysBetween, birthDate))
	}

	// iCalendar-Daten als String rendern
	calData := cal.Serialize()

	return []byte(calData), nil
}

// CreateCachedResults erstellt ein CachedResults-Objekt mit den aktuellen Daten
func GenerateJSONList(persons []models.Person, results []models.ResultEntry, excludedCategories []string, includeEmoji bool) models.CachedResultsJSON {
	resultsJSON := make([]models.ResultEntryJSON, 0, len(results))

	for _, result := range results {
		name, birth := result.Person.Name, result.Person.Birth
		resultsJSON = append(resultsJSON, models.ResultEntryJSON{
			OriginalValues:      result.OriginalValues.Values,
			ResultDate:          result.ResultDate.Format("2006-01-02"),
			FormattedDate:       result.FormattedDate,
			ResultId:            result.ResultId,
			FormattedTimePeriod: result.FormattedTimePeriod,
			DaysBetween:         result.DaysBetween,
			Name:                name,
			Birth:               birth.Format("2006-01-02"),
			Summary:             display.GetSummary(name, result.FormattedTimePeriod, includeEmoji, result.Emoji),
			Description:         display.GetDescription(name, result.DaysBetween, birth),
		})
	}

	personsJSON := make([]models.PersonJSON, 0, len(persons))
	for _, p := range persons {
		personsJSON = append(personsJSON, models.PersonJSON{Name: p.Name, Birth: p.Birth.Format("2006-01-02")})
	}

	// based_on_date und name bleiben aus Kompatibilitätsgründen erhalten (erste Person)
	var first models.Person
	if len(persons) > 0 {
		first = persons[0]
	}

	return models.CachedResultsJSON{
		GeneratedDate:      time.Now().Format(time.RFC3339),
		BasedOnDate:        first.Birth.Format("2006-01-02"),
		Name:               first.Name,
		Persons:            personsJSON,
		ExcludedCategories: excludedCategories,
		Results:            resultsJSON,
	}
}
