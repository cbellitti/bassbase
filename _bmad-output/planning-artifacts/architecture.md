---
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8]
lastStep: 8
status: 'complete'
completedAt: '2026-04-30'
inputDocuments: ['_bmad-output/planning-artifacts/prd.md', '_bmad-output/planning-artifacts/ux-design-specification.md']
workflowType: 'architecture'
project_name: 'bassbase'
user_name: 'Carl'
date: '2026-04-30'
---

# Architecture Decision Document

_This document builds collaboratively through step-by-step discovery. Sections are appended as we work through each architectural decision together._

## Project Context Analysis

### Requirements Overview

**Functional Requirements — 30 FRs across 6 capability areas:**

| Area | FRs | Architectural Implication |
|---|---|---|
| Song CRUD | FR1–FR4 | 4 HTTP handlers (list, create, read, update/delete) |
| Filter & Sort | FR5–FR16 | GET handler with query param parsing; SQL WHERE/ORDER BY builder |
| Artist & Genre (reference data) | FR17–FR20 | 2 additional entity tables; dropdown data loaded on form handlers |
| MuseScore Integration | FR21–FR24 | POST endpoint; `exec.Command` OS-aware file opener |
| CSV Seed Import | FR25–FR27 | Separate CLI binary (`cmd/seed/main.go`); shared DB layer |
| App Shell | FR28–FR30 | HTTP server entry point; route definitions; base template layout |

**Non-Functional Requirements:**

| NFR | Target | Architectural Approach |
|---|---|---|
| Page load | ≤200ms | SQLite on local disk is sub-millisecond; no concern |
| Filter/sort | ≤100ms | Indexed SQLite query; no full table scan at personal catalog scale |
| CSV import | ≤5s for 500 songs | Batch insert in a transaction; single pass |
| Data integrity | No silent loss | Explicit error returns on all DB writes; surface to UI via flash |
| Maintainability | Localized field changes | Thin handler → service → repository layers; templates as separate files |

**Scale & Complexity:**

- **Complexity level:** Low — well-understood CRUD, no external integrations, no auth, no concurrency concerns
- **Primary domain:** Local web app — Go HTTP server + server-rendered HTML
- **Data volume:** Personal catalog scale (~hundreds of songs); SQLite is the correct choice
- **Estimated architectural components:** ~8–10 route handlers, 3 DB entity types, 4 template partials, 1 CLI command, 1 OS-integration helper

### Technical Constraints & Dependencies

- **Language:** Go
- **UI:** Bootstrap 5 via CDN — no build pipeline, no npm
- **Database:** SQLite — single-file, embedded, no separate DB process
- **Rendering:** `html/template` — server-side only; no JS framework
- **OS Integration:** macOS `open` / Linux `xdg-open` — abstracted behind a helper; must not fail silently
- **Deployment:** Local only — `localhost:8080`, single user, no TLS, no auth needed
- **Go SQLite driver:** Must choose between `github.com/mattn/go-sqlite3` (CGO) and `modernc.org/sqlite` (pure Go, no CGO)
- **No dashboard in v1** — explicitly deferred; architecture must not bake in v2 assumptions

### Cross-Cutting Concerns Identified

1. **Error propagation** — all DB writes and the MuseScore launcher must return errors that surface to the user via flash messages; no silent failures
2. **Template data structs** — every page handler assembles a typed `PageData` struct; consistent shape across list/form/detail prevents template bugs
3. **Filter state encoding** — URL query params are the source of truth for filter state; parsing logic must be shared between the handler (applying filters) and template (pre-selecting dropdown values)
4. **Nullable date handling** — `date_started` and `date_learned` are nullable; `sql.NullTime` or `*time.Time` must be handled consistently in model, DB layer, and templates
5. **Progressive disclosure JS** — small JS behaviors co-located with templates; not a shared script file concern at v1 scale

## Starter Template Evaluation

### Primary Technology Domain

