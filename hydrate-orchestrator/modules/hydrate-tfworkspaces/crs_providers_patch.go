package main

import (
	"context"
	"dagger/hydrate-tfworkspaces/internal/dagger"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"sigs.k8s.io/yaml"
)

// firestartrPlatform and firestartrAllowedClaim are the parts of a
// platforms/*.yaml document this module reads. The firestartr-config module
// validates the full document against the schema.
type firestartrPlatform struct {
	Name          string                   `json:"name"`
	Tenants       []string                 `json:"tenants"`
	Envs          []string                 `json:"envs"`
	AllowedClaims []firestartrAllowedClaim `json:"allowedClaims"`
}

type firestartrAllowedClaim struct {
	ResourceTypes []string `json:"resourceTypes"`
	Providers     []string `json:"providers"`
	Backend       string   `json:"backend"`
}

type Context struct {
	Providers []Provider `json:"providers"`
	Backend   Backend    `json:"backend"`
}

type Provider struct {
	Name string `json:"name"`
}

type Backend struct {
	Name string `json:"name"`
}

func (m *HydrateTfworkspaces) PatchClaimWithInferredProviders(

	ctx context.Context,

	claimName string,

	claimsDir *dagger.Directory,

) (*dagger.Directory, error) {

	entries, err := claimsDir.Glob(ctx, "*/*/*/*.yaml")
	//                                  ./platform/tenant/env/claim.yaml

	fmt.Printf("🦖 Entries: %s\n", entries)

	if err != nil {

		return nil, err

	}

	var foundClaim *Claim

	var claimFileContents string

	var platform string

	var tenant string

	var env string

	var trappedEntry string

	for _, entry := range entries {

		fileContent, err := claimsDir.File(entry).Contents(ctx)

		if err != nil {

			return nil, err

		}

		claim := &Claim{}

		err = yaml.Unmarshal([]byte(fileContent), claim)

		if err != nil {

			return nil, err

		}

		fmt.Printf("🦖 Claim name %s from entry: %s\n", claim.Name, entry)

		fmt.Printf("Claim name from input: %s\n", claimName)

		if claim.Name == claimName {

			foundClaim = claim

			claimFileContents = fileContent

			trappedEntry = entry

			splitted := strings.Split(entry, "/")

			platform = splitted[0]

			tenant = splitted[1]

			env = splitted[2]

			fmt.Printf("Claim found! 🥮 %s\n", claim.Name)

			fmt.Printf("Platform: %s\n", platform)

			fmt.Printf("Tenant: %s\n", tenant)

			fmt.Printf("Env: %s\n", env)

		} else {

			fmt.Println(
				"claim does not match, patching with dummy providers",
			)

			yamlContent, err := m.PatchClaim(
				"/providers/terraform/context",
				`{"providers": [{"name": "dummy"}], "backend": {"name": "dummy"}}`,
				fileContent,
			)

			fmt.Printf("🦖 Patched dummy claim: %s\n", yamlContent)

			if err != nil {

				return nil, err

			}

			claimsDir = claimsDir.
				WithoutFile(entry).
				WithNewFile(entry, yamlContent)

			contents, _ := claimsDir.File(entry).Contents(ctx)

			fmt.Printf("🦖 Contents: %s\n", contents)

		}

	}

	if foundClaim == nil || claimFileContents == "" {

		return nil, fmt.Errorf("claim %s not found", claimName)

	}

	context, err := m.FindProvidersBy(
		ctx,
		foundClaim.ResourceType,
		platform,
		tenant,
		env,
	)
	if err != nil {

		return nil, err

	}

	contextToJson, err := json.Marshal(context)

	if err != nil {

		return nil, err

	}

	fmt.Printf("🦖 Context patch: %s", contextToJson)

	yamlContent, err := m.PatchClaim(
		"/providers/terraform/context",
		string(contextToJson),
		claimFileContents,
	)

	if err != nil {

		return nil, err

	}

	claimsDir = claimsDir.
		WithoutFile(trappedEntry).
		WithNewFile(trappedEntry, yamlContent)

	return claimsDir, nil

}

func (m *HydrateTfworkspaces) FindProvidersBy(

	ctx context.Context,

	resourceType string,

	platform string,

	tenant string,

	env string,

) (*Context, error) {

	platformsJSON, err := dag.
		FirestartrConfig(m.DotFirestartrDir).
		Platforms(ctx)

	if err != nil {

		return nil, err

	}

	var platforms []firestartrPlatform

	if err := json.Unmarshal([]byte(platformsJSON), &platforms); err != nil {

		return nil, fmt.Errorf("failed to decode platforms from the firestartr config: %w", err)

	}

	var context *Context

	for _, p := range platforms {

		if p.Name == "" {

			return nil, fmt.Errorf("a platform in the firestartr config is missing name: %+v", p)

		}

		if p.Name == platform && slices.Contains(p.Tenants, tenant) && slices.Contains(p.Envs, env) {

			var err error

			context, err = getContext(resourceType, p.AllowedClaims)

			if err != nil {

				return nil, err

			}

			if len(context.Providers) > 0 {

				return context, nil

			}

		} else {

			fmt.Printf("Skipping platform %s\n", p.Name)

		}

	}

	return context, nil
}

func getContext(

	resourceType string,

	allowedClaims []firestartrAllowedClaim,

) (*Context, error) {

	context := &Context{}

	fmt.Printf("🦖 Allowed claims: %v\n", allowedClaims)

	for _, allowedClaim := range allowedClaims {

		if slices.Contains(allowedClaim.ResourceTypes, resourceType) {

			fmt.Printf("Found allowed claim for resource type %s\n", resourceType)

			for _, provider := range allowedClaim.Providers {

				context.Providers = append(context.Providers, Provider{Name: provider})

			}

			context.Backend = Backend{Name: allowedClaim.Backend}

			return context, nil

		} else {
			fmt.Printf("No allowed claim for resource type %s\n", resourceType)
		}

	}

	return context, nil

}
