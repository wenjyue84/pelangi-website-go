package handlers

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSeoTitleClamps(t *testing.T) {
	long := "Medical Emergency in Johor Bahru: Hospitals, Clinics and Costs for Foreigners in 2026"
	got := seoTitle(long)
	if n := utf8.RuneCountInString(got); n > maxTitleRunes {
		t.Fatalf("title %d runes > %d: %q", n, maxTitleRunes, got)
	}
	if short := "Pelangi Capsule Hostel"; seoTitle(short) != short {
		t.Fatal("short title must be untouched")
	}
	zh := strings.Repeat("新山", 50)
	if n := utf8.RuneCountInString(seoTitle(zh)); n > maxTitleRunes {
		t.Fatalf("zh title %d runes", n)
	}
}

func TestSeoDescriptionPadsAndCaps(t *testing.T) {
	got := seoDescription("A practical guide to getting from Singapore to Johor Bahru by train, bus and Grab.", "en")
	if n := utf8.RuneCountInString(got); n < minDescRunes || n > maxDescRunes {
		t.Fatalf("en desc %d runes out of range: %q", n, got)
	}
	zh := seoDescription("新山到新加坡的交通指南", "zh")
	if n := utf8.RuneCountInString(zh); n < 40 || n > maxDescRunes {
		t.Fatalf("zh desc %d runes: %q", n, zh)
	}
	huge := seoDescription(strings.Repeat("word ", 80), "en")
	if utf8.RuneCountInString(huge) > maxDescRunes {
		t.Fatal("long desc not capped")
	}
	if seoDescription("", "en") != "" {
		t.Fatal("empty must stay empty")
	}
}
