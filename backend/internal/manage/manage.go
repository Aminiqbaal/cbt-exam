// Package manage: User, Academic, Class, Subject (ADM-025.., ADM-043.., ADM-052.., ADM-061..).
package manage

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"cbt-exam/internal/auth"
)

type Store interface {
	Edit(ctx context.Context, col, id string, fields map[string]any) error
	List(ctx context.Context, col, after string) ([]map[string]any, error)
	Create(ctx context.Context, col string, data map[string]any) (string, error)
	CreateUser(ctx context.Context, email, password, name, role string) (string, error)
	SetActive(ctx context.Context, col, id string, active bool) error
	Audit(ctx context.Context, action, target string) error
}

var resources = map[string]bool{"users": true, "academic_years": true, "semesters": true,
	"faculties": true, "study_programs": true, "departments": true, "classes": true, "subjects": true}

type input struct {
	Code, Name, Email, Password, Role string
}

// Routes mendaftarkan endpoint; semuanya khusus Administrator.
func Routes(mux *http.ServeMux, v auth.Verifier, s Store) {
	handle := func(p string, h http.HandlerFunc) {
		mux.Handle(p, auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
			if !resources[r.PathValue("res")] {
				auth.Fail(w, 404, "resource tidak dikenal")
				return
			}
			h(w, r)
		}, auth.Admin))
	}
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	audit := func(r *http.Request, action, id string) {
		// Kegagalan audit tidak membatalkan perubahan yang sudah tersimpan.
		_ = s.Audit(r.Context(), action, r.PathValue("res")+"/"+id)
	}

	handle("GET /api/v1/manage/{res}", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.List(r.Context(), r.PathValue("res"), r.URL.Query().Get("after"))
		if err != nil {
			auth.Fail(w, 500, "gagal memuat data")
			return
		}
		reply(w, 200, items)
	})
	handle("POST /api/v1/manage/{res}", func(w http.ResponseWriter, r *http.Request) {
		var in input
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in) != nil || strings.TrimSpace(in.Name) == "" {
			auth.Fail(w, 400, "nama wajib diisi")
			return
		}
		var id string
		var err error
		if res := r.PathValue("res"); res == "users" {
			validRole := in.Role == auth.Admin || in.Role == auth.Teacher || in.Role == auth.Student
			if !validRole || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
				auth.Fail(w, 400, "email, role, atau password (min. 8) tidak valid")
				return
			}
			id, err = s.CreateUser(r.Context(), in.Email, in.Password, in.Name, in.Role)
		} else {
			if strings.TrimSpace(in.Code) == "" {
				auth.Fail(w, 400, "kode wajib diisi")
				return
			}
			id, err = s.Create(r.Context(), res, map[string]any{"code": in.Code, "name": in.Name, "active": true})
		}
		if err != nil {
			auth.Fail(w, 409, "data gagal dibuat")
			return
		}
		audit(r, "CREATE", id)
		reply(w, 201, map[string]string{"id": id})
	})
	// ADM-028/053/062: ubah nama (dan kode untuk data akademik).
	handle("PUT /api/v1/manage/{res}/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in input
		res, id := r.PathValue("res"), r.PathValue("id")
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil || strings.TrimSpace(in.Name) == "" ||
			(res != "users" && strings.TrimSpace(in.Code) == "") {
			auth.Fail(w, 400, "nama dan kode wajib diisi")
			return
		}
		fields := map[string]any{"name": in.Name}
		if res != "users" {
			fields["code"] = in.Code
		}
		if s.Edit(r.Context(), res, id, fields) != nil {
			auth.Fail(w, 500, "gagal menyimpan")
			return
		}
		audit(r, "EDIT", id)
		w.WriteHeader(204)
	})
	handle("PATCH /api/v1/manage/{res}/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Active *bool }
		id := r.PathValue("id")
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil || in.Active == nil {
			auth.Fail(w, 400, "field active wajib")
			return
		}
		if r.PathValue("res") == "users" && id == auth.From(r.Context()).UID && !*in.Active {
			auth.Fail(w, 400, "tidak bisa menonaktifkan akun sendiri")
			return
		}
		if s.SetActive(r.Context(), r.PathValue("res"), id, *in.Active) != nil {
			auth.Fail(w, 500, "gagal mengubah status")
			return
		}
		audit(r, "SET_ACTIVE", id)
		w.WriteHeader(204)
	})
}
