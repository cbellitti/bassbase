package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"bassbase/internal/db"
	"bassbase/internal/models"
)

func (a *App) HandleArtistNew(w http.ResponseWriter, r *http.Request) {
	a.render(w, "artists/new.html", models.ArtistFormPageData{
		Flash: flashFromQuery(r),
	})
}

func (a *App) HandleArtistCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		a.render(w, "artists/new.html", models.ArtistFormPageData{
			Errors: map[string]string{"name": "Name is required"},
		})
		return
	}

	if _, err := db.CreateArtist(r.Context(), a.DB, name); err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/songs/new?flash="+url.QueryEscape("Artist added: "+name), http.StatusSeeOther)
}
