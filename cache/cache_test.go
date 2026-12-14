package cache

import (
	"baby-calendar/models"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestCacheFileNameNoCollisionAndFixedLength(t *testing.T) {
	d := time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC)
	a := GenerateCacheFileName([]models.Person{{Birth: d, Name: "O'Neil"}}, "v", []string{"birth"}, nil, false, "ical")
	b := GenerateCacheFileName([]models.Person{{Birth: d, Name: "ONeil"}}, "v", []string{"birth"}, nil, false, "ical")
	if a == b {
		t.Fatal("cache key collision")
	}
	c := GenerateCacheFileName([]models.Person{{Birth: d, Name: strings.Repeat("x", 100)}}, "v", []string{"birth"}, nil, true, "ical")
	if len(a) != len(c) {
		t.Fatal("cache file name length depends on input")
	}
	if strings.Contains(a, "Neil") {
		t.Fatal("name leaked into cache file name")
	}
}

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"Emil":                     "Emil",
		"  Tim%2520%2526%2520Tom ": "Tim & Tom",
		"<script>x</script>Ida":    "xIda",
		"Jö\r\nrg/../":             "Jö rg..",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Errorf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
	long := SanitizeName(strings.Repeat("ä", 500))
	if utf8.RuneCountInString(long) != MaxNameLength || !utf8.ValidString(long) {
		t.Errorf("long name not truncated correctly: %d runes", utf8.RuneCountInString(long))
	}
}

// Für eine Person muss der Fingerprint dem bisherigen Format entsprechen,
// damit bestehende Cache-Dateien weiter genutzt werden.
func TestCacheFileNameSinglePersonUnchanged(t *testing.T) {
	d := time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC)
	fingerprint := strings.Join([]string{"2025-04-21", "0.3.0", "ical", "birth,birthday", "Emil", "emoji=true"}, "\x00")
	sum := sha256.Sum256([]byte(fingerprint))
	want := filepath.Join(cacheDir, "results_"+hex.EncodeToString(sum[:])+".ical")
	got := GenerateCacheFileName([]models.Person{{Birth: d, Name: "Emil"}}, "0.3.0", []string{"birth", "birthday"}, nil, true, "ical")
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestCacheFileNameMultiplePersons(t *testing.T) {
	emil := models.Person{Birth: time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC), Name: "Emil"}
	mia := models.Person{Birth: time.Date(2022, 8, 3, 0, 0, 0, 0, time.UTC), Name: "Mia"}
	ab := GenerateCacheFileName(SortPersons([]models.Person{emil, mia}), "v", nil, nil, false, "ical")
	ba := GenerateCacheFileName(SortPersons([]models.Person{mia, emil}), "v", nil, nil, false, "ical")
	if ab != ba {
		t.Fatal("cache key depends on person order")
	}
	if ab == GenerateCacheFileName([]models.Person{emil}, "v", nil, nil, false, "ical") {
		t.Fatal("cache key collision between one and two persons")
	}
}

func TestCacheFileNameOnlyCategories(t *testing.T) {
	p := []models.Person{{Birth: time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC), Name: "Emil"}}
	if GenerateCacheFileName(p, "v", nil, nil, false, "ical") == GenerateCacheFileName(p, "v", nil, []string{"birthday"}, false, "ical") {
		t.Fatal("cache key ignores only categories")
	}
}
