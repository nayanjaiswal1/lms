package mcpconnect

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func writeSpecJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("mcpconnect: write json response", "error", err)
	}
}

func writeOAuthError(w http.ResponseWriter, status int, code, description string) {
	writeSpecJSON(w, status, map[string]string{
		"error":             code,
		"error_description": description,
	})
}