**Go local web application** — server-rendered MPA using `html/template`, SQLite, Bootstrap 5. No JS framework, no build pipeline. Stack is fully defined in the PRD and UX spec.

### Starter Options Considered

No third-party scaffold applies — Go's conventions make the directory structure well-understood. The meaningful decisions are the SQLite driver and HTTP router.

**SQLite Driver:**

| Option | Version | CGO | Tradeoff |
|---|---|---|---|
| `modernc.org/sqlite` | v1.50.0 (Apr 2026) | No — pure Go | Slightly slower; works anywhere Go works; no C toolchain required |
| `github.com/mattn/go-sqlite3` | v1.14.16 (Oct 2025) | Yes | Faster; requires C compiler (Xcode on macOS) |

**HTTP Router:**

| Option | Version | Notes |
|---|---|---|
| `net/http` stdlib | built-in | URL param extraction is manual |
| `github.com/go-chi/chi/v5` | v5.2.5 (Feb 2026) | Named URL params via `chi.URLParam`; stdlib-compatible |

### Selected Starter: Go module init + targeted packages

**No scaffold CLI — manual initialization is correct for this stack.**

**Initialization commands:**

```bash
mkdir bassbase && cd bassbase
go mod init bassbase
go get modernc.org/sqlite@v1.50.0
go get github.com/go-chi/chi/v5@v5.2.5
```

**Rationale:**
- `modernc.org/sqlite` — pure Go, no CGO, no Xcode dependency; performance difference is immaterial at personal catalog scale
- `github.com/go-chi/chi/v5` — named URL params needed for `/songs/{id}` and `/songs/{id}/open-score`; lightweight and stdlib-compatible

**Architectural Decisions Established:**

- **Language & Runtime:** Go (stdlib + two external packages)
- **Routing:** chi v5 — named URL params, route groups, stdlib middleware compatibility
- **Database driver:** `modernc.org/sqlite` — pure Go, no CGO required
- **Templating:** `html/template` stdlib
- **Styling:** Bootstrap 5 via CDN — no npm, no bundler
- **Build tooling:** `go build` / `go run` — no Makefile needed for v1
- **Testing:** `go test` stdlib — table-driven tests for handlers and DB layer

**Note:** Project initialization should be the first implementation story.

## Core Architectural Decisions

### Decision Priority Analysis

**Already decided (PRD + UX spec + Step 3):**
- Go language, `html/template`, Bootstrap 5 CDN
- `modernc.org/sqlite` v1.50.0 (pure Go driver)
- `github.com/go-chi/chi/v5` v5.2.5 (routing)
- Local deployment only, single user, no auth

**Critical decisions remaining (resolved below):**
- Schema/migration strategy
- Application struct pattern
- Nullable date representation
- Flash message mechanism
- Template organization
- Filter SQL building approach

**Deferred (post-MVP):**
- Dashboard queries / aggregation layer
- Any v2 fields (notes, URLs, key_signature, bpm)

### Data Architecture

**Schema migration strategy:** Embed `schema.sql` and execute via `CREATE TABLE IF NOT EXISTS` on every app start. No migration tool for v1 — the schema is stable and known. A `runMigrations(db)` helper can be added later if needed.

**DB connection:** Single `*sql.DB` in the `App` struct. Go's `database/sql` manages pooling internally. `db.SetMaxOpenConns(1)` for SQLite (single-user, no concurrent write contention needed).

**Nullable dates:** `*time.Time` (pointer) for `date_started` and `date_learned`. `nil` means NULL; stored as RFC3339 `TEXT` in SQLite. Templates check `{{if .DateLearned}}`.

**Caching:** None — local SQLite is sub-millisecond; no benefit.

### Authentication & Security

No auth required — single-user, localhost-only. No sessions.

Security note: `score_path` must be validated as a non-empty `.mscz` path before passing to `exec.Command` to prevent path injection.

### API & Communication Patterns

