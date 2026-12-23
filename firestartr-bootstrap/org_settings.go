package main

import (
	"context"
	"dagger/firestartr-bootstrap/internal/dagger"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// orgSettingDefaults holds the supported organization settings that have a
// default in the github-org-settings Terraform module, with that default
// (prefapp/tfm at commit c30c5dfd, the ref pinned by the Firestartr CLI 2.11.0,
// 3.0.0 and 3.3.2). A setting equal to its default is left out of the claim,
// because omitting it makes the module apply that same value.
//
// REVIEW THIS TABLE whenever the module ref pinned by the Firestartr CLI
// changes: if a default changes, an omitted setting silently takes the new one.
var orgSettingDefaults = map[string]any{
	"has_organization_projects":               true,
	"has_repository_projects":                 true,
	"default_repository_permission":           "read",
	"members_can_create_repositories":         true,
	"members_can_create_public_repositories":  true,
	"members_can_create_private_repositories": true,
	"members_can_create_pages":                true,
	"members_can_create_public_pages":         true,
	"members_can_create_private_pages":        true,
	"members_can_fork_private_repositories":   false,
	"web_commit_signoff_required":             false,
	// The module declares no default, but the provider sends false for an
	// omitted value, so an omitted setting turns it off in Enterprise orgs.
	"members_can_create_internal_repositories":                     false,
	"advanced_security_enabled_for_new_repositories":               false,
	"dependabot_alerts_enabled_for_new_repositories":               false,
	"dependabot_security_updates_enabled_for_new_repositories":     false,
	"dependency_graph_enabled_for_new_repositories":                false,
	"secret_scanning_enabled_for_new_repositories":                 false,
	"secret_scanning_push_protection_enabled_for_new_repositories": false,
}

// orgSettingRequired lists the policy settings that must be present in the
// GitHub API payload. Once defaults are omitted, a missing setting can't be told
// apart from a default-valued one, so the module default could silently replace
// a stricter value.
var orgSettingRequired = []string{
	"default_repository_permission",
	"members_can_create_repositories",
	"members_can_create_public_repositories",
	"members_can_create_private_repositories",
	"members_can_create_pages",
	"members_can_fork_private_repositories",
	"web_commit_signoff_required",
}

// orgProfileFields have no default: they are written when they have a value.
var orgProfileFields = []string{
	"company", "blog", "email", "twitter_username", "location", "description",
}

// isSet tells whether the API returned a value: GitHub returns "" or null for
// settings that were never filled in.
func isSet(v any) bool {
	s, isString := v.(string)

	return v != nil && !(isString && strings.TrimSpace(s) == "")
}

// parseOrgSettings parses the payload of GET /orgs/<org>. It fails when the
// billing email, which the OrgSettingsClaim requires, or a required policy
// setting is missing.
func parseOrgSettings(raw string) (map[string]any, error) {
	settings := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return nil, fmt.Errorf("error parsing the organization settings: %w", err)
	}

	if !isSet(settings["billing_email"]) {
		return nil, errors.New(
			"the organization has no billing email, or it is not visible to the " +
				"GitHub token (billing_email is only returned to organization owners)",
		)
	}

	var missing []string
	for _, key := range orgSettingRequired {
		if !isSet(settings[key]) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf(
			"GitHub did not return these organization settings: %s. They are only "+
				"returned to organization owners, so the GitHub token must belong to "+
				"an owner; without them the claim can't tell the organization's "+
				"policies apart from the Terraform module defaults",
			strings.Join(missing, ", "),
		)
	}

	return settings, nil
}

// missingOrgSettings lists the settings with a module default that GitHub did
// not return (it doesn't always return, e.g., deprecated flags). The module
// default applies to them, so they only deserve a warning.
func missingOrgSettings(settings map[string]any) []string {
	var missing []string
	for key := range orgSettingDefaults {
		if !isSet(settings[key]) {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)

	return missing
}

// renderOrgSettingsYAML renders the settings as a YAML mapping to be placed
// under providers.github of the OrgSettingsClaim. It only writes the billing
// email, the settings that differ from the module defaults and the profile
// fields that have a value, so no key outside the tables can reach the claim.
func renderOrgSettingsYAML(settings map[string]any) (string, error) {
	claim := map[string]any{"billing_email": settings["billing_email"]}

	for key, def := range orgSettingDefaults {
		if v := settings[key]; isSet(v) && v != def {
			claim[key] = v
		}
	}
	for _, key := range orgProfileFields {
		if v := settings[key]; isSet(v) {
			claim[key] = v
		}
	}

	out, err := yaml.Marshal(claim)
	if err != nil {
		return "", fmt.Errorf("error rendering the organization settings: %w", err)
	}

	return string(out), nil
}

// GetOrganizationSettingsYAML reads the organization's current settings and
// renders those that differ from the module defaults, so the OrgSettingsClaim
// preserves the organization's policies instead of letting the module defaults
// overwrite them.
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

	if missing := missingOrgSettings(settings); len(missing) > 0 {
		fmt.Printf(
			"WARNING: GitHub did not return these organization settings, so the "+
				"module defaults will apply to them: %s\n",
			strings.Join(missing, ", "),
		)
	}

	return renderOrgSettingsYAML(settings)
}
