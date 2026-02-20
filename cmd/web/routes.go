package main

import (
	"net/http"

	"github.com/justinas/alice"
	"github.com/michaelgov-ctrl/bored_search/ui"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	dynamic := alice.New(noSurf)

	mux.Handle("GET /static/", http.FileServerFS(ui.Files))

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /search", dynamic.ThenFunc(app.manager.ServeWS))

	// meme endpoint
	mux.HandleFunc("/teapot", app.teapot)

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)

	return standard.Then(mux)
}
