---
title: 'Song Catalog MVP — Foundation + CRUD + List'
type: 'feature'
created: '2026-04-30'
status: 'done'
baseline_commit: 'NO_VCS'
context: []
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** bassbase has a `go.mod` but no application code — there is no way to run the app, store songs, or see a song list.

**Approach:** Scaffold the full Go foundation (DB layer, HTTP server, chi routes, templates), implement all Song CRUD handlers, and render a working Song List page with Bootstrap 5 — giving a runnable, usable app from `go run main.go`.

## Boundaries & Constraints

**Always:**
- Use `modernc.org/sqlite` v1.50.0 (pure Go, no CGO)
- Use `github.com/go-chi/chi/v5` v5.2.5 for routing
- App struct holds `*sql.DB` and `*template.Template`; handlers are methods on App
- All template data must use typed PageData structs — never `map[string]any`
- Use `*time.Time` for nullable dates (DateStarted, DateLearned)
- SQL must use `?` placeholders — never fmt.Sprintf with user input
- Flash messages via redirect with `?flash=` query param — no cookies
- `//go:embed schema.sql` in `internal/db/db.go`
- Bootstrap 5 via CDN in layout.html

**Ask First:**
- Any schema change that adds or removes columns from the v1 Song model
- Any deviation from the directory structure or handler naming in the architecture doc

**Never:**
- Filter/sort on the song list (deferred to next spec)
- MuseScore launcher endpoint (deferred)
- CSV seed command (deferred)
- Progressive disclosure JS for score fields (deferred — render all fields unconditionally for now)

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| List (empty) | GET /songs, no rows | list.html with empty-state message | — |
| List (populated) | GET /songs, songs exist | Table rows: title, artist, genre, difficulty badge, learned | — |
| Add valid | POST /songs, all required fields | Insert row; redirect /songs?flash=Song+added | — |
| Add invalid | POST /songs, title="" | Re-render new.html 422 with title error; form values preserved | Errors map passed to template |
| Show | GET /songs/{id} | show.html with all 11 fields | 404 if not found |
| Edit valid | POST /songs/{id}, valid fields | Update row; redirect /songs/{id}?flash=Song+updated | — |
| Edit bad ID | GET /songs/xyz/edit | 404 error page | — |
| Delete | POST /songs/{id}/delete | Delete row; redirect /songs?flash=Song+deleted | — |

</frozen-after-approval>

## Code Map

- `go.mod` / `go.sum` — module file; add modernc.org/sqlite + chi deps
- `schema.sql` — DDL: artists, genres, songs tables
- `internal/models/models.go` — Song, Artist, Genre structs; all PageData types
- `internal/db/db.go` — OpenDB(), RunSchema(); `//go:embed schema.sql`
- `internal/db/artist_repo.go` — ListArtists(), CreateArtist()
- `internal/db/genre_repo.go` — ListGenres(), CreateGenre()
- `internal/db/song_repo.go` — ListSongs(), GetSong(), CreateSong(), UpdateSong(), DeleteSong()
- `internal/handlers/app.go` — App struct; render(), renderError(), flashFromQuery()
- `internal/handlers/song_handler.go` — all 7 song handlers
- `internal/handlers/artist_handler.go` — handleArtistNew (GET), handleArtistCreate (POST)
- `internal/handlers/genre_handler.go` — handleGenreNew (GET), handleGenreCreate (POST)
- `main.go` — init DB, parse templates, wire chi routes, serve :8080
- `templates/layout.html` — Bootstrap 5.3 CDN, navbar, flash alert, content block
- `templates/error.html` — error code + message
- `templates/songs/list.html` — sortable table stub; title links to show; Actions: Edit
- `templates/songs/new.html` — two-column form; all 11 v1 fields; artist/genre selects
- `templates/songs/show.html` — read-only detail; Edit + Delete buttons
- `templates/songs/edit.html` — same form as new.html; values pre-populated
- `templates/artists/new.html` — single name field; submit redirects back to /songs/new
- `templates/genres/new.html` — single name field; submit redirects back to /songs/new

## Tasks & Acceptance

**Execution:**
- [x] `go.mod` — run `go get modernc.org/sqlite@v1.50.0 github.com/go-chi/chi/v5@v5.2.5` to add deps
- [x] `schema.sql` — `CREATE TABLE IF NOT EXISTS artists (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE)`, same for genres; songs table with all 11 v1 columns; indexes on songs(artist_id), songs(learned), songs(difficulty)
- [x] `internal/models/models.go` — Song, Artist, Genre, SongRow, SongListPageData, SongFormPageData, SongShowPageData, ErrorPageData, ArtistFormPageData, GenreFormPageData
- [x] `internal/db/db.go` — OpenDB(path) opens/creates SQLite file with WAL mode + FK pragma; RunSchema(db, schema string) applies DDL
- [x] `internal/db/artist_repo.go` — ListArtists(ctx) ([]models.Artist, error); CreateArtist(ctx, name) (models.Artist, error)
- [x] `internal/db/genre_repo.go` — ListGenres(ctx) ([]models.Genre, error); CreateGenre(ctx, name) (models.Genre, error)
- [x] `internal/db/song_repo.go` — ListSongs(ctx) ([]models.SongRow, error) via LEFT JOIN; GetSong, CreateSong, UpdateSong, DeleteSong
- [x] `internal/handlers/app.go` — App{DB, Tmpl}; render, renderError, flashFromQuery
- [x] `internal/handlers/song_handler.go` — all 7 handlers; title validation; 422 on errors; redirect with flash on success
- [x] `internal/handlers/artist_handler.go` — HandleArtistNew + HandleArtistCreate
- [x] `internal/handlers/genre_handler.go` — HandleGenreNew + HandleGenreCreate
- [x] `main.go` — //go:embed schema.sql; OpenDB, RunSchema, parse templates per subdir, chi routes, serve :8080
- [x] `templates/layout.html` — defines html-head, html-foot, flash partials (Bootstrap 5.3 CDN)
- [x] `templates/error.html` — {{define "error.html"}} showing error code + message
- [x] `templates/songs/list.html` — Bootstrap table; difficulty badges; empty state
- [x] `templates/songs/new.html` + `edit.html` — two-column Bootstrap form; all 11 fields; artist/genre selects; isoDate for date inputs
- [x] `templates/songs/show.html` — dl/dt/dd layout; all fields; Edit + Delete buttons
- [x] `templates/artists/new.html` + `templates/genres/new.html` — minimal one-field forms

