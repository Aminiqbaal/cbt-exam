package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRBAC_ADM007_GDS006_STM006(t *testing.T) {
	v := func(_ context.Context, tok string) (User, error) {
		if tok == "bad" {
			return User{}, errors.New("bad")
		}
		return User{UID: "u1", Role: tok}, nil
	}
	h := Require(v, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }, Admin)
	for header, want := range map[string]int{
		"": 401, "Bearer bad": 401, "Bearer GDS": 403, "Bearer STM": 403, "Bearer ": 401, "Bearer ADM": 200,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%q: dapat %d, ingin %d", header, w.Code, want)
		}
	}
}
