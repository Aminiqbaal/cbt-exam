package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/exam"
	"cbt-exam/internal/limit"
	"cbt-exam/internal/manage"
	"cbt-exam/internal/media"
	"cbt-exam/internal/monitor"
	"cbt-exam/internal/portal"
	"cbt-exam/internal/report"
	"cbt-exam/internal/session"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// Firebase configuration
	firebaseConfig := &firebase.Config{
		ProjectID: "cbt-exam-cf08c",
	}

	var app *firebase.App
	var err error

	// Use Firebase Service Account from environment variable
	// when running on Vercel.
	if credentialsJSON := os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON"); credentialsJSON != "" {
		app, err = firebase.NewApp(
			ctx,
			firebaseConfig,
			option.WithCredentialsJSON([]byte(credentialsJSON)),
		)
	} else {
		// Use Application Default Credentials
		// for local development and Google Cloud Run.
		app, err = firebase.NewApp(ctx, firebaseConfig)
	}

	must(err)

	// Firebase Authentication
	fa, err := app.Auth(ctx)
	must(err)

	// Firestore
	db, err := app.Firestore(ctx)
	must(err)
	defer db.Close()

	// Verify Firebase ID Token
	verify := func(ctx context.Context, t string) (auth.User, error) {
		tok, err := fa.VerifyIDTokenAndCheckRevoked(ctx, t)
		if err != nil {
			return auth.User{}, err
		}

		role, _ := tok.Claims["role"].(string)

		return auth.User{
			UID:  tok.UID,
			Role: role,
		}, nil
	}

	// Audit log
	audit := func(ctx context.Context, r *http.Request, action string) error {
		u := auth.From(ctx)

		_, _, err := db.Collection("audit_logs").Add(ctx, map[string]any{
			"userId":    u.UID,
			"role":      u.Role,
			"action":    action,
			"ip":        r.RemoteAddr,
			"userAgent": r.UserAgent(),
			"createdAt": firestore.ServerTimestamp,
		})

		return err
	}

	// User roles
	all := []string{
		auth.Admin,
		auth.Teacher,
		auth.Student,
	}

	// HTTP router
	mux := http.NewServeMux()

	// Public endpoint: API status
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"app":    "CBT Exam API",
			"status": "ok",
		})
	})

	// Public endpoint: Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_ = json.NewEncoder(w).Encode(map[string]string{
			"app":    "CBT Exam API",
			"status": "ok",
		})
	})

	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, auth.Require(verify, h, all...))
	}

	// ADM-001/009, GDS-001, STM-001
	handle("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if err := audit(r.Context(), r, "LOGIN"); err != nil {
			slog.Error("audit", "error", err)
			auth.Fail(w, 500, "gagal mencatat login")
			return
		}

		w.WriteHeader(204)
	})

	// ADM-002, GDS-002, STM-002
	// Revoke all user refresh tokens.
	handle("POST /api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if err := fa.RevokeRefreshTokens(
			r.Context(),
			auth.From(r.Context()).UID,
		); err != nil {
			auth.Fail(w, 500, "gagal logout")
			return
		}

		if err := audit(r.Context(), r, "LOGOUT"); err != nil {
			slog.Error("audit", "error", err)
		}

		w.WriteHeader(204)
	})

	// STM-005
	handle("GET /api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		doc, err := db.Collection("users").
			Doc(auth.From(r.Context()).UID).
			Get(r.Context())

		if err != nil {
			auth.Fail(w, 404, "profil tidak ditemukan")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(doc.Data())
	})

	// Register application routes
	manage.Routes(mux, verify, store{db, fa})

	exam.Routes(mux, verify, examStore{db})
	exam.EditRoutes(mux, verify, examStore{db})

	manage.StudentAdminRoutes(mux, verify, store{db, fa})
	manage.StudentRoutes(mux, verify, store{db, fa})

	session.Routes(mux, verify, sessionStore{examStore{db}, fa})
	monitor.Routes(mux, verify, sessionStore{examStore{db}, fa})
	report.Routes(mux, verify, sessionStore{examStore{db}, fa})
	portal.Routes(mux, verify, sessionStore{examStore{db}, fa})
	portal.ProfileRoutes(mux, verify, sessionStore{examStore{db}, fa})

	// Firebase Storage (optional)
	var bucket *storage.BucketHandle

	if name := os.Getenv("STORAGE_BUCKET"); name != "" {
		sc, err := app.Storage(ctx)
		must(err)

		bucket, err = sc.Bucket(name)
		must(err)
	}

	media.Routes(
		mux,
		verify,
		mediaStore{
			sessionStore{examStore{db}, fa},
			bucket,
		},
	)

	// HTTP server
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           limit.New(mux, 240, time.Minute),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("server berjalan", "port", port)

	must(srv.ListenAndServe())
}

func must(err error) {
	if err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}
