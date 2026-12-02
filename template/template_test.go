package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderBuiltin(t *testing.T) {
	e := NewEngine("")
	out, err := e.Render("webroot/listing.gohtml", map[string]any{
		"Title":   "Index of /",
		"Entries": []dirEntry{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Index of /") {
		t.Error("output should contain title")
	}
	if !strings.Contains(out, "<table>") {
		t.Error("output should contain table")
	}
}

func TestCSSBuiltin(t *testing.T) {
	e := NewEngine("")
	css, darkCSS, printCSS := e.CSS("webroot")
	if css == "" {
		t.Error("expected non-empty CSS")
	}
	if darkCSS == "" {
		t.Error("expected non-empty dark CSS")
	}
	if printCSS == "" {
		t.Error("expected non-empty print CSS")
	}
	if !strings.Contains(css, "--bg") {
		t.Error("CSS should contain theme variables")
	}
}

type dirEntry struct {
	Name    string
	Size    string
	ModTime string
	IsDir   bool
	HasInfo bool
}

func TestRenderCustomDir(t *testing.T) {
	dir := t.TempDir()
	customPath := filepath.Join(dir, "webroot", "listing.gohtml")
	if err := os.MkdirAll(filepath.Dir(customPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(customPath, []byte("<h1>Custom: {{.Title}}</h1>"), 0644); err != nil {
		t.Fatal(err)
	}

	e := NewEngine(dir)
	out, err := e.Render("webroot/listing.gohtml", map[string]any{
		"Title": "TestDir",
	})
	if err != nil {
		t.Fatalf("Render from custom dir failed: %v", err)
	}
	if out != "<h1>Custom: TestDir</h1>" {
		t.Errorf("unexpected output: %q", out)
	}
}
