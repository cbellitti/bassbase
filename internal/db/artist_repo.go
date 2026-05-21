package db

import (
	"context"
	"database/sql"

	"bassbase/internal/models"
)

func ListArtists(ctx context.Context, db *sql.DB) ([]models.Artist, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name FROM artists ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artists []models.Artist
	for rows.Next() {
		var a models.Artist
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return nil, err
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

func CreateArtist(ctx context.Context, db *sql.DB, name string) (models.Artist, error) {
	res, err := db.ExecContext(ctx, `INSERT INTO artists (name) VALUES (?)`, name)
	if err != nil {
		return models.Artist{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.Artist{}, err
	}
	return models.Artist{ID: int(id), Name: name}, nil
}
