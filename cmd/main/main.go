package main

import (
	"log"

	"github.com/michaelzhan1/image-server/internal/server"
)

func main() {
	server := server.New(8080)
	if err := server.Start(); err != nil {
		log.Fatal(err)
		return
	}
}
