package s3

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/MarcosVOS/ia-study/api/internal/config"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

const (
	bucket = "ia-study-pdfs"
	key    = "iastudy"
	secret = "iastudy-test-secret"
)

func startSeaweedFS(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	ctr, err := testcontainers.Run(ctx, testsupport.ComposeImage(t, "seaweedfs"),
		testcontainers.WithExposedPorts("8333/tcp"),
		testcontainers.WithEnv(map[string]string{
			"AWS_ACCESS_KEY_ID": key, "AWS_SECRET_ACCESS_KEY": secret, "S3_BUCKET": bucket,
		}),
		testcontainers.WithWaitStrategy(wait.ForExec([]string{"sh", "-c",
			`curl -sf -o /dev/null -I --aws-sigv4 "aws:amz:us-east-1:s3" --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" "http://127.0.0.1:8333/$S3_BUCKET"`,
		}).WithStartupTimeout(2*time.Minute)),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := ctr.PortEndpoint(ctx, "8333/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}
	return endpoint
}

func storage(endpoint, bucketName string) config.Storage {
	return config.Storage{Endpoint: endpoint, Region: "us-east-1", AccessKeyID: key, SecretAccessKey: secret, Bucket: bucketName}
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
