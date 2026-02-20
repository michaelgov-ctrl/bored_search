package main

import (
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/michaelgov-ctrl/bored_search/ui"
	"github.com/michaelgov-ctrl/bored_search/ws"
)

type config struct {
	addr string
}

// this is for fun so I'll have a property for one template
// if i want to have a property for one template.
type application struct {
	config   config
	logger   *slog.Logger
	manager  *ws.Manager
	homePage *template.Template
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	man, err := ws.NewManager(logger)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	ts, err := template.ParseFS(ui.Files, "html/pages/home.tmpl.html")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := &application{
		config:   config{addr: ":4040"},
		logger:   logger,
		manager:  man,
		homePage: ts,
	}

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      app.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Info("starting server", "addr", app.config.addr)

	if err := srv.ListenAndServe(); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
