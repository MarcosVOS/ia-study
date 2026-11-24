package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
)

// documents implements app.Documents on the transaction.
type documents struct{ q *db.Queries }

var _ app.Documents = documents{}

func (s *txScope) Documents() app.Documents { return documents{q: db.New(s.tx)} }

func (r documents) Create(ctx context.Context, d document.Document) error {
	return r.q.CreateDocument(ctx, db.CreateDocumentParams{
		ID: pgUUID(d.ID), SubjectID: pgUUID(d.SubjectID), Name: d.Name,
	})
}

func (r documents) FindByID(ctx context.Context, userID, id uuid.UUID) (document.Document, bool, error) {
	row, err := r.q.FindDocument(ctx, db.FindDocumentParams{UserID: pgUUID(userID), ID: pgUUID(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return document.Document{}, false, nil
	}
	if err != nil {
		return document.Document{}, false, err
	}
	return document.Document{
		ID:        row.ID.Bytes,
		SubjectID: row.SubjectID.Bytes,
		Name:      row.Name,
		Status:    document.Status(row.Status),
		Reason:    document.Reason(row.RejectionReason.String),
		PageCount: int(row.PageCount.Int32),
		CreatedAt: row.CreatedAt.Time,
	}, true, nil
}

func (r documents) LockByID(ctx context.Context, id uuid.UUID) (document.Document, bool, error) {
	row, err := r.q.LockDocument(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return document.Document{}, false, nil
	}
	if err != nil {
		return document.Document{}, false, err
	}
	return document.Document{
		ID:        row.ID.Bytes,
		SubjectID: row.SubjectID.Bytes,
		Name:      row.Name,
		Status:    document.Status(row.Status),
		Reason:    document.Reason(row.RejectionReason.String),
		PageCount: int(row.PageCount.Int32),
		CreatedAt: row.CreatedAt.Time,
	}, true, nil
}

func (r documents) List(ctx context.Context, p app.DocumentPage) ([]app.DocumentRow, error) {
	// Never nil: an empty array means no search, and the statement takes it as such.
	terms := p.Terms
	if terms == nil {
		terms = []string{}
	}
	rows, err := r.q.ListDocuments(ctx, db.ListDocumentsParams{
		UserID:       pgUUID(p.UserID),
		SubjectID:    pgUUID(p.SubjectID),
		AfterNameKey: p.AfterNameKey,
		AfterID:      pgUUID(p.AfterID),
		Terms:        terms,
		PageLimit:    int32(p.Limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]app.DocumentRow, len(rows))
	for i, row := range rows {
		out[i] = app.DocumentRow{
			Document: document.Document{
				ID:        row.ID.Bytes,
				SubjectID: row.SubjectID.Bytes,
				Name:      row.Name,
				Status:    document.Status(row.Status),
				Reason:    document.Reason(row.RejectionReason.String),
				PageCount: int(row.PageCount.Int32),
				CreatedAt: row.CreatedAt.Time,
			},
			NameKey: row.NameKey,
		}
	}
	return out, nil
}

func (r documents) SetReady(ctx context.Context, id uuid.UUID, pages []document.Page) error {
	// Replacing the pages instead of adding to them is what lets the job run twice: a
	// deadline that expired after the work but before the commit leaves no second set.
	if err := r.q.DeleteDocumentPages(ctx, pgUUID(id)); err != nil {
		return err
	}
	ids := make([]pgtype.UUID, len(pages))
	numbers := make([]int32, len(pages))
	texts := make([]string, len(pages))
	for i, p := range pages {
		ids[i], numbers[i], texts[i] = pgUUID(uuid.NewV7()), int32(p.Number), p.Text
	}
	if err := r.q.InsertPages(ctx, db.InsertPagesParams{
		Ids: ids, DocumentID: pgUUID(id), Numbers: numbers, Texts: texts,
	}); err != nil {
		return err
	}
	return r.q.SetDocumentReady(ctx, db.SetDocumentReadyParams{
		ID: pgUUID(id), PageCount: pgtype.Int4{Int32: int32(len(pages)), Valid: true},
	})
}

func (r documents) SetRejected(ctx context.Context, id uuid.UUID, reason document.Reason) error {
	return r.q.SetDocumentRejected(ctx, db.SetDocumentRejectedParams{
		ID:              pgUUID(id),
		RejectionReason: pgtype.Text{String: string(reason), Valid: true},
	})
}

func (r documents) NotifyUpdated(ctx context.Context, id uuid.UUID) error {
	return r.q.NotifyDocumentUpdated(ctx, pgUUID(id))
}

func (r documents) Delete(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	rows, err := r.q.DeleteUserDocument(ctx, db.DeleteUserDocumentParams{
		UserID: pgUUID(userID), ID: pgUUID(id),
	})
	return rows > 0, err
}

func (r documents) IDsOfUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.ListUserDocumentIDs(ctx, pgUUID(userID))
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.Bytes
	}
	return ids, nil
}

func (r documents) IDsOfSubject(ctx context.Context, userID, subjectID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.ListSubjectDocumentIDs(ctx, db.ListSubjectDocumentIDsParams{
		UserID: pgUUID(userID), SubjectID: pgUUID(subjectID),
	})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.Bytes
	}
	return ids, nil
}

func (r documents) ExistingIDs(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	keys := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		keys[i] = pgUUID(id)
	}
	rows, err := r.q.ExistingDocumentIDs(ctx, keys)
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		out[i] = row.Bytes
	}
	return out, nil
}

func (r documents) NameTaken(ctx context.Context, subjectID uuid.UUID, name string) (bool, error) {
	return r.q.DocumentNameTaken(ctx, db.DocumentNameTakenParams{
		SubjectID: pgUUID(subjectID), Name: name,
	})
}
