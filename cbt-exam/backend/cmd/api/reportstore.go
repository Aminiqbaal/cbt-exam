package main

import (
	"context"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/report"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s sessionStore) Items(ctx context.Context, examID string) ([]report.Item, error) {
	e, err := s.Exam(ctx, examID)
	if err != nil {
		return nil, err
	}
	sessions, err := s.db.Collection("exam_sessions").Where("examId", "==", examID).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	all := []map[string]int{}
	for _, d := range sessions {
		if d.Data()["status"] == "IN_PROGRESS" {
			continue
		}
		answers, err := s.Answers(ctx, d.Ref.ID)
		if err != nil {
			return nil, err
		}
		all = append(all, answers)
	}
	out := []report.Item{}
	for _, id := range e.QuestionIDs {
		q, err := s.Question(ctx, id)
		if err != nil {
			return nil, err
		}
		key, err := s.doc("questions", id).Collection("private").Doc("key").Get(ctx)
		if err != nil {
			return nil, err
		}
		k, _ := key.Data()["answerKey"].(int64)
		item := report.Item{Text: q.Text, Total: len(all)}
		for _, answers := range all {
			if a, ok := answers[id]; ok && a == int(k) {
				item.Correct++
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s sessionStore) Recent(ctx context.Context, col string) ([]map[string]any, error) {
	docs, err := s.db.Collection(col).OrderBy("createdAt", firestore.Desc).Limit(50).Documents(ctx).GetAll()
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

func (s sessionStore) Announce(ctx context.Context, title, message, author string) error {
	_, _, err := s.db.Collection("announcements").Add(ctx, map[string]any{
		"title": title, "message": message, "authorId": author, "createdAt": firestore.ServerTimestamp,
	})
	return err
}

func (s sessionStore) Settings(ctx context.Context) (map[string]any, error) {
	d, err := s.doc("system_settings", "general").Get(ctx)
	if status.Code(err) == codes.NotFound {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	return d.Data(), nil
}

func (s sessionStore) SaveSettings(ctx context.Context, institution string) error {
	_, err := s.doc("system_settings", "general").Set(ctx, map[string]any{"institution": institution})
	return err
}

func (s sessionStore) Audit(ctx context.Context, action, target string) error {
	_, _, err := s.db.Collection("audit_logs").Add(ctx, map[string]any{
		"userId": auth.From(ctx).UID, "role": auth.From(ctx).Role, "action": action,
		"target": target, "createdAt": firestore.ServerTimestamp,
	})
	return err
}
