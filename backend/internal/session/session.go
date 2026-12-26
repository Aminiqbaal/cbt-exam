// Package session: mesin ujian (STM-043..073), autosave (STM-101..106), pelanggaran (STM-086..).
package session

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
)

type Exam struct {
	exam.Exam
	Token string `firestore:"token"`
}

type Session struct {
	ID       string    `firestore:"-"`
	ExamID   string    `firestore:"examId"`
	UserID   string    `firestore:"userId"`
	Status   string    `firestore:"status"`
	Deadline time.Time `firestore:"deadline"`
}

type Store interface {
	Played(ctx context.Context, sid string) (map[string]bool, error)
	Assigned(ctx context.Context, uid, classID, subjectID string) bool
	Enroll(ctx context.Context, email, classID string) error
	Publish(ctx context.Context, examID string, u auth.User, token string) (string, error)
	Available(ctx context.Context, uid string) ([]map[string]any, error)
	Exam(ctx context.Context, id string) (Exam, error)
	Member(ctx context.Context, classID, uid string) bool
	Start(ctx context.Context, s Session) (Session, error) // mengembalikan sesi lama bila sudah ada
	Session(ctx context.Context, id string) (Session, error)
	Question(ctx context.Context, id string) (exam.Question, error)
	Answers(ctx context.Context, sid string) (map[string]int, error)
	Save(ctx context.Context, sid, qid string, answer int) error
	Finish(ctx context.Context, sid, status string) error
	Violation(ctx context.Context, s Session, kind string) (count int, err error)
}

// Score menghitung nilai 0-100. Soal kosong tidak dikurangi.
func Score(keys, answers map[string]int, penalty float64) float64 {
	points := 0.0
	for q, k := range keys {
		if a, ok := answers[q]; ok && a == k {
			points++
		} else if ok {
			points -= penalty
		}
	}
	if len(keys) == 0 || points <= 0 {
		return 0
	}
	return points * 100 / float64(len(keys))
}

var tokenFormat = regexp.MustCompile(`^[A-Z0-9]{4,12}$`)

