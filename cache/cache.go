package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// Standard-Cache-Verzeichnis, kann über die Umgebungsvariable CACHE_DIR überschrieben werden
const defaultCacheDir = "/app/.cache"

// Maximale Anzahl an Cache-Dateien, um ein Volllaufen der Festplatte zu verhindern
const maxCacheFiles = 50000

// Maximale Länge eines Namens in Zeichen (Runen)
const MaxNameLength = 100

var (
	cacheDir       = defaultCacheDir
	cacheFileCount atomic.Int64

	htmlTagsRegex   = regexp.MustCompile(`<[^>]*>`)
	validCharsRegex = regexp.MustCompile(`[^\p{L}\p{N}\s'.\-&+]`)
	spaceRegex      = regexp.MustCompile(`\s+`)
)

func GenerateCacheFileName(date time.Time, version string, excludedCategories []string, name string, includeEmoji bool, format string) string {
	// Alle Bestandteile eindeutig getrennt zusammenfügen und hashen:
	// feste Dateinamenlänge, keine Kollisionen durch Zeichenersetzung, keine Klarnamen auf der Festplatte
	fingerprint := strings.Join([]string{
		date.Format("2006-01-02"),
		version,
		format,
		strings.Join(excludedCategories, ","),
		name,
		fmt.Sprintf("emoji=%t", includeEmoji),
	}, "\x00")
	sum := sha256.Sum256([]byte(fingerprint))
	return filepath.Join(cacheDir, fmt.Sprintf("results_%s.%s", hex.EncodeToString(sum[:]), format))
}

func CreateCacheDir() error {
	if dir := os.Getenv("CACHE_DIR"); dir != "" {
		cacheDir = dir
	}
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return fmt.Errorf("Fehler beim Erstellen des Cache-Verzeichnisses: %w", err)
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return fmt.Errorf("Fehler beim Lesen des Cache-Verzeichnisses: %w", err)
	}
	cacheFileCount.Store(int64(len(entries)))
	return nil
}

// Hilfsfunktion zum Laden von Cache-Daten als Byte-Array
func LoadCachedData(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Hilfsfunktion zum Speichern von Cache-Daten.
// Schreibt atomar (Temp-Datei + Rename), damit parallele Requests nie halbe Dateien lesen.
func SaveCachedData(path string, data []byte) error {
	if cacheFileCount.Load() >= maxCacheFiles {
		return fmt.Errorf("Cache-Limit von %d Dateien erreicht", maxCacheFiles)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op nach erfolgreichem Rename

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	_, statErr := os.Stat(path)
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if os.IsNotExist(statErr) {
		cacheFileCount.Add(1)
	}
	return nil
}

// SanitizeName bereinigt einen Personennamen für allgemeine Verwendung
// - Behält nur Buchstaben, Zahlen, Leerzeichen und gängige Interpunktionen
// - Entfernt HTML/Script-Tags und andere potenziell gefährliche Zeichen
// - Normalisiert Leerzeichen
// - Behält Umlaute und andere kulturspezifische Zeichen bei
// - Begrenzt die Länge auf MaxNameLength Zeichen
func SanitizeName(input string) string {
	// 1. Trimmen von Leerzeichen
	input = strings.TrimSpace(input)

	// 2. URL-Dekodierung für Werte die per URL übergeben wurden
	// z.B. "Tim%2520%2526%2520Tom" wird zu "Tim & Tom"
	decoded, err := url.QueryUnescape(input)
	if err == nil {
		input = decoded
		// Mehrfache URL-Dekodierung falls nötig (für doppelt kodierte Werte)
		if strings.Contains(input, "%") {
			decoded2, err2 := url.QueryUnescape(input)
			if err2 == nil {
				input = decoded2
			}
		}
	}

	// 3. Entfernung von HTML-Tags, Scripts, etc.
	input = htmlTagsRegex.ReplaceAllString(input, "")

	// 4. Erlaubte Zeichen für Namen (einschließlich internationaler Zeichen)
	// Behält Buchstaben (inkl. Umlaute), Zahlen, Leerzeichen, Apostroph, Bindestrich, Punkt, &, +
	input = validCharsRegex.ReplaceAllString(input, "")

	// 5. Mehrfache Leerzeichen normalisieren
	input = spaceRegex.ReplaceAllString(input, " ")

	// 6. Länge begrenzen (runenbasiert, damit kein UTF-8-Zeichen zerschnitten wird)
	if runes := []rune(input); len(runes) > MaxNameLength {
		input = string(runes[:MaxNameLength])
	}

	return strings.TrimSpace(input)
}
