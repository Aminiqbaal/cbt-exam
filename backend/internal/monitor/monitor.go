// Package monitor: monitoring (GDS-111..), penilaian (GDS-131..), hasil (STM-110..).
package monitor

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
	"cbt-exam/internal/session"
)

type Store interface {
	Answers(ctx context.Context, sid string) (map[string]int, error)
	Question(ctx context.Context, id string) (exam.Question, error)
	Key(ctx context.Context, questionID string) (int, error)
	Audit(ctx context.Context, action, target string) error
	Exam(ctx context.Context, id string) (session.Exam, error)
	Session(ctx context.Context, id string) (session.Session, error)
	Finish(ctx context.Context, sid, status string) error
	Rows(ctx context.Context, examID string) ([]map[string]any, error)
	Extend(ctx context.Context, sid string, d time.Duration) error
	SetScore(ctx context.Context, sid string, score float64, reason, actor string) error
	PublishResults(ctx context.Context, examID string) error
	MyResults(ctx context.Context, uid string) ([]map[string]any, error)
}

func reply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		auth.Fail(w, 500, "operasi gagal")
		return
	}
	if v == nil {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	// owned: hanya Admin atau guru pemilik ujian.
	owned := func(p string, h http.HandlerFunc) {
		mux.Handle(p, auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
			u := auth.From(r.Context())
			e, err := s.Exam(r.Context(), r.PathValue("id"))
			if err != nil || (u.Role == auth.Teacher && e.OwnerID != u.UID) {
				auth.Fail(w, 403, "akses ditolak")
				return
			}
			h(w, r)
			if r.Method != http.MethodGet {
				_ = s.Audit(r.Context(), "MONITOR_"+r.Method, r.URL.Path)
			}
		}, auth.Admin, auth.Teacher))
	}
	sid := func(r *http.Request) string { return r.PathValue("id") + "_" + r.PathValue("uid") }
	body := func(w http.ResponseWriter, r *http.Request, v any) bool {
		return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(v) == nil
	}
	const base = "/api/v1/monitoring/exams/{id}"

	owned("GET "+base, func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.Rows(r.Context(), r.PathValue("id"))
		reply(w, rows, err)
	})
	owned("GET "+base+"/sessions/{uid}/answers", func(w http.ResponseWriter, r *http.Request) {
		e, err := s.Exam(r.Context(), r.PathValue("id"))
		var answers map[string]int
		if err == nil {
			answers, err = s.Answers(r.Context(), sid(r))
		}
		out := []map[string]any{}
		for _, id := range e.QuestionIDs {
			if err != nil {
				break
			}
			var q exam.Question
			var key int
			if q, err = s.Question(r.Context(), id); err == nil {
				key, err = s.Key(r.Context(), id)
			}
			chosen, ok := answers[id]
			if !ok {
				chosen = -1
			}
			out = append(out, map[string]any{"text": q.Text, "options": q.Options, "key": key, "chosen": chosen})
		}
		reply(w, out, err)
	})
	owned("POST "+base+"/sessions/{uid}/terminate", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, s.Finish(r.Context(), sid(r), "TERMINATED"))
	})
	owned("POST "+base+"/sessions/{uid}/extend", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Minutes int }
		if !body(w, r, &in) || in.Minutes < 1 || in.Minutes > 60 {
			auth.Fail(w, 400, "tambahan waktu 1-60 menit")
			return
		}
		reply(w, nil, s.Extend(r.Context(), sid(r), time.Duration(in.Minutes)*time.Minute))
	})
	owned("PATCH "+base+"/sessions/{uid}/score", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Score  *float64
			Reason string
		}
		if !body(w, r, &in) || in.Score == nil || *in.Score < 0 || *in.Score > 100 || strings.TrimSpace(in.Reason) == "" {
			auth.Fail(w, 400, "nilai 0-100 dan alasan wajib diisi")
			return
		}
		reply(w, nil, s.SetScore(r.Context(), sid(r), *in.Score, in.Reason, auth.From(r.Context()).UID))
	})
	owned("POST "+base+"/publish-results", func(w http.ResponseWriter, r *http.Request) {
		reply(w, nil, s.PublishResults(r.Context(), r.PathValue("id")))
	})

	student := func(p string, h http.HandlerFunc) { mux.Handle(p, auth.Require(v, h, auth.Student)) }
	student("GET /api/v1/student/results", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.MyResults(r.Context(), auth.From(r.Context()).UID)
		reply(w, items, err)
	})
	student("GET /api/v1/student/exams/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		ss, err := s.Session(r.Context(), r.PathValue("id")+"_"+auth.From(r.Context()).UID)
		if err != nil {
			auth.Fail(w, 404, "sesi tidak ditemukan")
			return
		}
		reply(w, map[string]any{"status": ss.Status, "secondsLeft": max(0, int(time.Until(ss.Deadline).Seconds()))}, nil)
	})
}
