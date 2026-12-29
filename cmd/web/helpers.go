package main

import "net/http"

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {

	app.logger.Error(err.Error(), "uri", r.URL.Path)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)

}
