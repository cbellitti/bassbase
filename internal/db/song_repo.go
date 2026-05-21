package db

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"bassbase/internal/models"
)

const songJoinQuery = `
SELECT s.id, s.title, s.artist_id, s.genre_id, s.difficulty,
       s.has_music_score, s.score_path, s.has_midi_score, s.is_bassbuzz,
       s.learned, s.date_started, s.date_learned,
       COALESCE(a.name, ''), COALESCE(g.name, '')
FROM songs s
LEFT JOIN artists a ON a.id = s.artist_id
LEFT JOIN genres  g ON g.id = s.genre_id`

func scanSongRow(row interface {
	Scan(...any) error
}) (models.SongRow, error) {
	var sr models.SongRow
	var artistID, genreID sql.NullInt64
	var dateStarted, dateLearned sql.NullString
	err := row.Scan(
		&sr.ID, &sr.Title, &artistID, &genreID, &sr.Difficulty,
		&sr.HasMusicScore, &sr.ScorePath, &sr.HasMidiScore, &sr.IsBassBuzz,
		&sr.Learned, &dateStarted, &dateLearned,
		&sr.ArtistName, &sr.GenreName,
	)
	if artistID.Valid {
		sr.ArtistID = int(artistID.Int64)
	}
	if genreID.Valid {
		sr.GenreID = int(genreID.Int64)
	}
	if err != nil {
		return sr, err
	}
	if dateStarted.Valid && dateStarted.String != "" {
		t, err := time.Parse("2006-01-02", dateStarted.String)
		if err == nil {
			sr.DateStarted = &t
		}
	}
	if dateLearned.Valid && dateLearned.String != "" {
		t, err := time.Parse("2006-01-02", dateLearned.String)
		if err == nil {
			sr.DateLearned = &t
		}
	}
	return sr, nil
}

var allowedSortCols = map[string]string{
	"title":        "s.title",
	"difficulty":   "s.difficulty",
	"date_learned": "s.date_learned",
	"artist_name":  "a.name",
}

func ListSongs(ctx context.Context, db *sql.DB, f models.FilterParams) ([]models.SongRow, error) {
	var conds []string
	var args []any

	if f.Difficulty != "" {
		conds = append(conds, "s.difficulty = ?")
		args = append(args, f.Difficulty)
	}
	if f.Learned != nil {
		conds = append(conds, "s.learned = ?")
		args = append(args, boolToInt(*f.Learned))
	}
	if f.IsBassBuzz != nil {
		conds = append(conds, "s.is_bassbuzz = ?")
		args = append(args, boolToInt(*f.IsBassBuzz))
	}
	if f.ArtistID > 0 {
		conds = append(conds, "s.artist_id = ?")
		args = append(args, f.ArtistID)
	}
	if f.GenreID > 0 {
		conds = append(conds, "s.genre_id = ?")
		args = append(args, f.GenreID)
	}

	query := songJoinQuery
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}

	safeCol, ok := allowedSortCols[f.SortBy]
	if !ok {
		safeCol = "s.title"
	}
	safeDir := "ASC"
	if strings.EqualFold(f.SortDir, "desc") {
		safeDir = "DESC"
	}
	query += " ORDER BY " + safeCol + " " + safeDir

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var songs []models.SongRow
	for rows.Next() {
		sr, err := scanSongRow(rows)
		if err != nil {
			return nil, err
		}
		songs = append(songs, sr)
	}
	return songs, rows.Err()
}

func GetSong(ctx context.Context, db *sql.DB, id int) (models.SongRow, error) {
	row := db.QueryRowContext(ctx, songJoinQuery+` WHERE s.id = ?`, id)
	return scanSongRow(row)
}

func nullDate(t *time.Time) sql.NullString {
	if t == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: t.Format("2006-01-02"), Valid: true}
}

func CreateSong(ctx context.Context, db *sql.DB, s models.Song) (models.Song, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO songs (title, artist_id, genre_id, difficulty, has_music_score, score_path,
		 has_midi_score, is_bassbuzz, learned, date_started, date_learned)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.Title, nullInt(s.ArtistID), nullInt(s.GenreID), s.Difficulty,
		s.HasMusicScore, s.ScorePath, s.HasMidiScore, s.IsBassBuzz, s.Learned,
		nullDate(s.DateStarted), nullDate(s.DateLearned),
	)
	if err != nil {
		return s, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return s, err
	}
	s.ID = int(id)
	return s, nil
}

func UpdateSong(ctx context.Context, db *sql.DB, s models.Song) error {
	_, err := db.ExecContext(ctx,
		`UPDATE songs SET title=?, artist_id=?, genre_id=?, difficulty=?,
		 has_music_score=?, score_path=?, has_midi_score=?, is_bassbuzz=?,
		 learned=?, date_started=?, date_learned=?
		 WHERE id=?`,
		s.Title, nullInt(s.ArtistID), nullInt(s.GenreID), s.Difficulty,
		s.HasMusicScore, s.ScorePath, s.HasMidiScore, s.IsBassBuzz, s.Learned,
		nullDate(s.DateStarted), nullDate(s.DateLearned), s.ID,
	)
	return err
}

func DeleteSong(ctx context.Context, db *sql.DB, id int) error {
	_, err := db.ExecContext(ctx, `DELETE FROM songs WHERE id = ?`, id)
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullInt(v int) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(v), Valid: true}
}
