package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

//go:embed data/verse-of-the-day.json
var dailyData []byte

//go:embed data/english-to-hebrew.json
var versificationData []byte

type dailyReference struct {
	Book       string   `json:"book"`
	Chapter    int      `json:"chapter"`
	Verse      int      `json:"verse"`
	EndVerse   int      `json:"endVerse,omitempty"`
	Categories []string `json:"categories"`
	AddedIn    *int     `json:"addedIn,omitempty"`
	RemovedIn  *int     `json:"removedIn,omitempty"`
}
type dailyHoliday struct {
	ID    string   `json:"id"`
	Month int      `json:"month"`
	Day   int      `json:"day"`
	Dates []string `json:"dates"`
}
type dailyDataset struct {
	Verses   []dailyReference `json:"verses"`
	Holidays []dailyHoliday   `json:"holidays"`
}
type mappedVerse struct {
	Chapter int    `json:"chapter"`
	Verse   int    `json:"verse"`
	Part    string `json:"part"`
}
type dailyPassage struct {
	Translation string          `json:"translation"`
	Book        string          `json:"book"`
	Verses      []VerseResponse `json:"verses"`
}

var dailyOnce sync.Once
var dailyCollection dailyDataset
var hebrewMapping map[string]*mappedVerse
var dailyLoadErr error
var errPassageUnavailable = errors.New("passage unavailable")

func loadDailyData() error {
	dailyOnce.Do(func() {
		if err := json.Unmarshal(dailyData, &dailyCollection); err != nil {
			dailyLoadErr = err
			return
		}
		if err := json.Unmarshal(versificationData, &hebrewMapping); err != nil {
			dailyLoadErr = err
			return
		}
		if len(dailyCollection.Verses) == 0 || len(dailyCollection.Holidays) == 0 || len(hebrewMapping) == 0 {
			dailyLoadErr = fmt.Errorf("daily verse data is empty")
		}
	})
	return dailyLoadErr
}

// dailyHash implements HelloAO's FNV-1a and fmix32 ordering.
func dailyHash(s string) uint32 {
	hash := uint32(0x811c9dc5)
	for i := 0; i < len(s); i++ {
		hash ^= uint32(s[i])
		hash *= 0x01000193
	}
	hash ^= hash >> 16
	hash *= 0x85ebca6b
	hash ^= hash >> 13
	hash *= 0xc2b2ae35
	hash ^= hash >> 16
	return hash
}

func selectDailyVerse(data dailyDataset, date time.Time) (dailyReference, error) {
	year := date.Year()
	inUse := make([]dailyReference, 0, len(data.Verses))
	for _, v := range data.Verses {
		if (v.AddedIn == nil || *v.AddedIn <= year) && (v.RemovedIn == nil || year < *v.RemovedIn) {
			inUse = append(inUse, v)
		}
	}
	holidayIDs := make(map[string]bool, len(data.Holidays))
	dateStr := date.Format("2006-01-02")
	var holiday *dailyHoliday
	for i := range data.Holidays {
		h := &data.Holidays[i]
		holidayIDs[h.ID] = true
		match := h.Month == int(date.Month()) && h.Day == date.Day()
		for _, d := range h.Dates {
			if d == dateStr {
				match = true
				break
			}
		}
		if match && holiday == nil {
			holiday = h
		}
	}
	candidates := make([]dailyReference, 0)
	prefix := "|" + strconv.Itoa(year)
	position := date.YearDay() - 1
	if holiday != nil {
		for _, v := range inUse {
			if containsCategory(v.Categories, holiday.ID) {
				candidates = append(candidates, v)
			}
		}
		if len(candidates) > 0 {
			prefix = "|" + holiday.ID
			if holiday.Dates == nil {
				position = year
			} else {
				k, before := 0, 0
				yearPrefix := fmt.Sprintf("%04d-", year)
				for _, d := range holiday.Dates {
					if strings.HasPrefix(d, yearPrefix) {
						k++
						if d < dateStr {
							before++
						}
					}
				}
				position = year*k + before
			}
		}
	}
	if len(candidates) == 0 {
		for _, v := range inUse {
			holidayVerse := false
			for _, category := range v.Categories {
				if holidayIDs[category] {
					holidayVerse = true
					break
				}
			}
			if !holidayVerse {
				candidates = append(candidates, v)
			}
		}
	}
	if len(candidates) == 0 {
		return dailyReference{}, fmt.Errorf("no daily verse for date")
	}
	key := func(v dailyReference) string { return fmt.Sprintf("%s|%s %d:%d", prefix, v.Book, v.Chapter, v.Verse) }
	sort.Slice(candidates, func(i, j int) bool {
		a, b := key(candidates[i]), key(candidates[j])
		x, y := dailyHash(a), dailyHash(b)
		if x != y {
			return x < y
		}
		return a < b
	})
	return candidates[position%len(candidates)], nil
}
func containsCategory(categories []string, name string) bool {
	for _, category := range categories {
		if category == name {
			return true
		}
	}
	return false
}

