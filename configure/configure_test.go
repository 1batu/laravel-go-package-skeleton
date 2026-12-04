package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// nestedEnv sigortası: configure'un çalıştırdığı go test bu testlere yeniden girerse
// atlanır; aksi halde her seviye configure'u tekrar çağırır ve makine kilitlenir.
const nestedEnv = "SKELETON_CONFIGURE_NESTED"

func skipSlow(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping slow configure integration tests in short mode")
	}
	if os.Getenv(nestedEnv) != "" {
		t.Skip("nested run: configure integration tests must not recurse")
	}
}

// Alt testler bilerek sıralı: her biri ayrı go run/tidy/test başlatır, paralelde makineyi kilitliyor.
func TestConfigure(t *testing.T) {
	skipSlow(t)

	cases := []struct {
		name        string
		flags       []string
		wantExist   []string
		wantMissing []string
	}{
		{
			name:      "all",
			wantExist: []string{"routes.go", "views.go", "assets.go", "commands.go", "resources/views/index.html", "public/invoice.css", "database/migrations/migrations.go", "config_test.go", ".github/workflows/tests.yml", ".github/dependabot.yml", "AGENTS.md", "CLAUDE.md", "CHANGELOG.md"},
		},
		{
			name:        "commands_only",
			flags:       []string{"--commands"},
			wantExist:   []string{"commands.go", "commands_test.go"},
			wantMissing: []string{"routes.go", "views.go", "assets.go", "resources", "public", "database", "config_test.go"},
		},
		{
			name:        "migrations_only",
			flags:       []string{"--migrations"},
			wantExist:   []string{"database/migrations/migrations.go", "migrations_test.go"},
			wantMissing: []string{"routes.go", "views.go", "assets.go", "commands.go", "resources", "public"},
		},
		{
			name:        "routes_only",
			flags:       []string{"--routes"},
			wantExist:   []string{"routes.go", "routes_test.go", "views.go", "resources/views/index.html"},
			wantMissing: []string{"assets.go", "commands.go", "public", "database"},
		},
		{
			name:        "views_only",
			flags:       []string{"--views"},
			wantExist:   []string{"views.go", "resources/views/index.html"},
			wantMissing: []string{"routes.go", "assets.go", "commands.go", "public", "database"},
		},
		{
			name:        "assets_only",
			flags:       []string{"--assets"},
			wantExist:   []string{"assets.go", "assets_test.go", "public/invoice.css"},
			wantMissing: []string{"routes.go", "views.go", "commands.go", "resources", "database"},
		},
	}

	const testDesc = "Generates PDF invoices"

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyRepo(t)
			args := append([]string{"run", "./configure", "--no-interaction", "--vendor", "acme", "--name", "invoice", "--description", testDesc}, tc.flags...)
			runGo(t, dir, args...)

			assertCleanRepo(t, dir)
			for _, rel := range tc.wantExist {
				if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
					t.Errorf("expected %s to exist: %v", rel, err)
				}
			}
			for _, rel := range tc.wantMissing {
				if _, err := os.Stat(filepath.Join(dir, rel)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("expected %s to be removed, stat err = %v", rel, err)
				}
			}
			if tc.name == "all" || tc.name == "commands_only" {
				pkgDoc, err := os.ReadFile(filepath.Join(dir, "package.go"))
				if err != nil {
					t.Fatalf("read package.go: %v", err)
				}
				wantDoc := "// Package invoice is a Laravel for Go package. " + testDesc + "."
				if !strings.HasPrefix(string(pkgDoc), wantDoc+"\n") {
					t.Errorf("package.go does not start with %q:\n%s", wantDoc, pkgDoc)
				}

				agents, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
				if err != nil {
					t.Fatalf("read AGENTS.md: %v", err)
				}
				if strings.Contains(string(agents), "\n\n\n") {
					t.Errorf("AGENTS.md contains consecutive blank lines:\n%s", agents)
				}
			}
			if tc.name == "commands_only" {
				helpers, err := os.ReadFile(filepath.Join(dir, "helpers_test.go"))
				if err != nil {
					t.Fatalf("read helpers_test.go: %v", err)
				}
				if strings.Contains(strings.ToLower(string(helpers)), "sqlite") {
					t.Errorf("commands_only helpers_test.go still mentions sqlite:\n%s", helpers)
				}
			}
			// vet ve test'i configure'un kendisi çalıştırıp hata verirse durduğu için burada tekrar yok.
		})
	}
}

func TestConfigureInvalidName(t *testing.T) {
	skipSlow(t)

	dir := copyRepo(t)
	cmd := exec.Command("go", "run", "./configure", "--no-interaction", "--vendor", "acme", "--name", "Invoice-1")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), nestedEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected error for invalid name, got nil; output:\n%s", out)
	}
}

// copyRepo copies the repository root (excluding .git) into a fresh temp dir.
func copyRepo(t *testing.T) string {
	t.Helper()

	src, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	dst := t.TempDir()

	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(path, target, info.Mode().Perm())
	})
	if err != nil {
		t.Fatalf("copy repo: %v", err)
	}
	return dst
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func runGo(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), nestedEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// assertCleanRepo verifies configure/ was removed and no template leftovers remain.
func assertCleanRepo(t *testing.T, dir string) {
	t.Helper()

	if _, err := os.Stat(filepath.Join(dir, "configure")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected configure/ to be removed, stat err = %v", err)
	}

	forbidden := []string{"skeleton", "Skeleton", "SKELETON", "1batu", "skeleton:"}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		if strings.Contains(strings.ToLower(rel), "skeleton") {
			t.Errorf("leftover skeleton filename: %s", rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		for _, token := range forbidden {
			if strings.Contains(text, token) {
				t.Errorf("%s still contains %q", rel, token)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk output dir: %v", err)
	}
}
