package testsupport

import (
	"bytes"
	"mime/multipart"
	"testing"
)

// Multipart builds the body of an upload with one file part, as a browser sends it
// (openapi.yaml): the field name, the filename and the bytes. It returns the body and
// the Content-Type header that describes its boundary.
func Multipart(t *testing.T, field, filename string, data []byte) (body []byte, contentType string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), w.FormDataContentType()
}
