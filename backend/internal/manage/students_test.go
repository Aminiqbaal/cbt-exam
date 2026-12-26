package manage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type rec struct {
	fake
	role *string
}

func (r rec) CreateUser(_ context.Context, _, _, _, role string) (string, error) {
	*r.role = role
	return "1", nil
}

func TestTeacherCreatesStudentOnly(t *testing.T) {
	role := ""
	mux := http.NewServeMux()
	StudentRoutes(mux, func(_ context.Context, tok string) (auth.User, error) { return auth.User{UID: "u", Role: tok}, nil }, rec{role: &role})
	for tok, want := range map[string]int{"GDS": 201, "STM": 403} {
		r := httptest.NewRequest("POST", "/api/v1/students", strings.NewReader(`{"name":"A","email":"a@b.id","password":"rahasia123","role":"ADM"}`))
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: dapat %d", tok, w.Code)
		}
	}
	if role != "STM" {
		t.Error("role harus STM, dapat", role)
	}
}
