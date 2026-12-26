package portal

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"cbt-exam/internal/auth"
)

type ProfileStore interface {
	UpdateProfile(ctx context.Context, uid string, fields map[string]any) error
}

var identityFormat = regexp.MustCompile(`^[A-Za-z0-9./-]{3,30}$`)

// validPhoto hanya menerima JPEG kecil (sudah diperkecil di browser).
func validPhoto(value string) bool {
	raw, ok := strings.CutPrefix(value, "data:image/jpeg;base64,")
	if !ok || len(raw) > 140_000 {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	return err == nil && bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF})
}

// ProfileRoutes: foto dan nomor induk milik sendiri (GDS-164, STM-022, STM-124).
func ProfileRoutes(mux *http.ServeMux, v auth.Verifier, s ProfileStore) {
	mux.Handle("PUT /api/v1/me/profile", auth.Require(v, func(w http.ResponseWriter, r *http.Request) {
		var in struct{ IdentityNumber, Photo *string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18)).Decode(&in) != nil {
			auth.Fail(w, 400, "data tidak valid")
			return
		}
		fields := map[string]any{}
		if in.IdentityNumber != nil {
			if !identityFormat.MatchString(*in.IdentityNumber) {
				auth.Fail(w, 400, "nomor induk harus 3-30 karakter (huruf, angka, titik, garis)")
				return
			}
			fields["identityNumber"] = *in.IdentityNumber
		}
		if in.Photo != nil {
			if !validPhoto(*in.Photo) {
				auth.Fail(w, 400, "foto tidak valid")
				return
			}
			fields["photo"] = *in.Photo
		}
		if len(fields) == 0 {
			auth.Fail(w, 400, "tidak ada perubahan")
			return
		}
		if s.UpdateProfile(r.Context(), auth.From(r.Context()).UID, fields) != nil {
			auth.Fail(w, 500, "gagal menyimpan profil")
			return
		}
		w.WriteHeader(204)
	}, auth.Admin, auth.Teacher, auth.Student))
}
