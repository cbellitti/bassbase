package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	"bassbase/internal/models"
)

type App struct {
	DB   *sql.DB
	Tmpl *template.Template
}

func (a *App) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.Tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (a *App) renderError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := a.Tmpl.ExecuteTemplate(w, "error.html", models.ErrorPageData{Code: code, Message: msg}); err != nil {
		log.Printf("error template: %v", err)
		http.Error(w, msg, code)
	}
}

func flashFromQuery(r *http.Request) string {
	return r.URL.Query().Get("flash")
}
