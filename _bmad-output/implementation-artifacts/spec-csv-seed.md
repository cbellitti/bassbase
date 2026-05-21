---
title: 'CSV Seed Import Command'
type: 'feature'
created: '2026-05-05'
status: 'done'
baseline_commit: 'NO_VCS'
context: []
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** There is no way to bulk-load an existing song catalog into bassbase — setup from scratch requires adding songs one at a time through the UI.

**Approach:** Add a standalone CLI command (`go run cmd/seed/main.go songs.csv`) that reads a CSV file, looks up or creates artists and genres by name, inserts each song, reports per-row errors without stopping, and exits with a non-zero code if any rows failed.

## Boundaries & Constraints

**Always:**
- Reuse `internal/db` and `internal/models` packages — no duplicate DB logic
- Use the same `bassbase.db` file as the main app (path relative to CWD)
- Artist and genre dedup via an in-memory `map[string]int` (name → ID) to avoid repeated DB queries during bulk import; populate the map from existing DB rows before processing
- Use `INSERT OR IGNORE` + `SELECT id WHERE name=?` for artist/genre upsert to handle race conditions gracefully
- Per-row validation: title non-empty is the only hard-required field; all others are optional
- Boolean CSV values: accept `true`/`false`, `1`/`0`, `yes`/`no` (case-insensitive); anything else → validation error for that row
- Date CSV values: accept `2006-01-02` only; anything else → validation error for that row
- Print each row error to stderr with row number and reason; continue processing remaining rows
- Print summary line: `Imported N songs (E errors)` to stdout
- Exit code 0 if E == 0, exit code 1 if E > 0

**Ask First:**
- Any change to the DB file path (currently hardcoded `bassbase.db`)
- Any change to the CSV column names or format

