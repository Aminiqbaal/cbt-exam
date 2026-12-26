package manage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type fake struct{ Store }

func (fake) Create(context.Context, string, map[string]any) (string, error) { return "1", nil }
func (fake) CreateUser(context.Context, string, string, string, string) (string, error) {
	return "2", nil
}
func (fake) Audit(context.Context, string, string) error { return nil }

func TestManage_ADM025_ADM052(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(_ context.Context, tok string) (auth.User, error) { return auth.User{UID: "me", Role: tok}, nil }, fake{})
	cases := []struct {
		role, method, path, body string
		want                     int
	}{
		{"ADM", "POST", "classes", `{"code":"X1","name":"X-1"}`, 201},
		{"ADM", "POST", "classes", `{"name":"X-1"}`, 400},
		{"ADM", "POST", "users", `{"name":"A","email":"a@b.id","password":"rahasia123","role":"STM"}`, 201},
		{"ADM", "POST", "users", `{"name":"A","email":"a@b.id","password":"rahasia123","role":"ROOT"}`, 400},
		{"ADM", "POST", "audit_logs", `{"code":"1","name":"a"}`, 404},
		{"ADM", "PATCH", "users/me", `{"active":false}`, 400},
		{"GDS", "POST", "classes", `{"code":"X1","name":"X-1"}`, 403},
		{"STM", "GET", "users", ``, 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/api/v1/manage/"+c.path, strings.NewReader(c.body))
		r.Header.Set("Authorization", "Bearer "+c.role)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s %s: dapat %d, ingin %d", c.role, c.method, c.path, w.Code, c.want)
		}
	}
}
