package db

import (
	"context"
	"database/sql"

	"bassbase/internal/models"
)

func ListGenres(ctx context.Context, db *sql.DB) ([]models.Genre, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name FROM genres ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []models.Genre
	for rows.Next() {
		var g models.Genre
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

func CreateGenre(ctx context.Context, db *sql.DB, name string) (models.Genre, error) {
	res, err := db.ExecContext(ctx, `INSERT INTO genres (name) VALUES (?)`, name)
	if err != nil {
		return models.Genre{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.Genre{}, err
	}
	return models.Genre{ID: int(id), Name: name}, nil
}
