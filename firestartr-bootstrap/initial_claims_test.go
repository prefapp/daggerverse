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

	// Settings stricter than the module defaults must be rendered explicitly.
	settings, err := parseOrgSettings(`{
		"billing_email": "billing@example.com",
		"default_repository_permission": "none",
		"members_can_create_repositories": false,
		"web_commit_signoff_required": true,
		"secret_scanning_enabled_for_new_repositories": true,
		"description": ""
	}`)
	if err != nil {
		t.Fatal(err)
	}
	settingsYAML, err := renderOrgSettingsYAML(settings)
	if err != nil {
		t.Fatal(err)
	}

	rendered, err := renderTmpl(string(content), Bootstrap{
		Org:                    "example-org",
		OrgSettingsYAML:        settingsYAML,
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
				Github map[string]interface{} `yaml:"github"`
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
		for key, want := range map[string]interface{}{
			"org":                                          "example-org",
			"billing_email":                                "billing@example.com",
			"default_repository_permission":                "none",
			"members_can_create_repositories":              false,
			"web_commit_signoff_required":                  true,
			"secret_scanning_enabled_for_new_repositories": true,
		} {
			if gh[key] != want {
				t.Fatalf("%s = %v, want %v", key, gh[key], want)
			}
		}
		if _, ok := gh["description"]; ok {
			t.Fatal("empty description must be omitted")
		}
		vars, ok := gh["actions_variables"].([]interface{})
		if !ok || len(vars) != 1 {
			t.Fatalf("unexpected actions_variables: %v", gh["actions_variables"])
		}
		v := vars[0].(map[string]interface{})
		if v["name"] != "FIRESTARTR_CLI_VERSION" || v["value"] != "1.2.3" {
			t.Fatalf("unexpected variable: %v", v)
		}
		return
	}
}

func TestParseOrgSettingsRequiresBillingEmail(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"billing_email": null}`,
		`{"billing_email": ""}`,
		`{"billing_email": "  "}`,
		`not json`,
	} {
		if _, err := parseOrgSettings(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

func TestRenderOrgSettingsYAMLOnlyEmitsClaimKeys(t *testing.T) {
	settings, err := parseOrgSettings(`{
		"billing_email": "billing@example.com",
		"login": "example-org",
		"name": "Example Org",
		"plan": {"name": "team"},
		"has_repository_projects": false
	}`)
	if err != nil {
		t.Fatal(err)
	}
	out, err := renderOrgSettingsYAML(settings)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := yaml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 ||
		got["billing_email"] != "billing@example.com" ||
		got["has_repository_projects"] != false {
		t.Fatalf("unexpected settings: %v", got)
	}
}

func TestVersionAtLeast(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    bool
	}{
		{"v2.11.0", true}, {"2.11.0", true}, {"v2.11.1", true},
		{"v3.0.0", true}, {"3.3.2", true}, {"v2.10.9", false},
		{"v1.56.1", false}, {"2.11.0-rc1", true},
	} {
		got, err := versionAtLeast(tc.version, minOrgVariablesVersion)
		if err != nil || got != tc.want {
			t.Fatalf("versionAtLeast(%q) = %v, %v; want %v", tc.version, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "latest", "1.2", "a.b.c", "v1.2.x"} {
		if _, err := versionAtLeast(bad, minOrgVariablesVersion); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestValidateFirestartrVersions(t *testing.T) {
	newBootstrap := func(operator, cli string) *FirestartrBootstrap {
		return &FirestartrBootstrap{Bootstrap: &Bootstrap{
			Firestartr: Firestartr{OperatorVersion: operator, CliVersion: cli},
		}}
	}
	if err := newBootstrap("v2.11.0", "2.11.0").ValidateFirestartrVersions(); err != nil {
		t.Fatal(err)
	}
	if err := newBootstrap("v2.10.0", "2.11.0").ValidateFirestartrVersions(); err == nil {
		t.Fatal("old operator must be rejected")
	}
	if err := newBootstrap("v2.11.0", "2.10.0").ValidateFirestartrVersions(); err == nil {
		t.Fatal("old CLI must be rejected")
	}
	// Both problems are reported, in a fixed order.
	err := newBootstrap("v2.10.0", "2.10.0").ValidateFirestartrVersions()
	if err == nil ||
		!strings.Contains(err.Error(), "firestartr.operator") ||
		!strings.Contains(err.Error(), "firestartr.cli") ||
		strings.Index(err.Error(), "firestartr.operator") > strings.Index(err.Error(), "firestartr.cli") {
		t.Fatalf("expected both fields reported, operator first; got: %v", err)
	}
}

func TestGetSingularByKindOrgVariableSection(t *testing.T) {
	got, err := getSingularByKind("FirestartrGithubOrganizationVariableSection")
	if err != nil || got != "githuborganizationvariablesection" {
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
		provider   string
		finalStore string
		want       string
		wantRef    string
	}{
		{"default", "", "", "customer-aws-parameter-store", "aws", "/firestartr/customer/fs-customer-state/pem"},
		{"saas", DeploymentModeSaaS, CloudProviderAWS, "customer-aws-parameter-store", "aws", "/firestartr/customer/fs-customer-state/pem"},
		{"dedicated", DeploymentModeDedicated, "", "firestartr-kv", "firestartr-kv", "fs-state-pem"},
		{"dedicated azure", DeploymentModeDedicated, CloudProviderAzure, "firestartr-kv", "firestartr-kv", "fs-state-pem"},
		// Dedicated AWS reads SSM from the bootstrap "aws" store; UpdateSecretStoreRef
		// rewrites it to the deployed chart SecretStore before pushing.
		{"dedicated aws", DeploymentModeDedicated, CloudProviderAWS, DedicatedAWSSecretStoreName, "aws", "/firestartr/fs-customer-state/pem"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bootstrap := Bootstrap{
				DeploymentMode:         tc.mode,
				CloudProviderName:      tc.provider,
				FinalSecretStoreName:   tc.finalStore,
				Org:                    "example-org",
				Customer:               "customer",
				DefaultFirestartrGroup: "firestartr",
				DefaultGroup:           "developers",
				DefaultSystemName:      "default-system",
				DefaultDomainName:      "default-domain",
			}
			bootstrap.SSMPrefix = bootstrap.ssmPrefix()
			rendered, err := renderTmpl(string(content), bootstrap)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(rendered, `remoteRef: "`+tc.wantRef+`"`) {
				t.Fatalf("expected fs-state-pem to be read from %q", tc.wantRef)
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