**Route structure (chi):**
```
GET  /                        → redirect to /songs
GET  /songs                   → song list (filter/sort query params)
GET  /songs/new               → add song form
POST /songs                   → create song
GET  /songs/{id}              → song detail
GET  /songs/{id}/edit         → edit song form
POST /songs/{id}              → update song
POST /songs/{id}/delete       → delete song
POST /songs/{id}/open-score   → launch MuseScore
GET  /artists                 → artist list
POST /artists                 → create artist
GET  /genres                  → genre list
POST /genres                  → create genre
```

HTML forms only support GET/POST — update and delete use explicit POST routes; no method override middleware needed.

**Error handling standard:** All DB/OS errors propagate as Go `error` returns. Handlers render an error page or set a flash message and redirect. No `panic` in handlers.

**Flash messages:** `?flash=message` redirect query param for success feedback. Inline errors for validation failures (form stays open). Simpler than cookies for a local app.

### Frontend Architecture

**Application struct:**
```go
type App struct {
    db   *sql.DB
    tmpl *template.Template
}
// Handlers are methods on *App: func (a *App) handleSongList(w, r)
```
No global state; all dependencies explicit; easy to test.

**Template organization:**
```
templates/
  layout.html              ← base template (navbar, head, flash slot)
  songs/
    list.html
    new.html
    show.html
    edit.html
  partials/
    filter-bar.html
    sort-th.html
    score-fields.html
```
Templates parsed once at startup. `ExecuteTemplate` called by name per handler.

**Filter SQL building:** Manual `WHERE` clause construction with a `FilterParams` struct. Parameterized `?` placeholders throughout. No query builder library needed for 5 filter fields.

**JS approach:** Inline `<script>` blocks at bottom of relevant templates (~5–10 lines each). No separate `.js` file for v1.

### Infrastructure & Deployment

- **Start:** `go run main.go` or `./bassbase` after `go build`
- **DB file:** `bassbase.db` in working directory
- **Port:** `8080` (hardcoded for v1)
- **CSV seed:** `go run cmd/seed/main.go songs.csv` — separate binary sharing `internal/db`
- No CI/CD, no containers, no cloud

### Decision Impact Analysis

**Implementation sequence:**
1. Project init (`go mod init` + `go get`)
2. DB schema + connection setup (`internal/db`)
3. Artist & Genre CRUD (needed before Song — FK references)
4. Song CRUD (list → create → detail → edit → delete)
5. Filter & sort on song list
6. MuseScore launcher endpoint
7. CSV seed CLI
8. Template partials (filter bar, sort headers, score reveal, flash)

**Cross-component dependencies:**
- Artist and Genre tables must exist before Song CRUD
- `internal/db` package shared by `main.go` and `cmd/seed/main.go`
- `FilterParams` struct used by both the SQL builder and template data struct

## Implementation Patterns & Consistency Rules

### Naming Patterns

**Database naming — `snake_case`, plural tables:**

| Element | Convention | Example |
|---|---|---|
| Table names | `snake_case` plural | `songs`, `artists`, `genres` |
| Column names | `snake_case` | `artist_id`, `date_started`, `has_music_score`, `is_bassbuzz` |
| Primary keys | `id` (not `song_id`) | `id INTEGER PRIMARY KEY` |
| Foreign keys | `{entity}_id` | `artist_id`, `genre_id` |

**Go struct naming — PascalCase, exported:**

```go
type Song struct {
    ID            int
    Title         string
    ArtistID      int
    GenreID       int
    Difficulty    string
    HasMusicScore bool
    ScorePath     string
    HasMidiScore  bool
    IsBassBuzz    bool
    Learned       bool
    DateStarted   *time.Time
    DateLearned   *time.Time
}
type Artist struct { ID int; Name string }
type Genre  struct { ID int; Name string }
```

**Go file naming — `snake_case.go`:**
- Handlers: `song_handler.go`, `artist_handler.go`
- DB queries: `song_repo.go`, `artist_repo.go`, `genre_repo.go`
- Models: `models.go` (single file for all structs)

