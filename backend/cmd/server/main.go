package main

import (
	"log"
	"github.com/TwoKrayyz/krayyzchat/app"
)

func main() {
	if err := app.App(); err != nil {
		log.Fatal(err)
	}
}

/* Implement a better logging system */