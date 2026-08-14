package media

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStoreWritesInsideRootAndRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	objectStore, err := OpenLocalStore(root, "http://localhost:8080/media")
	if err != nil {
		t.Fatal(err)
	}
	if err := objectStore.Put(context.Background(), "listing/user/photo.jpg", "image/jpeg", 3, bytes.NewBufferString("jpg")); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(root, "listing", "user", "photo.jpg"))
	if err != nil || string(content) != "jpg" {
		t.Fatalf("stored content = %q, err %v", content, err)
	}
	if err := objectStore.Put(context.Background(), "../escape.jpg", "image/jpeg", 1, strings.NewReader("x")); err == nil {
		t.Fatal("path traversal was accepted")
	}
	if url := objectStore.PublicURL("listing/user/photo.jpg"); url != "http://localhost:8080/media/listing/user/photo.jpg" {
		t.Fatalf("url = %q", url)
	}
}
