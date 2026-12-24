package main

import (
	"os"
	"strings"
	"testing"

	yamlv3 "gopkg.in/yaml.v3"
	"sigs.k8s.io/yaml"
)

func TestFeatureRefParsedFromBootstrapFile(t *testing.T) {
	doc := `
components:
  - name: claims
    description: "claims"
    defaultBranch: main
    features:
      - name: claims_repo
        ref: claims_repo-v2
      - name: other
        version: 1.0.0
`
	bootstrap := &Bootstrap{}
	if err := yamlv3.Unmarshal([]byte(doc), bootstrap); err != nil {
		t.Fatal(err)
	}

	features := bootstrap.Components[0].Features
	if features[0].Ref != "claims_repo-v2" || features[0].Version != "" {
		t.Errorf("unexpected ref feature: %+v", features[0])
	}
	if features[1].Ref != "" || features[1].Version != "1.0.0" {
		t.Errorf("unexpected version feature: %+v", features[1])
	}
}

func TestFeatureNeedsVersionResolution(t *testing.T) {
	for _, tc := range []struct {
		name    string
		feature Feature
		want    bool
	}{
		{"empty version", Feature{Name: "f"}, true},
		{"latest", Feature{Name: "f", Version: "latest"}, true},
		{"pinned version", Feature{Name: "f", Version: "1.0.0"}, false},
		{"ref", Feature{Name: "f", Ref: "branch"}, false},
		{"ref with latest", Feature{Name: "f", Version: "latest", Ref: "branch"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := featureNeedsVersionResolution(tc.feature); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComponentsNeedFeatureVersionResolution(t *testing.T) {
	for _, tc := range []struct {
		name       string
		components []Component
		want       bool
	}{
		{"no components", nil, false},
		{"no features", []Component{{Name: "a"}}, false},
		{
			"all pinned to refs",
			[]Component{
				{Name: "a", Features: []Feature{{Name: "f", Ref: "branch"}}},
				{Name: "b", Features: []Feature{{Name: "g", Ref: "v2"}}},
			},
			false,
		},
		{
			"all pinned to versions",
			[]Component{
				{Name: "a", Features: []Feature{{Name: "f", Version: "1.0.0"}}},
			},
			false,
		},
		{
			"ref and latest",
			[]Component{
				{Name: "a", Features: []Feature{{Name: "f", Ref: "branch"}}},
				{Name: "b", Features: []Feature{{Name: "g", Version: "latest"}}},
			},
			true,
		},
		{
			"ref and empty version",
			[]Component{
				{Name: "a", Features: []Feature{
					{Name: "f", Ref: "branch"},
					{Name: "g"},
				}},
			},
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := componentsNeedFeatureVersionResolution(tc.components); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComponentsTemplateRendersFeatureRefInsteadOfVersion(t *testing.T) {
	content, err := os.ReadFile("templates/components.tmpl")
	if err != nil {
		t.Fatal(err)
	}

	// Valid git refs that YAML would resolve to a non-string type when
	// rendered unquoted, plus a regular ref.
	refs := []string{"claims_repo-v2", "true", "123", "null", "1.0", "~", "yes", "0x1F"}

	for _, ref := range refs {
		t.Run(ref, func(t *testing.T) {
			bootstrap := Bootstrap{
				Org:                    "example-org",
				DefaultFirestartrGroup: "firestartr",
				Components: []Component{
					{
						Name:          "claims",
						Description:   "claims",
						DefaultBranch: "main",
						Features: []Feature{
							{Name: "claims_repo", Ref: ref},
							{Name: "other", Version: "1.0.0"},
						},
					},
				},
			}

			rendered, err := renderTmpl(string(content), bootstrap)
			if err != nil {
				t.Fatal(err)
			}

			// Decode into `any` (not map[string]string) so a scalar emitted
			// unquoted as a bool/number/null is not silently coerced.
			var claim struct {
				Providers struct {
					Github struct {
						Features []map[string]any `yaml:"features"`
					} `yaml:"github"`
				} `yaml:"providers"`
			}
			if err := yamlv3.Unmarshal([]byte(rendered), &claim); err != nil {
				t.Fatalf("rendered claim is not valid YAML: %v\n%s", err, rendered)
			}

			features := claim.Providers.Github.Features
			if len(features) != 2 {
				t.Fatalf("expected 2 features, got %d\n%s", len(features), rendered)
			}
			if got, ok := features[0]["ref"].(string); !ok || got != ref {
				t.Errorf("expected string ref %q, got %#v\n%s", ref, features[0]["ref"], rendered)
			}
			if _, has := features[0]["version"]; has {
				t.Errorf("feature with ref must not render version: %v", features[0])
			}
			if features[1]["version"] != "1.0.0" {
				t.Errorf("expected version 1.0.0, got %v", features[1])
			}
			if _, has := features[1]["ref"]; has {
				t.Errorf("feature with version must not render ref: %v", features[1])
			}
		})
	}
}

func mustJSON(t *testing.T, doc string) string {
	t.Helper()
	jsonDoc, err := yaml.YAMLToJSON([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	return string(jsonDoc)
}

func TestBootstrapFileSchemaFeatureRef(t *testing.T) {
	schema, err := os.ReadFile("schemas/bootstrap-file.json")
	if err != nil {
		t.Fatal(err)
	}

	// The documented example is a complete Bootstrapfile; only its "env"
	// placeholder needs a real value to be schema-valid.
	exampleBytes, err := os.ReadFile("boot/BootstrapFile.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	base := []byte(strings.Replace(string(exampleBytes), "env: <environment>", "env: pre", 1))

	// Replace the "claims" component feature with the case under test.
	const original = "      - name: claims_repo\n        version: latest  # You can omit this field to use the latest avaliable version\n"
	if !strings.Contains(string(base), original) {
		t.Fatal("example no longer contains the expected claims_repo feature")
	}

	if err := validateDocumentSchema(mustJSON(t, string(base)), string(schema)); err != nil {
		t.Fatalf("example Bootstrapfile must be valid before mutation: %v", err)
	}

	for _, tc := range []struct {
		name    string
		feature string
		wantErr bool
	}{
		{"ref only", "      - name: claims_repo\n        ref: claims_repo-v2\n", false},
		{"version only", original, false},
		{"neither", "      - name: claims_repo\n", false},
		{"both", "      - name: claims_repo\n        version: 1.6.1\n        ref: claims_repo-v2\n", true},
		{"empty ref", "      - name: claims_repo\n        ref: \"\"\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(string(base), original, tc.feature, 1)
			err := validateDocumentSchema(mustJSON(t, doc), string(schema))
			if tc.wantErr && err == nil {
				t.Error("expected validation error, got none")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected validation error: %v", err)
			}
		})
	}
}
