package main

import (
	"testing"

	"sigs.k8s.io/yaml"
)

var testAllowedClaims = []firestartrAllowedClaim{
	{ResourceTypes: []string{"*"}, Providers: []string{"wild-provider"}, Backend: "wild-backend"},
	{ResourceTypes: []string{"example"}, Providers: []string{"aws"}, Backend: "aws-backend"},
}

func TestGetContextWildcard(t *testing.T) {

	tests := []struct {
		name         string
		resourceType string
		claims       []firestartrAllowedClaim
		provider     string
		backend      string
	}{
		{"exact entry wins over wildcard", "example", testAllowedClaims, "aws", "aws-backend"},
		{"wildcard used when no exact entry", "other", testAllowedClaims, "wild-provider", "wild-backend"},
		{"wildcard only", "example", testAllowedClaims[:1], "wild-provider", "wild-backend"},
		{"exact only, no match", "other", testAllowedClaims[1:], "", ""},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got, err := getContext(tt.resourceType, tt.claims)

			if err != nil {
				t.Fatal(err)
			}

			if tt.provider == "" {

				if len(got.Providers) != 0 || got.Backend.Name != "" {
					t.Fatalf("expected empty context, got %+v", got)
				}

				return

			}

			if len(got.Providers) != 1 || got.Providers[0].Name != tt.provider {
				t.Errorf("expected provider %s, got %+v", tt.provider, got.Providers)
			}

			if got.Backend.Name != tt.backend {
				t.Errorf("expected backend %s, got %s", tt.backend, got.Backend.Name)
			}

		})

	}

}

func TestValidateNoExplicitContext(t *testing.T) {

	tests := []struct {
		name    string
		doc     string
		wantErr bool
	}{
		{"no context", "name: a\nresourceType: x\nproviders:\n  terraform:\n    module: m\n", false},
		{"no providers", "name: a\nresourceType: x\n", false},
		{"providers null", "name: a\nresourceType: x\nproviders:\n", false},
		{"terraform null", "name: a\nresourceType: x\nproviders:\n  terraform:\n", false},
		{"similar key is not context", "name: a\nresourceType: x\nproviders:\n  terraform:\n    contextual: x\n", false},
		{"explicit context", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context:\n      backend:\n        name: b\n", true},
		{"empty context", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context: {}\n", true},
		{"context null", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context: null\n", true},
		{"context tilde", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context: ~\n", true},
		{"bare context key", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context:\n", true},
		{"context empty string", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context: \"\"\n", true},
		{"context list", "name: a\nresourceType: x\nproviders:\n  terraform:\n    context: [a]\n", true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			claim := &Claim{}

			if err := yaml.Unmarshal([]byte(tt.doc), claim); err != nil {
				t.Fatal(err)
			}

			err := validateNoExplicitContext(claim)

			if (err != nil) != tt.wantErr {
				t.Errorf("wantErr=%v, got %v", tt.wantErr, err)
			}

		})

	}

}
