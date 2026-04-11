package routes

import (
	"net/http"

	"github.com/ArtemII9a/genshi/internal/handlers"
)

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/time", handlers.GetServerTime)
	return mux
}
