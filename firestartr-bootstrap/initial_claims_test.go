package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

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
