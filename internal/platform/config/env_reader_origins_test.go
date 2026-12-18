package config

import (
	"strings"
	"testing"
)

func TestOriginsReadsAList(t *testing.T) {
	t.Setenv("MOBTALE_TEST_ORIGINS", " https://gigs.mobtale.com ,http://localhost:5173, http://127.0.0.1:5174")
	var r envReader
	got := r.origins("MOBTALE_TEST_ORIGINS")
	want := []string{"https://gigs.mobtale.com", "http://localhost:5173", "http://127.0.0.1:5174"}
	if r.err() != nil || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v, %v; want %v", got, r.err(), want)
	}
}

func TestOriginsEmptyIsOff(t *testing.T) {
	t.Setenv("MOBTALE_TEST_ORIGINS", "  ")
	var r envReader
	if got := r.origins("MOBTALE_TEST_ORIGINS"); got != nil || r.err() != nil {
		t.Fatalf("got %v, %v; want nothing", got, r.err())
	}
}

func TestOriginsRejectsAnythingButABareOrigin(t *testing.T) {
	for _, value := range []string{
		"http://gigs.mobtale.com",
		"https://gigs.mobtale.com/",
		"https://gigs.mobtale.com/app",
		"https://gigs.mobtale.com?x=1",
		"https://*.mobtale.com",
		"*",
		"null",
		"https://user@gigs.mobtale.com",
		"https://gigs.mobtale.com,",
		"ftp://localhost",
	} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("MOBTALE_TEST_ORIGINS", value)
			var r envReader
			if got := r.origins("MOBTALE_TEST_ORIGINS"); got != nil || r.err() == nil || !strings.Contains(r.err().Error(), "MOBTALE_TEST_ORIGINS") {
				t.Fatalf("got %v, %v; want an error naming the setting", got, r.err())
			}
		})
	}
}
