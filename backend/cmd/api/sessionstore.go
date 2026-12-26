package main

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"

	"cbt-exam/internal/auth"
	"cbt-exam/internal/session"

	"cloud.google.com/go/firestore"
	fbauth "firebase.google.com/go/v4/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type sessionStore struct {
	examStore
	fa *fbauth.Client
}

func (s sessionStore) doc(col, id string) *firestore.DocumentRef { return s.db.Collection(col).Doc(id) }

func (s sessionStore) Enroll(ctx context.Context, email, classID string) error {
	u, err := s.fa.GetUserByEmail(ctx, email)
	if err != nil || u.CustomClaims["role"] != "STM" {
		return errors.New("bukan siswa")
	}
	if _, err = s.doc("classes", classID).Get(ctx); err != nil {
		return err
	}
	_, err = s.doc("class_members", classID+"_"+u.UID).Set(ctx, map[string]any{"classId": classID, "userId": u.UID})
	return err
}

func (s sessionStore) Publish(ctx context.Context, id string, u auth.User, custom string) (string, error) {
	e, err := s.Exam(ctx, id)
	if err != nil || (u.Role == auth.Teacher && e.OwnerID != u.UID) {
		return "", errors.New("ditolak")
	}
	token := custom
	if token == "" {
		token = e.Token
	}
	if token == "" {
		b := make([]byte, 5)
		if _, err = rand.Read(b); err != nil {
			return "", err
		}
		token = base32.StdEncoding.EncodeToString(b)[:6]
	}
	_, err = s.doc("exams", id).Update(ctx, []firestore.Update{{Path: "status", Value: "PUBLISHED"}, {Path: "token", Value: token}})
	return token, err
}

func (s sessionStore) Available(ctx context.Context, uid string) ([]map[string]any, error) {
	members, err := s.db.Collection("class_members").Where("userId", "==", uid).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, m := range members {
		docs, err := s.db.Collection("exams").Where("classId", "==", m.Data()["classId"]).Documents(ctx).GetAll()
		if err != nil {
			return nil, err
		}
		for _, d := range docs {
			x := d.Data()
			if x["status"] == "PUBLISHED" { // token dan daftar soal tidak ikut dikirim
				out = append(out, map[string]any{"id": d.Ref.ID, "title": x["title"], "duration": x["duration"], "startAt": x["startAt"], "endAt": x["endAt"]})
			}
		}
	}
	return out, nil
}

func (s sessionStore) Exam(ctx context.Context, id string) (e session.Exam, err error) {
	d, err := s.doc("exams", id).Get(ctx)
	if err != nil {
		return e, err
	}
	// DataTo tidak andal untuk struct tertanam, jadi dibaca dua kali.
	if err = d.DataTo(&e.Exam); err != nil {
		return e, err
	}
	e.Token, _ = d.Data()["token"].(string)
	return e, nil
}

func (s sessionStore) Member(ctx context.Context, classID, uid string) bool {
	_, err := s.doc("class_members", classID+"_"+uid).Get(ctx)
	return err == nil
}

func (s sessionStore) Start(ctx context.Context, ss session.Session) (session.Session, error) {
	_, err := s.doc("exam_sessions", ss.ID).Create(ctx, ss)
	if status.Code(err) == codes.AlreadyExists {
		return s.Session(ctx, ss.ID)
	}
	return ss, err
}

func (s sessionStore) Session(ctx context.Context, id string) (ss session.Session, err error) {
	d, err := s.doc("exam_sessions", id).Get(ctx)
	if err != nil {
		return ss, err
	}
	err = d.DataTo(&ss)
	ss.ID = id
	return ss, err
}

func (s sessionStore) Answers(ctx context.Context, sid string) (map[string]int, error) {
	docs, err := s.db.Collection("exam_answers").Where("sessionId", "==", sid).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, d := range docs {
		q, _ := d.Data()["questionId"].(string)
		a, _ := d.Data()["answer"].(int64)
		out[q] = int(a)
	}
	return out, nil
}

func (s sessionStore) Save(ctx context.Context, sid, qid string, answer int) error {
	return s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		d, err := tx.Get(s.doc("exam_sessions", sid))
		if err != nil {
			return err
		}
		if d.Data()["status"] != "IN_PROGRESS" {
			return errors.New("sesi berakhir")
		}
		return tx.Set(s.doc("exam_answers", sid+"_"+qid), map[string]any{
			"sessionId": sid, "questionId": qid, "answer": answer, "savedAt": firestore.ServerTimestamp,
		})
	})
}

func (s sessionStore) Finish(ctx context.Context, sid, state string) error {
	ref := s.doc("exam_sessions", sid)
	err := s.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		d, err := tx.Get(ref)
		if err != nil || d.Data()["status"] != "IN_PROGRESS" {
			return err
		}
		return tx.Update(ref, []firestore.Update{{Path: "status", Value: state}, {Path: "submittedAt", Value: firestore.ServerTimestamp}})
	})
	if err != nil {
		return err
	}
	ss, err := s.Session(ctx, sid)
	if err != nil {
		return err
	}
	e, err := s.Exam(ctx, ss.ExamID)
	if err != nil {
		return err
	}
	keys := map[string]int{}
	for _, q := range e.QuestionIDs {
		d, err := s.doc("questions", q).Collection("private").Doc("key").Get(ctx)
		if err != nil {
			return err
		}
		k, _ := d.Data()["answerKey"].(int64)
		keys[q] = int(k)
	}
	answers, err := s.Answers(ctx, sid)
	if err != nil {
		return err
	}
	_, err = s.doc("exam_results", sid).Create(ctx, map[string]any{
		"examId": ss.ExamID, "userId": ss.UserID, "score": session.Score(keys, answers, e.Penalty), "published": false,
	})
	if status.Code(err) == codes.AlreadyExists {
		return nil
	}
	return err
}

func (s sessionStore) Violation(ctx context.Context, ss session.Session, kind string) (int, error) {
	_, _, err := s.db.Collection("exam_violations").Add(ctx, map[string]any{
		"userId": ss.UserID, "examId": ss.ExamID, "sessionId": ss.ID, "type": kind,
		"action": "RECORDED", "serverTime": firestore.ServerTimestamp,
	})
	if err != nil {
		return 0, err
	}
	docs, err := s.db.Collection("exam_violations").Where("sessionId", "==", ss.ID).Documents(ctx).GetAll()
	return len(docs), err
}
