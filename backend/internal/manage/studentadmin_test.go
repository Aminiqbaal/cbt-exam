package manage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type adminFake struct{ StudentStore }

func (adminFake) RoleOf(_ context.Context, id string) (string, error) {
	if id == "mhs" {
		return "STM", nil
	}
	return "ADM", nil
}
func (adminFake) Edit(context.Context, string, string, map[string]any) error { return nil }
func (adminFake) Audit(context.Context, string, string) error                { return nil }

func TestTeacherEditsOnlyStudents(t *testing.T) {
	mux := http.NewServeMux()
	StudentAdminRoutes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: "g", Role: "GDS"}, nil }, adminFake{})
	for id, want := range map[string]int{"mhs": 204, "admin": 403} {
		r := httptest.NewRequest("PUT", "/api/v1/students/"+id, strings.NewReader(`{"name":"Baru"}`))
		r.Header.Set("Authorization", "Bearer x")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: dapat %d", id, w.Code)
		}
	}
}