**Acceptance Criteria:**
- Given the repo is fresh with no DB file, when `go run main.go` runs, then the server prints "Listening on :8080", creates bassbase.db, and does not exit
- Given the server is running, when GET /songs is requested, then the song list page renders with empty state
- Given a valid form is submitted to POST /songs, when the handler runs, then the song is stored and GET /songs shows it with a flash message
- Given title is blank, when POST /songs fires, then new.html re-renders at status 422 with a visible title error and all other form values preserved
- Given a song ID exists, when GET /songs/{id} is requested, then show.html renders all 11 fields
- Given a song exists, when POST /songs/{id}/delete fires, then the song is removed and /songs shows a deletion flash
- Given a non-numeric or missing song ID, when any /songs/{id} route is hit, then a 404 error page renders

## Design Notes

**Template parsing in Go:** `html/template` `ParseGlob` does not support `**` recursive patterns. Parse subdirectories explicitly:
```go
tmpl := template.New("").Funcs(funcMap)
for _, pattern := range []string{"templates/*.html", "templates/songs/*.html", "templates/artists/*.html", "templates/genres/*.html"} {
    template.Must(tmpl.ParseGlob(pattern))
}
```

**Date storage:** Store dates as ISO-8601 TEXT in SQLite (`2006-01-02`). Scan into `*time.Time` using `time.Parse("2006-01-02", s)`.

**SongRow:** Define in models.go as a struct embedding Song plus `ArtistName string` and `GenreName string` — populated by the JOIN query so templates never issue per-row queries.

## Verification

**Commands:**
- `go build ./...` — expected: zero errors
- `go vet ./...` — expected: zero warnings
- `go run main.go` — expected: "Listening on :8080" printed, process stays alive

**Manual checks:**
- GET /songs renders (empty state) — no 500 errors in terminal
- Add song via /songs/new — appears in list with flash
- Click song title — show.html with all fields
- Edit song — form pre-populated; save shows flash
- Delete song — removed from list; flash shown
- GET /songs/999 — 404 error page (not a 500 panic)

## Suggested Review Order

**Entry point — HTTP wiring**

- App struct, template parsing per-subdir, chi route registration
  [`main.go:20`](../../main.go#L20)

**Data model**

- Song, Artist, Genre structs; all typed PageData structs (no map[string]any)
  [`models.go:15`](../../internal/models/models.go#L15)

**Schema and DB layer**

- DDL: songs table with nullable FK refs, indexes on learned/difficulty/artist_id
  [`schema.sql:11`](../../schema.sql#L11)

- OpenDB: WAL mode + FK pragma enabled; RunSchema applies embedded DDL
  [`db.go:9`](../../internal/db/db.go#L9)

- scanSongRow: NULL-safe scan for artist_id/genre_id (patch from review); date scan
  [`song_repo.go:20`](../../internal/db/song_repo.go#L20)

- ListSongs/GetSong LEFT JOIN query; CreateSong/UpdateSong NULL FK handling
  [`song_repo.go:56`](../../internal/db/song_repo.go#L56)

**Handler layer**

- render/renderError helpers; flash from query param (no cookies)
  [`app.go:17`](../../internal/handlers/app.go#L17)

- HandleSongList + HandleSongNew entry points
  [`song_handler.go:16`](../../internal/handlers/song_handler.go#L16)

- HandleSongCreate: validation, 422 re-render, redirect with flash
  [`song_handler.go:46`](../../internal/handlers/song_handler.go#L46)

- parseSongForm: checkbox→bool, date parse, title validation
  [`song_handler.go:192`](../../internal/handlers/song_handler.go#L192)

- HandleSongUpdate/Delete/Edit
  [`song_handler.go:128`](../../internal/handlers/song_handler.go#L128)

**Templates**

- Shared partials: html-head, flash alert, html-foot (avoids Go template block conflicts)
  [`layout.html:1`](../../templates/layout.html#L1)

- Song list: difficulty badges, empty state, row actions
  [`list.html:1`](../../templates/songs/list.html#L1)

- Add/Edit form: two-column layout, all 11 fields, isoDate for date inputs
  [`new.html:1`](../../templates/songs/new.html#L1)

- Detail view: dl/dt/dd, inline Delete form with confirm
  [`show.html:1`](../../templates/songs/show.html#L1)
