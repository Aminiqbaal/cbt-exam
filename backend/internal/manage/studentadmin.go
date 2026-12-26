package manage

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"cbt-exam/internal/auth"
)

type StudentStore interface {
	Store
	StudentUsers(ctx context.Context) ([]map[string]any, error)
	RoleOf(ctx context.Context, uid string) (string, error)
}

// StudentAdminRoutes: daftar, ubah nama, dan status akun mahasiswa saja.
func StudentAdminRoutes(mux *http.ServeMux, v auth.Verifier, s StudentStore) {
	handle := func(p string, h http.HandlerFunc) { mux.Handle(p, auth.Require(v, h, auth.Admin, auth.Teacher)) }
	handle("GET /api/v1/students", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.StudentUsers(r.Context())
		if err != nil {
			auth.Fail(w, 500, "gagal memuat mahasiswa")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})
	handle("PUT /api/v1/students/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		// Target wajib mahasiswa, agar dosen tidak bisa mengubah akun dosen atau admin.
		if role, err := s.RoleOf(r.Context(), id); err != nil || role != auth.Student {
			auth.Fail(w, 403, "hanya akun mahasiswa yang boleh diubah")
			return
		}
		var in struct {
			Name   string
			Active *bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil ||
			(strings.TrimSpace(in.Name) == "" && in.Active == nil) {
			auth.Fail(w, 400, "tidak ada perubahan")
			return
		}
		var err error
		if name := strings.TrimSpace(in.Name); name != "" {
			err = s.Edit(r.Context(), "users", id, map[string]any{"name": name})
		}
		if err == nil && in.Active != nil {
			err = s.SetActive(r.Context(), "users", id, *in.Active)
		}
		if err != nil {
			auth.Fail(w, 500, "gagal menyimpan")
			return
		}
		_ = s.Audit(r.Context(), "EDIT_STUDENT", "users/"+id)
		w.WriteHeader(204)
	})
}
