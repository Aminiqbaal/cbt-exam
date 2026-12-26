// Package auth: verifikasi token dan RBAC (ADM-006..008, GDS-006, STM-006).
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

const (
	Admin   = "ADM"
	Teacher = "GDS"
	Student = "STM"
)

type User struct {
	UID  string `json:"uid"`
	Role string `json:"role"`
}

type Verifier func(ctx context.Context, token string) (User, error)

type key struct{}

func From(ctx context.Context) User { u, _ := ctx.Value(key{}).(User); return u }

func Fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// Require menolak request tanpa token sah atau tanpa role yang diizinkan.
func Require(v Verifier, next http.HandlerFunc, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			Fail(w, 401, "token diperlukan")
			return
		}
		u, err := v(r.Context(), token)
		if err != nil {
			Fail(w, 401, "token tidak valid")
			return
		}
		for _, role := range roles {
			if u.Role == role {
				next(w, r.WithContext(context.WithValue(r.Context(), key{}, u)))
				return
			}
		}
		Fail(w, 403, "akses ditolak")
	})
}
