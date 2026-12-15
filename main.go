package main

import (
	"log"

	"github.com/Kamalpreet-singh007/go-chat/internals/app"
)

func main() {
	err := app.Run()
	if err != nil {
		log.Fatalf("could not run app: %s", err)
	}

}
