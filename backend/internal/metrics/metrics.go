package metrics

import (
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type routeKey struct {
	method string
	path   string
	status int
}

// Registry menyimpan metrik aplikasi Omnishelf dalam format teks Prometheus.
type Registry struct {
	mu           sync.Mutex
	httpRequests map[routeKey]uint64
	durCount     uint64
	durSumSec    float64
	durBuckets   [6]uint64

	SalesTotal         atomic.Uint64
	OrdersCreatedTotal atomic.Uint64
	OrdersExpiredTotal atomic.Uint64
}

var bucketBounds = [6]float64{0.01, 0.05, 0.1, 0.25, 0.5, 1.0}

func NewRegistry() *Registry {
	return &Registry{
		httpRequests: make(map[routeKey]uint64),
	}
}

func (r *Registry) ObserveHTTP(method, path string, status int, d time.Duration) {
	sec := d.Seconds()
	r.mu.Lock()
	r.httpRequests[routeKey{method: method, path: path, status: status}]++
	r.durCount++
	r.durSumSec += sec
	for i, bound := range bucketBounds {
		if sec <= bound {
			r.durBuckets[i]++
		}
	}
	r.mu.Unlock()
}

func (r *Registry) Handler(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	r.mu.Lock()
	keys := make([]routeKey, 0, len(r.httpRequests))
	for k := range r.httpRequests {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].path != keys[j].path {
			return keys[i].path < keys[j].path
		}
		if keys[i].method != keys[j].method {
			return keys[i].method < keys[j].method
		}
		return keys[i].status < keys[j].status
	})
	counts := make(map[routeKey]uint64, len(keys))
	for _, k := range keys {
		counts[k] = r.httpRequests[k]
	}
	durCount := r.durCount
	durSum := r.durSumSec
	buckets := r.durBuckets
	r.mu.Unlock()

	fmt.Fprintln(w, "# HELP omnishelf_http_requests_total Jumlah request HTTP berdasarkan method, path, dan status.")
	fmt.Fprintln(w, "# TYPE omnishelf_http_requests_total counter")
	for _, k := range keys {
		fmt.Fprintf(w, "omnishelf_http_requests_total{method=%q,path=%q,status=\"%d\"} %d\n", k.method, k.path, k.status, counts[k])
	}

	fmt.Fprintln(w, "# HELP omnishelf_http_request_duration_seconds Durasi pemrosesan request HTTP dalam detik.")
	fmt.Fprintln(w, "# TYPE omnishelf_http_request_duration_seconds histogram")
	for i, bound := range bucketBounds {
		fmt.Fprintf(w, "omnishelf_http_request_duration_seconds_bucket{le=\"%.2f\"} %d\n", bound, buckets[i])
	}
	fmt.Fprintf(w, "omnishelf_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", durCount)
	fmt.Fprintf(w, "omnishelf_http_request_duration_seconds_sum %.6f\n", durSum)
	fmt.Fprintf(w, "omnishelf_http_request_duration_seconds_count %d\n", durCount)

	fmt.Fprintln(w, "# HELP omnishelf_sales_total Total transaksi kasir berhasil.")
	fmt.Fprintln(w, "# TYPE omnishelf_sales_total counter")
	fmt.Fprintf(w, "omnishelf_sales_total %d\n", r.SalesTotal.Load())

	fmt.Fprintln(w, "# HELP omnishelf_orders_created_total Total pesanan online dibuat.")
	fmt.Fprintln(w, "# TYPE omnishelf_orders_created_total counter")
	fmt.Fprintf(w, "omnishelf_orders_created_total %d\n", r.OrdersCreatedTotal.Load())

	fmt.Fprintln(w, "# HELP omnishelf_orders_expired_total Total pesanan online kedaluwarsa yang dilepas oleh worker.")
	fmt.Fprintln(w, "# TYPE omnishelf_orders_expired_total counter")
	fmt.Fprintf(w, "omnishelf_orders_expired_total %d\n", r.OrdersExpiredTotal.Load())

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Fprintln(w, "# HELP omnishelf_go_goroutines Jumlah goroutine aktif.")
	fmt.Fprintln(w, "# TYPE omnishelf_go_goroutines gauge")
	fmt.Fprintf(w, "omnishelf_go_goroutines %d\n", runtime.NumGoroutine())

	fmt.Fprintln(w, "# HELP omnishelf_go_heap_alloc_bytes Memori heap Go yang sedang terpakai.")
	fmt.Fprintln(w, "# TYPE omnishelf_go_heap_alloc_bytes gauge")
	fmt.Fprintf(w, "omnishelf_go_heap_alloc_bytes %d\n", ms.HeapAlloc)
}