var kinds = map[string]bool{"EXIT_FULLSCREEN": true, "TAB_SWITCH": true}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	handle := func(p string, h http.HandlerFunc, roles ...string) { mux.Handle(p, auth.Require(v, h, roles...)) }
	read := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(v) != nil {
			auth.Fail(w, 400, "request tidak valid")
			return false
		}
		return true
	}
	// active memastikan sesi milik peserta dan waktunya belum habis (jam server).
	active := func(w http.ResponseWriter, r *http.Request) (Session, bool) {
		ss, err := s.Session(r.Context(), r.PathValue("id")+"_"+auth.From(r.Context()).UID)
		if err != nil {
			auth.Fail(w, 404, "sesi tidak ditemukan")
			return ss, false
		}
		if ss.Status != "IN_PROGRESS" || time.Now().After(ss.Deadline) {
			if ss.Status == "IN_PROGRESS" {
				_ = s.Finish(r.Context(), ss.ID, "AUTO_SUBMITTED")
			}
			auth.Fail(w, 409, "sesi sudah berakhir")
			return ss, false
		}
		return ss, true
	}

	handle("POST /api/v1/enroll", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, ClassID string }
		if !read(w, r, &in) {
			return
		}
		if u := auth.From(r.Context()); u.Role == auth.Teacher && !s.Assigned(r.Context(), u.UID, in.ClassID, "") {
			auth.Fail(w, 403, "Anda tidak mengampu kelas ini")
			return
		}
		if in.ClassID == "" || s.Enroll(r.Context(), in.Email, in.ClassID) != nil {
			auth.Fail(w, 400, "siswa atau kelas tidak valid")
			return
		}
		w.WriteHeader(204)
	}, auth.Admin, auth.Teacher)

	handle("POST /api/v1/exams/{id}/publish", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token string }
		if !read(w, r, &in) {
			return
		}
		// Token kosong berarti dibuatkan otomatis.
		custom := strings.ToUpper(strings.TrimSpace(in.Token))
		if custom != "" && !tokenFormat.MatchString(custom) {
			auth.Fail(w, 400, "token harus 4-12 huruf atau angka")
			return
		}
		token, err := s.Publish(r.Context(), r.PathValue("id"), auth.From(r.Context()), custom)
		if err != nil {
			auth.Fail(w, 403, "ujian tidak bisa diterbitkan")
			return
		}
		reply(w, map[string]string{"token": token})
	}, auth.Admin, auth.Teacher)

	handle("GET /api/v1/student/exams", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.Available(r.Context(), auth.From(r.Context()).UID)
		if err != nil {
			auth.Fail(w, 500, "gagal memuat ujian")
			return
		}
		reply(w, items)
	}, auth.Student)

	handle("POST /api/v1/student/exams/{id}/start", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token string }
		if !read(w, r, &in) {
			return
		}
		ctx, uid, now := r.Context(), auth.From(r.Context()).UID, time.Now()
		e, err := s.Exam(ctx, r.PathValue("id"))
		if err != nil || e.Status != "PUBLISHED" || !s.Member(ctx, e.ClassID, uid) ||
			!strings.EqualFold(in.Token, e.Token) || now.Before(e.StartAt) || (!now.Before(e.EndAt) && !resumable(ctx, s, r.PathValue("id")+"_"+uid)) {
			auth.Fail(w, 403, "token salah, di luar jadwal, atau bukan peserta")
			return
		}
		deadline := now.Add(time.Duration(e.Duration) * time.Minute)
		if deadline.After(e.EndAt) {
			deadline = e.EndAt
		}
		examID := r.PathValue("id")
		ss, err := s.Start(ctx, Session{ID: examID + "_" + uid, ExamID: examID, UserID: uid, Status: "IN_PROGRESS", Deadline: deadline})
		if err != nil {
			auth.Fail(w, 500, "gagal memulai ujian")
			return
		}
		if ss.Status != "IN_PROGRESS" || !now.Before(ss.Deadline) {
			_ = s.Finish(ctx, ss.ID, "AUTO_SUBMITTED")
			auth.Fail(w, 409, "sesi sudah berakhir")
			return
		}
		played, err := s.Played(ctx, ss.ID)
		if err != nil {
			auth.Fail(w, 500, "gagal memuat status audio")
			return
		}
		byID, counts := map[string]exam.Question{}, []int{}
		for _, id := range e.QuestionIDs {
			q, err := s.Question(ctx, id)
			if err != nil {
				auth.Fail(w, 500, "gagal memuat soal")
				return
			}
			byID[id], counts = q, append(counts, len(q.Options))
		}
		order, choices := Arrange(ss.ID, e.QuestionIDs, counts, e.Shuffle)
		questions := []map[string]any{}
		for i, id := range order {
			q := byID[id]
			if q.HideText && q.AudioID != "" {
				q.Text = ""
			}
			questions = append(questions, map[string]any{"id": id, "text": q.Text, "options": q.Options, "order": choices[i], "audio": q.AudioID != "", "played": played[id]})
		}
		answers, err := s.Answers(ctx, ss.ID)
		if err != nil {
			auth.Fail(w, 500, "gagal memuat jawaban")
			return
		}
		reply(w, map[string]any{"questions": questions, "answers": answers, "secondsLeft": int(time.Until(ss.Deadline).Seconds())})
	}, auth.Student)

	handle("PUT /api/v1/student/exams/{id}/answers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			QuestionID string
			Answer     *int
		}
		if !read(w, r, &in) {
			return
		}
		ss, ok := active(w, r)
		if !ok {
			return
		}
		e, err := s.Exam(r.Context(), ss.ExamID)
		found := false
		for _, id := range e.QuestionIDs {
			found = found || id == in.QuestionID
		}
		if err != nil || !found || in.Answer == nil || *in.Answer < 0 || *in.Answer > 4 {
			auth.Fail(w, 400, "jawaban tidak valid")
			return
		}
		if s.Save(r.Context(), ss.ID, in.QuestionID, *in.Answer) != nil {
			auth.Fail(w, 500, "jawaban belum tersimpan")
			return
		}
		w.WriteHeader(204)
	}, auth.Student)

	handle("POST /api/v1/student/exams/{id}/submit", func(w http.ResponseWriter, r *http.Request) {
		sid := r.PathValue("id") + "_" + auth.From(r.Context()).UID
		if s.Finish(r.Context(), sid, "SUBMITTED") != nil {
			auth.Fail(w, 500, "gagal mengumpulkan")
			return
		}
		w.WriteHeader(204)
	}, auth.Student)

	handle("POST /api/v1/student/exams/{id}/violations", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Type string }
		if !read(w, r, &in) {
			return
		}
		ss, ok := active(w, r)
		if !ok {
			return
		}
		if !kinds[in.Type] {
			auth.Fail(w, 400, "jenis pelanggaran tidak dikenal")
			return
		}
		e, err := s.Exam(r.Context(), ss.ExamID)
		var count int
		if err == nil {
			count, err = s.Violation(r.Context(), ss, in.Type)
		}
		terminated := err == nil && e.MaxViolations > 0 && count >= e.MaxViolations
		if terminated {
			err = s.Finish(r.Context(), ss.ID, "TERMINATED")
		}
		if err != nil {
			auth.Fail(w, 500, "gagal mencatat")
			return
		}
		reply(w, map[string]any{"count": count, "terminated": terminated})
	}, auth.Student)
}

func resumable(ctx context.Context, s Store, sid string) bool {
	ss, err := s.Session(ctx, sid)
	return err == nil && ss.Status == "IN_PROGRESS" && time.Now().Before(ss.Deadline)
}
