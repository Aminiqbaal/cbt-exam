// Package exam: bank soal (GDS-032..), ujian (GDS-059..) dan jadwal (GDS-079..).
package exam

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cbt-exam/internal/auth"
)

type Question struct {
	SubjectID string   `json:"subjectId" firestore:"subjectId"`
	Text      string   `json:"text" firestore:"text"`
	Options   []string `json:"options" firestore:"options"`
	OwnerID   string   `json:"ownerId" firestore:"ownerId"`
	AudioID   string   `json:"audioId" firestore:"audioId"`
	// HideText: soal listening, teks tidak dikirim ke siswa.
	HideText bool `json:"hideText" firestore:"hideText"`
	// Answer hanya diterima saat membuat soal; tidak disimpan atau dikirim bersama soal.
	Answer *int `json:"answer,omitempty" firestore:"-"`
}

type Exam struct {
	Title       string    `json:"title" firestore:"title"`
	SubjectID   string    `json:"subjectId" firestore:"subjectId"`
	ClassID     string    `json:"classId" firestore:"classId"`
	Duration    int       `json:"duration" firestore:"duration"`
	StartAt     time.Time `json:"startAt" firestore:"startAt"`
	EndAt       time.Time `json:"endAt" firestore:"endAt"`
	QuestionIDs []string  `json:"questionIds" firestore:"questionIds"`
	// Penalty: bagian nilai satu soal yang dikurangi untuk tiap jawaban salah (0-1).
	Penalty       float64 `json:"penalty" firestore:"penalty"`
	PassScore     float64 `json:"passScore" firestore:"passScore"` // KKM, 0 = tanpa kelulusan
	Shuffle       bool    `json:"shuffle" firestore:"shuffle"`
	MaxViolations int     `json:"maxViolations" firestore:"maxViolations"` // 0 = tanpa batas
	OwnerID       string  `json:"ownerId" firestore:"ownerId"`
	Status        string  `json:"status" firestore:"status"`
}

type Store interface {
	Key(ctx context.Context, questionID string) (int, error)
	AudioOwner(ctx context.Context, id string) (string, error)
	Assigned(ctx context.Context, uid, classID, subjectID string) bool
	// List mengembalikan data milik owner; owner kosong berarti semua.
	List(ctx context.Context, col, owner string) ([]map[string]any, error)
	Question(ctx context.Context, id string) (Question, error)
	AddQuestion(ctx context.Context, q Question, answer int) (string, error)
	AddExam(ctx context.Context, e Exam) (string, error)
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v) == nil
}

