package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadZipTreeSizes(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "SAMPLE.ZIP")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("sub/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	payload := "hello world 12345"
	if _, err := w.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	info, err := Read(zipPath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if info.FileCount != 1 {
		t.Errorf("FileCount = %d, want 1", info.FileCount)
	}
	if info.TotalSize != int64(len(payload)) {
		t.Errorf("TotalSize = %d, want %d", info.TotalSize, len(payload))
	}
	wantHTML := `<div class="file">hello.txt<span>17</span></div>`
	if !strings.Contains(info.TreeHTML, wantHTML) {
		t.Errorf("TreeHTML = %q, want substring %q", info.TreeHTML, wantHTML)
	}
}
