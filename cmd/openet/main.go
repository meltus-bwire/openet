package main

import (
	"log"

	"github.com/meltus-bwire/openet/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
