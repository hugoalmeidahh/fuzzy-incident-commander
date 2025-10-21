package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	_ "incident-commander/docs"
)






func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Msg("Starting Incident Commander...")

	app, err := NewApp()
	if err != nil {
		log.Fatal().
			Err(err).
			Msg("Failed to initialize application")
	}

	server := NewServer(app)
	if err := server.Start(); err != nil {
		log.Fatal().
			Err(err).
			Msg("Failed to start server")
	}
}
