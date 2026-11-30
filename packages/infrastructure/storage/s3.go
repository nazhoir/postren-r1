// Package storage stores tenant files in an S3-compatible private bucket.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	ErrInvalidCategory = errors.New("storage: category is not allowed")
	ErrInvalidMIME     = errors.New("storage: content type does not match file magic bytes")
	ErrInvalidKey      = errors.New("storage: object key is outside tenant scope")
)

// allowedMIME keeps each category narrow; an unexpected type is rejected even
// when the client declares a harmless Content-Type.
var allowedMIME = map[string]map[string]bool{
	"payment-proof": {"application/pdf": true, "image/jpeg": true, "image/png": true},
	"ppdb-document": {"application/pdf": true, "image/jpeg": true, "image/png": true},
}

// Config comes from S3_* environment variables (ADR-017).
type Config struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	Region    string
	Secure    bool
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		Endpoint:  os.Getenv("S3_ENDPOINT"),
		Bucket:    os.Getenv("S3_BUCKET"),
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
		Region:    os.Getenv("S3_REGION"),
	}
	if strings.HasPrefix(cfg.Endpoint, "https://") {
		cfg.Endpoint = strings.TrimPrefix(cfg.Endpoint, "https://")
		cfg.Secure = true
	} else {
		cfg.Endpoint = strings.TrimPrefix(cfg.Endpoint, "http://")
	}
	if useSSL := os.Getenv("S3_USE_SSL"); useSSL != "" {
		cfg.Secure = strings.EqualFold(useSSL, "true") || useSSL == "1"
	}
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return Config{}, errors.New("storage: S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY and S3_SECRET_KEY are required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	return cfg, nil
}

// Store is the seam used by application services; URLs are always presigned
// for the tenant that owns the object.
type Store interface {
	Put(ctx context.Context, foundationID, category, contentType string, data []byte) (string, error)
	Get(ctx context.Context, foundationID, key string) ([]byte, string, error)
	PresignGet(ctx context.Context, foundationID, key string, ttl time.Duration) (string, error)
}

type S3Store struct {
	client *minio.Client
	bucket string
	region string
}

func NewS3Store(cfg Config) (*S3Store, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.Secure,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("storage client: %w", err)
	}
	return &S3Store{client: client, bucket: cfg.Bucket, region: cfg.Region}, nil
}

// EnsureBucket creates the private bucket when it does not exist yet.
func (s *S3Store) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("storage bucket check: %w", err)
	}
	if exists {
		return nil
	}
	if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{Region: s.region}); err != nil {
		return fmt.Errorf("storage bucket create: %w", err)
	}
	return nil
}

func safeSegment(value string) bool {
	return value != "" && value != "." && value != ".." &&
		!strings.ContainsAny(value, "/\\") && !strings.Contains(value, "%")
}

// Put stores data under {foundation_id}/{category}/{uuid} after checking both
// the declared Content-Type and the file's magic bytes.
func (s *S3Store) Put(ctx context.Context, foundationID, category, contentType string, data []byte) (string, error) {
	if !safeSegment(foundationID) || !safeSegment(category) {
		return "", ErrInvalidKey
	}
	types := allowedMIME[category]
	if !types[contentType] {
		return "", ErrInvalidCategory
	}
	if detected := detectMIME(data); detected != contentType {
		return "", ErrInvalidMIME
	}
	id, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("storage object id: %w", err)
	}
	key := foundationID + "/" + category + "/" + id.String()
	_, err = s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
		UserMetadata: map[string]string{
			"foundation-id": foundationID,
			"category":      category,
		},
	})
	if err != nil {
		return "", fmt.Errorf("storage put %s: %w", key, err)
	}
	return key, nil
}

func tenantKey(foundationID, key string) error {
	if !safeSegment(foundationID) || !strings.HasPrefix(key, foundationID+"/") {
		return ErrInvalidKey
	}
	return nil
}

// Get returns the object bytes and stored Content-Type for an owned tenant key.
func (s *S3Store) Get(ctx context.Context, foundationID, key string) ([]byte, string, error) {
	if err := tenantKey(foundationID, key); err != nil {
		return nil, "", err
	}
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", fmt.Errorf("storage get %s: %w", key, err)
	}
	defer func() { _ = obj.Close() }()
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, "", fmt.Errorf("storage read %s: %w", key, err)
	}
	info, err := obj.Stat()
	if err != nil {
		return nil, "", fmt.Errorf("storage stat %s: %w", key, err)
	}
	return data, info.ContentType, nil
}

// PresignGet issues a short-lived authenticated download URL. The caller must
// still authorize the request; the prefix check prevents cross-tenant keys.
func (s *S3Store) PresignGet(ctx context.Context, foundationID, key string, ttl time.Duration) (string, error) {
	if err := tenantKey(foundationID, key); err != nil {
		return "", err
	}
	if ttl <= 0 || ttl > time.Hour {
		return "", errors.New("storage: presign TTL must be between 0 and 1 hour")
	}
	signedURL, err := s.client.PresignedGetObject(ctx, s.bucket, key, ttl, url.Values{})
	if err != nil {
		return "", fmt.Errorf("storage presign %s: %w", key, err)
	}
	return signedURL.String(), nil
}

func detectMIME(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return "application/pdf"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	default:
		return ""
	}
}
