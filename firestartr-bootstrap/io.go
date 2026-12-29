package main

import (
	"context"
	"dagger/firestartr-bootstrap/internal/dagger"
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

type Claim struct {
	Kind string `yaml:"kind"`
	Name string `yaml:"name"`
}

type Cr struct {
	Kind     string   `yaml:"kind"`
	Metadata Metadata `yaml:"metadata"`
}

type Metadata struct {
	Name string `yaml:"name"`
}

func (m *FirestartrBootstrap) SplitRenderedClaimsInFiles(renderedContent string) (*dagger.Directory, error) {

	fmt.Printf("Rendered Content: %s\n", renderedContent)

	claims := regexp.MustCompile(`(?m)^(---\n)`).Split(string(renderedContent), -1)

	dir := dag.Directory()

	for _, manifest := range claims {
		claim := Claim{}

		err := yaml.Unmarshal([]byte(manifest), &claim)
		if err != nil {
			return nil, err
		}

		if claim.Kind == "" && claim.Name == "" {
			continue
		}

		fileName := fmt.Sprintf("%s.yaml", claim.Name)

		manifest = "---\n" + manifest

		path, err := getPathByKind(claim.Kind)
		if err != nil {
			return nil, err
		}

		pathFile := fmt.Sprintf("claims/%s/%s", path, fileName)

		dir = dir.WithNewFile(pathFile, manifest)
	}

	return dir, nil
}

func getPathByKind(kind string) (string, error) {
	mapKindPath := map[string]string{
		"ComponentClaim":   "components",
		"GroupClaim":       "groups",
		"SystemClaim":      "systems",
		"DomainClaim":      "domains",
		"SecretsClaim":     "secrets",
		"OrgWebhookClaim":  "orgwebhooks",
		"OrgSettingsClaim": "orgsettings",
	}

	if path, ok := mapKindPath[kind]; ok {
		return path, nil
	} else {
		return "", fmt.Errorf("Unknown kind: %s", kind)
	}
}

func (m *FirestartrBootstrap) SplitRenderedCrsInFiles(
	renderedContent string,
) (*dagger.Directory, error) {
	fmt.Printf("Rendered Content: %s\n", renderedContent)

	claims := regexp.MustCompile(`(?m)^(---\n)`).Split(string(renderedContent), -1)

	dir := dag.Directory()

	for _, manifest := range claims {
		cr := Cr{}

		err := yaml.Unmarshal([]byte(manifest), &cr)
		if err != nil {
			return nil, err
		}

		if cr.Kind == "" && cr.Metadata.Name == "" {
			continue
		}

		fileName := fmt.Sprintf("%s.%s.yml", cr.Kind, cr.Metadata.Name)

		// Only add the <org>-all group file if the group doesn't already exist
		if m.IncludeAllGroup || (fileName != fmt.Sprintf(
			"FirestartrGithubGroup.%s-all-c8bc0fd3-78e1-42e0-8f5c-6b0bb13bb669.yml",
			m.GhOrg,
		)) {
			manifest = "---\n" + manifest

			dir = dir.WithNewFile(fileName, manifest)
		}
	}

	return dir, nil
}

func loadCredsFile(ctx context.Context, creds *dagger.Secret) (*CredsFile, error) {

	credsContent, err := creds.Plaintext(ctx)
	if err != nil {
		return nil, err
	}

	credsFile := &CredsFile{}

	err = yaml.Unmarshal([]byte(credsContent), credsFile)
	if err != nil {
		return nil, err
	}

	return credsFile, nil
}

func (m *FirestartrBootstrap) SetLatestFeatureVersionWhenNecessary(
	ctx context.Context,
	ghToken *dagger.Secret,
) error {
	// Only load the features release manifest when at least one feature
	// needs its version resolved (features pinned to a ref or to a concrete
	// version don't depend on it).
	if !componentsNeedFeatureVersionResolution(m.Bootstrap.Components) {
		return nil
	}

	err := m.SetLatestFeatureVersionInfo(ctx, ghToken)
	if err != nil {
		return err
	}

	for i, component := range m.Bootstrap.Components {
		for j, feature := range component.Features {
			if featureNeedsVersionResolution(feature) {
				latestVersion, err := m.GetLatestFeatureVersion(
					ctx, feature.Name,
				)
				if err != nil {
					return err
				}

				m.Bootstrap.Components[i].Features[j].Version = latestVersion
			}
		}
	}

	return nil
}
