package http

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// uploadField is the only part of the upload (openapi.yaml). The name of the PDF is the
// part's filename, so the body carries no name field.
const uploadField = "file"

// sniffSize is how much of the file is read to decide whether it is a PDF, which the
// header window of the domain bounds.
const sniffSize = 1024

func toDocument(d document.Document) Document {
	out := Document{
		Id:        openapi_types.UUID(d.ID),
		Name:      d.Name,
		Status:    DocumentStatus(d.Status),
		CreatedAt: d.CreatedAt,
	}
	// The two fields only one status fills, null outside it (docs/data-model.md).
	if d.Status == document.Ready {
		count := d.PageCount
		out.PageCount = &count
	}
	if d.Status == document.Rejected {
		reason := DocumentRejectionReason(d.Reason)
		out.RejectionReason = &reason
	}
	return out
}

// notFoundProblem is the one answer for a PDF or a subject of another student and for an
// id nobody has (RF-39).
func isNotFound(err error) bool {
	return errors.Is(err, document.ErrNotFound) || errors.Is(err, subject.ErrNotFound)
}

// CreateDocument stores one uploaded PDF and queues its processing (US-10). The file is
// written to a temporary file first: the object is stored only once the whole part has
// arrived, so an upload cut in the middle leaves nothing behind (RF-15).
func (s *server) CreateDocument(ctx context.Context, req CreateDocumentRequestObject) (CreateDocumentResponseObject, error) {
	if req.Body == nil {
		return CreateDocument400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, "The upload has no body.", nil)),
		}, nil
	}
	name, file, size, err := readUpload(req.Body)
	if file != nil {
		defer func() {
			file.Close()
			os.Remove(file.Name())
		}()
	}
	switch {
	case errors.Is(err, document.ErrTooLarge):
		return CreateDocument413ApplicationProblemPlusJSONResponse(newProblem(ctx, FileTooLarge, "", nil)), nil
	case errors.Is(err, document.ErrNotPDF):
		return CreateDocument415ApplicationProblemPlusJSONResponse(newProblem(ctx, NotAPdf, "", nil)), nil
	case errors.Is(err, document.ErrNoContent), errors.Is(err, document.ErrBadName):
		return CreateDocument400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, err.Error(), nil)),
		}, nil
	case err != nil:
		// A body that ended early is the student's connection, not the api's fault; the
		// answer never reaches them, and nothing was stored.
		return nil, err
	}

	doc, err := s.documents.Upload(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId), name, file, size)
	switch {
	case isNotFound(err):
		return CreateDocument404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	case errors.Is(err, document.ErrNameTaken):
		return CreateDocument409ApplicationProblemPlusJSONResponse(newProblem(ctx, DocumentNameTaken, "", nil)), nil
	case errors.Is(err, document.ErrTooLarge):
		return CreateDocument413ApplicationProblemPlusJSONResponse(newProblem(ctx, FileTooLarge, "", nil)), nil
	case errors.Is(err, document.ErrBadName):
		return CreateDocument400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, err.Error(), nil)),
		}, nil
	case err != nil:
		return nil, err
	}
	return CreateDocument201JSONResponse(toDocument(doc)), nil
}

// readUpload copies the file part to a temporary file, at most one byte over the limit of
// RNF-07, and reports its name and size. The caller closes and removes the file.
func readUpload(body *multipart.Reader) (name string, file *os.File, size int64, err error) {
	for {
		part, err := body.NextPart()
		if errors.Is(err, io.EOF) {
			return "", nil, 0, document.ErrNoContent
		}
		if err != nil {
			return "", nil, 0, err
		}
		if part.FormName() != uploadField {
			part.Close()
			continue
		}
		defer part.Close()

		name = document.NormalizeName(part.FileName())
		if err := document.ValidateName(name); err != nil {
			return "", nil, 0, err
		}
		file, err := os.CreateTemp("", "ia-study-upload-*.pdf")
		if err != nil {
			return "", nil, 0, err
		}
		// One byte over the limit is enough to know the file is over it (RNF-07).
		size, err := io.Copy(file, io.LimitReader(part, document.MaxSize+1))
		if err != nil {
			file.Close()
			os.Remove(file.Name())
			return "", nil, 0, err
		}
		if size > document.MaxSize {
			return name, file, size, document.ErrTooLarge
		}
		head := make([]byte, min(sniffSize, size))
		if _, err := file.ReadAt(head, 0); err != nil && !errors.Is(err, io.EOF) {
			file.Close()
			os.Remove(file.Name())
			return "", nil, 0, err
		}
		if !document.IsPDF(head) {
			return name, file, size, document.ErrNotPDF
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			file.Close()
			os.Remove(file.Name())
			return "", nil, 0, err
		}
		return name, file, size, nil
	}
}

// ListDocuments answers one page of a subject's PDFs (US-11, ADR-0014).
func (s *server) ListDocuments(ctx context.Context, req ListDocumentsRequestObject) (ListDocumentsResponseObject, error) {
	// Absent is the default page size; only here can an absent limit be told from zero.
	limit := appdocument.DefaultLimit
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := s.documents.List(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId),
		deref(req.Params.Q), derefCursor(req.Params.Cursor), limit)
	switch {
	case errors.Is(err, appdocument.ErrInvalidCursor):
		return ListDocuments400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, InvalidCursor, "", nil)),
		}, nil
	case isNotFound(err):
		return ListDocuments404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	case err != nil:
		return nil, err
	}
	items := make([]Document, len(page.Items))
	for i, doc := range page.Items {
		items[i] = toDocument(doc)
	}
	body := DocumentList{Items: items}
	if page.NextCursor != "" {
		body.NextCursor = &page.NextCursor
	}
	return ListDocuments200JSONResponse(body), nil
}

// GetDocument answers one PDF; another student's id is a 404, like an unknown one.
func (s *server) GetDocument(ctx context.Context, req GetDocumentRequestObject) (GetDocumentResponseObject, error) {
	doc, err := s.documents.Get(ctx, currentUserID(ctx), uuid.UUID(req.DocumentId))
	if isNotFound(err) {
		return GetDocument404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return GetDocument200JSONResponse(toDocument(doc)), nil
}

// DeleteDocument deletes the PDF and enqueues the removal of its object (US-12, RNF-23).
// A PDF of another student, and one already deleted, answer 404 (RF-39, RNF-18).
func (s *server) DeleteDocument(ctx context.Context, req DeleteDocumentRequestObject) (DeleteDocumentResponseObject, error) {
	err := s.documents.Delete(ctx, currentUserID(ctx), uuid.UUID(req.DocumentId))
	if isNotFound(err) {
		return DeleteDocument404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return DeleteDocument204Response{}, nil
}
