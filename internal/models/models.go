package models

import "time"

type Artist struct {
	ID   int
	Name string
}

type Genre struct {
	ID   int
	Name string
}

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

// SongRow is used in list and detail queries — includes joined artist/genre names.
type SongRow struct {
	Song
	ArtistName string
	GenreName  string
}

type FilterParams struct {
	Difficulty string
	Learned    *bool
	IsBassBuzz *bool
	ArtistID   int
	GenreID    int
	SortBy     string
	SortDir    string
}

type SongListPageData struct {
	Songs   []SongRow
	Flash   string
	Filter  FilterParams
	Artists []Artist
	Genres  []Genre
}

type SongFormPageData struct {
	Song    Song
	Artists []Artist
	Genres  []Genre
	Flash   string
	Errors  map[string]string
}

type SongShowPageData struct {
	Song  SongRow
	Flash string
}

type ErrorPageData struct {
	Code    int
	Message string
}

type ArtistFormPageData struct {
	Flash  string
	Errors map[string]string
}

type GenreFormPageData struct {
	Flash  string
	Errors map[string]string
}
