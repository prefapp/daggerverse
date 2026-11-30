package main

import (
	"context"
	"dagger/firestartr-config/internal/dagger"
	"dagger/firestartr-config/internal/npmschemas"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/xeipuuv/gojsonschema"
	"gopkg.in/yaml.v3"
)

const (
	DefaultSchemaVersion = npmschemas.DefaultVersion
	// DefaultSchemaPackage is the npm package that publishes dot-firestartr schemas.
	DefaultSchemaPackage = npmschemas.DefaultPackage
	// DefaultSchemaRegistry is the default npm registry base URL.
	DefaultSchemaRegistry = npmschemas.DefaultRegistry
)

var contractNames = npmschemas.Contracts

type schemaSourceKind string

const (
	schemaSourceNPM       schemaSourceKind = "npm"
	schemaSourceDirectory schemaSourceKind = "directory"
	schemaSourceRawHTTP   schemaSourceKind = "raw-http"
)

type schemaProvider struct {
	kind schemaSourceKind

	// requested is the version/tag as provided (after defaulting).
	requested string
	// npmVersion is the version/tag sent to the npm registry (e.g. v3.2.0 -> 3.2.0).
	npmVersion string
	// version is the display/request key used in schema paths (requested).
	version string

	registry string
	pkg      string
	rawBase  string

	dir *dagger.Directory

	client *http.Client

	mu          sync.Mutex
	loaded      bool
	loadErr     error
	raw         map[string][]byte
	resolved    string
	metadataURL string
	tarballURL  string

	cache map[string]*gojsonschema.Schema
}

func newSchemaProvider(version, base string, dir *dagger.Directory) (*schemaProvider, error) {
	if version == "" {
		version = DefaultSchemaVersion
	}
	version = strings.TrimSpace(version)
	if version == "" {
		return nil, fmt.Errorf("schema version must not be empty")
	}
	if strings.ContainsAny(version, " \t\n/\\") {
		return nil, fmt.Errorf("invalid schema version %q", version)
	}

	p := &schemaProvider{
		requested: version,
		version:   version,
		dir:       dir,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		cache: make(map[string]*gojsonschema.Schema),
		raw:   make(map[string][]byte),
	}

	if dir != nil {
		p.kind = schemaSourceDirectory
		return p, nil
	}

	base = strings.TrimSpace(base)
	switch {
	case base == "" || base == "npm" || base == "npm:":
		p.kind = schemaSourceNPM
		p.registry = DefaultSchemaRegistry
		p.pkg = DefaultSchemaPackage
		p.npmVersion = npmschemas.NormalizeVersion(version)
	case strings.HasPrefix(base, "npm+http://") || strings.HasPrefix(base, "npm+https://"):
		p.kind = schemaSourceNPM
		p.registry = strings.TrimRight(strings.TrimPrefix(base, "npm+"), "/")
		p.pkg = DefaultSchemaPackage
		p.npmVersion = npmschemas.NormalizeVersion(version)
	case strings.HasPrefix(base, "http://") || strings.HasPrefix(base, "https://"):
		p.kind = schemaSourceRawHTTP
		p.rawBase = strings.TrimRight(base, "/")
	default:
		return nil, fmt.Errorf("unsupported schema base %q: use empty or \"npm\" for the npm package artifact, \"npm+http(s)://...\" for an npm registry mirror, an http(s) URL for raw schemas, or pass schemaDirectory for offline pre-fetched schemas", base)
	}

	return p, nil
}

func (p *schemaProvider) schemaSource(contract string) string {
	switch p.kind {
	case schemaSourceDirectory:
		return path.Join(p.version, contract+".schema.json")
	case schemaSourceRawHTTP:
		return fmt.Sprintf("%s/%s/%s.schema.json", p.rawBase, p.version, contract)
	case schemaSourceNPM:
		p.mu.Lock()
		resolved := p.resolved
		tarball := p.tarballURL
		p.mu.Unlock()
		ver := p.npmVersion
		if resolved != "" {
			ver = resolved
		}
		loc := fmt.Sprintf("npm:%s@%s", p.pkg, ver)
		if tarball != "" {
			loc += " (" + tarball + ")"
		}
		return fmt.Sprintf("%s#dot-firestartr/%s.schema.json", loc, contract)
	default:
		return contract
	}
}

func (p *schemaProvider) sourceDescription() string {
	switch p.kind {
	case schemaSourceDirectory:
		return fmt.Sprintf("schema directory (Dagger Directory, version %s)", p.version)
	case schemaSourceRawHTTP:
		return fmt.Sprintf("raw HTTP schema base %s (requested version %s)", p.rawBase, p.requested)
	case schemaSourceNPM:
		p.mu.Lock()
		resolved := p.resolved
		meta := p.metadataURL
		tar := p.tarballURL
		p.mu.Unlock()
		desc := fmt.Sprintf("npm package %s (requested %s", p.pkg, p.requested)
		if resolved != "" {
			desc += ", resolved " + resolved
		} else {
			desc += ", registry version/tag " + p.npmVersion
		}
		desc += ", registry " + p.registry
		if meta != "" {
			desc += ", metadata " + meta
		}
		if tar != "" {
			desc += ", tarball " + tar
		}
		desc += ")"
		return desc
	default:
		return "unknown schema source"
	}
}

