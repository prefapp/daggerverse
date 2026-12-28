package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// orgPayload builds the payload of GET /orgs/<org> for an organization whose
// settings all equal the Terraform module defaults, with the given overrides
// (a nil override removes the setting).
func orgPayload(t *testing.T, overrides map[string]interface{}) string {
	t.Helper()
	payload := map[string]interface{}{"billing_email": "billing@example.com"}
	for key, def := range orgSettingDefaults {
		payload[key] = def
	}
	for key, v := range overrides {
		if v == nil {
			delete(payload, key)
		} else {
			payload[key] = v
		}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	return string(raw)
}

func renderedOrgSettings(t *testing.T, overrides map[string]interface{}) map[string]interface{} {
	t.Helper()
	settings, err := parseOrgSettings(orgPayload(t, overrides))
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

	return got
}

func TestInitialClaimsOrgSettingsClaim(t *testing.T) {
	content, err := os.ReadFile("templates/initial_claims.tmpl")
	if err != nil {
		t.Fatal(err)
	}

	settings, err := parseOrgSettings(orgPayload(t, map[string]interface{}{
		"default_repository_permission":                "none",
		"members_can_create_repositories":              false,
		"web_commit_signoff_required":                  true,
		"secret_scanning_enabled_for_new_repositories": true,
		"description": "",
	}))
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
			Name      string `yaml:"name"`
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
		if claim.Name != "example-org-org-settings" {
			t.Fatalf("claim name = %q, want example-org-org-settings", claim.Name)
		}
		gh := claim.Providers.Github
		for key, want := range map[string]interface{}{
			"name":                                         "example-org-org-settings",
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
		if _, ok := gh["has_organization_projects"]; ok {
			t.Fatal("a setting equal to the module default must be omitted")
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

func TestParseOrgSettingsRequiresPolicySettings(t *testing.T) {
	for _, key := range orgSettingRequired {
		_, err := parseOrgSettings(orgPayload(t, map[string]interface{}{key: nil}))
		if err == nil || !strings.Contains(err.Error(), key) ||
			!strings.Contains(err.Error(), "owner") {
			t.Fatalf("missing %s: expected an error naming it and mentioning owners, got %v", key, err)
		}
	}

	// An empty permission counts as missing, and every missing setting is listed.
	_, err := parseOrgSettings(orgPayload(t, map[string]interface{}{
		"default_repository_permission":   "",
		"web_commit_signoff_required":     nil,
		"members_can_create_repositories": nil,
	}))
	if err == nil ||
		!strings.Contains(err.Error(), "default_repository_permission") ||
		!strings.Contains(err.Error(), "web_commit_signoff_required") ||
		!strings.Contains(err.Error(), "members_can_create_repositories") {
		t.Fatalf("expected every missing setting to be listed, got %v", err)
	}
}

func TestMissingOrgSettingsOnlyWarn(t *testing.T) {
	// Settings GitHub doesn't always return must not fail the parse.
	settings, err := parseOrgSettings(orgPayload(t, map[string]interface{}{
		"members_can_create_internal_repositories":       nil,
		"advanced_security_enabled_for_new_repositories": nil,
	}))
	if err != nil {
		t.Fatalf("settings that only warn must not fail the parse: %v", err)
	}
	got := strings.Join(missingOrgSettings(settings), ",")
	want := "advanced_security_enabled_for_new_repositories,members_can_create_internal_repositories"
	if got != want {
		t.Fatalf("missing = %q, want %q", got, want)
	}
}

func TestRenderOrgSettingsYAML(t *testing.T) {
	billing := "billing@example.com"
	for _, tc := range []struct {
		name      string
		overrides map[string]interface{}
		want      map[string]interface{}
	}{
		{"all defaults", nil, map[string]interface{}{"billing_email": billing}},
		{
			"differing values, including false where the default is true",
			map[string]interface{}{"has_repository_projects": false, "web_commit_signoff_required": true},
			map[string]interface{}{"billing_email": billing, "has_repository_projects": false, "web_commit_signoff_required": true},
		},
		{
			"internal repositories default to false: written when true",
			map[string]interface{}{"members_can_create_internal_repositories": true},
			map[string]interface{}{"billing_email": billing, "members_can_create_internal_repositories": true},
		},
		{
			"internal repositories omitted when false",
			map[string]interface{}{"members_can_create_internal_repositories": false},
			map[string]interface{}{"billing_email": billing},
		},
		{
			"profile fields only when they have a value",
			map[string]interface{}{"company": "Example", "blog": "", "location": "  "},
			map[string]interface{}{"billing_email": billing, "company": "Example"},
		},
		{
			"keys outside the claim schema never reach the claim",
			map[string]interface{}{"login": "example-org", "name": "Example", "plan": map[string]interface{}{"name": "team"}},
			map[string]interface{}{"billing_email": billing},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := renderedOrgSettings(t, tc.overrides)
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for key, want := range tc.want {
				if got[key] != want {
					t.Fatalf("%s = %v, want %v (got %v)", key, got[key], want, got)
				}
			}
		})
	}
}

func TestRenderOrgSettingsYAMLWritesEveryNonDefault(t *testing.T) {
	// Move every setting away from its default: each one must be written, which
	// also proves every entry of the table is a key the claim can render.
	flipped := map[string]interface{}{}
	for key, def := range orgSettingDefaults {
		if b, ok := def.(bool); ok {
			flipped[key] = !b
		} else {
			flipped[key] = "admin"
		}
	}
	got := renderedOrgSettings(t, flipped)
	for key, want := range flipped {
		if got[key] != want {
			t.Fatalf("%s = %v, want %v", key, got[key], want)
		}
	}
	if len(got) != len(flipped)+1 { // + billing_email
		t.Fatalf("unexpected keys: %v", got)
	}
}

func TestVersionAtLeast(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    bool
	}{
		{"v3.0.0", true}, {"3.0.0", true}, {"v3.0.1", true},
		{"v3.3.2", true}, {"v2.11.0", false}, {"v2.99.9", false},
		{"v1.56.1", false}, {"3.0.0-rc1", true},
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
	if err := newBootstrap("v3.0.0", "3.0.0").ValidateFirestartrVersions(); err != nil {
		t.Fatal(err)
	}
	if err := newBootstrap("v2.11.0", "3.0.0").ValidateFirestartrVersions(); err == nil {
		t.Fatal("old operator must be rejected")
	}
	if err := newBootstrap("v3.0.0", "2.11.0").ValidateFirestartrVersions(); err == nil {
		t.Fatal("old CLI must be rejected")
	}
	// Both problems are reported, in a fixed order.
	err := newBootstrap("v2.11.0", "2.11.0").ValidateFirestartrVersions()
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
