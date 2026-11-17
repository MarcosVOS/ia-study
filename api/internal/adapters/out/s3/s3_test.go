package s3

import (
	"context"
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
