package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

func (m *FirestartrBootstrap) BuildHelmValues(
	ctx context.Context,
) (string, error) {

	operatorKindList := []string{
		"githubgroups",
		"githubmemberships",
		"githubrepositories",
		"githubrepositoryfeatures",
		"githubrepositorysecretssections",
		"terraformworkspaces",
		"terraformworkspaceplans",
	}

	if m.CreateWebhook {
		operatorKindList = append(operatorKindList, "githuborgwebhooks")
	}

	if !m.Bootstrap.HasFreePlan {
		operatorKindList = append(operatorKindList, "githuborganizationvariablesections")
	}

	helmValues := &HelmValues{
		Labels: Labels{},
		Deploy: Deploy{
			Replicas: 1,
			Image: Image{
				Name: "ghcr.io/firestartr-pro/firestartr",
				Tag: fmt.Sprintf(
					"%s_full-%s",
					m.Bootstrap.Firestartr.OperatorVersion,
					m.Creds.CloudProvider.ImageFlavorSuffix(),
				),
				PullPolicy: "Always",
			},
			Command:       []string{"./run.sh", "operator", "--start", "controller"},
			ContainerPort: 80,
			Probes:        Probes{},
			Resources:     nil,
			VolumeMounts:  nil,
			Volumes:       nil,
		},
		ServiceAccount: ServiceAccount{
			Annotations: nil,
		},
		RoleRules: []RoleRule{
			{
				APIGroups: []string{"*"},
				Resources: []string{"*"},
				Verbs:     []string{"*"},
			},
		},
		Secret: Secret{
			Type: "Opaque",
			Data: map[string]string{
				"GITHUB_APP_PEM_FILE": m.Creds.GithubAppOperator.Pem,
			},
		},
		Config: Config{
			Data: map[string]string{
				"OPERATOR_KIND_LIST":               strings.Join(operatorKindList, ","),
				"OPERATOR_NAMESPACE":               "default",
				"OPERATOR_IGNORE_LEASE":            "true",
				"GITHUB_APP_ID":                    m.Creds.GithubAppOperator.GhAppId,
				"GITHUB_APP_INSTALLATION_ID":       m.Creds.GithubAppOperator.InstallationId,
				"PREFAPP_BOT_PAT":                  m.Creds.GithubApp.PrefappBotPat,
				"NODE_TLS_REJECT_UNAUTHORIZED":     "0",
				"ORG":                              m.GhOrg,
				"LOG_LEVEL":                        "debug",
				"AVOID_PROVIDER_SECRET_ENCRYPTION": "1",
				"CHECK_IN_BOOTSTRAP_PROCESS":       "IN_BOOTSTRAP",
			},
		},
	}

	return dumpValuesToYaml(ctx, helmValues)
}

func dumpValuesToYaml(
	ctx context.Context,
	values *HelmValues,
) (string, error) {
	yamlContent, err := yaml.Marshal(values)
	if err != nil {
		return "", err
	}

	return string(yamlContent), nil
}

func encodeB64DaggerSecret(ctx context.Context, text string) string {

	return base64.StdEncoding.EncodeToString([]byte(text))

}
