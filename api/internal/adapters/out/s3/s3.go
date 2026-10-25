// Package s3 talks to the S3-compatible PDF storage through aws-sdk-go-v2 (ADR-0022).
package s3

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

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
