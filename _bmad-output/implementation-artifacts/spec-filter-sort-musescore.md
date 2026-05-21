---
title: 'Filter/Sort + MuseScore Launcher'
type: 'feature'
created: '2026-05-01'
status: 'done'
baseline_commit: 'NO_VCS'
context: []
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** The song list shows all songs with no way to narrow by difficulty, learned status, BassBuzz membership, artist, or genre — and there is no way to open a score in MuseScore Studio from the UI.

**Approach:** Add a GET-form filter bar + sort column headers to the song list (state in URL), add a `FilterParams` struct driving a dynamic WHERE query, and add a `POST /songs/{id}/open-score` endpoint that launches the score file via the OS-native open command.

## Boundaries & Constraints

**Always:**
- Filter state lives entirely in GET query params — no session, no cookie
- Sort column and direction must be allowlisted before interpolating into SQL — never fmt.Sprintf with user-supplied sort values
- `FilterParams` struct in `internal/models/models.go` (shared between DB layer and handlers)
- `ListSongs` signature changes to `ListSongs(ctx, db, FilterParams) ([]SongRow, error)` — update the one call site in `HandleSongList`
- MuseScore launcher uses `open` on macOS and `xdg-open` on Linux; unsupported OS returns a user-facing error
- `internal/score/launcher.go` — OS logic isolated here; `HandleSongOpenScore` in `internal/handlers/score_handler.go`
- All existing routes and handler signatures remain unchanged

**Ask First:**
- Any change to the Song data model or existing DB migrations
- If the score path is missing/empty — ask whether to show the button at all vs. return an error

