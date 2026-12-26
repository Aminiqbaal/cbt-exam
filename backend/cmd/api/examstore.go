package main

import (
	"context"

	"cbt-exam/internal/exam"

	"cloud.google.com/go/firestore"
)

type examStore struct{ db *firestore.Client }

func (s examStore) List(ctx context.Context, col, owner string) ([]map[string]any, error) {
	q := s.db.Collection(col).Limit(100)
	if owner != "" {
		q = q.Where("ownerId", "==", owner)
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

func (s examStore) Question(ctx context.Context, id string) (exam.Question, error) {
	var q exam.Question
	d, err := s.db.Collection("questions").Doc(id).Get(ctx)
	if err != nil {
		return q, err
	}
	return q, d.DataTo(&q)
}

// Soal dan kunci ditulis atomik; kunci berada di subkoleksi terpisah.
func (s examStore) AddQuestion(ctx context.Context, q exam.Question, answer int) (string, error) {
	ref := s.db.Collection("questions").NewDoc()
	err := s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		if err := tx.Create(ref, q); err != nil {
			return err
		}
		return tx.Create(ref.Collection("private").Doc("key"), map[string]any{"answerKey": answer})
	})
	return ref.ID, err
}

func (s examStore) AddExam(ctx context.Context, e exam.Exam) (string, error) {
	ref, _, err := s.db.Collection("exams").Add(ctx, e)
	if err != nil {
		return "", err
	}
	return ref.ID, nil
}

func (s examStore) Key(ctx context.Context, id string) (int, error) {
	d, err := s.db.Collection("questions").Doc(id).Collection("private").Doc("key").Get(ctx)
	if err != nil {
		return 0, err
	}
	k, _ := d.Data()["answerKey"].(int64)
	return int(k), nil
}
