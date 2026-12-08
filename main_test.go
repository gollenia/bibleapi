package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestModernVerseAPI(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE verses (book TEXT, chapter TEXT, startVerse TEXT, endVerse TEXT, verseText TEXT);
      INSERT INTO verses VALUES ('MAT','1','2','2','two'),('MAT','1','10','10','ten'),('MAT','2','1','1','next');`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loadTranslation(db); err == nil {
		t.Fatal("database without translation info must not load")
	}
	if _, err := db.Exec(`CREATE TABLE info (key TEXT, name TEXT, license TEXT, lang TEXT, font TEXT, direction TEXT);
		INSERT INTO info VALUES ('demo', 'Test Bible', 'CC BY 4.0', 'en', NULL, 'ltr')`); err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("books.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	tr, err := loadTranslation(db)
	if err != nil {
		t.Fatal(err)
	}
	translations = map[string]*translation{"test": tr}
	tr.info.Translation = "test"
	translationAliases = map[string]string{"demo": "test"}
	defaultTranslation = "test"
	if got := tr.books["matthaeus"].Chapters; got != 2 {
		t.Fatalf("chapters = %d", got)
	}
	if got := tr.schema["matthaeus"][1]; got != 2 {
		t.Fatalf("count = %d", got)
	}
	app := newApp()
	for _, tc := range []struct {
		path  string
		texts []string
	}{
		{"/verses/mat/1?translation=test", []string{"two", "ten"}},
		{"/verses/mat/1?translation=demo", []string{"two", "ten"}},
		{"/verses/matthaeus/1:2-10?translation=test", []string{"two", "ten"}},
		{"/verses/mat/1:10-2:1?translation=test", []string{"ten", "next"}},
	} {
		resp, err := app.Test(httptest.NewRequest("GET", tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %s", tc.path, resp.Status)
		}
		var body struct {
			Verses []VerseResponse `json:"verses"`
		}
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		var texts []string
		for _, v := range body.Verses {
			texts = append(texts, v.Text)
		}
		if strings.Join(texts, ",") != strings.Join(tc.texts, ",") {
			t.Fatalf("%s: got %v", tc.path, texts)
		}
	}
	if _, err := db.Exec(`UPDATE books SET long_name = 'Matthew custom' WHERE code = 'MAT'`); err != nil {
		t.Fatal(err)
	}
	withMetadata, err := loadTranslation(db)
	if err != nil {
		t.Fatal(err)
	}
	if got := withMetadata.books["matthaeus"].LongName; got != "Matthew custom" {
		t.Fatalf("custom book name = %q", got)
	}
}

func TestRealDatabases(t *testing.T) {
	if os.Getenv("BIBLEAPI_INTEGRATION") != "1" {
		t.Skip("set BIBLEAPI_INTEGRATION=1 to test local databases")
	}
	initStorage()
	for name, want := range map[string]int{"sch_esword": 66, "bsb_esword": 66, "fra_esword": 66, "wlc_esword": 39, "sbl_esword": 27} {
		tr, ok := translations[name]
		if !ok {
			t.Errorf("translation %s not loaded", name)
			continue
		}
		if len(tr.books) != want {
			t.Errorf("%s: %d books, want %d", name, len(tr.books), want)
		}
	}
	app := newApp()
	response, err := app.Test(httptest.NewRequest("GET", "/translations", nil))
	if err != nil {
		t.Fatal(err)
	}
	var listing struct {
		Translations []TranslationInfo `json:"translations"`
	}
	if err := json.NewDecoder(response.Body).Decode(&listing); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if len(listing.Translations) != 5 {
		t.Fatalf("translations count = %d", len(listing.Translations))
	}
	for _, info := range listing.Translations {
		if info.Key == "wlc" && (info.Direction != "rtl" || info.Font == nil || *info.Font != "hebrew") {
			t.Errorf("wrong WLC info: %+v", info)
		}
		if (info.Key == "slt" || info.Key == "sbl") && (info.License == nil || *info.License != "CC BY 4.0") {
			t.Errorf("wrong license: %+v", info)
		}
	}
	for _, path := range []string{"/verses/mat/17:22?translation=sbl_esword", "/verses/gen/1:1?translation=wlc_esword", "/verses/gen/1:1?translation=wlc", "/verses/johannes/3:16?translation=sch_esword", "/verses/jhn/3:16?translation=bsb_esword"} {
		resp, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		var data struct {
			Translation string          `json:"translation"`
			Verses      []VerseResponse `json:"verses"`
		}
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 || len(data.Verses) != 1 {
			t.Errorf("%s: status=%d verses=%d error=%v", path, resp.StatusCode, len(data.Verses), err)
		}
		if strings.HasSuffix(path, "translation=wlc") && data.Translation != "wlc_esword" {
			t.Errorf("%s resolved to %q", path, data.Translation)
		}
	}
}
