package exam

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type editFake struct {
	EditStore
	used, taken bool
}

func (editFake) Question(context.Context, string) (Question, error) {
	return Question{SubjectID: "m", OwnerID: "guru"}, nil
}
func (f editFake) Usage(context.Context, string) (bool, bool, error)         { return f.used, f.taken, nil }
func (editFake) UpdateQuestion(context.Context, string, Question, int) error { return nil }
func (editFake) DeleteQuestion(context.Context, string) error                { return nil }
func (editFake) Assigned(context.Context, string, string, string) bool       { return true }

func TestEditQuestion_GDS033(t *testing.T) {
	body := `{"subjectId":"m","text":"x","options":["1","2"],"answer":0}`
	for _, c := range []struct {
		uid, method string
		f           editFake
		want        int
	}{
		{"guru", "PUT", editFake{used: true}, 204},
		{"guru", "PUT", editFake{used: true, taken: true}, 409},
		{"lain", "PUT", editFake{}, 404},
		{"guru", "DELETE", editFake{used: true}, 409},
		{"guru", "DELETE", editFake{}, 204},
	} {
		mux := http.NewServeMux()
		EditRoutes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: c.uid, Role: "GDS"}, nil }, c.f)
		r, w := httptest.NewRequest(c.method, "/api/v1/questions/q", strings.NewReader(body)), httptest.NewRecorder()
		r.Header.Set("Authorization", "Bearer x")
		mux.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s %+v: dapat %d, ingin %d", c.uid, c.method, c.f, w.Code, c.want)
		}
	}
}
