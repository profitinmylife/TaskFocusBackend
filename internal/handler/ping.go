package handler

import (
	"net/http"
)

// Ping отвечает на GET /ping
func Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))
}
