package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dagger/firestartr-config/internal/dagger"
)

// schemaDirAddingRequired returns a schemaDirectory whose helm_repositories
// schema additionally requires a property, to simulate a schema release that
// adds a field the module has never heard of.
func schemaDirAddingRequired(t *testing.T, property string) *dagger.Directory {
	t.Helper()
	dir := dag.Directory()
	for _, c := range contractNames {
		b, err := os.ReadFile(filepath.Join(schemaCacheDir, DefaultSchemaVersion, c+".schema.json"))
		if err != nil {
			t.Fatal(err)
		}
		if c == "helm_repositories" {
			var doc map[string]interface{}
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatal(err)
			}
			doc["properties"].(map[string]interface{})[property] = map[string]interface{}{"type": "string"}
			required, _ := doc["required"].([]interface{})
			doc["required"] = append(required, property)
			if b, err = json.Marshal(doc); err != nil {
				t.Fatal(err)
			}
		}
		dir = dir.WithNewFile(filepath.Join(DefaultSchemaVersion, c+".schema.json"), string(b))
	}
	return dir
}

func TestDocumentsPreserveEveryProperty(t *testing.T) {
	ctx := context.Background()

	t.Run("A property added by a newer schema reaches consumers untouched", func(t *testing.T) {
		schemas, err := newSchemaProvider(DefaultSchemaVersion, "", schemaDirAddingRequired(t, "x_extra"))
		if err != nil {
			t.Fatal(err)
		}
		dir := dag.Directory().WithNewFile("helm_repositories/r.yaml", "name: x\nurl: https://charts.example.com\nx_extra: kept\n")

		docs, err := loadDocuments(ctx, dir, schemas, "helm_repositories")
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if len(docs) != 1 || str(docs[0], "x_extra") != "kept" {
			t.Fatalf("expected x_extra to be preserved, got %#v", docs)
		}
	})

	t.Run("A property required by the schema is still enforced", func(t *testing.T) {
		schemas, err := newSchemaProvider(DefaultSchemaVersion, "", schemaDirAddingRequired(t, "x_extra"))
		if err != nil {
			t.Fatal(err)
		}
		dir := dag.Directory().WithNewFile("helm_repositories/r.yaml", "name: x\nurl: https://charts.example.com\n")

		if _, err := loadDocuments(ctx, dir, schemas, "helm_repositories"); err == nil {
			t.Fatal("expected validation to fail without the schema-required property")
		}
	})
}

func TestNewReturnsValidatedDocumentsAsJSON(t *testing.T) {
	ctx := context.Background()
	schemas := testSchemaProvider()

	for contract, wantLen := range map[string]int{"apps": 1, "platforms": 2, "docker_registries": 2, "helm_repositories": 3} {
		docs, err := loadDocuments(ctx, testFixturesDir(), schemas, contract)
		if err != nil {
			t.Fatalf("%s: %s", contract, err)
		}
		encoded, err := json.Marshal(docs)
		if err != nil {
			t.Fatalf("%s: documents must be JSON-encodable: %s", contract, err)
		}
		var back []document
		if err := json.Unmarshal(encoded, &back); err != nil || len(back) != wantLen {
			t.Fatalf("%s: expected %d documents round-tripping through JSON, got %d (%v)", contract, wantLen, len(back), err)
		}
	}
}