func (p *schemaProvider) loadSchema(ctx context.Context, contract string) (*gojsonschema.Schema, error) {
	if s, ok := p.cache[contract]; ok {
		return s, nil
	}

	data, err := p.contractBytes(ctx, contract)
	if err != nil {
		return nil, fmt.Errorf("failed to load schema for contract %q (%s): %w", contract, p.sourceDescription(), err)
	}

	data = normalizeDraftSchema(data)

	loader := gojsonschema.NewBytesLoader(data)
	schema, err := gojsonschema.NewSchema(loader)
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema for contract %q (%s): %w", contract, p.sourceDescription(), err)
	}
	p.cache[contract] = schema
	return schema, nil
}

func (p *schemaProvider) contractBytes(ctx context.Context, contract string) ([]byte, error) {
	switch p.kind {
	case schemaSourceDirectory:
		filePath := path.Join(p.version, contract+".schema.json")
		content, err := p.dir.File(filePath).Contents(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to read schema file %s from schema directory (version %s): %w", filePath, p.version, err)
		}
		return []byte(content), nil
	case schemaSourceRawHTTP:
		url := p.schemaSource(contract)
		data, err := p.fetchHTTP(ctx, url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch schema from %s (version %s): %w", url, p.version, err)
		}
		return data, nil
	case schemaSourceNPM:
		if err := p.ensureNPMLoaded(ctx); err != nil {
			return nil, err
		}
		p.mu.Lock()
		data, ok := p.raw[contract]
		p.mu.Unlock()
		if !ok {
			return nil, fmt.Errorf("schema for contract %q not found in npm package %s (%s)", contract, p.pkg, p.sourceDescription())
		}
		return data, nil
	default:
		return nil, fmt.Errorf("unsupported schema source")
	}
}

func (p *schemaProvider) ensureNPMLoaded(ctx context.Context) error {
	p.mu.Lock()
	if p.loaded || p.loadErr != nil {
		err := p.loadErr
		p.mu.Unlock()
		return err
	}
	p.mu.Unlock()

	err := p.loadFromNPM(ctx)

	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.loadErr = err
		return err
	}
	p.loaded = true
	return nil
}

func (p *schemaProvider) loadFromNPM(ctx context.Context) error {
	res, err := npmschemas.Fetch(ctx, p.client, p.registry, p.pkg, p.requested)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metadataURL = res.MetadataURL
	p.tarballURL = res.TarballURL
	p.resolved = res.Resolved
	if err != nil {
		return err
	}
	for k, v := range res.Schemas {
		p.raw[k] = v
	}
	return nil
}

func (p *schemaProvider) fetchHTTP(ctx context.Context, url string) ([]byte, error) {
	return npmschemas.Get(ctx, p.client, url)
}

func normalizeDraftSchema(data []byte) []byte {
	// The published contracts may declare draft 2020-12. gojsonschema v1.2.0
	// validates draft-04/06/07; the constraints used by these contracts are
	// compatible, so normalize the meta-schema identifier for validation.
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return data
	}
	if v, ok := raw["$schema"].(string); ok && strings.Contains(v, "draft/2020-12") {
		raw["$schema"] = "http://json-schema.org/draft-07/schema#"
		if b, mErr := json.Marshal(raw); mErr == nil {
			return b
		}
	}
	return data
}

func (p *schemaProvider) validateDocument(ctx context.Context, contract string, filePath string, yamlContent string) (interface{}, error) {
	schema, err := p.loadSchema(ctx, contract)
	if err != nil {
		return nil, err
	}

	var doc interface{}
	if err := yaml.Unmarshal([]byte(yamlContent), &doc); err != nil {
		return nil, fmt.Errorf("invalid YAML in %s (%s schema, %s): %w", filePath, contract, p.sourceDescription(), err)
	}
	if doc == nil {
		return nil, fmt.Errorf("invalid configuration in %s (%s schema, %s): document is empty", filePath, contract, p.sourceDescription())
	}

	docLoader := gojsonschema.NewGoLoader(doc)
	result, err := schema.Validate(docLoader)
	if err != nil {
		return nil, fmt.Errorf("failed to validate %s against %s schema (%s): %w", filePath, contract, p.sourceDescription(), err)
	}
	if !result.Valid() {
		errs := result.Errors()
		msgs := make([]string, 0, len(errs))
		for _, e := range errs {
			msgs = append(msgs, fmt.Sprintf("- %s: %s", e.Field(), e.Description()))
		}
		return nil, fmt.Errorf("configuration %s is invalid against %s schema (%s):\n%s", filePath, contract, p.sourceDescription(), strings.Join(msgs, "\n"))
	}

	return doc, nil
}

// decodeStrict decodes an already schema-validated YAML document into out and
// rejects fields the generated models do not know. Without this, a selected
// schema (schemaDirectory or another schemaVersion) that requires a field
// missing from the pinned models would pass validation and have that field
// silently dropped.
func (p *schemaProvider) decodeStrict(filePath, contract, yamlContent string, out interface{}) error {
	dec := yaml.NewDecoder(strings.NewReader(yamlContent))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("failed to decode %s (%s schema, %s): %w; the document is valid against the selected schema but uses fields unknown to the pinned models (%s), use the pinned schemaVersion or regenerate types_gen.go", filePath, contract, p.sourceDescription(), err, DefaultSchemaVersion)
	}
	return nil
}

func listConfigFiles(ctx context.Context, dir interface {
	Glob(context.Context, string) ([]string, error)
}, subdir string) ([]string, error) {
	files := []string{}
	seen := map[string]bool{}
	for _, ext := range []string{".yaml", ".yml"} {
		paths, err := dir.Glob(ctx, filepath.ToSlash(filepath.Join(subdir, "*"+ext)))
		if err != nil {
			return nil, err
		}
		for _, p := range paths {
			if seen[p] {
				continue
			}
			seen[p] = true
			files = append(files, p)
		}
	}
	sort.Strings(files)
	return files, nil
}
