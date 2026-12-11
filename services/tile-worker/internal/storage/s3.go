// Package storage is a thin streaming client for S3 and S3-compatible stores (MinIO locally).
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// Config selects real S3 (Endpoint empty) or MinIO (Endpoint set, path-style addressing).
type Config struct {
	Region    string
	Endpoint  string // e.g. http://localhost:9000; empty = AWS
	AccessKey string // optional static creds (tests); empty = default AWS chain (env, ECS task role…)
	SecretKey string
}

// Client streams objects without buffering them in memory.
type Client struct {
	s3 *s3.Client
}

// New builds a Client from cfg.
func New(ctx context.Context, cfg Config) (*Client, error) {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.Region)}
	if cfg.AccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("storage: load aws config: %w", err)
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			o.UsePathStyle = true
		}
	})
	return &Client{s3: client}, nil
}

// ErrNotFound is returned when the bucket or key does not exist.
var ErrNotFound = errors.New("storage: object not found")

// Open starts streaming s3://bucket/key. The caller must Close the body. size is -1 if unknown.
func (c *Client) Open(ctx context.Context, bucket, key string) (body io.ReadCloser, size int64, err error) {
	out, err := c.s3.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		var nsk *types.NoSuchKey
		var nsb *types.NoSuchBucket
		if errors.As(err, &nsk) || errors.As(err, &nsb) {
			return nil, 0, fmt.Errorf("%w: s3://%s/%s", ErrNotFound, bucket, key)
		}
		return nil, 0, fmt.Errorf("storage: get s3://%s/%s: %w", bucket, key, err)
	}
	size = -1
	if out.ContentLength != nil {
		size = *out.ContentLength
	}
	return out.Body, size, nil
}

// Put uploads size bytes from r (used by tests and tooling).
func (c *Client) Put(ctx context.Context, bucket, key string, r io.Reader, size int64) error {
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &bucket, Key: &key, Body: r, ContentLength: aws.Int64(size),
	})
	if err != nil {
		return fmt.Errorf("storage: put s3://%s/%s: %w", bucket, key, err)
	}
	return nil
}

// EnsureBucket creates bucket if it does not exist (local/dev convenience).
func (c *Client) EnsureBucket(ctx context.Context, bucket string) error {
	if _, err := c.s3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &bucket}); err == nil {
		return nil
	}
	_, err := c.s3.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &bucket})
	var owned *types.BucketAlreadyOwnedByYou
	if err != nil && !errors.As(err, &owned) {
		return fmt.Errorf("storage: create bucket %s: %w", bucket, err)
	}
	return nil
}
