package exam

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-exam/internal/auth"
)

type fake struct{ Store }

func (fake) Question(context.Context, string) (Question, error) {
	return Question{SubjectID: "m", OwnerID: "guru"}, nil
}
func (fake) AddQuestion(context.Context, Question, int) (string, error) { return "q", nil }
func (fake) AddExam(context.Context, Exam) (string, error)              { return "e", nil }

func (fake) Assigned(_ context.Context, _, class, _ string) bool { return class != "lain" }

func TestExam_GDS032_GDS059(t *testing.T) {
	uid := "guru"
	mux := http.NewServeMux()
	Routes(mux, func(_ context.Context, t string) (auth.User, error) { return auth.User{UID: uid, Role: t}, nil }, fake{})
	send := func(role, path, body string, want int) {
		r := httptest.NewRequest("POST", "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+role)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s %s: dapat %d, ingin %d", role, path, w.Code, want)
		}
	}
	q := `{"subjectId":"m","text":"1+1?","options":["1","2"],"answer":1}`
	e := `{"title":"UAS","subjectId":"m","classId":"c","duration":60,"startAt":"2027-01-04T01:00:00Z","endAt":"2027-01-04T03:00:00Z","questionIds":["q"]}`
	send("GDS", "questions", q, 201)
	send("GDS", "questions", strings.Replace(q, `"answer":1`, `"answer":9`, 1), 400)
	send("STM", "questions", q, 403)
	send("GDS", "exams", e, 201)
	send("GDS", "exams", strings.Replace(e, "T03:", "T01:", 1), 400)
	send("GDS", "exams", strings.Replace(e, `"classId":"c"`, `"classId":"lain"`, 1), 403)
	uid = "guru-lain"
	send("GDS", "exams", e, 400) // soal milik guru lain
}
