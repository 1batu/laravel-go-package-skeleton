package main

import "testing"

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
