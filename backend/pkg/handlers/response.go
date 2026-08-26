// Package handlers implements HTTP handlers for followers, profiles,
// posts, and comments.
package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON encodes body as JSON with the given status code. A nil body
// writes only the status code (e.g. for 204 No Content).
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("handlers: failed to encode response: %v", err)
	}
}

// httpError writes a standard {"error": message} JSON body.
func httpError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// logNotifyError logs a best-effort notification failure without failing
// the request that triggered it.
func logNotifyError(kind string, err error) {
	log.Printf("handlers: failed to send %s notification: %v", kind, err)
}
