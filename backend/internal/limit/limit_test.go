package limit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimitPerToken(t *testing.T) {
	h := New(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), 2, time.Hour)
	for i, c := range []struct {
		token string
		want  int
	}{{"a", 200}, {"a", 200}, {"a", 429}, {"b", 200}} {
		r, w := httptest.NewRequest("GET", "/", nil), httptest.NewRecorder()
		r.Header.Set("Authorization", c.token)
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("request %d: dapat %d, ingin %d", i, w.Code, c.want)
		}
	}
}