**Handler function naming — `handle` + Resource + Action:**

```go
func (a *App) handleSongList(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongNew(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongCreate(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongShow(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongEdit(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongUpdate(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongDelete(w http.ResponseWriter, r *http.Request)
func (a *App) handleSongOpenScore(w http.ResponseWriter, r *http.Request)
```

**URL query param naming — `snake_case`:**
- Filter: `artist_id`, `genre_id`, `difficulty`, `learned`, `is_bassbuzz`
- Sort: `sort_by`, `sort_dir` (values: `asc` / `desc`)
- Flash: `flash` (URL-encoded human-readable string)

**Template naming — path/name with `/` separator:**
- Pages: `songs/list`, `songs/new`, `songs/show`, `songs/edit`
- Partials: `partials/filter-bar`, `partials/sort-th`, `partials/score-fields`
- Base: `layout`

### Structure Patterns

**Package layout:**
```
bassbase/
  main.go                    ← server setup, route registration, App init
  go.mod / go.sum
  schema.sql                 ← embedded via go:embed
  internal/
    models/
      models.go              ← Song, Artist, Genre, FilterParams, PageData structs
    db/
      db.go                  ← OpenDB(), RunSchema()
      song_repo.go           ← ListSongs, GetSong, CreateSong, UpdateSong, DeleteSong
      artist_repo.go         ← ListArtists, GetArtist, CreateArtist
      genre_repo.go          ← ListGenres, GetGenre, CreateGenre
    handlers/
      song_handler.go
      artist_handler.go
      genre_handler.go
      score_handler.go       ← handleSongOpenScore
    score/
      launcher.go            ← OpenScore(path string) error — OS-aware exec.Command
  cmd/
    seed/
      main.go                ← CSV import CLI
  templates/
    layout.html
    songs/
      list.html / new.html / show.html / edit.html
    partials/
      filter-bar.html / sort-th.html / score-fields.html
```

Tests: co-located `_test.go` files (Go convention).

### Format Patterns

**Date storage:** `TEXT` column, `"2006-01-02"` format. Parsed with `time.Parse("2006-01-02", s)`.

**Date display in templates:**
- Human-readable: `{{.DateStarted.Format "Jan 2, 2006"}}`
- HTML date input: `{{.DateStarted.Format "2006-01-02"}}`
- Always nil-check: `{{if .DateStarted}}...{{end}}`

**Difficulty values:** Lowercase strings: `"easy"`, `"medium"`, `"difficult"`. Never uppercase, never int enum.

**Boolean display:** `{{if .Learned}}Yes{{else}}No{{end}}` — never "true"/"false" in UI.

**Flash message:** `http.Redirect(w, r, "/songs?flash=Song+saved", http.StatusSeeOther)`

### Process Patterns

**Filter SQL building:**
```go
type FilterParams struct {
    ArtistID   int
    GenreID    int
    Difficulty string
    Learned    *bool
    IsBassBuzz *bool
    SortBy     string
    SortDir    string
}
// Dynamic WHERE: build []string conds + []any args; join with " AND "
// All SQL uses ? placeholders — never fmt.Sprintf with user values
```

**Handler error pattern:**
```go
songs, err := a.db.ListSongs(r.Context(), filter)
if err != nil {
    a.renderError(w, r, http.StatusInternalServerError, err)
    return
}
// Never continue past a non-nil error
```

**Page data struct pattern — one typed struct per page:**
```go
type SongListPageData struct {
    Songs   []models.Song
    Artists []models.Artist
    Genres  []models.Genre
    Filter  models.FilterParams
    Flash   string
}
// Never pass map[string]any to templates
```

### Enforcement Guidelines

**All agents MUST:**
- `snake_case` for DB columns and URL params; `PascalCase` for Go exported identifiers
- `*time.Time` for nullable dates — not `sql.NullTime`
- `?` SQL placeholders — never `fmt.Sprintf` with user input in SQL
- Typed `PageData` structs — never `map[string]any` as template data
- `handle` + Resource + Action naming for all handlers
- Check every `error` return — never silently discard
- All SQL in `internal/db/` repo files — no inline SQL in handlers

