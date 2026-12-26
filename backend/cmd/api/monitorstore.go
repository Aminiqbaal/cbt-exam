package main

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
)

func (s sessionStore) Rows(ctx context.Context, examID string) ([]map[string]any, error) {
	docs, err := s.db.Collection("exam_sessions").Where("examId", "==", examID).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	violations, err := s.db.Collection("exam_violations").Where("examId", "==", examID).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	count := map[any]int{}
	for _, v := range violations {
		count[v.Data()["sessionId"]]++
	}
	out := []map[string]any{}
	for _, d := range docs {
		ss, err := s.Session(ctx, d.Ref.ID)
		if err != nil {
			return nil, err
		}
		// Selesaikan sesi kedaluwarsa, termasuk yang browsernya sudah ditutup.
		expired := ss.Status == "IN_PROGRESS" && time.Now().After(ss.Deadline)
		if expired {
			ss.Status = "AUTO_SUBMITTED"
		}
		if ss.Status != "IN_PROGRESS" {
			if err := s.Finish(ctx, ss.ID, ss.Status); err != nil {
				return nil, err
			}
		}
		answers, err := s.Answers(ctx, ss.ID)
		if err != nil {
			return nil, err
		}
		row := map[string]any{"userId": ss.UserID, "name": ss.UserID, "status": ss.Status, "answered": len(answers), "violations": count[ss.ID]}
		if u, err := s.doc("users", ss.UserID).Get(ctx); err == nil {
			row["name"] = u.Data()["name"]
		}
		if res, err := s.doc("exam_results", ss.ID).Get(ctx); err == nil {
			row["score"], row["published"] = res.Data()["score"], res.Data()["published"]
		}
		out = append(out, row)
	}
	return out, nil
}

func (s sessionStore) Extend(ctx context.Context, sid string, add time.Duration) error {
	ref := s.doc("exam_sessions", sid)
	return s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		d, err := tx.Get(ref)
		if err != nil {
			return err
		}
		deadline, ok := d.Data()["deadline"].(time.Time)
		if !ok || d.Data()["status"] != "IN_PROGRESS" || time.Now().After(deadline) {
			return errors.New("sesi sudah berakhir")
		}
		return tx.Update(ref, []firestore.Update{{Path: "deadline", Value: deadline.Add(add)}})
	})
}

func (s sessionStore) SetScore(ctx context.Context, sid string, score float64, reason, actor string) error {
	ref := s.doc("exam_results", sid)
	return s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		d, err := tx.Get(ref)
		if err != nil {
			return err
		}
		if err := tx.Create(s.db.Collection("exam_grades").NewDoc(), map[string]any{
			"sessionId": sid, "oldScore": d.Data()["score"], "score": score, "reason": reason,
			"actorId": actor, "createdAt": firestore.ServerTimestamp,
		}); err != nil {
			return err
		}
		return tx.Update(ref, []firestore.Update{{Path: "score", Value: score}})
	})
}

func (s sessionStore) PublishResults(ctx context.Context, examID string) error {
	docs, err := s.db.Collection("exam_results").Where("examId", "==", examID).Documents(ctx).GetAll()
	if err != nil {
		return err
	}
	for _, d := range docs {
		if _, err := d.Ref.Update(ctx, []firestore.Update{{Path: "published", Value: true}}); err != nil {
			return err
		}
	}
	return nil
}

func (s sessionStore) MyResults(ctx context.Context, uid string) ([]map[string]any, error) {
	docs, err := s.db.Collection("exam_results").Where("userId", "==", uid).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, d := range docs {
		if d.Data()["published"] != true {
			continue
		}
		id, _ := d.Data()["examId"].(string)
		e, err := s.Exam(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"title": e.Title, "score": d.Data()["score"], "passScore": e.PassScore})
	}
	return out, nil
}
