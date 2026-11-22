// Package s3 talks to the S3-compatible PDF storage through aws-sdk-go-v2 (ADR-0022).
package s3

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/config"
)

// NewClient builds a client for any S3-compatible endpoint: path-style addressing,
// and checksums only when an operation requires them.
func NewClient(c config.Storage) *s3.Client {
	return s3.New(s3.Options{
		BaseEndpoint:               aws.String(c.Endpoint),
		Region:                     c.Region,
		Credentials:                credentials.NewStaticCredentialsProvider(c.AccessKeyID, c.SecretAccessKey, ""),
		UsePathStyle:               true,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
}

// BucketCheck reports whether the bucket is reachable with the configured credentials.
func BucketCheck(client *s3.Client, bucket string) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)})
		return err
	}
}

// Store implements app.ObjectStore on one bucket (ADR-0007): the uploaded PDFs, under a
// key derived from the PDF's id.
type Store struct {
	client *s3.Client
	bucket string
}

var _ app.ObjectStore = Store{}

// NewStore binds a client to the bucket its objects live in.
func NewStore(client *s3.Client, bucket string) Store {
	return Store{client: client, bucket: bucket}
}

// Put stores size bytes read from body under key. The size is required: the request is
// signed, and a stream of unknown length would have to be buffered again here.
func (s Store) Put(ctx context.Context, key string, body io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key), Body: body, ContentLength: &size,
	})
	return err
}

// Delete removes what key holds. A key that is not there answers no error, which is the
// storage's own behaviour and not a case this adapter maps: DeleteObject of a key that
// was never there is a success, and that is what lets the removal job of item 0013 be
// retried after it deleted the object and failed before reporting itself done (door 3).
// TestStoreDelete asserts both halves against the real storage.
func (s Store) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key),
	})
	return err
}

// Get opens what key holds; the caller closes it.
func (s Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}
