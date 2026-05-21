package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"bassbase/internal/db"
	"bassbase/internal/models"
)

func (a *App) HandleGenreNew(w http.ResponseWriter, r *http.Request) {
	a.render(w, "genres/new.html", models.GenreFormPageData{
		Flash: flashFromQuery(r),
	})
}

func (a *App) HandleGenreCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		a.render(w, "genres/new.html", models.GenreFormPageData{
			Errors: map[string]string{"name": "Name is required"},
		})
		return
	}

	if _, err := db.CreateGenre(r.Context(), a.DB, name); err != nil {
		a.renderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/songs/new?flash="+url.QueryEscape("Genre added: "+name), http.StatusSeeOther)
}
