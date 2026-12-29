package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// minOrgVariablesVersion is the minimum Firestartr release (operator and CLI)
// that supports FirestartrGithubOrganizationVariableSection and the
// actions_variables field of the OrgSettingsClaim.
var minOrgVariablesVersion = [3]int{3, 0, 0}

// parseVersion parses "v1.2.3", "1.2.3" or "1.2.3-suffix" into its numeric
// major, minor and patch components.
func parseVersion(version string) ([3]int, error) {
	var parsed [3]int

	core := strings.TrimPrefix(strings.TrimSpace(version), "v")
	if i := strings.IndexAny(core, "-+"); i >= 0 {
		core = core[:i]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return parsed, fmt.Errorf("%q is not a valid MAJOR.MINOR.PATCH version", version)
	}

	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsed, fmt.Errorf("%q is not a valid MAJOR.MINOR.PATCH version", version)
		}
		parsed[i] = n
	}

	return parsed, nil
}

// versionAtLeast reports whether version >= minimum.
func versionAtLeast(version string, minimum [3]int) (bool, error) {
	parsed, err := parseVersion(version)
	if err != nil {
		return false, err
	}

	for i := range parsed {
		if parsed[i] != minimum[i] {
			return parsed[i] > minimum[i], nil
		}
	}

	return true, nil
}

// ValidateFirestartrVersions checks that the operator and CLI versions support
// the organization variables created by the bootstrap.
func (m *FirestartrBootstrap) ValidateFirestartrVersions() error {
	minimum := fmt.Sprintf(
		"v%d.%d.%d",
		minOrgVariablesVersion[0], minOrgVariablesVersion[1], minOrgVariablesVersion[2],
	)

	var problems []string

	for _, entry := range []struct{ field, version string }{
		{"firestartr.operator", m.Bootstrap.Firestartr.OperatorVersion},
		{"firestartr.cli", m.Bootstrap.Firestartr.CliVersion},
	} {
		ok, err := versionAtLeast(entry.version, minOrgVariablesVersion)
		if err != nil {
			problems = append(problems, fmt.Sprintf("invalid %s: %v", entry.field, err))
		} else if !ok {
			problems = append(problems, fmt.Sprintf(
				"%s %s is too old: the bootstrap creates the FIRESTARTR_CLI_VERSION "+
					"organization variable through an OrgSettingsClaim, which requires %s or later",
				entry.field, entry.version, minimum,
			))
		}
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}

	return nil
}
