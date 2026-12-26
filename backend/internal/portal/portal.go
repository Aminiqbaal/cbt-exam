// Package portal: dashboard dan profil (GDS-007.., STM-009..), pengampu (ADM-057).
package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/session"
)

type Store interface {
	StudentUsers(ctx context.Context) ([]map[string]any, error)
	User(ctx context.Context, uid string) (map[string]any, error)
	Teaching(ctx context.Context, field, value string) ([]map[string]any, error)
	Classes(ctx context.Context, studentUID string) ([]string, error)
	Students(ctx context.Context, classID string) ([]string, error)
	List(ctx context.Context, col, owner string) ([]map[string]any, error)
	Available(ctx context.Context, uid string) ([]map[string]any, error)
	Session(ctx context.Context, id string) (session.Session, error)
	Assign(ctx context.Context, email, classID, subjectID string) error
}

// State menentukan status jadwal peserta (STM-055) dari jam server.
func State(now, start, end time.Time, sessionStatus string) string {
	switch {
	case sessionStatus != "" && sessionStatus != "IN_PROGRESS":
		return "SELESAI"
	case now.Before(start):
		return "MENDATANG"
	case now.Before(end):
		return "AKTIF"
	}
	return "TERLEWAT"
}

func dashboard(ctx context.Context, s Store, u auth.User) (map[string]any, error) {
	profile, err := s.User(ctx, u.UID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"profile": profile, "stats": map[string]int{}, "teaching": []map[string]any{}, "exams": []map[string]any{}}
	teaching := []map[string]any{}
	switch u.Role {
	case auth.Teacher:
		if teaching, err = s.Teaching(ctx, "teacherId", u.UID); err != nil {
			return nil, err
		}
		students := map[string]bool{}
		classes := map[string]bool{}
		for _, t := range teaching {
			id, _ := t["classId"].(string)
			classes[id] = true
			members, err := s.Students(ctx, id)
			if err != nil {
				return nil, err
			}
			for _, m := range members {
				students[m] = true
			}
		}
		questions, err := s.List(ctx, "questions", u.UID)
		if err != nil {
			return nil, err
		}
		exams, err := s.List(ctx, "exams", u.UID)
		if err != nil {
			return nil, err
		}
		out["stats"] = map[string]int{"Kelas": len(classes), "Peserta": len(students), "Soal": len(questions), "Ujian": len(exams)}
		out["exams"] = exams
	case auth.Student:
		ids, err := s.Classes(ctx, u.UID)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			t, err := s.Teaching(ctx, "classId", id)
			if err != nil {
				return nil, err
			}
			teaching = append(teaching, t...)
		}
		exams, err := s.Available(ctx, u.UID)
		if err != nil {
			return nil, err
		}
		stats := map[string]int{"AKTIF": 0, "MENDATANG": 0, "SELESAI": 0}
		for _, e := range exams {
			id, _ := e["id"].(string)
			start, _ := e["startAt"].(time.Time)
			end, _ := e["endAt"].(time.Time)
			ss, _ := s.Session(ctx, id+"_"+u.UID) // belum ada sesi = status kosong
			state := State(time.Now(), start, end, ss.Status)
			e["status"] = state
			stats[state]++
		}
		out["stats"], out["exams"] = stats, exams
	}
	out["teaching"] = teaching
	return out, nil
}

// overview: riwayat penugasan dan anggota kelas. Guru hanya melihat miliknya.
func overview(ctx context.Context, s Store, u auth.User) (map[string]any, error) {
	field, value := "", ""
	if u.Role == auth.Teacher {
		field, value = "teacherId", u.UID
	}
	assignments, err := s.Teaching(ctx, field, value)
	if err != nil {
		return nil, err
	}
	students, err := s.StudentUsers(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[any]map[string]any{}
	for _, st := range students {
		byID[st["id"]] = st
	}
	classes := map[string]any{}
	for _, a := range assignments {
		id, _ := a["classId"].(string)
		classes[id] = a["class"]
	}
	if u.Role == auth.Admin {
		all, err := s.List(ctx, "classes", "")
		if err != nil {
			return nil, err
		}
		for _, c := range all {
			id, _ := c["id"].(string)
			classes[id] = c["name"]
		}
	}
	members := []map[string]any{}
	for id, name := range classes {
		uids, err := s.Students(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, uid := range uids {
			if st := byID[uid]; st != nil {
				members = append(members, map[string]any{"class": name, "name": st["name"], "email": st["email"]})
			}
		}
	}
	return map[string]any{"assignments": assignments, "members": members, "students": students}, nil
}

func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	mux.Handle("GET /api/v1/me/dashboard", auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
		data, err := dashboard(r.Context(), s, auth.From(r.Context()))
		if err != nil {
			auth.Fail(w, 500, "gagal memuat dashboard")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	}, auth.Admin, auth.Teacher, auth.Student))

	mux.Handle("GET /api/v1/assignments", auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
		data, err := overview(r.Context(), s, auth.From(r.Context()))
		if err != nil {
			auth.Fail(w, 500, "gagal memuat penugasan")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	}, auth.Admin, auth.Teacher))

	mux.Handle("POST /api/v1/assignments", auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, ClassID, SubjectID string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil || in.ClassID == "" || in.SubjectID == "" ||
			s.Assign(r.Context(), in.Email, in.ClassID, in.SubjectID) != nil {
			auth.Fail(w, 400, "guru, kelas, atau mata pelajaran tidak valid")
			return
		}
		w.WriteHeader(204)
	}, auth.Admin))
}
