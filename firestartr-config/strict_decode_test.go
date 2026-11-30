package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dagger/firestartr-config/internal/dagger"
)

// extraField is required by the modified schemas below but absent from the
// pinned generated models.
const extraField = "x_extra"

// schemaDirRequiring returns a schemaDirectory whose schema for contract
// additionally requires extraField; the other contracts are left untouched.
func schemaDirRequiring(t *testing.T, contract string) *dagger.Directory {
	t.Helper()
	dir := dag.Directory()
	for _, c := range contractNames {
		b, err := os.ReadFile(filepath.Join(schemaCacheDir, DefaultSchemaVersion, c+".schema.json"))
		if err != nil {
			t.Fatal(err)
		}
		if c == contract {
			var doc map[string]interface{}
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatal(err)
			}
			props := doc["properties"].(map[string]interface{})
			props[extraField] = map[string]interface{}{"type": "string"}
			required, _ := doc["required"].([]interface{})
			doc["required"] = append(required, extraField)
			if b, err = json.Marshal(doc); err != nil {
				t.Fatal(err)
			}
		}
		dir = dir.WithNewFile(filepath.Join(DefaultSchemaVersion, c+".schema.json"), string(b))
	}
	return dir
}

func TestLoadersRejectFieldsUnknownToPinnedModels(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		contract string
		subdir   string
		file     string
		base     string
		load     func(context.Context, *dagger.Directory, *schemaProvider) error
	}{
		{"apps", "apps", "apps/sample.yaml", "fixtures/.firestartr/apps/sample.yaml",
			func(ctx context.Context, d *dagger.Directory, s *schemaProvider) error {
				_, err := loadApps(ctx, d, s)
				return err
			}},
		{"docker_registries", "docker_registries", "docker_registries/aws.yaml", "fixtures/.firestartr/docker_registries/aws.yaml",
			func(ctx context.Context, d *dagger.Directory, s *schemaProvider) error {
				_, err := loadRegistries(ctx, d, s)
				return err
			}},
		{"helm_repositories", "helm_repositories", "helm_repositories/http.yaml", "fixtures/.firestartr/helm_repositories/http.yaml",
			func(ctx context.Context, d *dagger.Directory, s *schemaProvider) error {
				_, err := loadRepositories(ctx, d, s)
				return err
			}},
		{"platforms", "platforms", "platforms/cluster.yaml", "fixtures/.firestartr/platforms/cluster.yaml",
			func(ctx context.Context, d *dagger.Directory, s *schemaProvider) error {
				_, err := loadPlatforms(ctx, d, s)
				return err
			}},
	}

	for _, tc := range cases {
		t.Run(tc.contract, func(t *testing.T) {
			base, err := os.ReadFile(tc.base)
			if err != nil {
				t.Fatal(err)
			}
			withExtra := string(base) + "\n" + extraField + ": value\n"
			dir := dag.Directory().WithNewFile(tc.file, withExtra)

			schemas, err := newSchemaProvider(DefaultSchemaVersion, "", schemaDirRequiring(t, tc.contract))
			if err != nil {
				t.Fatal(err)
			}

			err = tc.load(ctx, dir, schemas)
			if err == nil {
				t.Fatalf("expected an error: %s is required by the schema but unknown to the pinned models", extraField)
			}
			for _, want := range []string{extraField, tc.file, "unknown to the pinned models"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("expected error to mention %q, got: %s", want, err)
				}
			}
		})
	}

	t.Run("control: unmodified schema and fixtures still load", func(t *testing.T) {
		if _, err := loadApps(ctx, testFixturesDir(), testSchemaProvider()); err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
	})
}
