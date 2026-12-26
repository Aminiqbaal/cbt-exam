package manage

import (
	"encoding/json"
	"net/http"
	"strings"

	"cbt-exam/internal/auth"
)

// StudentRoutes: Admin dan Guru membuat akun; role selalu STM, apa pun isi request.
func StudentRoutes(mux *http.ServeMux, v auth.Verifier, s Store) {
	mux.Handle("POST /api/v1/students", auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
		var in input
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil ||
			strings.TrimSpace(in.Name) == "" || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
			auth.Fail(w, 400, "nama, email, dan password (min. 8) wajib diisi")
			return
		}
		id, err := s.CreateUser(r.Context(), in.Email, in.Password, in.Name, auth.Student)
		if err != nil {
			auth.Fail(w, 409, "akun gagal dibuat; email mungkin sudah terdaftar")
			return
		}
		_ = s.Audit(r.Context(), "CREATE_STUDENT", "users/"+id)
		w.WriteHeader(201)
	}, auth.Admin, auth.Teacher))
}
