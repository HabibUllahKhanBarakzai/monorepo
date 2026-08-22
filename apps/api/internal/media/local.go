package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type localStore struct {
	root    string
	baseURL string
	handler http.Handler
}

// OpenLocalStore creates the media directory and confines every object to it.
func OpenLocalStore(root, publicBaseURL string) (ObjectStore, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve local media root: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, fmt.Errorf("create local media root: %w", err)
	}
	return &localStore{
		root: absolute, baseURL: strings.TrimRight(publicBaseURL, "/"),
		handler: http.StripPrefix("/media/", http.FileServer(http.Dir(absolute))),
	}, nil
}

func (s *localStore) Provider() string { return "local" }
func (s *localStore) Close() error     { return nil }

func (s *localStore) Put(_ context.Context, key, _ string, _ int64, body io.Reader) error {
	target, err := s.target(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return fmt.Errorf("create media directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return fmt.Errorf("create temporary media file: %w", err)
	}
	temporaryName := temporary.Name()
	defer func() { _ = os.Remove(temporaryName) }()
	if _, err := io.Copy(temporary, body); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write local media: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync local media: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close local media: %w", err)
	}
	if err := os.Rename(temporaryName, target); err != nil {
		return fmt.Errorf("publish local media: %w", err)
	}
	return nil
}

func (s *localStore) Delete(_ context.Context, key string) error {
	target, err := s.target(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete local media: %w", err)
	}
	return nil
}

func (s *localStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	target, err := s.target(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, fmt.Errorf("open local media: %w", err)
	}
	return file, nil
}

func (s *localStore) PublicURL(key string) string {
	return s.baseURL + "/" + escapeObjectKey(key)
}

func (s *localStore) PublicHandler() http.Handler { return s.handler }

func (s *localStore) target(key string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(key))
	if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe media object key %q", key)
	}
	target := filepath.Join(s.root, clean)
	if !strings.HasPrefix(target, s.root+string(filepath.Separator)) {
		return "", fmt.Errorf("media object escapes configured root")
	}
	return target, nil
}