**Never:**
- Server-side pagination (catalog is personal-scale)
- JavaScript-driven filter UI (plain GET form is spec'd)
- MuseScore launcher on Windows (out of scope per architecture)

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| Filter by difficulty | GET /songs?difficulty=easy | Only easy songs returned | — |
| Multi-filter | GET /songs?difficulty=easy&learned=true | Songs matching both conditions | — |
| Filter by artist | GET /songs?artist_id=3 | Songs for that artist only | — |
| Sort by title desc | GET /songs?sort_by=title&sort_dir=desc | Songs in reverse alpha order | — |
| Clear filters | GET /songs (no params) | Full unfiltered list | — |
| Open score (valid path) | POST /songs/{id}/open-score, score_path set | OS opens file; redirect back with flash | — |
| Open score (empty path) | POST /songs/{id}/open-score, score_path="" | Redirect back with error flash | No crash |
| Open score (song not found) | POST /songs/{id}/open-score, bad id | 404 | — |
| Unknown sort_by value | GET /songs?sort_by=injected | Fallback to default sort (title asc) | No SQL injection |

</frozen-after-approval>

## Code Map

- `internal/models/models.go` — add FilterParams struct; update SongListPageData
- `internal/db/song_repo.go` — update ListSongs to accept FilterParams; dynamic WHERE builder
- `internal/handlers/song_handler.go` — HandleSongList parses filter from query, passes to ListSongs
- `internal/handlers/score_handler.go` — new file: HandleSongOpenScore
- `internal/score/launcher.go` — new file: Open(path) OS-dispatch
- `main.go` — register POST /songs/{id}/open-score route
- `templates/songs/list.html` — add filter bar (GET form) + sortable column headers
- `templates/songs/show.html` — add "Open Score" button when ScorePath non-empty

## Tasks & Acceptance

**Execution:**
- [x] `internal/models/models.go` — add `FilterParams`; update `SongListPageData` with Filter/Artists/Genres
- [x] `internal/db/song_repo.go` — `ListSongs(ctx, db, FilterParams)`; dynamic WHERE builder; allowlisted sort
- [x] `internal/handlers/song_handler.go` — `HandleSongList` + `parseFilterParams`; load Artists/Genres for filter bar
- [x] `internal/score/launcher.go` — `Open(path string) error`: OS dispatch via `runtime.GOOS`; non-blocking `Start()`
- [x] `internal/handlers/score_handler.go` — `HandleSongOpenScore`: fetch song, call `score.Open`, redirect with flash
- [x] `main.go` — register `POST /songs/{id}/open-score`; add `ptrBoolStr` template func
- [x] `templates/songs/list.html` — filter bar (GET form with difficulty/learned/bassbuzz/artist/genre selects + sort dropdowns); "Clear" link
- [x] `templates/songs/show.html` — "Open Score" button visible only when `ScorePath` non-empty

**Acceptance Criteria:**
- Given songs with varying difficulties exist, when GET /songs?difficulty=medium is requested, then only medium songs appear in the table
- Given filters are active, when the "Clear" link is clicked, then GET /songs returns the full unfiltered list
- Given sort_by=title&sort_dir=desc, when the list renders, then songs are in reverse alphabetical order
- Given ?sort_by=malicious_input, when the list renders, then the query uses the default sort and no SQL error occurs
- Given a song has a non-empty score_path, when the "Open Score" button is submitted, then the OS receives the open command and the page redirects with a flash
- Given a song has an empty score_path, when POST /songs/{id}/open-score fires, then the page redirects with an error flash (no crash, no 500)
- Given filter params are set and the user clicks Edit on a song, when they return to /songs, then the list reverts to unfiltered (no filter state preservation across navigation — acceptable)

## Design Notes

**Dynamic WHERE pattern:**
```go
var conds []string
var args  []any
if f.Difficulty != "" {
    conds = append(conds, "s.difficulty = ?")
    args = append(args, f.Difficulty)
}
// ... repeat for each filter
query := songJoinQuery
if len(conds) > 0 {
    query += " WHERE " + strings.Join(conds, " AND ")
}
query += " ORDER BY " + safeCol + " " + safeDir
```

**Sort allowlist:**
```go
var allowedSort = map[string]string{
    "title": "s.title", "difficulty": "s.difficulty",
    "date_learned": "s.date_learned", "artist_name": "a.name",
}
safeCol, ok := allowedSort[f.SortBy]
if !ok { safeCol = "s.title" }
```

**Filter bar `learned` param:** HTML select with values `""` (any), `"true"`, `"false"`. Parse in handler: `"true"` → `*bool(true)`, `"false"` → `*bool(false)`, `""` → nil.

## Verification

**Commands:**
- `go build ./...` — expected: zero errors
- `go vet ./...` — expected: zero warnings

**Manual checks:**
- GET /songs?difficulty=easy — only easy songs shown; filter bar shows "easy" selected
- GET /songs?sort_by=title&sort_dir=desc — songs in reverse alpha order
- GET /songs?sort_by=DROP+TABLE — list loads normally, default sort applied
- Show page for song with score_path set — "Open Score" button visible
- Show page for song with empty score_path — "Open Score" button absent

## Suggested Review Order

**Entry point — filter query builder**

- `ListSongs` dynamic WHERE builder; allowlisted sort; `boolToInt` patch for SQLite bool args
  [`song_repo.go:57`](../../internal/db/song_repo.go#L57)

**Filter parameter parsing**

- `parseFilterParams`: `*bool` parsing for learned/is_bassbuzz; strconv for artist/genre IDs
  [`song_handler.go:43`](../../internal/handlers/song_handler.go#L43)

- `HandleSongList`: loads Artists + Genres for filter bar dropdowns alongside song results
  [`song_handler.go:16`](../../internal/handlers/song_handler.go#L16)

**MuseScore launcher**

- OS dispatch; `Start()` + `go Wait()` goroutine to reap child without blocking request
  [`launcher.go:1`](../../internal/score/launcher.go#L1)

- `HandleSongOpenScore`: fetch song, call `score.Open`, redirect with flash on error
  [`score_handler.go:1`](../../internal/handlers/score_handler.go#L1)

**Templates**

- Filter bar: `ptrBoolStr` usage for `*bool` selects; sort dropdowns; "Clear" link
  [`list.html:1`](../../templates/songs/list.html#L1)

- "Open Score" button conditional on `ScorePath`
  [`show.html:17`](../../templates/songs/show.html#L17)

**Supporting types**

- `FilterParams` struct; updated `SongListPageData` with Filter/Artists/Genres
  [`models.go:37`](../../internal/models/models.go#L37)

- `ptrBoolStr` template function registration
  [`main.go:37`](../../main.go#L37)
