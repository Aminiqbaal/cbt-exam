package media

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
	"cbt-exam/internal/session"
)

type fake struct {
	Store
	used bool
}

func (f *fake) Session(context.Context, string) (session.Session, error) {
	return session.Session{Status: "IN_PROGRESS", Deadline: time.Now().Add(time.Hour)}, nil
}
func (f *fake) Exam(context.Context, string) (session.Exam, error) {
	return session.Exam{Exam: exam.Exam{QuestionIDs: []string{"q"}}}, nil
}
func (f *fake) Question(context.Context, string) (exam.Question, error) {
	return exam.Question{AudioID: "a"}, nil
}
func (f *fake) Audio(context.Context, string) (string, string, []byte, error) {
	return "g", "audio/mpeg", []byte("x"), nil
}
func (f *fake) Claim(context.Context, string, string) error {
	if f.used {
		return ErrUsed
	}
	f.used = true
	return nil
}

func TestPlayOnce_STM075(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: "s", Role: "STM"}, nil }, &fake{})
	for _, c := range []struct {
		path string
		want int
	}{{"q", 200}, {"q", 409}, {"lain", 404}} {
		r := httptest.NewRequest("POST", "/api/v1/student/exams/e/audio/"+c.path, nil)
		r.Header.Set("Authorization", "Bearer t")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: dapat %d, ingin %d", c.path, w.Code, c.want)
		}
	}
	if Sniff([]byte("<html>bukan audio")) != "" || Sniff([]byte("ID3 0000000000")) != "audio/mpeg" {
		t.Error("deteksi format salah")
	}
}
