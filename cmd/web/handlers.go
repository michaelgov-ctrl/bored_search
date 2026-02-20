package main

import (
	"net/http"
)

func (app *application) teapot(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusTeapot)
	w.Write([]byte("i'm a teapot..."))
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if err := app.homePage.Execute(w, nil); err != nil {
		app.serverError(w, r, err)
	}
}
