package main

import (
	"context"

	"cbt-exam/internal/auth"

	"cloud.google.com/go/firestore"
	fbauth "firebase.google.com/go/v4/auth"
)

type store struct {
	db *firestore.Client
	fa *fbauth.Client
}

func (s store) List(ctx context.Context, col, after string) ([]map[string]any, error) {
	q := s.db.Collection(col).OrderBy(firestore.DocumentID, firestore.Asc).Limit(20)
	if after != "" {
		q = q.StartAfter(after)
	}
	docs, err := q.Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, d := range docs {
		m := d.Data()
		m["id"] = d.Ref.ID
		out = append(out, m)
	}
	return out, nil
}

func (s store) Create(ctx context.Context, col string, data map[string]any) (string, error) {
	ref := s.db.Collection(col).NewDoc()
	_, err := ref.Create(ctx, data)
	return ref.ID, err
}

func (s store) CreateUser(ctx context.Context, email, password, name, role string) (string, error) {
	u, err := s.fa.CreateUser(ctx, (&fbauth.UserToCreate{}).Email(email).Password(password).DisplayName(name))
	if err != nil {
		return "", err
	}
	if err = s.fa.SetCustomUserClaims(ctx, u.UID, map[string]any{"role": role}); err == nil {
		_, err = s.db.Collection("users").Doc(u.UID).Create(ctx, map[string]any{
			"email": email, "name": name, "role": role, "active": true, "createdAt": firestore.ServerTimestamp,
		})
	}
	if err != nil {
		_ = s.fa.DeleteUser(ctx, u.UID) // jangan tinggalkan akun setengah jadi
	}
	return u.UID, err
}

func (s store) SetActive(ctx context.Context, col, id string, active bool) error {
	if col == "users" {
		if _, err := s.fa.UpdateUser(ctx, id, (&fbauth.UserToUpdate{}).Disabled(!active)); err != nil {
			return err
		}
		if !active {
			if err := s.fa.RevokeRefreshTokens(ctx, id); err != nil {
				return err
			}
		}
	}
	_, err := s.db.Collection(col).Doc(id).Update(ctx, []firestore.Update{{Path: "active", Value: active}})
	return err
}

func (s store) Audit(ctx context.Context, action, target string) error {
	_, _, err := s.db.Collection("audit_logs").Add(ctx, map[string]any{
		"userId": auth.From(ctx).UID, "action": action, "target": target, "createdAt": firestore.ServerTimestamp,
	})
	return err
}

func (s store) Edit(ctx context.Context, col, id string, fields map[string]any) error {
	updates := []firestore.Update{}
	for k, v := range fields {
		updates = append(updates, firestore.Update{Path: k, Value: v})
	}
	_, err := s.db.Collection(col).Doc(id).Update(ctx, updates)
	return err
}

func (s store) StudentUsers(ctx context.Context) ([]map[string]any, error) {
	docs, err := s.db.Collection("users").Where("role", "==", "STM").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, d := range docs {
		m := d.Data()
		out = append(out, map[string]any{"id": d.Ref.ID, "name": m["name"], "email": m["email"], "active": m["active"], "identityNumber": m["identityNumber"]})
	}
	return out, nil
}

func (s store) RoleOf(ctx context.Context, uid string) (string, error) {
	u, err := s.fa.GetUser(ctx, uid)
	if err != nil {
		return "", err
	}
	role, _ := u.CustomClaims["role"].(string)
	return role, nil
}
