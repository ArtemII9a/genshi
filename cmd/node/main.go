package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/ArtemII9a/genshi/internal/routes"
	"github.com/ArtemII9a/genshi/pkg/utils"
)

func main() {
	// TODO: write type Config struct to handle all variables from .env
	// TODO: find a library/libraries to connect postgresql
	// TODO: connect postgresql

	err := godotenv.Load()
	utils.HandleFatal("Could not load .env: ", err)

	addr := os.Getenv("NODE_ADDR")
	server := &http.Server{
		Addr:    addr,
		Handler: routes.New(),
	}

	log.Printf("Node starting on http://localhost%v", addr)

	err = server.ListenAndServe()
	utils.HandleFatal("Failed to start the node: ", err)
}
