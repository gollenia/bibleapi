package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDailyHashVectors(t *testing.T) {
	for key, want := range map[string]uint32{"": 2872998923, "a": 444641715, "|2026|JHN 3:16": 1930190452, "my-app|2026|PSA 23:1": 2020168843, "é|1|GEN 1:1": 3677064616} {
		if got := dailyHash(key); got != want {
			t.Errorf("hash %q = %d, want %d", key, got, want)
		}
	}
}

// Expected results are HelloAO's published vectors for the complete dataset.
func TestDailySelectionVectors(t *testing.T) {
	if err := loadDailyData(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		date, book          string
		chapter, verse, end int
	}{
		{"2026-01-01", "PSA", 32, 1, 0}, {"2026-04-03", "LUK", 23, 33, 0},
		{"2026-04-05", "MAT", 28, 9, 0}, {"2026-04-06", "REV", 1, 17, 18},
		{"2026-06-15", "EST", 4, 14, 0}, {"2026-10-28", "PSA", 136, 1, 0},
		{"2026-10-31", "EPH", 5, 8, 0}, {"2026-11-29", "MAL", 3, 1, 0},
		{"2026-12-24", "MAT", 1, 21, 0}, {"2026-12-25", "ISA", 9, 6, 0},
		{"2026-12-31", "EZK", 36, 26, 0},
	} {
		date, err := time.Parse("2006-01-02", test.date)
		if err != nil {
			t.Fatal(err)
		}
		got, err := selectDailyVerse(dailyCollection, date)
		if err != nil {
			t.Fatal(err)
		}
		if got.Book != test.book || got.Chapter != test.chapter || got.Verse != test.verse || got.EndVerse != test.end {
			t.Errorf("%s: got %+v, want %s %d:%d-%d", test.date, got, test.book, test.chapter, test.verse, test.end)
		}
	}
}

func TestDailyAPIWithDatabases(t *testing.T) {
	if os.Getenv("BIBLEAPI_INTEGRATION") != "1" {
		t.Skip("set BIBLEAPI_INTEGRATION=1 to test local databases")
	}
	initStorage()
	t.Cleanup(func() {
		for _, tr := range translations {
			tr.db.Close()
		}
	})
	app := newApp()
	check := func(path string, status int) map[string]json.RawMessage {
		t.Helper()
		res, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s: got status %d, want %d: %s", path, res.StatusCode, status, payload["error"])
		}
		return payload
	}
	payload := check("/verse-of-the-day?date=2026-12-25&translation=slt&original=true", 200)
	var ref dailyReference
	if err := json.Unmarshal(payload["reference"], &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Book != "ISA" || ref.Chapter != 9 || ref.Verse != 6 {
		t.Fatalf("wrong reference: %+v", ref)
	}
	var passage, original dailyPassage
	if err := json.Unmarshal(payload["passage"], &passage); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload["original"], &original); err != nil {
		t.Fatal(err)
	}
	if passage.Translation != "sch_esword" || len(passage.Verses) != 1 || passage.Verses[0].Verse != 6 {
		t.Fatalf("wrong passage: %+v", passage)
	}
	if original.Translation != "wlc_esword" || len(original.Verses) != 1 || original.Verses[0].Chapter != 9 || original.Verses[0].Verse != 5 {
		t.Fatalf("wrong original: %+v", original)
	}
	payload = check("/verse-of-the-day?date=2026-12-25&translation=lsg", 200)
	if err := json.Unmarshal(payload["passage"], &passage); err != nil {
		t.Fatal(err)
	}
	if len(passage.Verses) != 1 || passage.Verses[0].Verse != 5 {
		t.Fatalf("wrong French mapping: %+v", passage)
	}
	check("/verse-of-the-day?date=2026-06-15&translation=sbl", 404)
	check("/verse-of-the-day?date=2026-02-30", 400)
	check("/verse-of-the-day?date=0000-01-01", 400)
	check("/verse-of-the-day?timezone=not-a-timezone", 400)
	check("/verse-of-the-day?translation=missing", 404)
	check("/verse-of-the-day?original=invalid", 400)
	check("/verse-of-the-day?date=2026-04-05&original=true", 200)
	// The Bible schema exposes original verse numbers, not a renumbered copy.
	if strings.TrimSpace(original.Verses[0].Text) == "" {
		t.Fatal("original verse text is empty")
	}
	for _, test := range []struct {
		translation string
		ref         dailyReference
		chapter     int
		verse       int
	}{
		{"wlc_esword", dailyReference{Book: "JOL", Chapter: 2, Verse: 32}, 3, 5},
		{"wlc_esword", dailyReference{Book: "MAL", Chapter: 4, Verse: 2}, 3, 20},
		{"fra_esword", dailyReference{Book: "PSA", Chapter: 3, Verse: 1}, 3, 2},
		{"sch_esword", dailyReference{Book: "PSA", Chapter: 3, Verse: 1}, 3, 1},
	} {
		got, err := readDailyPassage(test.translation, translations[test.translation], test.ref)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Verses) != 1 || got.Verses[0].Chapter != test.chapter || got.Verses[0].Verse != test.verse {
			t.Errorf("%s %+v resolved to %+v", test.translation, test.ref, got.Verses)
		}
	}
}
