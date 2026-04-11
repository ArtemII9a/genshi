package handlers

import (
	"encoding/json"
	"net/http"
	"time"
)

func GetServerTime(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(time.Now())
}
