// Package handler berisi fungsi yang menerima request HTTP dan membalas JSON.
// Handler TIDAK berisi aturan bisnis; tugasnya hanya: baca request, panggil service, balas.
package handler

import (
	"encoding/json"
	"net/http"
)

// writeJSON menulis jawaban JSON dengan kode status tertentu.
// Dibuat sebagai helper agar semua handler membalas dengan cara yang seragam.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// WriteHeader harus dipanggil SETELAH header diatur dan SEBELUM menulis isi.
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
