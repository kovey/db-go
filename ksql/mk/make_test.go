package mk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetFullPackageBoundary(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/proj\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "version", "migrations")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}

	if got := getFullPackage(sub); got != "example.com/proj/version/migrations" {
		t.Fatalf("getFullPackage(sub)=%q", got)
	}
	if got := getFullPackage(root); got != "example.com/proj" {
		t.Fatalf("getFullPackage(root)=%q", got)
	}
}

func TestGetFullPackageWithoutGoModDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked: %v", r)
		}
	}()
	_ = getFullPackage(dir)
}

func TestGetTemplateSortsMigrates(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.go", "a.go", "c.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package migrations"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tpl := getTemplate(dir, "v1", "example.com/proj")
	if tpl == nil {
		t.Fatal("template is nil")
	}
	want := []string{"a", "b", "c"}
	if len(tpl.Migrates) != len(want) {
		t.Fatalf("unexpected migrates: %#v", tpl.Migrates)
	}
	for i := range want {
		if tpl.Migrates[i] != want[i] {
			t.Fatalf("migrates not sorted: %#v", tpl.Migrates)
		}
	}
}
