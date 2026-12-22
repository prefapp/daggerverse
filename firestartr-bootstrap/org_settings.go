package main

import (
	"context"
	"dagger/firestartr-bootstrap/internal/dagger"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// orgSettings holds the organization settings that the OrgSettingsClaim
// supports. Fields are pointers so that a value GitHub did not return can be
// told apart from an explicit false/empty value. The same tags are used to
// read the GitHub API payload (json) and to render the claim (yaml); the field
// names match the claim schema, so only supported keys can ever be rendered.
type orgSettings struct {
	BillingEmail    *string `json:"billing_email" yaml:"billing_email,omitempty"`
	Company         *string `json:"company" yaml:"company,omitempty"`
	Blog            *string `json:"blog" yaml:"blog,omitempty"`
	Email           *string `json:"email" yaml:"email,omitempty"`
	TwitterUsername *string `json:"twitter_username" yaml:"twitter_username,omitempty"`
	Location        *string `json:"location" yaml:"location,omitempty"`
	Description     *string `json:"description" yaml:"description,omitempty"`

	HasOrganizationProjects     *bool   `json:"has_organization_projects" yaml:"has_organization_projects,omitempty"`
	HasRepositoryProjects       *bool   `json:"has_repository_projects" yaml:"has_repository_projects,omitempty"`
	DefaultRepositoryPermission *string `json:"default_repository_permission" yaml:"default_repository_permission,omitempty"`

	MembersCanCreateRepositories         *bool `json:"members_can_create_repositories" yaml:"members_can_create_repositories,omitempty"`
	MembersCanCreatePublicRepositories   *bool `json:"members_can_create_public_repositories" yaml:"members_can_create_public_repositories,omitempty"`
	MembersCanCreatePrivateRepositories  *bool `json:"members_can_create_private_repositories" yaml:"members_can_create_private_repositories,omitempty"`
	MembersCanCreateInternalRepositories *bool `json:"members_can_create_internal_repositories" yaml:"members_can_create_internal_repositories,omitempty"`
	MembersCanCreatePages                *bool `json:"members_can_create_pages" yaml:"members_can_create_pages,omitempty"`
	MembersCanCreatePublicPages          *bool `json:"members_can_create_public_pages" yaml:"members_can_create_public_pages,omitempty"`
	MembersCanCreatePrivatePages         *bool `json:"members_can_create_private_pages" yaml:"members_can_create_private_pages,omitempty"`
	MembersCanForkPrivateRepositories    *bool `json:"members_can_fork_private_repositories" yaml:"members_can_fork_private_repositories,omitempty"`
	WebCommitSignoffRequired             *bool `json:"web_commit_signoff_required" yaml:"web_commit_signoff_required,omitempty"`

	AdvancedSecurityEnabledForNewRepositories             *bool `json:"advanced_security_enabled_for_new_repositories" yaml:"advanced_security_enabled_for_new_repositories,omitempty"`
	DependabotAlertsEnabledForNewRepositories             *bool `json:"dependabot_alerts_enabled_for_new_repositories" yaml:"dependabot_alerts_enabled_for_new_repositories,omitempty"`
	DependabotSecurityUpdatesEnabledForNewRepositories    *bool `json:"dependabot_security_updates_enabled_for_new_repositories" yaml:"dependabot_security_updates_enabled_for_new_repositories,omitempty"`
	DependencyGraphEnabledForNewRepositories              *bool `json:"dependency_graph_enabled_for_new_repositories" yaml:"dependency_graph_enabled_for_new_repositories,omitempty"`
	SecretScanningEnabledForNewRepositories               *bool `json:"secret_scanning_enabled_for_new_repositories" yaml:"secret_scanning_enabled_for_new_repositories,omitempty"`
	SecretScanningPushProtectionEnabledForNewRepositories *bool `json:"secret_scanning_push_protection_enabled_for_new_repositories" yaml:"secret_scanning_push_protection_enabled_for_new_repositories,omitempty"`
}

// parseOrgSettings parses the payload of GET /orgs/<org>. It fails when the
// billing email is missing, because the OrgSettingsClaim requires it.
func parseOrgSettings(raw string) (*orgSettings, error) {
	settings := &orgSettings{}
	if err := json.Unmarshal([]byte(raw), settings); err != nil {
		return nil, fmt.Errorf("error parsing the organization settings: %w", err)
	}

	if settings.BillingEmail == nil || strings.TrimSpace(*settings.BillingEmail) == "" {
		return nil, errors.New(
			"the organization has no billing email, or it is not visible to the " +
				"GitHub token (billing_email is only returned to organization owners)",
		)
	}

	return settings, nil
}

// withoutEmptyStrings returns a copy where empty strings are treated as unset,
// as GitHub returns "" for profile fields that were never filled in.
func (s orgSettings) withoutEmptyStrings() orgSettings {
	for _, field := range []**string{
		&s.Company, &s.Blog, &s.Email, &s.TwitterUsername, &s.Location,
		&s.Description, &s.DefaultRepositoryPermission,
	} {
		if *field != nil && strings.TrimSpace(**field) == "" {
			*field = nil
		}
	}

	return s
}

// renderOrgSettingsYAML renders the settings as a YAML mapping to be placed
// under providers.github of the OrgSettingsClaim. Unset fields are omitted.
func renderOrgSettingsYAML(settings *orgSettings) (string, error) {
	out, err := yaml.Marshal(settings.withoutEmptyStrings())
	if err != nil {
		return "", fmt.Errorf("error rendering the organization settings: %w", err)
	}

	return string(out), nil
}

// GetOrganizationSettingsYAML reads the organization's current settings and
// renders them, so the OrgSettingsClaim preserves them instead of letting the
// module defaults overwrite them.
func (m *FirestartrBootstrap) GetOrganizationSettingsYAML(
	ctx context.Context,
	ghToken *dagger.Secret,
) (string, error) {
	ctr, err := m.GhContainer(ctx, ghToken)
	if err != nil {
		return "", err
	}

	out, err := ctr.
		WithEnvVariable("BUST_CACHE", time.Now().String()).
		WithExec([]string{"gh", "api", fmt.Sprintf("/orgs/%s", m.GhOrg)}).
		Stdout(ctx)
	if err != nil {
		errMsg := extractErrorMessage(err, "Failed to get the organization settings")
		return "", errors.New(errMsg)
	}

	settings, err := parseOrgSettings(out)
	if err != nil {
		return "", err
	}

	return renderOrgSettingsYAML(settings)
}
