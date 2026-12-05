package handler

import (
	"context"
	"net/http"
	"time"
)

// Pinger adalah apa pun yang bisa "dipanggil untuk memastikan hidup".
// *pgxpool.Pool memenuhi interface ini otomatis (punya method Ping yang sama).
// Kenapa pakai interface, bukan langsung pool? Supaya di tes kita bisa memakai
// pengganti palsu (tanpa database asli), sehingga tes cepat dan mudah.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler menjawab GET /api/health.
type HealthHandler struct {
	db Pinger
}

// NewHealthHandler membuat HealthHandler dengan "penguji" database yang diberikan.
func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

// ServeHTTP membuat HealthHandler bisa langsung dipasang ke router.
func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Batasi pengecekan database 2 detik. Health check yang menggantung lama
	// lebih buruk daripada health check yang jujur melapor "gagal".
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		// 503 = layanan sedang tidak tersedia. Detail error TIDAK dikirim ke klien
		// (bisa membocorkan info internal); cukup tahu bahwa database bermasalah.
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "degraded",
			"database": "error",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "ok",
	})
}
