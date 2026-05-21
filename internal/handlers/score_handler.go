package handlers

import (
	"net/http"
	"net/url"
	"strconv"

	"bassbase/internal/db"
	"bassbase/internal/score"
)

func (a *App) HandleSongOpenScore(w http.ResponseWriter, r *http.Request) {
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
	redirectBase := "/songs/" + strconv.Itoa(id)
	if err := score.Open(sr.ScorePath); err != nil {
		http.Redirect(w, r, redirectBase+"?flash="+url.QueryEscape("Could not open score: "+err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, redirectBase+"?flash="+url.QueryEscape("Score opened in MuseScore"), http.StatusSeeOther)
}
