package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	appdb "bassbase/internal/db"
	"bassbase/internal/handlers"
)

//go:embed schema.sql
var schemaSQL string

func main() {
	database, err := appdb.OpenDB("bassbase.db")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := appdb.RunSchema(database, schemaSQL); err != nil {
		log.Fatalf("run schema: %v", err)
	}

	funcMap := template.FuncMap{
		"formatDate": func(t *time.Time) string {
			if t == nil {
				return "—"
			}
			return t.Format("Jan 2, 2006")
		},
		"isoDate": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("2006-01-02")
		},
		// ptrBoolStr converts *bool to "true", "false", or "" (nil).
		"ptrBoolStr": func(b *bool) string {
			if b == nil {
				return ""
			}
			if *b {
				return "true"
			}
			return "false"
		},
	}

	tmpl := template.New("").Funcs(funcMap)
	for _, pattern := range []string{
		"templates/*.html",
		"templates/songs/*.html",
		"templates/artists/*.html",
		"templates/genres/*.html",
	} {
		template.Must(tmpl.ParseGlob(pattern))
	}

	app := &handlers.App{
		DB:   database,
		Tmpl: tmpl,
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/songs", http.StatusFound)
	})

	r.Get("/songs", app.HandleSongList)
	r.Get("/songs/new", app.HandleSongNew)
	r.Post("/songs", app.HandleSongCreate)
	r.Get("/songs/{id}", app.HandleSongShow)
	r.Get("/songs/{id}/edit", app.HandleSongEdit)
	r.Post("/songs/{id}", app.HandleSongUpdate)
	r.Post("/songs/{id}/delete", app.HandleSongDelete)
	r.Post("/songs/{id}/open-score", app.HandleSongOpenScore)

	r.Get("/artists/new", app.HandleArtistNew)
	r.Post("/artists", app.HandleArtistCreate)

	r.Get("/genres/new", app.HandleGenreNew)
	r.Post("/genres", app.HandleGenreCreate)

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
