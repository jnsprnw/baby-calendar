package cache

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestCacheFileNameNoCollisionAndFixedLength(t *testing.T) {
	d := time.Date(2025, 4, 21, 0, 0, 0, 0, time.UTC)
	a := GenerateCacheFileName(d, "v", []string{"birth"}, "O'Neil", false, "ical")
	b := GenerateCacheFileName(d, "v", []string{"birth"}, "ONeil", false, "ical")
	if a == b {
		t.Fatal("cache key collision")
	}
	c := GenerateCacheFileName(d, "v", []string{"birth"}, strings.Repeat("x", 100), true, "ical")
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
