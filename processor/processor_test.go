package processor

import (
	"baby-calendar/models"
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestAddYearsMonthsClamped(t *testing.T) {
	cases := []struct {
		birth         time.Time
		years, months int
		want          time.Time
	}{
		{date(2025, 1, 31), 0, 1, date(2025, 2, 28)},
		{date(2024, 1, 31), 0, 1, date(2024, 2, 29)},
		{date(2025, 3, 31), 0, 1, date(2025, 4, 30)},
		{date(2024, 2, 29), 1, 0, date(2025, 2, 28)},
		{date(2024, 2, 29), 4, 0, date(2028, 2, 29)},
		{date(2025, 4, 21), 0, 6, date(2025, 10, 21)},
		{date(2025, 11, 30), 0, 3, date(2026, 2, 28)},
	}
	for _, c := range cases {
		if got := addYearsMonthsClamped(c.birth, c.years, c.months); !got.Equal(c.want) {
			t.Errorf("%s +%dy%dm = %s, want %s", c.birth.Format("2006-01-02"), c.years, c.months,
				got.Format("2006-01-02"), c.want.Format("2006-01-02"))
		}
	}
}

func TestDaysBetweenBeyondDurationLimit(t *testing.T) {
	birth := date(2025, 4, 21)
	far := birth.AddDate(0, 0, 99999*7)
	if got := daysBetween(birth, far); got != 99999*7 {
		t.Errorf("daysBetween = %d, want %d", got, 99999*7)
	}
}

func TestCalculateResultsSortedAndComplete(t *testing.T) {
	periods, err := LoadTimePeriods("../data/periods.json")
	if err != nil {
		t.Fatal(err)
	}
	results := CalculateResults(periods, date(2025, 1, 31), []string{}, nil)
	if len(results) != len(periods) {
		t.Fatalf("got %d results, want %d", len(results), len(periods))
	}
	for i := 1; i < len(results); i++ {
		if results[i].DaysBetween < results[i-1].DaysBetween {
			t.Fatalf("results not sorted at %d", i)
		}
		if results[i].ResultDate.Before(results[i-1].ResultDate) {
			t.Fatalf("result dates not ascending at %d: %v", i, results[i].ResultId)
		}
	}
}

func TestOneMonthEntry(t *testing.T) {
	periods := []models.TimePeriod{{Values: [4]int{0, 1, 0, 0}}}
	r := CalculateResults(periods, date(2025, 1, 31), nil, nil)
	if r[0].FormattedDate != "28.02.2025" || r[0].DaysBetween != 28 {
		t.Errorf("got %s / %d days", r[0].FormattedDate, r[0].DaysBetween)
	}
}

func TestCalculateResultsForPersons(t *testing.T) {
	periods, err := LoadTimePeriods("../data/periods.json")
	if err != nil {
		t.Fatal(err)
	}
	emil := models.Person{Birth: date(2025, 4, 21), Name: "Emil"}
	ida := models.Person{Birth: date(2025, 4, 21), Name: "Ida"} // Zwilling

	single := CalculateResultsForPersons(periods, []models.Person{emil}, []string{}, nil)
	plain := CalculateResults(periods, emil.Birth, []string{}, nil)
	for i := range single {
		if single[i].ResultId != plain[i].ResultId {
			t.Fatalf("single person result id changed: %s != %s", single[i].ResultId, plain[i].ResultId)
		}
	}

	both := CalculateResultsForPersons(periods, []models.Person{emil, ida}, []string{}, nil)
	if len(both) != 2*len(plain) {
		t.Fatalf("got %d results, want %d", len(both), 2*len(plain))
	}
	ids := make(map[string]bool, len(both))
	for i, r := range both {
		if ids[r.ResultId] {
			t.Fatalf("duplicate result id %s", r.ResultId)
		}
		ids[r.ResultId] = true
		if i > 0 && r.ResultDate.Before(both[i-1].ResultDate) {
			t.Fatalf("results not sorted by date at %d", i)
		}
	}
}

func TestCalculateResultsOnlyBirthdays(t *testing.T) {
	periods, err := LoadTimePeriods("../data/periods.json")
	if err != nil {
		t.Fatal(err)
	}
	birth := date(2024, 2, 29)

	results := CalculateResults(periods, birth, []string{"birth"}, []string{"birthday", "birth"})
	if len(results) != 100 {
		t.Fatalf("got %d results, want 100 birthdays", len(results))
	}
	for i, r := range results {
		v := r.OriginalValues.Values
		if v[0] != i+1 || v[1] != 0 || v[2] != 0 || v[3] != 0 {
			t.Fatalf("unexpected entry %v at %d", v, i)
		}
	}

	// Geburt nur, wenn sie nicht ausgeschlossen ist
	withBirth := CalculateResults(periods, birth, []string{}, []string{"birthday", "birth"})
	if len(withBirth) != 101 || withBirth[0].DaysBetween != 0 {
		t.Fatalf("got %d results, want birth + 100 birthdays", len(withBirth))
	}
}
