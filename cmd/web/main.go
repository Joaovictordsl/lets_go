package main

import (
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"snippetbox/internal/models"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type application struct {
	logger   *slog.Logger
	snippets *models.SnippetModel
}

func main() {

	port := flag.String("port", ":4000", "escreva a porta a expor")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	db, err := sql.Open("pgx", "postgres://localhost:5432/snippetbox")

	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
		return
	}

	err = db.Ping()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
		return
	}

	defer db.Close()

	logger.Info("conectado ao banco")

	app := &application{
		logger:   logger,
		snippets: &models.SnippetModel{DB: db},
	}

	logger.Info("Iniciando server", "port", *port)
	err = http.ListenAndServe(*port, app.routes())
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