**Anti-patterns to avoid:**
- `sql.NullString`, `sql.NullBool` for app fields
- Global `var db *sql.DB` — hold in `App` struct
- `difficulty == "Easy"` — always compare lowercase
- `template.Execute` — always use `ExecuteTemplate` with named templates

## Project Structure & Boundaries

### Complete Project Directory Structure

```
bassbase/
├── main.go                        ← HTTP server, route registration, App struct init (FR28-FR30)
├── go.mod
├── go.sum
├── schema.sql                     ← Embedded via //go:embed; CREATE TABLE IF NOT EXISTS for all 3 tables
├── README.md
├── .gitignore
│
├── internal/
│   ├── models/
│   │   └── models.go              ← Song, Artist, Genre, FilterParams; all PageData structs
│   │
│   ├── db/
│   │   ├── db.go                  ← OpenDB(), RunSchema(), connection setup
│   │   ├── song_repo.go           ← ListSongs, GetSong, CreateSong, UpdateSong, DeleteSong (FR1-FR4, FR5-FR16)
│   │   ├── song_repo_test.go
│   │   ├── artist_repo.go         ← ListArtists, GetArtist, CreateArtist (FR17-FR18)
│   │   ├── artist_repo_test.go
│   │   ├── genre_repo.go          ← ListGenres, GetGenre, CreateGenre (FR19-FR20)
│   │   └── genre_repo_test.go
│   │
│   ├── handlers/
│   │   ├── app.go                 ← App struct, render(), renderError(), parseFlash()
│   │   ├── song_handler.go        ← handleSongList, handleSongNew, handleSongCreate,
│   │   │                            handleSongShow, handleSongEdit, handleSongUpdate,
│   │   │                            handleSongDelete (FR1-FR4, FR5-FR16)
│   │   ├── song_handler_test.go
│   │   ├── artist_handler.go      ← handleArtistList, handleArtistCreate (FR17-FR18)
│   │   ├── genre_handler.go       ← handleGenreList, handleGenreCreate (FR19-FR20)
│   │   └── score_handler.go       ← handleSongOpenScore (FR24)
│   │
│   └── score/
│       ├── launcher.go            ← OpenScore(path string) error; OS-aware exec.Command (FR24)
│       └── launcher_test.go
│
├── cmd/
│   └── seed/
│       └── main.go                ← CSV import CLI; uses internal/db + internal/models (FR25-FR27)
│
└── templates/
    ├── layout.html                ← Base: <html>, navbar, Bootstrap 5 CDN, flash slot, {{block "content"}}
    ├── error.html                 ← Generic error page (500, 404)
    ├── songs/
    │   ├── list.html              ← Song list + inline filter bar + sortable table (FR5-FR16)
    │   ├── new.html               ← Add song form with progressive disclosure (FR1, FR21-FR23)
    │   ├── show.html              ← Song detail + Open Score button (FR4, FR24)
    │   └── edit.html              ← Edit form + delete button + confirmation modal (FR2-FR3, FR21-FR23)
    └── partials/
        ├── filter-bar.html        ← Filter form partial; receives FilterParams (FR5-FR10, FR16)
        ├── sort-th.html           ← Sortable <th> partial; receives field/currentSort/currentDir (FR11-FR14)
        └── score-fields.html      ← Progressive disclosure section; receives Song (FR21-FR23)
```

### Architectural Boundaries

**HTTP Layer (`internal/handlers/`):**
- All HTTP concerns: request parsing, form decoding, response writing, redirects
- Handlers call repo functions from `internal/db/` — never touch `database/sql` directly
- Handlers assemble typed `PageData` structs and call `a.render(w, "template/name", data)`
- No SQL, no `exec.Command` in handlers

