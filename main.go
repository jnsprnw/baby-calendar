package main

import (
	"baby-calendar/cache"
	"baby-calendar/models"
	"baby-calendar/output"
	"baby-calendar/processor"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/rs/cors"
)

const version = "0.3.0"
const port = 8080

// Erlaubter Bereich für Geburtsdaten
var (
	minBirth = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	maxBirth = time.Date(2100, 12, 31, 0, 0, 0, 0, time.UTC)
)

// Global verfügbare timePeriods - werden nur einmal beim Serverstart geladen
var timePeriods []models.TimePeriod

func main() {
	// Sicherstellen, dass das Cache-Verzeichnis existiert
	if err := cache.CreateCacheDir(); err != nil {
		log.Fatal(err)
	}

	// Lade timePeriods einmalig beim Serverstart
	var err error
	timePeriods, err = processor.LoadTimePeriods("data/periods.json")
	if err != nil {
		log.Fatalf("Fehler beim Laden der Zeitperioden: %v", err)
	}
	fmt.Printf("%d Zeitperioden erfolgreich geladen\n", len(timePeriods))

	http.HandleFunc("/subscribe", handleCalendarRequest)
	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173", // SvelteKit dev Server
			"https://baby-calendar.jonasparnow.com",
			"https://*.observableusercontent.com",
		},
		AllowedMethods:   []string{"GET"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: false,
		Debug:            false,
	})

	// Die Hauptsache hier: Wir erstellen einen neuen Handler, der alle
	// registrierten http.DefaultServeMux-Routen umhüllt
	handler := c.Handler(http.DefaultServeMux)

	fmt.Printf("Server läuft auf Port %d in der Version %s\n", port, version)
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Fatal(server.ListenAndServe())
}

func getExcludedCategories(query url.Values) []string {
	var excludedCategories = []string{}

	if !query.Has("include-birth") {
		excludedCategories = append(excludedCategories, "birth")
	}
	if !query.Has("include-birthdays") {
		excludedCategories = append(excludedCategories, "birthday")
	}
	if query.Has("exclude-first-year-weeks") {
		excludedCategories = append(excludedCategories, "first-year-weeks")
	}
	if !query.Has("include-above-100") {
		excludedCategories = append(excludedCategories, "above-100")
	}
	if !query.Has("include-second-year-weeks") {
		excludedCategories = append(excludedCategories, "second-year-weeks")
	}
	if !query.Has("include-second-year-months") {
		excludedCategories = append(excludedCategories, "second-year-months")
	}
	return excludedCategories
}

func handleCalendarRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	var name string
	if query.Has("name") {
		// Parameter existiert (mit oder ohne Wert)
		name = query.Get("name")
	}
	cleanName := ""
	if name != "" {
		cleanName = cache.SanitizeName(name)
	}

	// Alles außer "json" wird als iCalendar ausgeliefert
	format := "ical"
	if query.Get("format") == "json" {
		format = "json"
	}

	includeEmoji := query.Has("emoji")

	excludedCategories := getExcludedCategories(query)

	paramBirth := query.Get("birth")
	if paramBirth == "" {
		http.Error(w, "Missing required parameter 'birth' (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}
	birth, err := time.Parse("2006-01-02", paramBirth)
	if err != nil {
		http.Error(w, "Invalid birth date format. Use YYYY-MM-DD.", http.StatusBadRequest)
		return
	}
	if birth.Before(minBirth) || birth.After(maxBirth) {
		http.Error(w, "Birth date out of supported range (1900-01-01 to 2100-12-31)", http.StatusBadRequest)
		return
	}

	dateNow := time.Now().Format("2006-01-02 15:04:05")

	// Nur iCal-Abos werden gecacht. JSON dient nur der Vorschau im Frontend, das bei
	// jeder Eingabe (z. B. jedem Buchstaben des Namens) neu anfragt; das würde den Cache
	// mit Zwischenständen füllen. Die Berechnung selbst ist günstig.
	useCache := format == "ical"
	cachePath := cache.GenerateCacheFileName(birth, version, excludedCategories, cleanName, includeEmoji, format)

	// 3. Prüfen, ob bereits eine Cache-Datei existiert
	if useCache {
		if cachedData, err := cache.LoadCachedData(cachePath); err == nil {
			// Cache gefunden, direkt ausliefern
			fmt.Printf("%s: Cache gefunden im Format %s.\n", dateNow, format)
			output.SetContentTypeByFormat(w, format)
			w.Write(cachedData)
			return
		}
	}

	// 4. Kein Cache (oder JSON-Vorschau) - Neue Berechnung durchführen
	fmt.Printf("%s: Berechne neue Ergebnisse im Format %s.\n", dateNow, format)

	// 6. Berechnung der neuen Daten durchführen
	results := processor.CalculateResults(timePeriods, birth, excludedCategories)
	// display.DisplayResults(results)

	// Je nach Format die Antwort generieren
	var responseData []byte

	if format == "json" {
		// JSON-Antwort erstellen
		cachedResults := output.GenerateJSONList(birth, results, cleanName, excludedCategories, includeEmoji)
		responseData, err = json.MarshalIndent(cachedResults, "", "  ")
		if err != nil {
			http.Error(w, "Error generating JSON response", http.StatusInternalServerError)
			return
		}
	} else {
		// iCalendar-Antwort erstellen
		responseData, err = output.GenerateICalendar(results, birth, cleanName, version, includeEmoji)
		if err != nil {
			http.Error(w, "Error generating iCalendar", http.StatusInternalServerError)
			return
		}
	}

	// Ergebnisse im Cache speichern
	if useCache {
		if err := cache.SaveCachedData(cachePath, responseData); err != nil {
			fmt.Printf("%s: Fehler beim Speichern im Cache im Format %s: %v\n", dateNow, format, err)
		}
	}

	// Content-Type setzen basierend auf Format
	output.SetContentTypeByFormat(w, format)

	// Antwort an Client senden
	w.Write(responseData)
}
