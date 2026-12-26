// Membuat Administrator pertama: go run ./cmd/seed <email>  (password dari SEED_PASSWORD)
package main

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	fbauth "firebase.google.com/go/v4/auth"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	if len(os.Args) != 2 || len(os.Getenv("SEED_PASSWORD")) < 8 {
		log.Fatal("isi email dan SEED_PASSWORD (minimal 8 karakter)")
	}
	ctx := context.Background()
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: "cbt-exam-cf08c"})
	check(err)
	a, err := app.Auth(ctx)
	check(err)
	db, err := app.Firestore(ctx)
	check(err)
	u, err := a.CreateUser(ctx, (&fbauth.UserToCreate{}).Email(os.Args[1]).Password(os.Getenv("SEED_PASSWORD")))
	check(err)
	check(a.SetCustomUserClaims(ctx, u.UID, map[string]any{"role": "ADM"}))
	_, err = db.Collection("users").Doc(u.UID).Set(ctx, map[string]any{
		"email": os.Args[1], "role": "ADM", "active": true, "createdAt": firestore.ServerTimestamp,
	})
	check(err)
	log.Println("Administrator dibuat:", u.UID)
}
