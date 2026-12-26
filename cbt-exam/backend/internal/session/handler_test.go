package session

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
)

type fake struct {
	Store
	member   bool
	sessions map[string]Session
	finished string
}

func (f *fake) Exam(context.Context, string) (Exam, error) {
	now := time.Now()
	return Exam{Token: "ABC123", Exam: exam.Exam{Status: "PUBLISHED", Duration: 60, StartAt: now.Add(-time.Hour), EndAt: now.Add(time.Hour)}}, nil
}
func (f *fake) Member(context.Context, string, string) bool { return f.member }
func (f *fake) Session(_ context.Context, id string) (Session, error) {
	s, ok := f.sessions[id]
	if !ok {
		return s, errors.New("tidak ada")
	}
	return s, nil
}
func (f *fake) Finish(_ context.Context, _, status string) error { f.finished = status; return nil }

func (f *fake) Assigned(context.Context, string, string, string) bool { return false }

func TestEnrollOtherClass_GDS025(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: "g", Role: "GDS"}, nil }, &fake{})
	r := httptest.NewRequest("POST", "/api/v1/enroll", strings.NewReader(`{"email":"a@b.id","classId":"c"}`))
	r.Header.Set("Authorization", "Bearer x")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestSessionSecurity_STM043_STM101(t *testing.T) {
	f := &fake{sessions: map[string]Session{
		"e_lama": {ID: "e_lama", Status: "IN_PROGRESS", Deadline: time.Now().Add(-time.Second)},
	}}
	mux := http.NewServeMux()
	Routes(mux, func(_ context.Context, uid string) (auth.User, error) { return auth.User{UID: uid, Role: "STM"}, nil }, f)
	check := func(name, uid, method, path, body string, want int) {
		r := httptest.NewRequest(method, "/api/v1/student/exams/e/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+uid)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: dapat %d, ingin %d", name, w.Code, want)
		}
	}
	answer := `{"questionId":"q","answer":0}`
	check("bukan peserta", "x", "POST", "start", `{"token":"ABC123"}`, 403)
	f.member = true
	check("token salah", "x", "POST", "start", `{"token":"SALAH1"}`, 403)
	check("sesi siswa lain", "x", "PUT", "answers", answer, 404)
	check("waktu habis", "lama", "PUT", "answers", answer, 409)
	if f.finished != "AUTO_SUBMITTED" {
		t.Error("sesi habis waktu tidak difinalisasi:", f.finished)
	}
}

func TestTokenFormat_GDS070(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(context.Context, string) (auth.User, error) { return auth.User{UID: "g", Role: "GDS"}, nil }, &fake{})
	r := httptest.NewRequest("POST", "/api/v1/exams/e/publish", strings.NewReader(`{"token":"a b"}`))
	r.Header.Set("Authorization", "Bearer x")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
