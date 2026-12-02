package content

import (
	"archive/tar"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"blik/blikconfig"
	bliktmpl "blik/template"
)

func TestIconName(t *testing.T) {
	tests := []struct {
		name  string
		isDir bool
		want  string
	}{
		{"", true, "folder"},
		{"dir", true, "folder"},
		{"file.go", false, "file-code"},
		{"file.js", false, "file-type-js"},
		{"file.ts", false, "file-type-ts"},
		{"file.tsx", false, "file-type-tsx"},
		{"file.jsx", false, "file-type-jsx"},
		{"file.css", false, "file-type-css"},
		{"file.html", false, "file-type-html"},
		{"file.rs", false, "file-type-rs"},
		{"file.py", false, "file-code"},
		{"file.md", false, "file-text"},
		{"file.txt", false, "file-text"},
		{"file.jpg", false, "file-type-jpg"},
		{"file.jpeg", false, "file-type-jpg"},
		{"file.png", false, "file-type-png"},
		{"file.zip", false, "file-zip"},
		{"file.tar.gz", false, "file-zip"},
		{"file.mp3", false, "music"},
		{"file.mp4", false, "video"},
		{"file.pdf", false, "file-type-pdf"},
		{"file.unknown", false, "file-unknown"},
	}
	for _, tt := range tests {
		got := iconName(tt.name, tt.isDir)
		if got != tt.want {
			t.Errorf("iconName(%q, %v) = %q, want %q", tt.name, tt.isDir, got, tt.want)
		}
	}
}

func TestIsImage(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"photo.jpg", true},
		{"photo.jpeg", true},
		{"photo.png", true},
		{"photo.gif", true},
		{"photo.webp", true},
		{"photo.bmp", true},
		{"photo.ico", true},
		{"file.txt", false},
		{"file.go", false},
	}
	for _, tt := range tests {
		got := isImage(tt.name)
		if got != tt.want {
			t.Errorf("isImage(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestIconSVG(t *testing.T) {
	home, _ := os.UserHomeDir()
	iconDir := filepath.Join(home, "src", "MIT-free-icons", "icons")
	initIconCache(iconDir)

	svg := iconSVG("main.go", false)
	if svg == "" || strings.HasPrefix(svg, "<!--") {
		t.Errorf("iconSVG for .go returned empty or missing: %q", svg[:min(len(svg), 50)])
	}
	if !strings.Contains(svg, "<svg") {
		t.Errorf("iconSVG does not contain <svg tag")
	}

	svgDir := iconSVG("somedir", true)
	if !strings.Contains(svgDir, "<svg") {
		t.Errorf("iconSVG for dir does not contain <svg tag")
	}

	svgUnknown := iconSVG("file.xyz123", false)
	if !strings.Contains(svgUnknown, "<svg") {
		t.Errorf("iconSVG for unknown ext does not contain <svg tag")
	}
}

func TestGuessFormat(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"photo.jpg", "JPEG"},
		{"photo.jpeg", "JPEG"},
		{"photo.png", "PNG"},
		{"photo.gif", "GIF"},
		{"photo.webp", "WebP"},
		{"photo.bmp", "BMP"},
		{"photo.ico", "ICO"},
		{"file.txt", ".txt"},
	}
	for _, tt := range tests {
		got := guessFormat(tt.name)
		if got != tt.want {
			t.Errorf("guessFormat(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1048576, "1.0 MiB"},
		{1073741824, "1.0 GiB"},
		{1610612736, "1.5 GiB"},
	}
	for _, tt := range tests {
		got := formatSize(tt.input)
		if got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSetCompressionHeader(t *testing.T) {
	tests := []struct {
		name        string
		encoding    string
		contentType string
	}{
		{"file.data.br", "br", ""},
		{"script.js.br", "br", ""},
		{"module.wasm.br", "br", "application/wasm"},
		{"bundle.tar.gz", "gzip", ""},
		{"archive.gz", "gzip", ""},
		{"module.wasm.gz", "gzip", "application/wasm"},
		{"file.data", "", ""},
		{"file.js", "", ""},
		{"file.html", "", ""},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		setCompressionHeader(w, tt.name)
		gotEnc := w.Header().Get("Content-Encoding")
		if gotEnc != tt.encoding {
			t.Errorf("setCompressionHeader(%q): Content-Encoding = %q, want %q", tt.name, gotEnc, tt.encoding)
		}
		gotCT := w.Header().Get("Content-Type")
		if gotCT != tt.contentType {
			t.Errorf("setCompressionHeader(%q): Content-Type = %q, want %q", tt.name, gotCT, tt.contentType)
		}
	}
}

func TestHandlerSecurityAndListing(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".blik"), []byte("[blik]\nsymlinks=no\n[*.tar.gz]\ntype=archive\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a valid .tar.gz file.
	tgzPath := filepath.Join(root, "release.tar.gz")
	f, err := os.Create(tgzPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	_ = tw.WriteHeader(&tar.Header{Name: "README", Size: 2, Mode: 0644})
	_, _ = tw.Write([]byte("hi"))
	tw.Close()
	gw.Close()
	f.Close()

	// Create a symlinked directory and file inside it.
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "symdir")); err != nil {
		t.Fatal(err)
	}

	// Create an image with XSS-like characters in its filename.
	if err := os.WriteFile(filepath.Join(root, `x<script>.png`), []byte("not-a-png"), 0644); err != nil {
		t.Fatal(err)
	}

	bs := blikconfig.NewStore(root)
	tmpl := bliktmpl.NewEngine("")
	h := NewHandler(root, bs, tmpl, "")

	// 1. Directory listing should include release.tar.gz.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "release.tar.gz") {
		t.Error("directory listing should include release.tar.gz")
	}

	// 2. .BLIK (case-insensitive) should return 404.
	req = httptest.NewRequest(http.MethodGet, "/.BLIK", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /.BLIK status = %d, want 404", rec.Code)
	}

	// 3. File inside symlinked directory should return 404 when symlinks=no.
	req = httptest.NewRequest(http.MethodGet, "/symdir/secret.txt", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /symdir/secret.txt status = %d, want 404", rec.Code)
	}

	// 4. Archive ?info should NOT set Content-Encoding: gzip.
	req = httptest.NewRequest(http.MethodGet, "/release.tar.gz?info", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /release.tar.gz?info status = %d, want 200", rec.Code)
	}
	if enc := rec.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("GET /release.tar.gz?info Content-Encoding = %q, want empty", enc)
	}

	// 5. Image ?info should escape filename in HTML.
	req = httptest.NewRequest(http.MethodGet, "/x%3Cscript%3E.png?info", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET image ?info status = %d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "<script>") {
		t.Errorf("unescaped <script> in image info response: %s", rec.Body.String())
	}
}
