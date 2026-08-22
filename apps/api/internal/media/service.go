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

const (
	MaxListingImageBytes      int64 = 8 << 20
	MaxVerificationImageBytes int64 = 12 << 20
)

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
	db                *pg.DB
	store             ObjectStore
	verificationStore ObjectStore
}

func NewService(db *pg.DB, objectStore ObjectStore, verificationStores ...ObjectStore) *Service {
	verificationStore := objectStore
	if len(verificationStores) > 0 && verificationStores[0] != nil {
		verificationStore = verificationStores[0]
	}
	return &Service{db: db, store: objectStore, verificationStore: verificationStore}
}

func (s *Service) PublicHandler() http.Handler { return s.store.PublicHandler() }

// UploadListingImage validates, stores, and records one seller-owned image.
func (s *Service) UploadListingImage(ctx context.Context, ownerUserID uuid.UUID, input UploadInput) (Asset, error) {
	return s.uploadImage(ctx, ownerUserID, "listing", "listing", MaxListingImageBytes, s.store, input)
}

// UploadVerificationImage writes to the private verification store. No public
// URL is created; operations reads it only through an authenticated API route.
func (s *Service) UploadVerificationImage(ctx context.Context, ownerUserID uuid.UUID, input UploadInput) (Asset, error) {
	return s.uploadImage(ctx, ownerUserID, "verification", "cnic", MaxVerificationImageBytes, s.verificationStore, input)
}

func (s *Service) uploadImage(ctx context.Context, ownerUserID uuid.UUID, purpose, directory string, maxBytes int64, objectStore ObjectStore, input UploadInput) (Asset, error) {
	if input.Size <= 0 || input.Size > maxBytes {
		return Asset{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "file", Code: "file_size", Message: fmt.Sprintf("Choose an image smaller than %d MB.", maxBytes>>20),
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
	objectKey := filepath.ToSlash(filepath.Join(directory, ownerUserID.String(), assetID.String()+extension))
	if err := objectStore.Put(ctx, objectKey, contentType, input.Size, input.Body); err != nil {
		return Asset{}, err
	}

	var row store.MediaAsset
	err = s.db.Write(ctx, func(q *store.Queries) error {
		var err error
		row, err = q.InsertMediaAsset(ctx, store.InsertMediaAssetParams{
			OwnerUserID: ownerUserID, MediaPurpose: purpose, StorageProvider: objectStore.Provider(),
			ObjectKey: objectKey, OriginalFilename: safeFilename(input.Filename, contentType),
			ContentType: contentType, ByteSize: input.Size, ChecksumSha256: digest.Sum(nil),
		})
		return err
	})
	if err != nil {
		deleteErr := objectStore.Delete(ctx, objectKey)
		return Asset{}, errors.Join(fmt.Errorf("record media asset: %w", err), deleteErr)
	}
	publicURL := ""
	if purpose == "listing" {
		publicURL = objectStore.PublicURL(row.ObjectKey)
	}
	return assetFrom(row, publicURL), nil
}

func (s *Service) OpenVerificationImage(ctx context.Context, mediaID uuid.UUID) (Asset, io.ReadCloser, error) {
	row, err := s.db.Read().FetchMediaAsset(ctx, mediaID)
	if pg.IsNotFound(err) || (err == nil && row.MediaPurpose != "verification") {
		return Asset{}, nil, pg.ErrNotFound
	}
	if err != nil {
		return Asset{}, nil, err
	}
	reader, err := s.verificationStore.Open(ctx, row.ObjectKey)
	if err != nil {
		return Asset{}, nil, err
	}
	return assetFrom(row, ""), reader, nil
}

func (s *Service) DeleteVerificationImage(ctx context.Context, mediaID uuid.UUID) error {
	row, err := s.db.Read().FetchMediaAsset(ctx, mediaID)
	if pg.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.MediaPurpose != "verification" {
		return fmt.Errorf("media %s is not a verification image", mediaID)
	}
	if err := s.verificationStore.Delete(ctx, row.ObjectKey); err != nil {
		return err
	}
	return s.db.Write(ctx, func(q *store.Queries) error { return q.MarkMediaAssetDeleted(ctx, row.ID) })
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
