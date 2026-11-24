package s3

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/config"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

const bucket = testsupport.StorageBucket

// startSeaweedFS and the configuration that reaches it are testsupport's, shared with
// the tests of the upload flow (ADR-0017).
func startSeaweedFS(t *testing.T) string { return testsupport.StorageEndpoint(t) }

func storage(endpoint, bucketName string) config.Storage {
	return testsupport.StorageConfig(endpoint, bucketName)
}

func check(t *testing.T, s config.Storage) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return BucketCheck(NewClient(s), s.Bucket)(ctx)
}

func TestHeadBucketReal(t *testing.T) {
	endpoint := startSeaweedFS(t)
	if err := check(t, storage(endpoint, bucket)); err != nil {
		t.Fatalf("existing bucket: %v", err)
	}
}

func TestHeadBucketMissing(t *testing.T) {
	endpoint := startSeaweedFS(t)
	if err := check(t, storage(endpoint, "no-such-bucket")); err == nil {
		t.Fatal("missing bucket succeeded, want an error")
	}
}

func TestHeadBucketUnreachable(t *testing.T) {
	if err := check(t, storage("http://127.0.0.1:1", bucket)); err == nil {
		t.Fatal("endpoint where nothing listens succeeded, want an error")
	}
}

// TestStoreDelete is item 0013 door 3: the delete takes the object out, and a key that is
// not there is a success, which is what makes the removal job safe to retry.
func TestStoreDelete(t *testing.T) {
	endpoint := startSeaweedFS(t)
	cfg := storage(endpoint, bucket)
	store := NewStore(NewClient(cfg), cfg.Bucket)
	ctx := context.Background()
	const key = "documents/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c11.pdf"
	const body = "%PDF-1.7 a page of text"

	if err := store.Put(ctx, key, strings.NewReader(body), int64(len(body))); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, key); err != nil {
		t.Fatalf("the object was not stored: %v", err)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete of the object it holds: %v", err)
	}
	if _, err := store.Get(ctx, key); err == nil {
		t.Error("the object is still there after the delete")
	}

	// The second delete is the retry of a job that already did the work.
	if err := store.Delete(ctx, key); err != nil {
		t.Errorf("Delete of a key that is not there: %v, want no error", err)
	}
}
