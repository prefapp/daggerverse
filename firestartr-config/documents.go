package main

import (
	"context"
	"dagger/firestartr-config/internal/dagger"
	"fmt"
)

// document is a schema-validated configuration document. The module does not
// model the contracts with Go types: the published JSON Schemas are the only
// definition of their shape, so documents are passed on as they were written.
type document = map[string]interface{}

// loadDocuments validates every YAML file of a contract directory against its
// schema and returns the parsed documents. The directory is named after the
// contract (apps, platforms, docker_registries, helm_repositories).
func loadDocuments(ctx context.Context, firestartrDir *dagger.Directory, schemas *schemaProvider, contract string) ([]document, error) {
	docs := []document{}

	filePaths, err := listConfigFiles(ctx, firestartrDir, contract)
	if err != nil {
		return nil, err
	}

	for _, filePath := range filePaths {
		fileContent, err := firestartrDir.File(filePath).Contents(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", filePath, err)
		}

		parsed, err := schemas.validateDocument(ctx, contract, filePath, fileContent)
		if err != nil {
			return nil, err
		}

		doc, ok := parsed.(document)
		if !ok {
			return nil, fmt.Errorf("invalid configuration in %s (%s schema): expected a mapping, got %T", filePath, contract, parsed)
		}
		docs = append(docs, doc)
	}

	return docs, nil
}