func blank(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return true
		}
	}
	return false
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	handle := func(p string, h http.HandlerFunc) {
		mux.Handle(p, auth.Require(v, h, auth.Admin, auth.Teacher))
	}
	list := func(col string, owned bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			owner := ""
			if u := auth.From(r.Context()); owned && u.Role == auth.Teacher {
				owner = u.UID
			}
			items, err := s.List(r.Context(), col, owner)
			if err != nil {
				auth.Fail(w, 500, "gagal memuat data")
				return
			}
			// Guru hanya melihat mapel dan kelas yang diampu (GDS-024, GDS-025).
			if u := auth.From(r.Context()); !owned && u.Role == auth.Teacher {
				mine := []map[string]any{}
				for _, item := range items {
					id, _ := item["id"].(string)
					classID, subjectID := "", id
					if col == "classes" {
						classID, subjectID = id, ""
					}
					if s.Assigned(r.Context(), u.UID, classID, subjectID) {
						mine = append(mine, item)
					}
				}
				items = mine
			}
			reply(w, 200, items)
		}
	}
	handle("GET /api/v1/questions", list("questions", true))
	handle("GET /api/v1/exams", list("exams", true))
	// Bank soal beserta kunci; hanya Admin dan guru pemilik.
	handle("GET /api/v1/question-bank", func(w http.ResponseWriter, r *http.Request) {
		owner := ""
		if u := auth.From(r.Context()); u.Role == auth.Teacher {
			owner = u.UID
		}
		items, err := s.List(r.Context(), "questions", owner)
		for i := 0; err == nil && i < len(items); i++ {
			id, _ := items[i]["id"].(string)
			items[i]["answer"], err = s.Key(r.Context(), id)
		}
		if err != nil {
			auth.Fail(w, 500, "gagal memuat bank soal")
			return
		}
		reply(w, 200, items)
	})
	handle("GET /api/v1/subjects", list("subjects", false))
	handle("GET /api/v1/classes", list("classes", false))

	handle("POST /api/v1/questions", func(w http.ResponseWriter, r *http.Request) {
		var q Question
		ok := decode(w, r, &q) && !blank(q.SubjectID) && (!blank(q.Text) || q.AudioID != "") && !blank(q.Options...) &&
			len(q.Options) >= 2 && len(q.Options) <= 5 &&
			q.Answer != nil && *q.Answer >= 0 && *q.Answer < len(q.Options)
		if !ok {
			auth.Fail(w, 400, "soal, mapel, 2-5 pilihan, dan kunci wajib diisi")
			return
		}
		if u := auth.From(r.Context()); u.Role == auth.Teacher && !s.Assigned(r.Context(), u.UID, "", q.SubjectID) {
			auth.Fail(w, 403, "Anda tidak mengampu mata pelajaran ini")
			return
		}
		if q.AudioID != "" {
			u := auth.From(r.Context())
			owner, err := s.AudioOwner(r.Context(), q.AudioID)
			if err != nil || (u.Role == auth.Teacher && owner != u.UID) {
				auth.Fail(w, 400, "audio tidak valid")
				return
			}
		}
		q.OwnerID = auth.From(r.Context()).UID
		id, err := s.AddQuestion(r.Context(), q, *q.Answer)
		if err != nil {
			auth.Fail(w, 500, "gagal menyimpan soal")
			return
		}
		reply(w, 201, map[string]string{"id": id})
	})

	handle("POST /api/v1/exams", func(w http.ResponseWriter, r *http.Request) {
		var e Exam
		problem := ""
		switch {
		case !decode(w, r, &e) || blank(e.Title, e.SubjectID, e.ClassID):
			problem = "nama ujian, mata pelajaran, dan kelas wajib diisi"
		case len(e.QuestionIDs) == 0 || len(e.QuestionIDs) > 100:
			problem = "centang 1 sampai 100 soal"
		case e.Penalty < 0 || e.Penalty > 1:
			problem = "pengurangan nilai harus 0 sampai 1"
		case e.PassScore < 0 || e.PassScore > 100 || e.MaxViolations < 0 || e.MaxViolations > 50:
			problem = "KKM 0-100 dan batas pelanggaran 0-50"
		case e.Duration <= 0 || e.Duration > 600:
			problem = "durasi harus 1 sampai 600 menit"
		case e.StartAt.IsZero() || e.EndAt.Sub(e.StartAt) < time.Duration(e.Duration)*time.Minute:
			problem = "jarak waktu mulai dan selesai minimal sama dengan durasi"
		}
		if problem != "" {
			auth.Fail(w, 400, problem)
			return
		}
		u := auth.From(r.Context())
		if u.Role == auth.Teacher && !s.Assigned(r.Context(), u.UID, e.ClassID, e.SubjectID) {
			auth.Fail(w, 403, "Anda tidak mengampu kelas dan mata pelajaran ini")
			return
		}
		seen := map[string]bool{}
		for _, id := range e.QuestionIDs {
			q, err := s.Question(r.Context(), id)
			if err != nil || seen[id] || q.SubjectID != e.SubjectID || (u.Role == auth.Teacher && q.OwnerID != u.UID) {
				auth.Fail(w, 400, "daftar soal tidak valid")
				return
			}
			seen[id] = true
		}
		e.OwnerID, e.Status = u.UID, "DRAFT"
		id, err := s.AddExam(r.Context(), e)
		if err != nil {
			auth.Fail(w, 500, "gagal menyimpan ujian")
			return
		}
		reply(w, 201, map[string]string{"id": id})
	})
}
