package main

import (
	"context"
	"dagger/hydrate-orchestrator/internal/dagger"
	"encoding/json"
	"fmt"
)

// firestartrApp is the part of an apps/*.yaml document this module reads. The
// firestartr-config module validates the full document against the schema.
type firestartrApp struct {
	Name      string `json:"name"`
	StateRepo string `json:"state_repo"`
}

type EventType string

const (
	// Undetermined risk; analyze further.
	PullRequest EventType = "pr"

	// Minimal risk; routine fix.
	Manual EventType = "manual"

	// Moderate risk; timely fix.
	Dispatch EventType = "dispatch"
)

type HydrateOrchestrator struct {
	Repo             string
	GhToken          *dagger.Secret
	App              string
	ValuesStateDir   *dagger.Directory
	WetStateDir      *dagger.Directory
	AuthDir          *dagger.Directory
	DeploymentBranch string
	Event            EventType
	DotFirestartr    *dagger.Directory
	GhCliVersion     string
	ArtifactRef      string
	LocalGhCliPath   *dagger.File
}

func New(
	ctx context.Context,
	// Github repository name <owner>/<repo>
	// +required
	repo string,
	// GitHub token
	// +required
	ghToken *dagger.Secret,
	// State values directory (e.g. state-app-<app>#main)
	// +required
	valuesStateDir *dagger.Directory,
	// Wet state directory (e.g. wet-state-app-<app>#<deployment-branch>)
	// +required
	wetStateDir *dagger.Directory,
	// Auth directory
	// +optional
	// +defaultPath="/tmp"
	authDir *dagger.Directory,
	// Deployment branch to hydrate
	// +optional
	// +default="deployment"
	deploymentBranch string,
	// Event that triggered the workflow
	// +optional
	// +default="pr"
	event EventType,
	// .firestartr directory. It contains de org global configurations.
	// +required
	dotFirestartr *dagger.Directory,

	//Gh CLI Version
	// +optional
	// +default="v2.66.1"
	ghCliVersion string,

	// Path to the GitHub CLI binary file on the runner
	// If not provided, the workflow will download the GitHub CLI binary automatically.
	// +optional
	localGhCliPath *dagger.File,

) *HydrateOrchestrator {
	appName := ""
	appsJSON, err := dag.FirestartrConfig(dotFirestartr).Apps(ctx)
	if err != nil {
		panic(err)
	}

	var apps []firestartrApp
	if err := json.Unmarshal([]byte(appsJSON), &apps); err != nil {
		panic(fmt.Errorf("failed to decode apps from the firestartr config: %w", err))
	}

	for _, app := range apps {
		if app.Name == "" || app.StateRepo == "" {
			panic(fmt.Errorf("an app in the firestartr config is missing name or state_repo: %+v", app))
		}

		if app.StateRepo == repo {
			appName = app.Name
		}
	}

	return &HydrateOrchestrator{
		Repo:             repo,
		GhToken:          ghToken,
		App:              appName,
		ValuesStateDir:   valuesStateDir,
		WetStateDir:      wetStateDir,
		DeploymentBranch: deploymentBranch,
		AuthDir:          authDir,
		Event:            event,
		DotFirestartr:    dotFirestartr,
		GhCliVersion:     ghCliVersion,
		LocalGhCliPath:   localGhCliPath,
	}
}
