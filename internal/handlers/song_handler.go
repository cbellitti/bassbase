package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"bassbase/internal/db"
	"bassbase/internal/models"
)

func (a *App) HandleSongList(w http.ResponseWriter, r *http.Request) {
	filter := parseFilterParams(r)

	songs, err := db.ListSongs(r.Context(), a.DB, filter)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	artists, err := db.ListArtists(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	genres, err := db.ListGenres(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.render(w, "songs/list.html", models.SongListPageData{
		Songs:   songs,
		Flash:   flashFromQuery(r),
		Filter:  filter,
		Artists: artists,
		Genres:  genres,
	})
}

func parseFilterParams(r *http.Request) models.FilterParams {
	q := r.URL.Query()
	f := models.FilterParams{
		Difficulty: q.Get("difficulty"),
		SortBy:     q.Get("sort_by"),
		SortDir:    q.Get("sort_dir"),
	}
	f.ArtistID, _ = strconv.Atoi(q.Get("artist_id"))
	f.GenreID, _ = strconv.Atoi(q.Get("genre_id"))
	if v := q.Get("learned"); v == "true" {
		b := true
		f.Learned = &b
	} else if v == "false" {
		b := false
		f.Learned = &b
	}
	if v := q.Get("is_bassbuzz"); v == "true" {
		b := true
		f.IsBassBuzz = &b
	} else if v == "false" {
		b := false
		f.IsBassBuzz = &b
	}
	return f
}

func (a *App) HandleSongNew(w http.ResponseWriter, r *http.Request) {
	artists, err := db.ListArtists(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	genres, err := db.ListGenres(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.render(w, "songs/new.html", models.SongFormPageData{
		Artists: artists,
		Genres:  genres,
		Flash:   flashFromQuery(r),
	})
}

func (a *App) HandleSongCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	song, errors := parseSongForm(r)
	if len(errors) > 0 {
		artists, err := db.ListArtists(r.Context(), a.DB)
		if err != nil {
			a.renderError(w, http.StatusInternalServerError, err.Error())
			return
		}
		genres, err := db.ListGenres(r.Context(), a.DB)
		if err != nil {
			a.renderError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.render(w, "songs/new.html", models.SongFormPageData{
			Song:    song,
			Artists: artists,
			Genres:  genres,
			Errors:  errors,
		})
		return
	}

	created, err := db.CreateSong(r.Context(), a.DB, song)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/songs/"+strconv.Itoa(created.ID)+"?flash="+url.QueryEscape("Song added"), http.StatusSeeOther)
}

func (a *App) HandleSongShow(w http.ResponseWriter, r *http.Request) {
	id, ok := songIDFromURL(r)
	if !ok {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	sr, err := db.GetSong(r.Context(), a.DB, id)
	if err != nil {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	a.render(w, "songs/show.html", models.SongShowPageData{
		Song:  sr,
		Flash: flashFromQuery(r),
	})
}

func (a *App) HandleSongEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := songIDFromURL(r)
	if !ok {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	sr, err := db.GetSong(r.Context(), a.DB, id)
	if err != nil {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	artists, err := db.ListArtists(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	genres, err := db.ListGenres(r.Context(), a.DB)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.render(w, "songs/edit.html", models.SongFormPageData{
		Song:    sr.Song,
		Artists: artists,
		Genres:  genres,
		Flash:   flashFromQuery(r),
	})
}

func (a *App) HandleSongUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := songIDFromURL(r)
	if !ok {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	song, errors := parseSongForm(r)
	song.ID = id

	if len(errors) > 0 {
		artists, err := db.ListArtists(r.Context(), a.DB)
		if err != nil {
			a.renderError(w, http.StatusInternalServerError, err.Error())
			return
		}
		genres, err := db.ListGenres(r.Context(), a.DB)
		if err != nil {
			a.renderError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.render(w, "songs/edit.html", models.SongFormPageData{
			Song:    song,
			Artists: artists,
			Genres:  genres,
			Errors:  errors,
		})
		return
	}

	if err := db.UpdateSong(r.Context(), a.DB, song); err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/songs/"+strconv.Itoa(id)+"?flash="+url.QueryEscape("Song updated"), http.StatusSeeOther)
}

func (a *App) HandleSongDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := songIDFromURL(r)
	if !ok {
		a.renderError(w, http.StatusNotFound, "song not found")
		return
	}
	if err := db.DeleteSong(r.Context(), a.DB, id); err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/songs?flash="+url.QueryEscape("Song deleted"), http.StatusSeeOther)
}

func songIDFromURL(r *http.Request) (int, bool) {
	s := chi.URLParam(r, "id")
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func parseSongForm(r *http.Request) (models.Song, map[string]string) {
	errors := map[string]string{}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		errors["title"] = "Title is required"
	}

	artistID, _ := strconv.Atoi(r.FormValue("artist_id"))
	genreID, _ := strconv.Atoi(r.FormValue("genre_id"))

	song := models.Song{
		Title:         title,
		ArtistID:      artistID,
		GenreID:       genreID,
		Difficulty:    r.FormValue("difficulty"),
		HasMusicScore: r.FormValue("has_music_score") == "on",
		ScorePath:     strings.TrimSpace(r.FormValue("score_path")),
		HasMidiScore:  r.FormValue("has_midi_score") == "on",
		IsBassBuzz:    r.FormValue("is_bassbuzz") == "on",
		Learned:       r.FormValue("learned") == "on",
		DateStarted:   parseDate(r.FormValue("date_started")),
		DateLearned:   parseDate(r.FormValue("date_learned")),
	}
	return song, errors
}

func parseDate(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}
