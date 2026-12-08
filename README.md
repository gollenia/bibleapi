# Bible API

Small Go API for serving Bible content from one or more SQLite databases.

The service:

- loads every supported SQLite database in `./db` at startup
- exposes translation and book metadata
- exposes a chapter/verse schema
- returns verses for single verses, chapters, and verse ranges

The HTTP server runs on port `8080`.

## Project Layout

- `main.go` defines the Fiber routes
- `storage.go` loads SQLite files from `./db` and builds in-memory caches
- `parser.go` parses verse requests such as `jhn/3:16-18`
- `db/` contains translation databases such as `sch_esword.db`

## Requirements

- Go 1.26.3+
- at least one SQLite database in `./db`

The app automatically treats each database filename as a translation key. For example, `db/sch_esword.db` becomes `translation=sch_esword`.

## Run Locally

Install dependencies:

```bash
make setup
```

Start the API:

```bash
make run
```

Or run it directly:

```bash
go run .
```

Build a binary:

```bash
make build
```

## Run With Docker

The image includes the `*_esword.db` databases present in the build context. Start the API with Docker Compose:

```bash
docker compose up -d
```

The image is published to GitHub Container Registry as
`ghcr.io/gollenia/bibleapi:latest`. For a specific release, use its version tag
instead of `latest` in `docker-compose.yml`.

To build and run the image locally:

```bash
docker build -t bibleapi .
docker run --rm -p 8080:8080 bibleapi
```

## Translation Selection

Use the `translation` query parameter to select a database:

```text
GET /books?translation=sch_esword
```

If `translation` is omitted or unknown, the API uses `sch_esword` when available;
otherwise it uses the first translation in alphabetical order.

## API Endpoints

### `GET /translations`

Lists the available translations and their display information from each database's
`info` table. `key` may also be used as the `translation` query parameter; the
original filename-based `translation` value remains supported. `font` and `license`
are `null` when the database has no value.

```json
{
  "translations": [
    {
      "translation": "wlc_esword",
      "key": "wlc",
      "name": "Westminster-Leningrad Codex",
      "license": "Public Domain",
      "lang": "hb",
      "font": "hebrew",
      "direction": "rtl"
    }
  ]
}
```

`font` is an application-defined alias, not a font file or a CSS font-family name.
The current `lang` values `gr` and `hb` are database identifiers, not BCP 47 codes.

### `GET /books`

Returns the list of books for a translation.

Example:

```bash
curl "http://localhost:8080/books?translation=sch_esword"
```

Response shape:

```json
{
  "translation": "sch_esword",
  "books": [
    {
      "code": "JHN",
      "id": 500,
      "short_name": "johannes",
      "long_name": "Johannes",
      "section": "gospel",
      "order": 4300,
      "chapters": 21,
      "testament": "nt",
      "number": 43
    }
  ]
}
```

### `GET /schema`

Returns chapter-to-verse counts for each book, sorted by canonical order.

Example:

```bash
curl "http://localhost:8080/schema?translation=sch_esword"
```

Response shape:

```json
{
  "translation": "sch_esword",
  "schema": [
    {
      "id": "genesis",
      "name": "Genesis",
      "order": 100,
      "verses": {
        "1": 31,
        "2": 25
      }
    }
  ]
}
```

### `GET /verses/*`

Returns verse text for a book reference.

Supported formats:

- `/verses/jhn/3` for a full chapter
- `/verses/jhn/3:16` for a single verse
- `/verses/jhn/3:16-18` for a range in one chapter
- `/verses/jhn/3:16-4:3` for a range across chapters

Examples:

```bash
curl "http://localhost:8080/verses/jhn/3?translation=sch_esword"
```

```bash
curl "http://localhost:8080/verses/jhn/3:16?translation=sch_esword"
```

```bash
curl "http://localhost:8080/verses/jhn/3:16-18?translation=sch_esword"
```

```bash
curl "http://localhost:8080/verses/jhn/3:16-4:3?translation=sch_esword"
```

Response shape:

```json
{
  "translation": "sch_esword",
  "book": "Johannes",
  "verses": [
    {
      "book_id": 500,
      "chapter": 3,
      "verse": 16,
      "text": "Denn Gott hat die Welt so geliebt, ...",
      "linebreak": 0
    }
  ]
}
```

## Error Behavior

- invalid verse path returns `400`
- unknown book returns `404`
- database/query failures return `500`

## Notes

- Book identifiers in verse URLs accept the `short_name` and book `code`, case-insensitively.
- Supported database extensions are `.db`, `.sqlite`, and `.sqlite3`.
- The API will not start if no valid SQLite database is found in `./db`.

## VPL databases

Each translation database must have a `verses` table containing `book`,
`chapter`, `startVerse`, `endVerse`, and `verseText`, and a `books` table
containing `id`, `code`, `short_name`, `long_name`, `section`, `order`,
`testament`, and `number`. Each database also needs an `info` table with exactly
one row containing `key`, `name`, `license`, `lang`, `font`, and `direction`. Book metadata is read from the database, and
`/books` and `/schema` only include books for which verses exist.

Chapter and verse counts are computed at startup; a count is not necessarily
the largest verse number when the translation omits verses. The `short_name`
and the book `code` can both be used in verse URLs.

For a new database without book metadata, `books.sql` can add the common German
book names and categories for the books it contains:

```bash
sqlite3 -bail db/example.db < books.sql
```

Existing book rows are preserved. The database files and their texts retain
their respective source and licence requirements.

See [BIBLE_SOURCES.md](BIBLE_SOURCES.md) for the sources, attribution and licenses of the bundled Bible texts.
