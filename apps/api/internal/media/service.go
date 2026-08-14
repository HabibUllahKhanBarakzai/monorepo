package media

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

const MaxListingImageBytes int64 = 8 << 20

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Asset struct {
	ID               uuid.UUID
	OwnerUserID      uuid.UUID
	StorageProvider  string
	ObjectKey        string
	OriginalFilename string
	ContentType      string
	ByteSize         int64
	URL              string
}

type UploadInput struct {
	Filename    string
	ContentType string
	Size        int64
	Body        io.ReadSeeker
}

type Service struct {
	db    *pg.DB
	store ObjectStore
}

func NewService(db *pg.DB, objectStore ObjectStore) *Service {
	return &Service{db: db, store: objectStore}
}

func (s *Service) PublicHandler() http.Handler { return s.store.PublicHandler() }

// UploadListingImage validates, stores, and records one seller-owned image.
func (s *Service) UploadListingImage(ctx context.Context, ownerUserID uuid.UUID, input UploadInput) (Asset, error) {
	if input.Size <= 0 || input.Size > MaxListingImageBytes {
		return Asset{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "file", Code: "file_size", Message: "Choose an image smaller than 8 MB.",
		}}}
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(input.ContentType, ";")[0]))
	sniff := make([]byte, 512)
	read, err := io.ReadFull(input.Body, sniff)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return Asset{}, fmt.Errorf("inspect upload: %w", err)
	}
	detected := http.DetectContentType(sniff[:read])
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = detected
	}
	extension, allowed := allowedImageTypes[contentType]
	if !allowed {
		return Asset{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "file", Code: "file_type", Message: "Use a JPG, PNG, or WebP image.",
		}}}
	}
	if detected != contentType {
		return Asset{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "file", Code: "file_content", Message: "The file contents do not match the image type.",
		}}}
	}
	if _, err := input.Body.Seek(0, io.SeekStart); err != nil {
		return Asset{}, fmt.Errorf("rewind inspected upload: %w", err)
	}

	digest := sha256.New()
	if _, err := io.Copy(digest, input.Body); err != nil {
		return Asset{}, fmt.Errorf("hash upload: %w", err)
	}
	if _, err := input.Body.Seek(0, io.SeekStart); err != nil {
		return Asset{}, fmt.Errorf("rewind upload: %w", err)
	}

	assetID := uuid.New()
	objectKey := filepath.ToSlash(filepath.Join("listing", ownerUserID.String(), assetID.String()+extension))
	if err := s.store.Put(ctx, objectKey, contentType, input.Size, input.Body); err != nil {
		return Asset{}, err
	}

	var row store.MediaAsset
	err = s.db.Write(ctx, func(q *store.Queries) error {
		var err error
		row, err = q.InsertMediaAsset(ctx, store.InsertMediaAssetParams{
			OwnerUserID: ownerUserID, MediaPurpose: "listing", StorageProvider: s.store.Provider(),
			ObjectKey: objectKey, OriginalFilename: safeFilename(input.Filename, contentType),
			ContentType: contentType, ByteSize: input.Size, ChecksumSha256: digest.Sum(nil),
		})
		return err
	})
	if err != nil {
		deleteErr := s.store.Delete(ctx, objectKey)
		return Asset{}, errors.Join(fmt.Errorf("record media asset: %w", err), deleteErr)
	}
	return assetFrom(row, s.store.PublicURL(row.ObjectKey)), nil
}

func assetFrom(row store.MediaAsset, publicURL string) Asset {
	return Asset{
		ID: row.ID, OwnerUserID: row.OwnerUserID, StorageProvider: row.StorageProvider,
		ObjectKey: row.ObjectKey, OriginalFilename: row.OriginalFilename,
		ContentType: row.ContentType, ByteSize: row.ByteSize, URL: publicURL,
	}
}

func safeFilename(filename, contentType string) string {
	name := filepath.Base(strings.TrimSpace(filename))
	if name != "." && name != "" {
		return name
	}
	extension, _ := mime.ExtensionsByType(contentType)
	if len(extension) > 0 {
		return "upload" + extension[0]
	}
	return "upload"
}