**DB Layer (`internal/db/`):**
- All SQL lives here; repo functions: `ListSongs(ctx, FilterParams) ([]Song, error)`
- Accept `context.Context` as first param; return `(T, error)`
- No `http.ResponseWriter`, no request parsing
- Shared by `main.go` server and `cmd/seed/main.go` CLI — zero SQL duplication

**OS Integration (`internal/score/`):**
- All `exec.Command` logic isolated here; returns plain `error`
- `runtime.GOOS` check: `"darwin"` → `open`, `"linux"` → `xdg-open`, else → unsupported error
- No HTTP awareness, no template data

**Template boundary (`templates/`):**
- Templates receive typed `PageData` structs — never `*sql.Rows` or `map[string]any`
- `layout.html` defines `{{block "content" .}}` — page templates override this block
- Partials receive their specific sub-struct: `{{template "partials/filter-bar" .Filter}}`
- JS is inline `<script>` at bottom of templates that need it

### Requirements to Structure Mapping

| FR Category | Files |
|---|---|
| FR1–FR4: Song CRUD | `handlers/song_handler.go`, `db/song_repo.go`, `templates/songs/*.html` |
| FR5–FR16: Filter & Sort | `db/song_repo.go` (ListSongs), `templates/songs/list.html`, `templates/partials/filter-bar.html`, `templates/partials/sort-th.html` |
| FR17–FR18: Artist management | `handlers/artist_handler.go`, `db/artist_repo.go` |
| FR19–FR20: Genre management | `handlers/genre_handler.go`, `db/genre_repo.go` |
| FR21–FR23: Score metadata | `models/models.go` (Song fields), `templates/partials/score-fields.html` |
| FR24: MuseScore launcher | `handlers/score_handler.go`, `score/launcher.go` |
| FR25–FR27: CSV import | `cmd/seed/main.go` |
| FR28–FR30: App shell | `main.go`, `templates/layout.html` |

### Integration Points

**Data flow (every page request):**
```
HTTP Request → chi router → Handler → Repo function → SQLite
                                          ↓
                                   []Model structs
                                          ↓
                                   PageData assembly
                                          ↓
                              template.ExecuteTemplate → HTTP Response
```

**Score launch flow:**
```
POST /songs/{id}/open-score → handleSongOpenScore → GetSong()
  → validate score_path → score.OpenScore(path) → exec.Command
  → redirect /songs/{id}?flash=Score+opened  (or error page)
```

**CSV seed flow:**
```
cmd/seed/main.go → opens songs.csv → db.OpenDB() + RunSchema()
  → per row: CreateArtist (if new), CreateGenre (if new), CreateSong
  → per-row errors logged; processing continues
```

**External integrations:**
- Bootstrap 5: CDN `<link>`/`<script>` in `layout.html` — no local files
- MuseScore Studio: OS file association via `exec.Command` — no API, no socket

## Architecture Validation Results

### Coherence Validation ✅

**Decision Compatibility:**
- `modernc.org/sqlite` v1.50.0 + `go-chi/chi` v5.2.5 + Go `html/template` — no conflicts; all stdlib-compatible
- `*time.Time` nullable dates + SQLite `TEXT` + RFC3339 — coherent end-to-end
- chi route params + `FilterParams` struct + `?`-placeholder SQL — consistent URL-to-DB data flow
- No version incompatibilities

**Pattern Consistency:**
- `snake_case` DB columns ↔ `PascalCase` Go struct fields — consistent and expected
- `handle` + Resource + Action naming ↔ chi route registration — consistent
- Typed `PageData` structs ↔ template field access — no `map[string]any` risks

**Structure Alignment:**
- `internal/db/` SQL boundary ↔ handler-never-touches-sql rule — structure enforces the pattern
- `internal/score/` OS boundary ↔ no `exec.Command` in handlers rule — structure enforces the pattern

### Requirements Coverage Validation ✅

**All 30 FRs covered:**

