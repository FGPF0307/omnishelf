package handler

import (
	"net/http"

	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	httpx.WriteJSON(w, status, body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	httpx.WriteError(w, status, code, message)
}
