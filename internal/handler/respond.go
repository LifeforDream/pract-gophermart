package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, payload any, logger *slog.Logger) {
	var buf bytes.Buffer

	if payload != nil {
		if err := json.NewEncoder(&buf).Encode(payload); err != nil {
			logger.Error("unexpected error on response payload encode", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	if buf.Len() > 0 {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(status)
	if buf.Len() > 0 {
		if _, err := w.Write(buf.Bytes()); err != nil {
			logger.Error("unexpected error on response payload write", "error", err)
		}
	}
}

func respondStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}