// The bundled French Louis Segond uses the Hebrew numbering for these books
// and chapters; its remaining selected passages use the English numbering.
func usesHebrewNumbering(key, book string, chapter int) (bool, error) {
	switch strings.ToLower(key) {
	case "wlc":
		return true, nil
	case "bsb", "slt", "sbl":
		return false, nil
	case "lsg":
		return book == "PSA" || (book == "ISA" && (chapter == 9 || chapter == 64)) || (book == "JON" && chapter == 2) || (book == "MIC" && chapter == 5), nil
	default:
		return false, fmt.Errorf("versification is not configured for translation %s", key)
	}
}

func readDailyPassage(name string, t *translation, ref dailyReference) (dailyPassage, error) {
	passage := dailyPassage{Translation: name, Verses: make([]VerseResponse, 0)}
	short, ok := t.aliases[strings.ToLower(ref.Book)]
	if !ok {
		return passage, fmt.Errorf("%w: book %s is not available in translation %s", errPassageUnavailable, ref.Book, name)
	}
	book, ok := t.books[short]
	if !ok {
		return passage, fmt.Errorf("%w: book %s is not available in translation %s", errPassageUnavailable, ref.Book, name)
	}
	passage.Book = book.LongName
	end := ref.EndVerse
	if end == 0 {
		end = ref.Verse
	}
	seen := make(map[[2]int]bool)
	for v := ref.Verse; v <= end; v++ {
		chapter, verse := ref.Chapter, v
		hebrew, err := usesHebrewNumbering(t.info.Key, ref.Book, chapter)
		if err != nil {
			return passage, fmt.Errorf("%w: %v", errPassageUnavailable, err)
		}
		if hebrew {
			key := fmt.Sprintf("%s %d:%d", ref.Book, chapter, verse)
			if mapped, exists := hebrewMapping[key]; exists {
				if mapped == nil || mapped.Part != "" {
					return passage, fmt.Errorf("%w: no complete verse mapping for %s", errPassageUnavailable, key)
				}
				chapter, verse = mapped.Chapter, mapped.Verse
			}
		}
		coord := [2]int{chapter, verse}
		if seen[coord] {
			continue
		}
		seen[coord] = true
		result := VerseResponse{BookID: book.ID}
		err = t.db.QueryRow(`SELECT CAST(chapter AS INTEGER), CAST(startVerse AS INTEGER), verseText FROM verses WHERE book = ? AND CAST(chapter AS INTEGER) = ? AND CAST(startVerse AS INTEGER) = ?`, book.Code, chapter, verse).Scan(&result.Chapter, &result.Verse, &result.Text)
		if errors.Is(err, sql.ErrNoRows) {
			return passage, fmt.Errorf("%w: verse %s %d:%d is not available in translation %s", errPassageUnavailable, book.Code, chapter, verse, name)
		}
		if err != nil {
			return passage, err
		}
		passage.Verses = append(passage.Verses, result)
	}
	return passage, nil
}

func dailyVerseHandler(c *fiber.Ctx) error {
	if err := loadDailyData(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Cannot load daily verse dataset"})
	}
	now := time.Now().UTC()
	if zone := c.Query("timezone"); zone != "" {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid timezone"})
		}
		now = now.In(loc)
	}
	date := now
	if raw := c.Query("date"); raw != "" {
		var err error
		date, err = time.Parse("2006-01-02", raw)
		if err != nil || len(raw) != 10 || date.Year() < 1 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid date, expected YYYY-MM-DD"})
		}
	}
	requested := strings.ToLower(c.Query("translation"))
	name := getTranslationParam(c)
	if requested != "" {
		if _, exists := translations[requested]; !exists {
			if _, exists = translationAliases[requested]; !exists {
				return c.Status(404).JSON(fiber.Map{"error": "Translation not found: " + requested})
			}
		}
	}
	original := false
	if raw := c.Query("original"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid original parameter"})
		}
		original = value
	}
	ref, err := selectDailyVerse(dailyCollection, date)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	passage, err := readDailyPassage(name, translations[name], ref)
	if err != nil {
		status := fiber.StatusInternalServerError
		if errors.Is(err, errPassageUnavailable) {
			status = fiber.StatusNotFound
		}
		return c.Status(status).JSON(fiber.Map{"error": err.Error(), "date": date.Format("2006-01-02"), "reference": ref})
	}
	result := fiber.Map{"date": date.Format("2006-01-02"), "reference": ref, "passage": passage}
	if original {
		book := translations[name].books[translations[name].aliases[strings.ToLower(ref.Book)]]
		key := "sbl"
		if strings.EqualFold(book.Testament, "ot") {
			key = "wlc"
		}
		originalName, ok := translationAliases[key]
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "Original language translation not available: " + key, "reference": ref})
		}
		value, err := readDailyPassage(originalName, translations[originalName], ref)
		if err != nil {
			status := fiber.StatusInternalServerError
			if errors.Is(err, errPassageUnavailable) {
				status = fiber.StatusNotFound
			}
			return c.Status(status).JSON(fiber.Map{"error": err.Error(), "reference": ref})
		}
		result["original"] = value
	}
	return c.JSON(result)
}
