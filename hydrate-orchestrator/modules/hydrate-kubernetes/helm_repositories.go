package main

import (
	"context"
	"dagger/hydrate-kubernetes/internal/dagger"
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type HelmRepo struct {
	Name     string `yaml:"name"`
	Url      string `yaml:"url"`
	Username string `yaml:"username,omitempty"`
	Oci      bool   `yaml:"oci,omitempty"`
}

type RepositoriesStructFile struct {
	Repositories []HelmRepo `yaml:"repositories"`
}

func (m *HydrateKubernetes) getDeploymentConfig(
	ctx context.Context,

	envFileLocation string,
) (*EnvYaml, error) {

	envFile := m.ValuesDir.File(envFileLocation)

	envYamlContent, err := envFile.Contents(ctx)

	if err != nil {

		return nil, err

	}

	envYamlStruct := EnvYaml{}

	err = yaml.Unmarshal([]byte(envYamlContent), &envYamlStruct)

	if err != nil {

		return nil, err

	}

	return &envYamlStruct, nil
}

// firestartrRegistry and firestartrRepository are the parts of the
// docker_registries and helm_repositories documents this module reads. The
// firestartr-config module validates the full documents against the schema.
type firestartrRegistry struct {
	Name     string `json:"name"`
	Registry string `json:"registry"`
}

type firestartrRepository struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

const ociScheme = "oci://"

// helmRepoFromURL builds a HelmRepo from a helm_repositories entry. Helmfile
// adds the oci:// scheme itself for OCI repositories, so the scheme is
// stripped from the URL and Oci is set instead.
func helmRepoFromURL(name, url string) HelmRepo {
	if strings.HasPrefix(url, ociScheme) {
		return HelmRepo{
			Name: name,
			Url:  strings.TrimPrefix(url, ociScheme),
			Oci:  true,
		}
	}

	return HelmRepo{Name: name, Url: url}
}

/*
getHelmReposFromFirestartrConfig collects all Helm repository configurations
from the Firestartr config directory and returns them as a slice of HelmRepo.
It aggregates all possible Helm repositories that can be used by the Helm
charts in the Firestartr config directory into a single repositories
representation.
*/
func (m *HydrateKubernetes) getHelmReposFromFirestartrConfig(
	ctx context.Context,

	dotFirestartrDir *dagger.Directory,

	deploymentConfig *EnvYaml,
) ([]HelmRepo, error) {

	// Resulting array of helm repositories
	var helmRepos []HelmRepo

	repositoryName := strings.Split(deploymentConfig.Chart, "/")[0]

	fsConf := dag.FirestartrConfig(dotFirestartrDir)

	registriesJSON, err := fsConf.Registries(ctx)

	if err != nil {

		return nil, err

	}

	var registries []firestartrRegistry

	if err := json.Unmarshal([]byte(registriesJSON), &registries); err != nil {

		return nil, fmt.Errorf("failed to decode registries from the firestartr config: %w", err)

	}

	for _, reg := range registries {

		if reg.Name == "" || reg.Registry == "" {

			return nil, fmt.Errorf("a docker registry in the firestartr config is missing name or registry: %+v", reg)

		}

		if repositoryName == reg.Name {

			helmRepos = append(helmRepos, HelmRepo{

				Name: reg.Name,

				Url: reg.Registry,

				Oci: true,
			})

		}
	}

	repositoriesJSON, err := fsConf.Repositories(ctx)

	if err != nil {

		return nil, err

	}

	var repositories []firestartrRepository

	if err := json.Unmarshal([]byte(repositoriesJSON), &repositories); err != nil {

		return nil, fmt.Errorf("failed to decode helm repositories from the firestartr config: %w", err)

	}

	for _, repo := range repositories {

		if repo.Name == "" || repo.URL == "" {

			return nil, fmt.Errorf("a helm repository in the firestartr config is missing name or url: %+v", repo)

		}

		if repositoryName == repo.Name {

			helmRepos = append(helmRepos, helmRepoFromURL(repo.Name, repo.URL))
		}
	}

	if len(helmRepos) == 0 {

		return nil, fmt.Errorf("no registry or helm repository found for %s in your firestartr config directory", repositoryName)
	}

	return helmRepos, nil
}

func (m *HydrateKubernetes) BuildHelmRepositoriesFile(

	ctx context.Context,

	dotFirestartrDir *dagger.Directory,

	envFileLocation string,

) (*dagger.File, error) {

	envConfig, err := m.getDeploymentConfig(ctx, envFileLocation)

	if err != nil {
		return nil, err
	}

	helmRepos, err := m.getHelmReposFromFirestartrConfig(
		ctx,
		dotFirestartrDir,
		envConfig,
	)
	if err != nil {

		return nil, err

	}

	reposStruct := RepositoriesStructFile{

		Repositories: helmRepos,
	}

	reposStructYamlContent, err := yaml.Marshal(reposStruct)

	if err != nil {

		return nil, err

	}

	return dag.Directory().
		WithNewFile("repositories.yaml", string(reposStructYamlContent)).
		File("repositories.yaml"), nil
}
