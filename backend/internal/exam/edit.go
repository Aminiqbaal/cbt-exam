package exam

import (
	"context"
	"net/http"
	"time"

	"cbt-exam/internal/auth"
)

// EditStore: edit soal (GDS-033/034), ubah jadwal (GDS-084) dan hapus ujian (GDS-061).
type EditStore interface {
	Store
	UpdateQuestion(ctx context.Context, id string, q Question, answer int) error
	DeleteQuestion(ctx context.Context, id string) error
	// Usage: apakah soal ada di suatu ujian, dan apakah ujian itu sudah dikerjakan.
	Usage(ctx context.Context, questionID string) (used, taken bool, err error)
	ExamByID(ctx context.Context, id string) (Exam, error)
	HasSessions(ctx context.Context, examID string) (bool, error)
	Reschedule(ctx context.Context, id string, start, end time.Time, duration int) error
	DeleteExam(ctx context.Context, id string) error
}

func EditRoutes(mux *http.ServeMux, v auth.Verifier, s EditStore) {
	handle := func(p string, h http.HandlerFunc) { mux.Handle(p, auth.Require(v, h, auth.Admin, auth.Teacher)) }
	mine := func(r *http.Request, owner string) bool {
		u := auth.From(r.Context())
		return u.Role == auth.Admin || u.UID == owner
	}
	done := func(w http.ResponseWriter, err error) {
		if err != nil {
			auth.Fail(w, 500, "operasi gagal")
			return
		}
		w.WriteHeader(204)
	}
	// question memeriksa kepemilikan dan pemakaian soal.
	question := func(w http.ResponseWriter, r *http.Request) (old Question, used, taken, ok bool) {
		old, err := s.Question(r.Context(), r.PathValue("id"))
		if err != nil || !mine(r, old.OwnerID) {
			auth.Fail(w, 404, "soal tidak ditemukan")
			return
		}
		used, taken, err = s.Usage(r.Context(), r.PathValue("id"))
		if err != nil {
			auth.Fail(w, 500, "operasi gagal")
			return
		}
		return old, used, taken, true
	}

	handle("PUT /api/v1/questions/{id}", func(w http.ResponseWriter, r *http.Request) {
		old, used, taken, ok := question(w, r)
		if !ok {
			return
		}
		if taken {
			auth.Fail(w, 409, "soal sudah dikerjakan peserta; simpan sebagai soal baru")
			return
		}
		var q Question
		valid := decode(w, r, &q) && (!blank(q.Text) || q.AudioID != "") && !blank(q.Options...) &&
			len(q.Options) >= 2 && len(q.Options) <= 5 && q.Answer != nil && *q.Answer >= 0 && *q.Answer < len(q.Options)
		if !valid || (used && q.SubjectID != old.SubjectID) {
			auth.Fail(w, 400, "isi soal, pilihan, dan kunci; mapel soal yang dipakai ujian tidak bisa diganti")
			return
		}
		if q.AudioID != "" && q.AudioID != old.AudioID {
			owner, err := s.AudioOwner(r.Context(), q.AudioID)
			if err != nil || !mine(r, owner) {
				auth.Fail(w, 400, "audio tidak valid")
				return
			}
		}
		if u := auth.From(r.Context()); u.Role == auth.Teacher && !s.Assigned(r.Context(), u.UID, "", q.SubjectID) {
			auth.Fail(w, 403, "Anda tidak mengampu mata pelajaran ini")
			return
		}
		q.OwnerID = old.OwnerID
		done(w, s.UpdateQuestion(r.Context(), r.PathValue("id"), q, *q.Answer))
	})

	handle("DELETE /api/v1/questions/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, used, _, ok := question(w, r)
		if !ok {
			return
		}
		if used {
			auth.Fail(w, 409, "soal dipakai ujian; hapus ujiannya dulu")
			return
		}
		done(w, s.DeleteQuestion(r.Context(), r.PathValue("id")))
	})

	exam := func(w http.ResponseWriter, r *http.Request) bool {
		e, err := s.ExamByID(r.Context(), r.PathValue("id"))
		if err != nil || !mine(r, e.OwnerID) {
			auth.Fail(w, 404, "ujian tidak ditemukan")
			return false
		}
		return true
	}
	handle("PATCH /api/v1/exams/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !exam(w, r) {
			return
		}
		var in Exam
		if !decode(w, r, &in) || in.Duration < 1 || in.Duration > 600 || in.StartAt.IsZero() ||
			in.EndAt.Sub(in.StartAt) < time.Duration(in.Duration)*time.Minute {
			auth.Fail(w, 400, "jadwal tidak valid: jarak mulai dan selesai minimal sama dengan durasi")
			return
		}
		done(w, s.Reschedule(r.Context(), r.PathValue("id"), in.StartAt, in.EndAt, in.Duration))
	})
	handle("DELETE /api/v1/exams/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !exam(w, r) {
			return
		}
		taken, err := s.HasSessions(r.Context(), r.PathValue("id"))
		if err == nil && taken {
			auth.Fail(w, 409, "ujian sudah dikerjakan peserta, tidak bisa dihapus")
			return
		}
		if err == nil {
			err = s.DeleteExam(r.Context(), r.PathValue("id"))
		}
		done(w, err)
	})
}
