package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// Hızlı birim testleri: alt süreç başlatmaz, -short modunda da çalışır.

func TestProcessMarkers(t *testing.T) {
	in := "a\n// skeleton:routes\nr\n// skeleton:commands\nrc\n// skeleton:end\n// skeleton:end\n// skeleton:commands\nc\n// skeleton:end\nz\n"
	got, changed := processMarkers(in, "// skeleton:", "", map[string]bool{"commands": true})
	if want := "a\nc\nz\n"; got != want || !changed {
		t.Fatalf("got %q (changed=%v), want %q", got, changed, want)
	}

	md := "x\n<!-- skeleton:commands -->\ny\n<!-- skeleton:end -->\n"
	if got, _ := processMarkers(md, "<!-- skeleton:", "-->", map[string]bool{}); got != "x\n" {
		t.Fatalf("markdown: got %q", got)
	}
}

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"invoice", "my_pkg", "a1"} {
		if err := validateName(ok); err != nil {
			t.Errorf("validateName(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", "Invoice", "1pkg", "my-pkg", "func"} {
		if validateName(bad) == nil {
			t.Errorf("validateName(%q) = nil, want error", bad)
		}
	}
}

func TestToPascal(t *testing.T) {
	if got := toPascal("my_cool_pkg"); got != "MyCoolPkg" {
		t.Fatalf("got %q", got)
	}
}

func TestStripFeaturesCollapsesBlankLinesOnlyInMarkdownAndHTML(t *testing.T) {
	dir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	files := map[string]string{
		"README.md":  "# Title\n\n<!-- skeleton:routes -->\nremoved\n<!-- skeleton:end -->\n\n## Next\n",
		"index.html": "<div>\n\n<!-- skeleton:routes -->\n<p>removed</p>\n<!-- skeleton:end -->\n\n</div>\n",
		"sample.go":  "package sample\n\n// skeleton:routes\nvar x = 1\n// skeleton:end\n\nvar y = 2\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	if err := stripFeatures(map[string]bool{}); err != nil {
		t.Fatalf("stripFeatures: %v", err)
	}

	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}

	if got := read("README.md"); strings.Contains(got, "\n\n\n") || got != "# Title\n\n## Next\n" {
		t.Errorf("README.md = %q, want collapsed blank lines", got)
	}
	if got := read("index.html"); strings.Contains(got, "\n\n\n") || got != "<div>\n\n</div>\n" {
		t.Errorf("index.html = %q, want collapsed blank lines", got)
	}
	if got := read("sample.go"); !strings.Contains(got, "\n\n\n") {
		t.Errorf("sample.go = %q, want blank lines untouched in .go files", got)
	}
}

func TestFormatPackageDocAndWrapGoComment(t *testing.T) {
	if got, want := formatPackageDoc("invoice", ""), "// Package invoice is a starter Laravel for Go package."; got != want {
		t.Errorf("empty description = %q, want %q", got, want)
	}
	if got, want := formatPackageDoc("invoice", "Generates PDF invoices"), "// Package invoice is a Laravel for Go package. Generates PDF invoices."; got != want {
		t.Errorf("no trailing period = %q, want %q", got, want)
	}
	if got, want := formatPackageDoc("invoice", "Generates PDF invoices."), "// Package invoice is a Laravel for Go package. Generates PDF invoices."; got != want {
		t.Errorf("with trailing period = %q, want %q", got, want)
	}

	longDesc := "Generates and emails PDF invoices with automatic numbering, tax calculation, multi-currency totals, and audit history for Laravel applications"
	got := formatPackageDoc("invoice", longDesc)
	lines := strings.Split(got, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected long description to wrap into multiple lines, got %q", got)
	}
	for i, line := range lines {
		if !strings.HasPrefix(line, "// ") {
			t.Errorf("line %d %q does not start with \"// \"", i, line)
		}
		if n := utf8.RuneCountInString(line); n > 80 {
			t.Errorf("line %d has %d runes (> 80): %q", i, n, line)
		}
	}
	if !strings.HasSuffix(got, ".") || strings.HasSuffix(got, "..") {
		t.Errorf("wrapped doc should end with single period: %q", got)
	}
}
