package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The npm schema package is the single source of truth, so the committed
// types_gen.go must match what the generator produces from the pinned release.
func TestGeneratedTypesUpToDate(t *testing.T) {
	out := filepath.Join(t.TempDir(), "types_gen.go")
	cmd := exec.Command("go", "run", "./tools/gentypes", "-version", DefaultSchemaVersion, "-out", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("running generator: %s\n%s", err, b)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("types_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("types_gen.go is out of date with npm schemas %s; run `go generate ./...` and commit the result", DefaultSchemaVersion)
	}
}
