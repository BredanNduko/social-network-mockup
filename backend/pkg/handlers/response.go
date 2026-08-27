package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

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

func httpError(w http.ResponseWriter, status int, message string) {
	code := strings.ReplaceAll(strings.ToLower(http.StatusText(status)), " ", "_")
	if code == "" {
		code = "request_error"
	}
	writeJSON(w, status, map[string]errorResponse{
		"error": {Code: code, Message: message},
	})
}

func logNotifyError(kind string, err error) {
	log.Printf("handlers: failed to send %s notification: %v", kind, err)
}
