// Package media: audio soal (GDS-049..) dan pemutaran satu kali (STM-074..).
package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
	"cbt-exam/internal/session"
)

const maxBytes = 10 << 20

var ErrUsed = errors.New("audio sudah diputar")

type Store interface {
	SaveAudio(ctx context.Context, owner, mime string, data []byte) (string, error)
	Audio(ctx context.Context, id string) (owner, mime string, data []byte, err error)
	Session(ctx context.Context, id string) (session.Session, error)
	Exam(ctx context.Context, id string) (session.Exam, error)
	Question(ctx context.Context, id string) (exam.Question, error)
	Claim(ctx context.Context, sessionID, questionID string) error // atomik; ErrUsed bila sudah ada
}

// Sniff mengenali format dari isi berkas, bukan dari nama atau header.
func Sniff(b []byte) string {
	switch {
	case len(b) < 12:
	case bytes.HasPrefix(b, []byte("ID3")), b[0] == 0xFF && b[1]&0xE0 == 0xE0:
		return "audio/mpeg"
	case bytes.HasPrefix(b, []byte("RIFF")) && string(b[8:12]) == "WAVE":
		return "audio/wav"
	case bytes.HasPrefix(b, []byte("OggS")):
		return "audio/ogg"
	case string(b[4:8]) == "ftyp":
		return "audio/mp4"
	case bytes.HasPrefix(b, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return "audio/webm"
	}
	return ""
}

func send(w http.ResponseWriter, mime string, data []byte) {
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	handle := func(p string, h http.HandlerFunc, roles ...string) { mux.Handle(p, auth.Require(v, h, roles...)) }

	handle("POST /api/v1/audio", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
		mime := Sniff(data)
		if err != nil || mime == "" {
			auth.Fail(w, 400, "berkas harus audio (MP3, WAV, OGG, M4A, WEBM) maksimal 10 MB")
			return
		}
		id, err := s.SaveAudio(r.Context(), auth.From(r.Context()).UID, mime, data)
		if err != nil {
			auth.Fail(w, 500, "gagal menyimpan audio")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": id})
	}, auth.Admin, auth.Teacher)

	handle("GET /api/v1/audio/{id}", func(w http.ResponseWriter, r *http.Request) {
		u := auth.From(r.Context())
		owner, mime, data, err := s.Audio(r.Context(), r.PathValue("id"))
		if err != nil || (u.Role == auth.Teacher && owner != u.UID) {
			auth.Fail(w, 404, "audio tidak ditemukan")
			return
		}
		send(w, mime, data)
	}, auth.Admin, auth.Teacher)

	handle("POST /api/v1/student/exams/{id}/audio/{qid}", func(w http.ResponseWriter, r *http.Request) {
		ctx, qid := r.Context(), r.PathValue("qid")
		ss, err := s.Session(ctx, r.PathValue("id")+"_"+auth.From(ctx).UID)
		if err != nil || ss.Status != "IN_PROGRESS" || !time.Now().Before(ss.Deadline) {
			auth.Fail(w, 403, "tidak ada sesi aktif")
			return
		}
		e, err := s.Exam(ctx, ss.ExamID)
		if err != nil || !slices.Contains(e.QuestionIDs, qid) {
			auth.Fail(w, 404, "soal tidak ada di ujian ini")
			return
		}
		q, err := s.Question(ctx, qid)
		if err != nil || q.AudioID == "" {
			auth.Fail(w, 404, "soal tidak memiliki audio")
			return
		}
		// Berkas dibaca dulu agar kegagalan baca tidak menghanguskan jatah putar.
		_, mime, data, err := s.Audio(ctx, q.AudioID)
		if err != nil {
			auth.Fail(w, 500, "audio gagal dimuat")
			return
		}
		if err := s.Claim(ctx, ss.ID, qid); errors.Is(err, ErrUsed) {
			auth.Fail(w, 409, err.Error())
			return
		} else if err != nil {
			auth.Fail(w, 500, "audio gagal dimuat")
			return
		}
		send(w, mime, data)
	}, auth.Student)
}
