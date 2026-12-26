package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/session"
)

type fake struct{ Store }

func (fake) Exam(context.Context, string) (e session.Exam, err error) {
	e.OwnerID = "guru"
	return
}
func (fake) SetScore(context.Context, string, float64, string, string) error { return nil }

func (fake) Audit(context.Context, string, string) error { return nil }

func TestScoreOverride_GDS133(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(_ context.Context, tok string) (auth.User, error) {
		role, uid, _ := strings.Cut(tok, ":")
		return auth.User{UID: uid, Role: role}, nil
	}, fake{})
	for _, c := range []struct {
		tok, body string
		want      int
	}{
		{"GDS:guru", `{"score":80,"reason":"koreksi"}`, 204},
		{"GDS:guru", `{"score":80}`, 400},
		{"GDS:guru", `{"score":101,"reason":"x"}`, 400},
		{"GDS:lain", `{"score":80,"reason":"x"}`, 403},
		{"STM:s", `{"score":100,"reason":"x"}`, 403},
	} {
		r := httptest.NewRequest("PATCH", "/api/v1/monitoring/exams/e/sessions/s/score", strings.NewReader(c.body))
		r.Header.Set("Authorization", "Bearer "+c.tok)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s: dapat %d, ingin %d", c.tok, c.body, w.Code, c.want)
		}
	}
}
