package dates

import (
	"testing"
	"time"
)

func TestParseAcceptsDateAndRFC3339(t *testing.T) {
	plain, err := Parse("2021-10-08")
	if err != nil {
		t.Fatalf("parse plain date: %v", err)
	}
	if plain.Year() != 2021 || plain.Month() != time.October || plain.Day() != 8 {
		t.Fatalf("unexpected date: %v", plain)
	}

	timestamp, err := Parse("2021-10-08T15:04:05Z")
	if err != nil {
		t.Fatalf("parse RFC3339: %v", err)
	}
	if timestamp.Year() != 2021 || timestamp.Month() != time.October || timestamp.Day() != 8 {
		t.Fatalf("unexpected timestamp: %v", timestamp)
	}
}

func TestParseRejectsInvalidValues(t *testing.T) {
	if _, err := Parse("08.10.2021"); err == nil {
		t.Fatal("expected an error for an invalid date")
	}
}

func TestDaysBetween(t *testing.T) {
	from, _ := Parse("2021-10-08")
	to, _ := Parse("2021-10-11")

	if days := DaysBetween(from, to); days != 3 {
		t.Fatalf("DaysBetween = %d, want 3", days)
	}
	if days := DaysBetween(to, from); days != 3 {
		t.Fatalf("DaysBetween is not symmetric: %d", days)
	}
}

func TestFormat(t *testing.T) {
	value, _ := Parse("2021-10-08")
	if formatted := Format(value); formatted != "2021-10-08" {
		t.Fatalf("Format = %q, want %q", formatted, "2021-10-08")
	}
}
