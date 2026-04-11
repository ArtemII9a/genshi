package main

import (
	"log"
	"net/http"

	"github.com/ArtemII9a/genshi/internal/routes"
)

func main() {
	// TODO: load the addr from env
	addr := ":5757"
	server := &http.Server{
		Addr:    addr,
		Handler: routes.New(),
	}

	log.Printf("Node starting on http://localhost%v", addr)

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal("Failed to start the node: ", err)
	}
}
