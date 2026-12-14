package main

import (
	"net/url"
	"testing"
)

func TestParsePersons(t *testing.T) {
	ok := map[string]int{
		"birth=2025-04-21":                                              1,
		"birth=2025-04-21&name=Emil":                                    1,
		"person=2025-04-21":                                             1,
		"person=2025-04-21,Emil":                                        1,
		"person=2025-04-21,Emil&person=2022-08-03,Mia":                  2,
		"person=2025-04-21,Emil&person=2025-04-21,Ida":                  2,
		"person=2025-04-21,Tim%2520%2526%2520Tom&person=2022-08-03,Mia": 2,
	}
	for raw, n := range ok {
		q, _ := url.ParseQuery(raw)
		persons, err := parsePersons(q)
		if err != nil {
			t.Errorf("%s: unexpected error %v", raw, err)
			continue
		}
		if len(persons) != n {
			t.Errorf("%s: got %d persons, want %d", raw, len(persons), n)
		}
	}

	bad := []string{
		"",
		"name=Emil",
		"birth=2025-13-01",
		"birth=1800-01-01",
		"person=2025-04-21,Emil&birth=2022-08-03",
		"person=2025-04-21,Emil&person=2022-08-03",      // Name fehlt
		"person=2025-04-21,Emil&person=2025-04-21,Emil", // doppelt
		"person=21.04.2025,Emil",
	}
	for _, raw := range bad {
		q, _ := url.ParseQuery(raw)
		if _, err := parsePersons(q); err == nil {
			t.Errorf("%s: expected error", raw)
		}
	}

	q := url.Values{}
	for i := 0; i <= maxPersons; i++ {
		q.Add("person", "2025-04-21,Kind"+string(rune('A'+i)))
	}
	if _, err := parsePersons(q); err == nil {
		t.Error("expected error for too many persons")
	}
}

func TestParsePersonsName(t *testing.T) {
	q, _ := url.ParseQuery("person=2025-04-21,Tim%2520%2526%2520Tom")
	persons, err := parsePersons(q)
	if err != nil {
		t.Fatal(err)
	}
	if persons[0].Name != "Tim & Tom" {
		t.Errorf("got name %q", persons[0].Name)
	}
}
