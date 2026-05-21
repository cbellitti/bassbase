package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	appdb "bassbase/internal/db"
	"bassbase/internal/models"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: seed <csv-file>")
		fmt.Fprintln(os.Stderr, "Run from the project root directory.")
		os.Exit(1)
	}

	schemaBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		log.Fatalf("read schema.sql (run from project root): %v", err)
	}

	db, err := appdb.OpenDB("bassbase.db")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := appdb.RunSchema(db, string(schemaBytes)); err != nil {
		log.Fatalf("run schema: %v", err)
	}

	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("open csv: %v", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		log.Fatalf("read csv header: %v", err)
	}
	colIdx := make(map[string]int)
	for i, h := range header {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	if _, ok := colIdx["title"]; !ok {
		fmt.Fprintln(os.Stderr, "CSV missing required column: title")
		os.Exit(1)
	}

	ctx := context.Background()
	artistCache, err := buildArtistCache(ctx, db)
	if err != nil {
		log.Fatalf("load artists: %v", err)
	}
	genreCache, err := buildGenreCache(ctx, db)
	if err != nil {
		log.Fatalf("load genres: %v", err)
	}

	get := func(record []string, col string) string {
		if i, ok := colIdx[col]; ok && i < len(record) {
			return strings.TrimSpace(record[i])
		}
		return ""
	}

	imported, errCount, rowNum := 0, 0, 1
	for {
		record, err := r.Read()
		rowNum++
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: %v\n", rowNum, err)
			errCount++
			continue
		}

		title := get(record, "title")
		if title == "" {
			fmt.Fprintf(os.Stderr, "row %d: title is required\n", rowNum)
			errCount++
			continue
		}

		artistID, err := resolveRef(ctx, db, artistCache, get(record, "artist"), "artist")
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: %v\n", rowNum, err)
			errCount++
			continue
		}

		genreID, err := resolveRef(ctx, db, genreCache, get(record, "genre"), "genre")
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: %v\n", rowNum, err)
			errCount++
			continue
		}

		hasMusicScore, err := parseBool(get(record, "has_music_score"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: has_music_score: %v\n", rowNum, err)
			errCount++
			continue
		}
		hasMidiScore, err := parseBool(get(record, "has_midi_score"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: has_midi_score: %v\n", rowNum, err)
			errCount++
			continue
		}
		isBassBuzz, err := parseBool(get(record, "is_bassbuzz"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: is_bassbuzz: %v\n", rowNum, err)
			errCount++
			continue
		}
		learned, err := parseBool(get(record, "learned"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: learned: %v\n", rowNum, err)
			errCount++
			continue
		}
		dateStarted, err := parseDate(get(record, "date_started"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: date_started: %v\n", rowNum, err)
			errCount++
			continue
		}
		dateLearned, err := parseDate(get(record, "date_learned"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "row %d: date_learned: %v\n", rowNum, err)
			errCount++
			continue
		}

		song := models.Song{
			Title:         title,
			ArtistID:      artistID,
			GenreID:       genreID,
			Difficulty:    get(record, "difficulty"),
			HasMusicScore: hasMusicScore,
			ScorePath:     get(record, "score_path"),
			HasMidiScore:  hasMidiScore,
			IsBassBuzz:    isBassBuzz,
			Learned:       learned,
			DateStarted:   dateStarted,
			DateLearned:   dateLearned,
		}
		if _, err := appdb.CreateSong(ctx, db, song); err != nil {
			fmt.Fprintf(os.Stderr, "row %d: insert: %v\n", rowNum, err)
			errCount++
			continue
		}
		imported++
	}

	fmt.Printf("Imported %d songs (%d errors)\n", imported, errCount)
	if errCount > 0 {
		os.Exit(1)
	}
}

func buildArtistCache(ctx context.Context, db *sql.DB) (map[string]int, error) {
	cache := make(map[string]int)
	artists, err := appdb.ListArtists(ctx, db)
	if err != nil {
		return nil, err
	}
	for _, a := range artists {
		cache[a.Name] = a.ID
	}
	return cache, nil
}

func buildGenreCache(ctx context.Context, db *sql.DB) (map[string]int, error) {
	cache := make(map[string]int)
	genres, err := appdb.ListGenres(ctx, db)
	if err != nil {
		return nil, err
	}
	for _, g := range genres {
		cache[g.Name] = g.ID
	}
	return cache, nil
}

// resolveRef looks up or creates an artist or genre by name. Returns 0 for empty names.
func resolveRef(ctx context.Context, db *sql.DB, cache map[string]int, name, kind string) (int, error) {
	if name == "" {
		return 0, nil
	}
	if id, ok := cache[name]; ok {
		return id, nil
	}
	var insertSQL, selectSQL string
	if kind == "artist" {
		insertSQL = `INSERT OR IGNORE INTO artists (name) VALUES (?)`
		selectSQL = `SELECT id FROM artists WHERE name = ?`
	} else {
		insertSQL = `INSERT OR IGNORE INTO genres (name) VALUES (?)`
		selectSQL = `SELECT id FROM genres WHERE name = ?`
	}
	if _, err := db.ExecContext(ctx, insertSQL, name); err != nil {
		return 0, fmt.Errorf("%s %q: %v", kind, name, err)
	}
	var id int
	if err := db.QueryRowContext(ctx, selectSQL, name).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s %q: %v", kind, name, err)
	}
	cache[name] = id
	return id, nil
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "", "false", "0", "no":
		return false, nil
	case "true", "1", "yes":
		return true, nil
	default:
		return false, fmt.Errorf("invalid boolean %q — use true/false/1/0/yes/no", s)
	}
}

func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, fmt.Errorf("invalid date %q — use YYYY-MM-DD", s)
	}
	return &t, nil
}
