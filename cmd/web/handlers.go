package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("id")

	num, err := strconv.Atoi(code)

	if err != nil || num <= 0 {
		http.NotFound(w, r)
		return
	}

	snippet, err := app.snippets.GetByID(num)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {

			http.NotFound(w, r)
			return

		}
		app.serverError(w, r, err)
		return
	}

	ts, err := template.ParseFiles("./ui/html/pages/view.tmpl")
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	err = ts.Execute(w, snippet)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Crie aqui o snippet:")
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	id, err := app.snippets.Insert("titlehere", "queryworking", 7)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.logger.Info("id", "id", id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	fmt.Fprintf(w, `{"id":%d}`, id)
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	ts, err := template.ParseFiles("./ui/html/pages/home.tmpl")
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	err = ts.Execute(w, nil)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	recentSnippets, err := app.snippets.GetRecent()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {

			http.NotFound(w, r)
			return

		}
		app.serverError(w, r, err)
		return

	}

	fmt.Fprintf(w, "%+v", recentSnippets)
}

func (app *application) teaPot(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(418)
	fmt.Fprintf(w, "hey, im a tea pot")
}
