// Package media owns uploaded-file identity and storage-provider integration.
package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ObjectStore is the stable boundary shared by local, S3, and GCS storage.
type ObjectStore interface {
	Close() error
	Provider() string
	Put(ctx context.Context, objectKey, contentType string, size int64, body io.Reader) error
	Open(ctx context.Context, objectKey string) (io.ReadCloser, error)
	Delete(ctx context.Context, objectKey string) error
	PublicURL(objectKey string) string
	PublicHandler() http.Handler
}

// StoreConfig contains only provider concerns; domain code never reads it.
type StoreConfig struct {
	Provider      string
	LocalRoot     string
	PublicBaseURL string
	Bucket        string
	Prefix        string
	Region        string
	Endpoint      string
	PathStyle     bool
}

// OpenStore selects exactly one configured media provider.
func OpenStore(ctx context.Context, cfg StoreConfig) (ObjectStore, error) {
	switch cfg.Provider {
	case "local":
		return OpenLocalStore(cfg.LocalRoot, cfg.PublicBaseURL)
	case "s3":
		return openS3Store(ctx, cfg)
	case "gcs":
		return openGCSStore(ctx, cfg)
	default:
		return nil, fmt.Errorf("unknown media storage provider %q", cfg.Provider)
	}
}

type cloudStore struct {
	provider string
	prefix   string
	baseURL  string
	put      func(context.Context, string, string, int64, io.Reader) error
	delete   func(context.Context, string) error
	open     func(context.Context, string) (io.ReadCloser, error)
	close    func() error
}

func (s *cloudStore) Close() error {
	if s.close == nil {
		return nil
	}
	return s.close()
}

func (s *cloudStore) Provider() string { return s.provider }

func (s *cloudStore) Put(ctx context.Context, key, contentType string, size int64, body io.Reader) error {
	return s.put(ctx, s.key(key), contentType, size, body)
}

func (s *cloudStore) Delete(ctx context.Context, key string) error {
	return s.delete(ctx, s.key(key))
}

func (s *cloudStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.open(ctx, s.key(key))
}

func (s *cloudStore) PublicURL(key string) string {
	return strings.TrimRight(s.baseURL, "/") + "/" + escapeObjectKey(s.key(key))
}

func (s *cloudStore) PublicHandler() http.Handler { return http.NotFoundHandler() }

func (s *cloudStore) key(key string) string {
	if s.prefix == "" {
		return key
	}
	return path.Join(s.prefix, key)
}

func openS3Store(ctx context.Context, cfg StoreConfig) (ObjectStore, error) {
	loaded, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	if err != nil {
		return nil, fmt.Errorf("load S3 configuration: %w", err)
	}
	client := s3.NewFromConfig(loaded, func(options *s3.Options) {
		options.UsePathStyle = cfg.PathStyle
		if cfg.Endpoint != "" {
			options.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})
	baseURL := cfg.PublicBaseURL
	if baseURL == "" {
		baseURL = fmt.Sprintf("https://%s.s3.%s.amazonaws.com", cfg.Bucket, cfg.Region)
	}
	return &cloudStore{
		provider: "s3",
		prefix:   cfg.Prefix,
		baseURL:  baseURL,
		put: func(ctx context.Context, key, contentType string, size int64, body io.Reader) error {
			_, err := client.PutObject(ctx, &s3.PutObjectInput{
				Bucket: aws.String(cfg.Bucket), ContentType: aws.String(contentType),
				ContentLength: aws.Int64(size), Key: aws.String(key), Body: body,
			})
			if err != nil {
				return fmt.Errorf("put S3 object: %w", err)
			}
			return nil
		},
		delete: func(ctx context.Context, key string) error {
			_, err := client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(cfg.Bucket), Key: aws.String(key)})
			return err
		},
		open: func(ctx context.Context, key string) (io.ReadCloser, error) {
			result, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(cfg.Bucket), Key: aws.String(key)})
			if err != nil {
				return nil, fmt.Errorf("get S3 object: %w", err)
			}
			return result.Body, nil
		},
		close: func() error { return nil },
	}, nil
}

func openGCSStore(ctx context.Context, cfg StoreConfig) (ObjectStore, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("open GCS client: %w", err)
	}
	bucket := client.Bucket(cfg.Bucket)
	baseURL := cfg.PublicBaseURL
	if baseURL == "" {
		baseURL = "https://storage.googleapis.com/" + cfg.Bucket
	}
	return &cloudStore{
		provider: "gcs",
		prefix:   cfg.Prefix,
		baseURL:  baseURL,
		put: func(ctx context.Context, key, contentType string, _ int64, body io.Reader) error {
			writer := bucket.Object(key).NewWriter(ctx)
			writer.ContentType = contentType
			if _, err := io.Copy(writer, body); err != nil {
				_ = writer.Close()
				return fmt.Errorf("write GCS object: %w", err)
			}
			if err := writer.Close(); err != nil {
				return fmt.Errorf("close GCS object: %w", err)
			}
			return nil
		},
		delete: func(ctx context.Context, key string) error { return bucket.Object(key).Delete(ctx) },
		open:   func(ctx context.Context, key string) (io.ReadCloser, error) { return bucket.Object(key).NewReader(ctx) },
		close:  client.Close,
	}, nil
}

func escapeObjectKey(key string) string {
	parts := strings.Split(key, "/")
	for index, part := range parts {
		parts[index] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}
