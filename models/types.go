package models

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// TimePeriod repräsentiert die Einträge in der JSON-Datei
// type TimePeriod [int, int, int, int, []string, string] // Jahr, Monat, Woche, Tag
type TimePeriod struct {
	Values     [4]int   `json:"values"`
	Categories []string `json:"categories"`
	Emoji      string   `json:"emoji,omitempty"`
}

// ResultEntry enthält die ursprünglichen Werte und das berechnete Datum
type ResultEntry struct {
	OriginalValues      TimePeriod `json:"original_values"`
	ResultDate          time.Time  `json:"result_date"`
	FormattedDate       string     `json:"formatted_date"`
	ResultId            string     `json:"result_id"`
	FormattedTimePeriod string     `json:"formatted_time_period"`
	DaysBetween         int        `json:"days_between"`
	Emoji               string     `json:"emoji"`
	Categories          []string   `json:"categories"`
	Person              Person     `json:"-"`
}

type ResultEntryJSON struct {
	OriginalValues      [4]int `json:"original_values"`
	ResultDate          string `json:"result_date"`
	FormattedDate       string `json:"formatted_date"`
	ResultId            string `json:"result_id"`
	FormattedTimePeriod string `json:"formatted_time_period"`
	DaysBetween         int    `json:"days_between"`
	Name                string `json:"name"`
	Birth               string `json:"birth"`
	Summary             string `json:"summary"`
	Description         string `json:"description"`
}

// CachedResults enthält die Metadaten und Ergebnisse
type CachedResultsJSON struct {
	GeneratedDate      string            `json:"generated_date"`
	BasedOnDate        string            `json:"based_on_date"`
	Name               string            `json:"name"`
	Persons            []PersonJSON      `json:"persons"`
	ExcludedCategories []string          `json:"excluded_categories"`
	Results            []ResultEntryJSON `json:"results"`
}

// Person ist ein Mensch, für den Einträge berechnet werden
type Person struct {
	Birth time.Time
	Name  string
}

// Key liefert eine kurze, stabile Kennung aus Geburtsdatum und Name.
// Sie unterscheidet Personen in einem gemeinsamen Kalender (z. B. Zwillinge)
// und hängt nicht von der Reihenfolge in der URL ab.
func (p Person) Key() string {
	sum := sha256.Sum256([]byte(p.Birth.Format("2006-01-02") + "\x00" + p.Name))
	return hex.EncodeToString(sum[:4])
}

type PersonJSON struct {
	Name  string `json:"name"`
	Birth string `json:"birth"`
}
