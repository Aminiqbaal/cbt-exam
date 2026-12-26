package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type saved struct{ uid string }

func (s *saved) UpdateProfile(_ context.Context, uid string, _ map[string]any) error {
	s.uid = uid
	return nil
}

func TestProfile_STM124(t *testing.T) {
	mux, s := http.NewServeMux(), &saved{}
	ProfileRoutes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: "saya", Role: "STM"}, nil }, s)
	for body, want := range map[string]int{
		`{"identityNumber":"210411100"}`:                 204,
		`{"identityNumber":"<script>"}`:                  400,
		`{"photo":"data:image/svg+xml;base64,PHN2Zz4="}`: 400,
		`{"photo":"data:image/jpeg;base64,/9j/4AAQ"}`:    204,
		`{"role":"ADM"}`:                                 400,
	} {
		r, w := httptest.NewRequest("PUT", "/api/v1/me/profile", strings.NewReader(body)), httptest.NewRecorder()
		r.Header.Set("Authorization", "Bearer x")
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: dapat %d, ingin %d", body, w.Code, want)
		}
	}
	if s.uid != "saya" {
		t.Error("harus hanya mengubah profil sendiri")
	}
}
