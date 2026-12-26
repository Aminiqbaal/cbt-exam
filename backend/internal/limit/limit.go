// Package limit: rate limiting sederhana per instance server.
package limit

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// New membatasi max request per window. Kuncinya token pengguna, bukan IP,
// karena satu sekolah biasanya berbagi satu IP publik.
func New(next http.Handler, max int, window time.Duration) http.Handler {
	var mu sync.Mutex
	hits, reset := map[string]int{}, time.Now().Add(window)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Authorization")
		if key == "" {
			key, _, _ = net.SplitHostPort(r.RemoteAddr)
		}
		mu.Lock()
		if time.Now().After(reset) {
			hits, reset = map[string]int{}, time.Now().Add(window)
		}
		hits[key]++
		over := hits[key] > max
		mu.Unlock()
		if over {
			w.Header().Set("Retry-After", "60")
			http.Error(w, `{"error":"terlalu banyak permintaan"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
