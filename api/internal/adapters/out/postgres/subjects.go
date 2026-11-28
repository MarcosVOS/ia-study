package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// subjects implements app.Subjects on the transaction.
type subjects struct{ q *db.Queries }

var _ app.Subjects = subjects{}

func (s *txScope) Subjects() app.Subjects { return subjects{q: db.New(s.tx)} }

func (r subjects) Create(ctx context.Context, s subject.Subject) error {
	return r.q.CreateSubject(ctx, db.CreateSubjectParams{
		ID: pgUUID(s.ID), UserID: pgUUID(s.UserID), Name: s.Name,
	})
}

func (r subjects) FindByID(ctx context.Context, userID, id uuid.UUID) (app.SubjectDetailRow, bool, error) {
	row, err := r.q.FindSubject(ctx, db.FindSubjectParams{UserID: pgUUID(userID), ID: pgUUID(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SubjectDetailRow{}, false, nil
	}
	if err != nil {
		return app.SubjectDetailRow{}, false, err
	}
	return app.SubjectDetailRow{
		Subject:       subject.Subject{ID: row.ID.Bytes, UserID: row.UserID.Bytes, Name: row.Name},
		DocumentCount: int(row.DocumentCount),
		QuizCount:     int(row.QuizCount),
	}, true, nil
}

func (r subjects) Rename(ctx context.Context, userID, id uuid.UUID, name string) (app.SubjectDetailRow, bool, error) {
	row, err := r.q.RenameSubject(ctx, db.RenameSubjectParams{
		UserID: pgUUID(userID), ID: pgUUID(id), Name: name,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.SubjectDetailRow{}, false, nil
	}
	if err != nil {
		return app.SubjectDetailRow{}, false, err
	}
	return app.SubjectDetailRow{
		Subject:       subject.Subject{ID: row.ID.Bytes, UserID: row.UserID.Bytes, Name: row.Name},
		DocumentCount: int(row.DocumentCount),
		QuizCount:     int(row.QuizCount),
	}, true, nil
}

func (r subjects) Delete(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	rows, err := r.q.DeleteUserSubject(ctx, db.DeleteUserSubjectParams{
		UserID: pgUUID(userID), ID: pgUUID(id),
	})
	return rows > 0, err
}

func (r subjects) List(ctx context.Context, p app.SubjectPage) ([]app.SubjectRow, error) {
	// Never nil: an empty array means no search, and the statement takes it as such.
	terms := p.Terms
	if terms == nil {
		terms = []string{}
	}
	rows, err := r.q.ListSubjects(ctx, db.ListSubjectsParams{
		UserID:       pgUUID(p.UserID),
		AfterNameKey: p.AfterNameKey,
		AfterID:      pgUUID(p.AfterID),
		Terms:        terms,
		PageLimit:    int32(p.Limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]app.SubjectRow, len(rows))
	for i, row := range rows {
		out[i] = app.SubjectRow{
			Subject:            subject.Subject{ID: row.ID.Bytes, UserID: row.UserID.Bytes, Name: row.Name},
			NameKey:            row.NameKey,
			ReadyDocumentCount: int(row.ReadyDocumentCount),
			HasQuizInProgress:  row.HasQuizInProgress.Bool,
		}
	}
	return out, nil
}
