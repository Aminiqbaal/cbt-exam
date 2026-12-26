package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"cbt-exam/internal/media"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// mediaStore memakai Firebase Storage bila bucket diisi, selain itu folder lokal.
type mediaStore struct {
	sessionStore
	bucket *storage.BucketHandle
}

const audioDir = "audio-data"

func (s mediaStore) SaveAudio(ctx context.Context, owner, mime string, data []byte) (string, error) {
	ref := s.db.Collection("audio_files").NewDoc()
	if s.bucket != nil {
		w := s.bucket.Object("audio/" + ref.ID).NewWriter(ctx)
		w.ContentType = mime
		if _, err := w.Write(data); err != nil {
			w.Close()
			return "", err
		}
		if err := w.Close(); err != nil {
			return "", err
		}
	} else {
		if err := os.MkdirAll(audioDir, 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(audioDir, ref.ID), data, 0o600); err != nil {
			return "", err
		}
	}
	_, err := ref.Create(ctx, map[string]any{"ownerId": owner, "mime": mime, "size": len(data), "createdAt": firestore.ServerTimestamp})
	return ref.ID, err
}

func (s mediaStore) Audio(ctx context.Context, id string) (string, string, []byte, error) {
	d, err := s.doc("audio_files", id).Get(ctx)
	if err != nil {
		return "", "", nil, err
	}
	owner, _ := d.Data()["ownerId"].(string)
	mime, _ := d.Data()["mime"].(string)
	var data []byte
	if s.bucket != nil {
		r, err := s.bucket.Object("audio/" + d.Ref.ID).NewReader(ctx)
		if err != nil {
			return "", "", nil, err
		}
		defer r.Close()
		data, err = io.ReadAll(r)
		return owner, mime, data, err
	}
	data, err = os.ReadFile(filepath.Join(audioDir, d.Ref.ID))
	return owner, mime, data, err
}

func (s mediaStore) Claim(ctx context.Context, sid, qid string) error {
	_, err := s.doc("audio_playbacks", sid+"_"+qid).Create(ctx, map[string]any{
		"sessionId": sid, "questionId": qid, "status": "PLAYING", "claimedAt": firestore.ServerTimestamp,
	})
	if status.Code(err) == codes.AlreadyExists {
		return media.ErrUsed
	}
	return err
}

func (s sessionStore) Played(ctx context.Context, sid string) (map[string]bool, error) {
	docs, err := s.db.Collection("audio_playbacks").Where("sessionId", "==", sid).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, d := range docs {
		q, _ := d.Data()["questionId"].(string)
		out[q] = true
	}
	return out, nil
}

func (s examStore) AudioOwner(ctx context.Context, id string) (string, error) {
	d, err := s.db.Collection("audio_files").Doc(id).Get(ctx)
	if err != nil {
		return "", err
	}
	owner, ok := d.Data()["ownerId"].(string)
	if !ok {
		return "", errors.New("audio tidak valid")
	}
	return owner, nil
}
