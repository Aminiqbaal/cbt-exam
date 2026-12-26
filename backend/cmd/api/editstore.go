package main

import (
	"context"
	"time"

	"cbt-exam/internal/exam"

	"cloud.google.com/go/firestore"
)

func (s examStore) UpdateQuestion(ctx context.Context, id string, q exam.Question, answer int) error {
	ref := s.db.Collection("questions").Doc(id)
	return s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		if err := tx.Set(ref, q); err != nil {
			return err
		}
		return tx.Set(ref.Collection("private").Doc("key"), map[string]any{"answerKey": answer})
	})
}

func (s examStore) DeleteQuestion(ctx context.Context, id string) error {
	ref := s.db.Collection("questions").Doc(id)
	return s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		if err := tx.Delete(ref.Collection("private").Doc("key")); err != nil {
			return err
		}
		return tx.Delete(ref)
	})
}

func (s examStore) HasSessions(ctx context.Context, examID string) (bool, error) {
	docs, err := s.db.Collection("exam_sessions").Where("examId", "==", examID).Limit(1).Documents(ctx).GetAll()
	return len(docs) > 0, err
}

func (s examStore) Usage(ctx context.Context, questionID string) (bool, bool, error) {
	docs, err := s.db.Collection("exams").Where("questionIds", "array-contains", questionID).Documents(ctx).GetAll()
	if err != nil {
		return false, false, err
	}
	for _, d := range docs {
		taken, err := s.HasSessions(ctx, d.Ref.ID)
		if err != nil || taken {
			return true, taken, err
		}
	}
	return len(docs) > 0, false, nil
}

func (s examStore) ExamByID(ctx context.Context, id string) (exam.Exam, error) {
	var e exam.Exam
	d, err := s.db.Collection("exams").Doc(id).Get(ctx)
	if err != nil {
		return e, err
	}
	return e, d.DataTo(&e)
}

func (s examStore) Reschedule(ctx context.Context, id string, start, end time.Time, duration int) error {
	_, err := s.db.Collection("exams").Doc(id).Update(ctx, []firestore.Update{
		{Path: "startAt", Value: start}, {Path: "endAt", Value: end}, {Path: "duration", Value: duration},
	})
	return err
}

func (s examStore) DeleteExam(ctx context.Context, id string) error {
	_, err := s.db.Collection("exams").Doc(id).Delete(ctx)
	return err
}
