package main

import (
	"context"
	"errors"

	"cloud.google.com/go/firestore"
)

// Assigned: nilai kosong berarti kelas atau mapel apa saja.
func (s examStore) Assigned(ctx context.Context, uid, classID, subjectID string) bool {
	q := s.db.Collection("teaching_assignments").Where("teacherId", "==", uid)
	if classID != "" {
		q = q.Where("classId", "==", classID)
	}
	if subjectID != "" {
		q = q.Where("subjectId", "==", subjectID)
	}
	docs, err := q.Limit(1).Documents(ctx).GetAll()
	return err == nil && len(docs) > 0
}

func (s sessionStore) User(ctx context.Context, uid string) (map[string]any, error) {
	d, err := s.doc("users", uid).Get(ctx)
	if err != nil {
		return nil, err
	}
	return d.Data(), nil
}

func (s sessionStore) name(ctx context.Context, col string, id any) any {
	if key, ok := id.(string); ok && key != "" {
		if d, err := s.doc(col, key).Get(ctx); err == nil {
			return d.Data()["name"]
		}
	}
	return id
}

func (s sessionStore) Teaching(ctx context.Context, field, value string) ([]map[string]any, error) {
	q := s.db.Collection("teaching_assignments").Query
	if field != "" {
		q = q.Where(field, "==", value)
	}
	docs, err := q.Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, d := range docs {
		m := d.Data()
		m["class"] = s.name(ctx, "classes", m["classId"])
		m["subject"] = s.name(ctx, "subjects", m["subjectId"])
		m["teacher"] = s.name(ctx, "users", m["teacherId"])
		out = append(out, m)
	}
	return out, nil
}

func (s sessionStore) memberField(ctx context.Context, where, value, get string) ([]string, error) {
	docs, err := s.db.Collection("class_members").Where(where, "==", value).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, d := range docs {
		v, _ := d.Data()[get].(string)
		out = append(out, v)
	}
	return out, nil
}

func (s sessionStore) Classes(ctx context.Context, uid string) ([]string, error) {
	return s.memberField(ctx, "userId", uid, "classId")
}

func (s sessionStore) Students(ctx context.Context, classID string) ([]string, error) {
	return s.memberField(ctx, "classId", classID, "userId")
}

func (s sessionStore) Assign(ctx context.Context, email, classID, subjectID string) error {
	u, err := s.fa.GetUserByEmail(ctx, email)
	if err != nil || u.CustomClaims["role"] != "GDS" {
		return errors.New("bukan guru")
	}
	for col, id := range map[string]string{"classes": classID, "subjects": subjectID} {
		if _, err := s.doc(col, id).Get(ctx); err != nil {
			return err
		}
	}
	_, err = s.doc("teaching_assignments", classID+"_"+subjectID+"_"+u.UID).Set(ctx, map[string]any{
		"teacherId": u.UID, "classId": classID, "subjectId": subjectID, "createdAt": firestore.ServerTimestamp,
	})
	return err
}

func (s sessionStore) StudentUsers(ctx context.Context) ([]map[string]any, error) {
	docs, err := s.db.Collection("users").Where("role", "==", "STM").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, d := range docs {
		m := d.Data()
		out = append(out, map[string]any{"id": d.Ref.ID, "name": m["name"], "email": m["email"], "active": m["active"]})
	}
	return out, nil
}

func (s sessionStore) UpdateProfile(ctx context.Context, uid string, fields map[string]any) error {
	_, err := s.doc("users", uid).Set(ctx, fields, firestore.MergeAll)
	return err
}
