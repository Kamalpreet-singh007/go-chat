package main

import (
	"log"

	"github.com/Kamalpreet-singh007/go-chat/internals/app"
)

func main() {
	config, err := app.LoadConfig()
	if err != nil {
		log.Fatalf("could not load config: %s", err)
	}
	err = app.Run(config)
	if err != nil {
		log.Fatalf("could not run app: %s", err)
	}

}
