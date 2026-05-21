# Deferred Work

## From spec-song-catalog-mvp

### render() partial-write on template error
**File:** `internal/handlers/app.go` — `render()`  
`html/template` starts writing to `http.ResponseWriter` immediately. If a template errors mid-execution, the 200 status and partial HTML are already sent; the fallback `http.Error` is silently ignored. Fix: render to `bytes.Buffer` first, only write to `w` on success.

### UpdateSong silent no-op on stale ID
**File:** `internal/handlers/song_handler.go` — `HandleSongUpdate`  
`UPDATE ... WHERE id=?` silently affects 0 rows if the song was deleted between edit-page load and form submit. The handler still redirects with a "Song updated" flash, then `HandleSongShow` returns 404. Fix: check `sql.Result.RowsAffected()` after update and return 404 if 0.

## From spec-filter-sort-musescore

### nil slice from ListSongs when no rows match
**File:** `internal/db/song_repo.go` — `ListSongs`  
Returns `nil` instead of `[]SongRow{}` on zero results. Templates handle this fine (range over nil = zero iterations), but any future JSON serialization would emit `null`. Fix: initialize `songs := []models.SongRow{}`.

### Open Score always reports success when file is missing
**File:** `internal/score/launcher.go` — `Open`  
`cmd.Start()` only errors on process launch failure, not on "file not found" exit codes. If the `.mscz` file was moved or deleted, the user gets a success flash. Fix: add `os.Stat(path)` check before launching, or switch to `cmd.Run()` (blocking) and report the exit error.

## From spec-csv-seed

### CSV BOM stripping
**File:** `cmd/seed/main.go`  
If the input CSV starts with a UTF-8 BOM (`\xEF\xBB\xBF`), the first header column name is corrupted (e.g. `"\xEF\xBB\xBFtitle"` instead of `"title"`), causing the required-column check to fatal-exit. Fix: read and discard the first 3 bytes before creating the CSV reader if they match the UTF-8 BOM signature.

---

### Silent date parse on malformed stored data
**File:** `internal/db/song_repo.go` — `scanSongRow`  
If a date column contains a non-`2006-01-02` value (e.g. manually inserted SQL), the parse error is silently swallowed and the field renders blank. Low risk for app-managed data. Fix: log the parse error at minimum; consider returning an error.
