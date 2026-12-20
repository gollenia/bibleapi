package main

import (
	"log"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v2"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func main() {
	initStorage()
	log.Fatal(newApp().Listen(":8080"))
}

func newApp() *fiber.App {
	app := fiber.New()
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	app.Get("/verse-of-the-day", dailyVerseHandler)
	app.Get("/translations", func(c *fiber.Ctx) error {
		items := make([]TranslationInfo, 0, len(translations))
		for _, t := range translations {
			items = append(items, t.info)
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
		return c.JSON(fiber.Map{"translations": items})
	})
	app.Get("/books", func(c *fiber.Ctx) error {
		name := getTranslationParam(c)
		t := translations[name]
		books := make([]Book, 0, len(t.books))
		for _, b := range t.books {
			books = append(books, b)
		}
		sort.Slice(books, func(i, j int) bool { return books[i].Order < books[j].Order })
		return c.JSON(fiber.Map{"translation": name, "books": books})
	})
	app.Get("/schema", func(c *fiber.Ctx) error {
		name := getTranslationParam(c)
		t := translations[name]
		type schemaBook struct {
			ID     string      `json:"id"`
			Name   string      `json:"name"`
			Order  int         `json:"order"`
			Verses map[int]int `json:"verses"`
		}
		output := make([]schemaBook, 0, len(t.schema))
		for short, chapters := range t.schema {
			b := t.books[short]
			output = append(output, schemaBook{ID: b.ShortName, Name: b.LongName, Order: b.Order, Verses: chapters})
		}
		sort.Slice(output, func(i, j int) bool { return output[i].Order < output[j].Order })
		return c.JSON(fiber.Map{"translation": name, "schema": output})
	})
	app.Get("/verses/*", func(c *fiber.Ctx) error {
		name := getTranslationParam(c)
		t := translations[name]
		req := parseBibleUri(c.Params("*"))
		if req.BookStr == "" || req.StartChap < 1 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid URL format."})
		}
		key, ok := t.aliases[req.BookStr]
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "Book not found: " + req.BookStr})
		}
		book, ok := t.books[key]
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "Book not found: " + req.BookStr})
		}
		chapterCol := "CAST(chapter AS INTEGER)"
		verseCol := "CAST(startVerse AS INTEGER)"
		query := "SELECT " + chapterCol + ", " + verseCol + ", verseText FROM verses WHERE book = ?"
		bookArg := book.Code
		args := []any{bookArg}
		if !req.IsRange {
			query += " AND " + chapterCol + " = ?"
			args = append(args, req.StartChap)
			if req.StartVerse != 0 {
				query += " AND " + verseCol + " = ?"
				args = append(args, req.StartVerse)
			}
		} else if req.StartChap == req.EndChap {
			query += " AND " + chapterCol + " = ? AND " + verseCol + " BETWEEN ? AND ?"
			args = append(args, req.StartChap, req.StartVerse, req.EndVerse)
		} else {
			query += " AND ((" + chapterCol + " = ? AND " + verseCol + " >= ?) OR (" + chapterCol + " = ? AND " + verseCol + " <= ?) OR (" + chapterCol + " > ? AND " + chapterCol + " < ?))"
			args = append(args, req.StartChap, req.StartVerse, req.EndChap, req.EndVerse, req.StartChap, req.EndChap)
		}
		query += " ORDER BY " + chapterCol + ", " + verseCol
		rows, err := t.db.Query(query, args...)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()
		results := make([]VerseResponse, 0)
		for rows.Next() {
			v := VerseResponse{BookID: book.ID}
			if err := rows.Scan(&v.Chapter, &v.Verse, &v.Text); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			results = append(results, v)
		}
		if err := rows.Err(); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"translation": name, "book": book.LongName, "verses": results})
	})
	return app
}

func getTranslationParam(c *fiber.Ctx) string {
	name := strings.ToLower(c.Query("translation", ""))
	if _, ok := translations[name]; ok {
		return name
	}
	if canonical, ok := translationAliases[name]; ok {
		return canonical
	}
	return defaultTranslation
}