**Never:**
- Truncate or delete existing songs before import
- Silently skip rows with errors — always report them
- Create duplicate songs (no unique constraint on songs; the seed command inserts regardless — duplicates are the operator's responsibility)

## CSV Format

Required header row. Column names (case-insensitive):

| Column | Required | Notes |
|--------|----------|-------|
| title | yes | Non-empty string |
| artist | no | Looked up or created by name |
| genre | no | Looked up or created by name |
| difficulty | no | `easy`, `medium`, `difficult`, or empty |
| has_music_score | no | bool |
| score_path | no | string |
| has_midi_score | no | bool |
| is_bassbuzz | no | bool |
| learned | no | bool |
| date_started | no | `2006-01-02` or empty |
| date_learned | no | `2006-01-02` or empty |

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| Valid CSV | All rows valid | All songs inserted; exit 0 | — |
| Missing title | Row with empty title | Row skipped; error printed; exit 1 | Continue to next row |
| Unknown artist | Artist not in DB | Artist created; song inserted | — |
| Duplicate artist name | Same artist in two rows | Created once (map cache); both songs linked | — |
| Bad bool | `has_music_score=maybe` | Row error reported; row skipped | Continue |
| Bad date | `date_started=05/01/2026` | Row error reported; row skipped | Continue |
| Missing CSV column | Header missing `title` | Fatal: print error and exit 1 immediately | No rows processed |
| File not found | Bad path arg | Fatal: print error and exit 1 | — |
| No args | `go run cmd/seed/main.go` | Fatal: print usage and exit 1 | — |

</frozen-after-approval>

## Code Map

- `cmd/seed/main.go` — new file: full CLI entrypoint
- `internal/db/db.go` — OpenDB + RunSchema (reused, no changes)
- `internal/db/artist_repo.go` — ListArtists, CreateArtist (reused, no changes)
- `internal/db/genre_repo.go` — ListGenres, CreateGenre (reused, no changes)
- `internal/db/song_repo.go` — CreateSong (reused, no changes)
- `internal/models/models.go` — Song struct (reused, no changes)

## Tasks & Acceptance

**Execution:**
- [x] `cmd/seed/main.go` — implement full seed command:
  - Validate args: require exactly 1 positional arg (CSV path); print usage + exit 1 otherwise
  - `appdb.OpenDB("bassbase.db")` + `appdb.RunSchema(db, schemaSQL)` using `//go:embed ../../schema.sql`
  - Open CSV file; read header row; build column-index map; validate required column `title` present — fatal if missing
  - Pre-load existing artists and genres into `map[string]int` (name → ID) to seed the dedup cache
  - For each data row: validate title non-empty; parse artist/genre names (look up cache → `INSERT OR IGNORE` + SELECT if cache miss); parse difficulty (allow empty string); parse bool fields with `parseBool`; parse date fields with `parseDate`; collect per-row errors; on any error print `row N: <reason>` to stderr and skip row; otherwise call `db.CreateSong`
  - After all rows: print `Imported N songs (E errors)` to stdout; exit 1 if E > 0
- [x] `cmd/seed/main.go` — `parseBool(s string) (bool, error)`: accepts `true`/`1`/`yes` → true, `false`/`0`/`no` → false, empty → false (no error), anything else → error
- [x] `cmd/seed/main.go` — `parseDate(s string) (*time.Time, error)`: empty → nil (no error), `2006-01-02` → `*time.Time`, anything else → error
- [x] `cmd/seed/main.go` — artist/genre upsert: `INSERT OR IGNORE INTO artists (name) VALUES (?)` then `SELECT id FROM artists WHERE name = ?`; store result in cache; reuse `internal/db` connection

**Acceptance Criteria:**
- Given a valid 40-row CSV, when `go run cmd/seed/main.go songs.csv` runs, then all 40 songs are in the DB and `Imported 40 songs (0 errors)` is printed
- Given a CSV where 2 rows have empty titles and 38 are valid, when the command runs, then 38 songs are inserted, 2 errors are printed to stderr with row numbers, and exit code is 1
- Given a CSV where "Jaco Pastorius" appears as artist on 5 songs, when the command runs, then exactly one artist row is created and all 5 songs reference it
- Given no arguments, when the command runs, then usage is printed and exit code is 1
- Given a CSV with `has_music_score=maybe`, when that row is processed, then the row is skipped with an error message and other rows still import

## Design Notes

**`//go:embed` path:** `cmd/seed/main.go` is two levels below project root; embed schema.sql as `../../schema.sql` won't work. Options: (a) copy schema.sql into `cmd/seed/` (maintenance burden), (b) read `schema.sql` from disk at runtime with `os.ReadFile`, (c) expose a `SchemaSQL` exported var from `internal/db`. Use option (c): add `var SchemaSQL string` to `internal/db/db.go` initialized from the embed, and export it so `cmd/seed/main.go` can call `RunSchema(db, db.SchemaSQL)`.

**Artist/genre upsert pattern:**
```go
func upsertArtist(ctx, db, cache, name) (int, error) {
    if id, ok := cache[name]; ok { return id, nil }
    db.ExecContext(ctx, `INSERT OR IGNORE INTO artists (name) VALUES (?)`, name)
    var id int
    db.QueryRowContext(ctx, `SELECT id FROM artists WHERE name = ?`, name).Scan(&id)
    cache[name] = id
    return id, nil
}
```

## Verification

**Commands:**
- `go build ./cmd/seed/` — expected: zero errors
- `go vet ./cmd/seed/` — expected: zero warnings
- `go run cmd/seed/main.go` — expected: usage printed, exit code 1
- Create a 3-row CSV and run `go run cmd/seed/main.go test.csv` — expected: `Imported 3 songs (0 errors)`

## Suggested Review Order

**Entry point — arg validation and schema bootstrap**

- Arg check, `os.ReadFile("schema.sql")`, `OpenDB` + `RunSchema`
  [`main.go:18`](../../cmd/seed/main.go#L18)

**CSV parsing and column index**

- Header read, `colIdx` map, required-column guard; `get()` closure for safe column access
  [`main.go:46`](../../cmd/seed/main.go#L46)

**Artist/genre dedup cache**

- `buildArtistCache` / `buildGenreCache`: propagate DB errors; seed the `map[string]int` from existing rows
  [`main.go:179`](../../cmd/seed/main.go#L179)

- `resolveRef`: cache lookup → `INSERT OR IGNORE` → `SELECT id`; stores result back in cache
  [`main.go:197`](../../cmd/seed/main.go#L197)

**Per-row processing loop**

- Title validation, `resolveRef` calls, `parseBool` × 4, `parseDate` × 2, `CreateSong`; per-row stderr + `continue`
  [`main.go:80`](../../cmd/seed/main.go#L80)

**Helpers**

- `parseBool`: accepts true/false/1/0/yes/no case-insensitive; anything else → error
  [`main.go:224`](../../cmd/seed/main.go#L224)

- `parseDate`: empty → nil; `2006-01-02` → `*time.Time`; anything else → error
  [`main.go:235`](../../cmd/seed/main.go#L235)
