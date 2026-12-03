package main

import (
	"context"
	"dagger/firestartr-config/internal/dagger"
	"encoding/json"
	"fmt"
)

// FirestartrConfig holds the schema-validated contents of a .firestartr
// directory. Each list is a JSON array of the documents as written in the
// config files; callers parse only the properties they need.
type FirestartrConfig struct {
	DotFirestartrDir *dagger.Directory
	// JSON array of the validated apps/*.yaml documents.
	Apps string
	// JSON array of the validated docker_registries/*.yaml documents.
	Registries string
	// JSON array of the validated helm_repositories/*.yaml documents.
	Repositories string
	// JSON array of the validated platforms/*.yaml documents.
	Platforms string
}

func New(
	ctx context.Context,

	// The path to the .firestartr directory
	dotFirestartr *dagger.Directory,

	// Schema release to validate against: a major line such as "v3" (newest
	// stable 3.x), an exact version such as "v3.2.0", or a dist-tag such as
	// "latest". Also the <schemaVersion> path segment for directory and raw
	// HTTP sources.
	// +optional
	// +default="v3"
	schemaVersion string,

	// Schema source selector when schemaDirectory is not provided:
	// empty or "npm" resolves the @firestartr/firestartr-claims_schemas package
	// from the npm registry, "npm+http(s)://..." resolves it from a registry
	// mirror, and an HTTP(S) URL is a raw schema file base serving
	// <schemaVersion>/<contract>.schema.json. For offline/pre-fetched schemas,
	// pass schemaDirectory instead.
	// +optional
	schemaBaseURL string,

	// Optional directory containing pre-fetched schemas at
	// <schemaVersion>/<contract>.schema.json, read via the Dagger API. When
	// provided, it takes precedence over schemaBaseURL (portable offline fallback).
	// +optional
	schemaDirectory *dagger.Directory,

) (*FirestartrConfig, error) {
	schemas, err := newSchemaProvider(schemaVersion, schemaBaseURL, schemaDirectory)
	if err != nil {
		return nil, err
	}

	config := &FirestartrConfig{DotFirestartrDir: dotFirestartr}
	for contract, target := range map[string]*string{
		"docker_registries": &config.Registries,
		"helm_repositories": &config.Repositories,
		"apps":              &config.Apps,
		"platforms":         &config.Platforms,
	} {
		docs, err := loadDocuments(ctx, dotFirestartr, schemas, contract)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(docs)
		if err != nil {
			return nil, fmt.Errorf("failed to encode %s documents: %w", contract, err)
		}
		*target = string(encoded)
	}

	return config, nil
}

// FindPlatformByName returns the platform document with the given name as JSON.
func (m *FirestartrConfig) FindPlatformByName(name string) (string, error) {
	var platforms []document
	if err := json.Unmarshal([]byte(m.Platforms), &platforms); err != nil {
		return "", fmt.Errorf("failed to decode platforms: %w", err)
	}
	for _, platform := range platforms {
		if platform["name"] == name {
			encoded, err := json.Marshal(platform)
			return string(encoded), err
		}
	}
	return "", fmt.Errorf("platform %q not found", name)
}
