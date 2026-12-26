// Package report: laporan (GDS-147..), pengumuman (STM-123), audit dan pengaturan (ADM-188..).
package report

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/session"
)

type Item struct {
	Text    string `json:"text"`
	Correct int    `json:"correct"`
	Total   int    `json:"total"`
}

type Summary struct {
	Count   int     `json:"count"`
	Average float64 `json:"average"`
	Highest float64 `json:"highest"`
	Lowest  float64 `json:"lowest"`
}

func Summarize(scores []float64) (s Summary) {
	for i, v := range scores {
		if i == 0 || v > s.Highest {
			s.Highest = v
		}
		if i == 0 || v < s.Lowest {
			s.Lowest = v
		}
		s.Average += v
	}
	if s.Count = len(scores); s.Count > 0 {
		s.Average /= float64(s.Count)
	}
	return s
}

type Store interface {
	Exam(ctx context.Context, id string) (session.Exam, error)
	Rows(ctx context.Context, examID string) ([]map[string]any, error)
	Items(ctx context.Context, examID string) ([]Item, error)
	Recent(ctx context.Context, col string) ([]map[string]any, error)
	Announce(ctx context.Context, title, message, author string) error
	Settings(ctx context.Context) (map[string]any, error)
	SaveSettings(ctx context.Context, institution string) error
	Audit(ctx context.Context, action, target string) error
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	handle := func(p string, h http.HandlerFunc, roles ...string) { mux.Handle(p, auth.Require(v, h, roles...)) }
	everyone := []string{auth.Admin, auth.Teacher, auth.Student}
	reply := func(w http.ResponseWriter, data any, err error) {
		if err != nil {
			auth.Fail(w, 500, "operasi gagal")
			return
		}
		if data == nil {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	}
	read := func(w http.ResponseWriter, r *http.Request, data any) bool {
		return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<13)).Decode(data) == nil
	}

	handle("GET /api/v1/reports/exams/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx, id, u := r.Context(), r.PathValue("id"), auth.From(r.Context())
		e, err := s.Exam(ctx, id)
		if err != nil || (u.Role == auth.Teacher && e.OwnerID != u.UID) {
			auth.Fail(w, 403, "akses ditolak")
			return
		}
		rows, err := s.Rows(ctx, id)
		if err != nil {
			reply(w, nil, err)
			return
		}
		scores := []float64{}
		for _, row := range rows {
			if score, ok := row["score"].(float64); ok {
				scores = append(scores, score)
			}
		}
		items, err := s.Items(ctx, id)
		reply(w, map[string]any{"title": e.Title, "passScore": e.PassScore, "summary": Summarize(scores), "rows": rows, "items": items}, err)
	}, auth.Admin, auth.Teacher)

	handle("GET /api/v1/announcements", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.Recent(r.Context(), "announcements")
		reply(w, items, err)
	}, everyone...)
	handle("POST /api/v1/announcements", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Title, Message string }
		if !read(w, r, &in) || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Message) == "" {
			auth.Fail(w, 400, "judul dan isi wajib diisi")
			return
		}
		err := s.Announce(r.Context(), in.Title, in.Message, auth.From(r.Context()).UID)
		if err == nil {
			_ = s.Audit(r.Context(), "ANNOUNCE", in.Title)
		}
		reply(w, nil, err)
	}, auth.Admin, auth.Teacher)

	handle("GET /api/v1/audit-logs", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.Recent(r.Context(), "audit_logs")
		reply(w, items, err)
	}, auth.Admin)
	handle("GET /api/v1/settings", func(w http.ResponseWriter, r *http.Request) {
		data, err := s.Settings(r.Context())
		reply(w, data, err)
	}, everyone...)
	handle("PUT /api/v1/settings", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Institution string }
		if !read(w, r, &in) || strings.TrimSpace(in.Institution) == "" {
			auth.Fail(w, 400, "nama lembaga wajib diisi")
			return
		}
		err := s.SaveSettings(r.Context(), in.Institution)
		if err == nil {
			_ = s.Audit(r.Context(), "SETTINGS", "institution")
		}
		reply(w, nil, err)
	}, auth.Admin)
}
