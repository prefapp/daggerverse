package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestInitialClaimsOrgSettingsClaim(t *testing.T) {
	content, err := os.ReadFile("templates/initial_claims.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := renderTmpl(string(content), Bootstrap{
		Org:                    "example-org",
		BillingEmail:           "billing@example.com",
		Firestartr:             Firestartr{CliVersion: "1.2.3"},
		DefaultFirestartrGroup: "firestartr",
		DefaultGroup:           "developers",
		DefaultSystemName:      "default-system",
		DefaultDomainName:      "default-domain",
	})
	if err != nil {
		t.Fatal(err)
	}
	decoder := yaml.NewDecoder(strings.NewReader(rendered))
	for {
		var claim struct {
			Kind      string `yaml:"kind"`
			Providers struct {
				Github struct {
					Org              string `yaml:"org"`
					BillingEmail     string `yaml:"billing_email"`
					ActionsVariables []struct {
						Name       string `yaml:"name"`
						Value      string `yaml:"value"`
						Visibility string `yaml:"visibility"`
					} `yaml:"actions_variables"`
				} `yaml:"github"`
			} `yaml:"providers"`
		}
		if err := decoder.Decode(&claim); err == io.EOF {
			t.Fatal("OrgSettingsClaim not found")
		} else if err != nil {
			t.Fatal(err)
		}
		if claim.Kind != "OrgSettingsClaim" {
			continue
		}
		gh := claim.Providers.Github
		if gh.Org != "example-org" || gh.BillingEmail != "billing@example.com" {
			t.Fatalf("unexpected org/billing_email: %+v", gh)
		}
		if len(gh.ActionsVariables) != 1 ||
			gh.ActionsVariables[0].Name != "FIRESTARTR_CLI_VERSION" ||
			gh.ActionsVariables[0].Value != "1.2.3" {
			t.Fatalf("unexpected actions_variables: %+v", gh.ActionsVariables)
		}
		return
	}
}

func TestParseBillingEmail(t *testing.T) {
	for _, raw := range []string{"", "\n", "null\n", "  "} {
		if _, err := parseBillingEmail(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
	got, err := parseBillingEmail("billing@example.com\n")
	if err != nil || got != "billing@example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestInitialClaimsBootstrapSecretStore(t *testing.T) {
	content, err := os.ReadFile("templates/initial_claims.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		mode       string
		finalStore string
		want       string
	}{
		{"default", "", "customer-aws-parameter-store", "aws"},
		{"saas", DeploymentModeSaaS, "customer-aws-parameter-store", "aws"},
		{"dedicated", DeploymentModeDedicated, "firestartr-kv", "firestartr-kv"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rendered, err := renderTmpl(string(content), Bootstrap{
				DeploymentMode:         tc.mode,
				FinalSecretStoreName:   tc.finalStore,
				Org:                    "example-org",
				Customer:               "customer",
				DefaultFirestartrGroup: "firestartr",
				DefaultGroup:           "developers",
				DefaultSystemName:      "default-system",
				DefaultDomainName:      "default-domain",
			})
			if err != nil {
				t.Fatal(err)
			}
			decoder := yaml.NewDecoder(strings.NewReader(rendered))
			for {
				var claim struct {
					Kind      string `yaml:"kind"`
					Providers struct {
						ExternalSecrets struct {
							SecretStore struct {
								Name string `yaml:"name"`
							} `yaml:"secretStore"`
						} `yaml:"external_secrets"`
					} `yaml:"providers"`
				}
				if err := decoder.Decode(&claim); err == io.EOF {
					t.Fatal("SecretsClaim not found")
				} else if err != nil {
					t.Fatal(err)
				}
				if claim.Kind == "SecretsClaim" {
					if got := claim.Providers.ExternalSecrets.SecretStore.Name; got != tc.want {
						t.Fatalf("bootstrap SecretStore = %q, want %q", got, tc.want)
					}
					break
				}
			}
		})
	}
}
