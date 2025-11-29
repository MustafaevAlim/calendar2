package main

import (
	"context"

	"github.com/rs/zerolog/log"

	"l4.3/internal/app"
)

func main() {

	a, err := app.NewApp(context.Background())
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	if err := a.Run(); err != nil {
		log.Fatal().Msg(err.Error())

	}
}
