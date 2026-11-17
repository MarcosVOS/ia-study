package testsupport

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/MarcosVOS/ia-study/api/internal/config"
)

// The credentials of the storage container, which exists for one test (ADR-0017).
const (
	StorageBucket = "ia-study-pdfs"
	storageKey    = "iastudy"
	storageSecret = "iastudy-test-secret"
)

// Storage starts the S3-compatible storage of the DEV stack, with its bucket created,
// and returns the configuration that reaches it (ADR-0022). The image is the one in
// compose.yaml, so the tests run the version the DEV stack runs.
func Storage(t *testing.T) config.Storage {
	t.Helper()
	return StorageConfig(StorageEndpoint(t), StorageBucket)
}

// StorageEndpoint starts the container and returns its endpoint, for a test that reaches
// it with a configuration of its own.
func StorageEndpoint(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	ctr, err := testcontainers.Run(ctx, ComposeImage(t, "seaweedfs"),
		testcontainers.WithExposedPorts("8333/tcp"),
		testcontainers.WithEnv(map[string]string{
			"AWS_ACCESS_KEY_ID": storageKey, "AWS_SECRET_ACCESS_KEY": storageSecret, "S3_BUCKET": StorageBucket,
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

// StorageConfig is the configuration of a bucket at an endpoint, with the container's
// credentials.
func StorageConfig(endpoint, bucket string) config.Storage {
	return config.Storage{
		Endpoint: endpoint, Region: "us-east-1",
		AccessKeyID: storageKey, SecretAccessKey: storageSecret, Bucket: bucket,
	}
}
