package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type translation struct {
	db      *sql.DB
	books   map[string]Book
	aliases map[string]string
	schema  map[string]map[int]int
}

var translations map[string]*translation
var defaultTranslation string

func initStorage() {
	files, err := os.ReadDir("./db")
	if err != nil {
		log.Fatalf("Error reading DB folder: %v", err)
	}
	translations = make(map[string]*translation)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(file.Name()))
		if ext != ".db" && ext != ".sqlite" && ext != ".sqlite3" {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(file.Name(), filepath.Ext(file.Name())))
		db, err := sql.Open("sqlite3", "file:"+filepath.ToSlash(filepath.Join("db", file.Name()))+"?mode=ro")
		if err != nil {
			log.Printf("WARNING: %s: %v", name, err)
			continue
		}
		t, err := loadTranslation(db)
		if err != nil {
			db.Close()
			log.Printf("WARNING: ignoring %s: %v", name, err)
			continue
		}
		if _, exists := translations[name]; exists {
			db.Close()
			log.Printf("WARNING: duplicate translation %s", name)
			continue
		}
		translations[name] = t
		log.Printf("Translation loaded: %s (%d books)", name, len(t.books))
	}
	if len(translations) == 0 {
		log.Fatal("No valid SQLite databases found!")
	}
	names := make([]string, 0, len(translations))
	for name := range translations {
		names = append(names, name)
	}
	sort.Strings(names)
	defaultTranslation = names[0]
	if _, ok := translations["sch_esword"]; ok {
		defaultTranslation = "sch_esword"
	}
}

func loadTranslation(db *sql.DB) (*translation, error) {
	t := &translation{db: db, books: make(map[string]Book), aliases: make(map[string]string), schema: make(map[string]map[int]int)}
	verseColumns, err := db.Query(`SELECT book, chapter, startVerse, endVerse, verseText FROM verses LIMIT 0`)
	if err != nil {
		return nil, fmt.Errorf("unsupported verses schema: %w", err)
	}
	verseColumns.Close()
	byCode := make(map[string]Book)
	bookRows, err := db.Query(`SELECT id, code, short_name, long_name, section, "order", testament, number FROM books`)
	if err != nil {
		return nil, fmt.Errorf("cannot load books: %w", err)
	}
	for bookRows.Next() {
		var b Book
		if err := bookRows.Scan(&b.ID, &b.Code, &b.ShortName, &b.LongName, &b.Section, &b.Order, &b.Testament, &b.Number); err != nil {
			bookRows.Close()
			return nil, err
		}
		b.Code = strings.ToUpper(strings.TrimSpace(b.Code))
		b.ShortName = strings.TrimSpace(b.ShortName)
		b.LongName = strings.TrimSpace(b.LongName)
		if b.Code == "" || b.ShortName == "" {
			bookRows.Close()
			return nil, fmt.Errorf("book %d is missing code or short name", b.ID)
		}
		if _, exists := byCode[b.Code]; exists {
			bookRows.Close()
			return nil, fmt.Errorf("duplicate book code %s", b.Code)
		}
		byCode[b.Code] = b
	}
	if err := bookRows.Err(); err != nil {
		bookRows.Close()
		return nil, err
	}
	bookRows.Close()
	rows, err := db.Query(`SELECT book, CAST(chapter AS INTEGER), COUNT(*) FROM verses GROUP BY book, CAST(chapter AS INTEGER)`)
	if err != nil {
		return nil, fmt.Errorf("cannot load verse schema: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var chapter, count int
		if err := rows.Scan(&code, &chapter, &count); err != nil {
			return nil, err
		}
		b, ok := byCode[strings.ToUpper(code)]
		if !ok {
			return nil, fmt.Errorf("no metadata for book %s", code)
		}
		if chapter < 1 {
			return nil, fmt.Errorf("invalid chapter %d in %s", chapter, code)
		}
		short := strings.ToLower(b.ShortName)
		if existing, exists := t.books[short]; exists && existing.Code != b.Code {
			return nil, fmt.Errorf("duplicate book short name %s", b.ShortName)
		}
		t.books[short] = b
		if t.schema[short] == nil {
			t.schema[short] = make(map[int]int)
		}
		t.schema[short][chapter] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(t.schema) == 0 {
		return nil, fmt.Errorf("no verses")
	}
	for short, b := range t.books {
		b.Chapters = len(t.schema[short])
		t.books[short] = b
		for _, alias := range []string{short, strings.ToLower(b.Code)} {
			if existing, ok := t.aliases[alias]; ok && existing != short {
				return nil, fmt.Errorf("duplicate book alias %s", alias)
			}
			t.aliases[alias] = short
		}
	}
	return t, nil
}