| FR Range | Coverage |
|---|---|
| FR1–FR4 (Song CRUD) | `song_handler.go` + `song_repo.go` + `templates/songs/` |
| FR5–FR16 (Filter & Sort) | `ListSongs(FilterParams)` + filter bar partial + sort-th partial |
| FR17–FR20 (Artist/Genre) | dedicated handler + repo files for each |
| FR21–FR24 (Score integration) | Song model fields + `score-fields.html` + `launcher.go` |
| FR25–FR27 (CSV import) | `cmd/seed/main.go` + shared `internal/db` |
| FR28–FR30 (App shell) | `main.go` + `layout.html` + chi router |

**NFRs addressed:** ≤200ms loads (SQLite sub-ms), ≤100ms filter (indexed SQL), data integrity (explicit error returns), MuseScore OS compat (`runtime.GOOS` switch), localized field changes (layered architecture).

### Implementation Readiness Validation ✅

All critical decisions documented with verified versions. All files named with purpose and FR mapping. Naming, SQL building, error handling, template data, and flash patterns all specified with code examples.

### Gap Analysis Results

**Critical gaps:** None.

**Minor gaps (non-blocking):**

1. **`SongFormPageData` struct** — Add/Edit form needs Artists/Genres for dropdowns. Define explicitly:
   ```go
   type SongFormPageData struct {
       Song    models.Song
       Artists []models.Artist
       Genres  []models.Genre
       Flash   string
       Errors  map[string]string
   }
   ```

2. **Go template parsing** — Sub-templates use `{{define "content"}}...{{end}}`; layout uses `{{block "content" .}}{{end}}`. All `.html` files must be parsed into a single `*template.Template` at startup via `template.ParseGlob` or sequential `ParseFiles`.

3. **SQLite indexes** — Add to `schema.sql`: indexes on `songs(difficulty)`, `songs(learned)`, `songs(artist_id)` for fast filter queries.

4. **`//go:embed` directive** — `schema.sql` must be embedded with `//go:embed schema.sql` above a `var schemaSQL string` declaration in `internal/db/db.go`.

### Architecture Completeness Checklist

**Requirements Analysis**
- [x] Project context thoroughly analyzed
- [x] Scale and complexity assessed
- [x] Technical constraints identified
- [x] Cross-cutting concerns mapped

**Architectural Decisions**
- [x] Critical decisions documented with versions
- [x] Technology stack fully specified
- [x] Integration patterns defined
- [x] Performance considerations addressed

**Implementation Patterns**
- [x] Naming conventions established
- [x] Structure patterns defined
- [x] Communication patterns specified
- [x] Process patterns documented

**Project Structure**
- [x] Complete directory structure defined
- [x] Component boundaries established
- [x] Integration points mapped
- [x] Requirements to structure mapping complete

### Architecture Readiness Assessment

**Overall Status: READY FOR IMPLEMENTATION**

**Confidence Level:** High — low-complexity project, well-understood patterns, all decisions clear and non-controversial.

**Key Strengths:**
- Zero ambiguity in technology choices — every package named with version
- Layered architecture enforced by package structure, not discipline alone
- All 30 FRs traced to specific files
- Pattern rules concrete with code examples

**Areas for Future Enhancement (v2):**
- Dashboard aggregation queries — no architecture change needed, just new repo functions
- Additional Song fields — localized change by design

### Implementation Handoff

**AI Agent Guidelines:**
- Follow all architectural decisions exactly as documented
- Use implementation patterns consistently across all components
- Respect package boundaries — no SQL in handlers, no HTTP in repos
- Refer to this document for all architectural questions

**First Implementation Priority:**
```bash
mkdir bassbase && cd bassbase
go mod init bassbase
go get modernc.org/sqlite@v1.50.0
go get github.com/go-chi/chi/v5@v5.2.5
```
Then: `schema.sql` → `internal/models/models.go` → `internal/db/` → `internal/handlers/` → `templates/` → `cmd/seed/`
