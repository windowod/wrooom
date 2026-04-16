package main

import (
	"log"

	"wroooom/game"
)

func main() {
	if err := game.Run(); err != nil {
		log.Fatal(err)
	}
}
