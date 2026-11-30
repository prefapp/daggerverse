package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dagger/firestartr-config/internal/npmschemas"
)

// schemaCacheDir is a gitignored cache of the pinned schema release, populated
// from the npm package (the single source of truth) so the repository carries
// no copy of the schemas.
var schemaCacheDir = filepath.Join("testdata", "dot-firestartr")

func TestMain(m *testing.M) {
	if err := ensureSchemaCache(); err != nil {
		fmt.Fprintf(os.Stderr, "cannot prepare schema cache from npm (network or a registry mirror is required to run the tests): %s\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func ensureSchemaCache() error {
	dir := filepath.Join(schemaCacheDir, DefaultSchemaVersion)
	complete := true
	for _, c := range contractNames {
		if _, err := os.Stat(filepath.Join(dir, c+".schema.json")); err != nil {
			complete = false
			break
		}
	}
	if complete {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	res, err := npmschemas.Fetch(ctx, &http.Client{Timeout: 30 * time.Second}, DefaultSchemaRegistry, DefaultSchemaPackage, DefaultSchemaVersion)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, data := range res.Schemas {
		if err := os.WriteFile(filepath.Join(dir, name+".schema.json"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
