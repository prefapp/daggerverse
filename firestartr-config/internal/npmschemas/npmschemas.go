// Package npmschemas resolves the dot-firestartr contract schemas from the
// @firestartr/firestartr-claims_schemas npm package, which is the single source
// of truth for them. It has no Dagger dependency so it can be tested on its own.
package npmschemas

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const (
	// DefaultVersion tracks the latest stable release of the 3.x major line.
	DefaultVersion = "v3"
	// DefaultPackage is the npm package that publishes dot-firestartr schemas.
	DefaultPackage = "@firestartr/firestartr-claims_schemas"
	// DefaultRegistry is the default npm registry base URL.
	DefaultRegistry = "https://registry.npmjs.org"
)

// Contracts are the schema contracts extracted from the package.
var Contracts = []string{"apps", "platforms", "docker_registries", "helm_repositories"}

// Result describes a resolved package. On error it still carries whatever was
// resolved before the failure, so callers can include it in diagnostics.
type Result struct {
	// Schemas maps contract name to raw schema bytes.
	Schemas map[string][]byte
	// Resolved is the exact version the registry resolved the request to.
	Resolved    string
	MetadataURL string
	TarballURL  string
}

type packageMetadata struct {
	Version string `json:"version"`
	Dist    struct {
		Tarball   string `json:"tarball"`
		Integrity string `json:"integrity"`
		Shasum    string `json:"shasum"`
	} `json:"dist"`
}

// NormalizeVersion converts a release label (v3.2.0) into an npm version
// (3.2.0). Dist-tags such as "latest" pass through unchanged.
func NormalizeVersion(v string) string {
	if strings.HasPrefix(v, "v") && len(v) > 1 && v[1] >= '0' && v[1] <= '9' {
		return strings.TrimPrefix(v, "v")
	}
	return v
}

// EncodePackage encodes a scoped package name for registry URLs ('/' -> %2f).
func EncodePackage(name string) string {
	return strings.ReplaceAll(name, "/", "%2f")
}

// DisplayResolved renders the requested version, noting a differing resolution.
func DisplayResolved(requested, resolved string) string {
	if resolved == "" || resolved == requested || resolved == NormalizeVersion(requested) {
		return requested
	}
	return fmt.Sprintf("%s (resolved %s)", requested, resolved)
}

// Fetch resolves pkg@version from registry, verifies the tarball integrity and
// extracts the contract schemas.
func Fetch(ctx context.Context, client *http.Client, registry, pkg, version string) (*Result, error) {
	res := &Result{}

	npmVersion := NormalizeVersion(version)
	if isRange(version) {
		packumentURL := fmt.Sprintf("%s/%s", strings.TrimRight(registry, "/"), EncodePackage(pkg))
		res.MetadataURL = packumentURL
		resolved, err := resolveRange(ctx, client, packumentURL, version)
		if err != nil {
			return res, fmt.Errorf("failed to resolve npm schema package %s@%s from registry %s (versions %s): %w", pkg, version, registry, packumentURL, err)
		}
		npmVersion = resolved
	}
	res.MetadataURL = fmt.Sprintf("%s/%s/%s", strings.TrimRight(registry, "/"), EncodePackage(pkg), npmVersion)

	metaBytes, err := Get(ctx, client, res.MetadataURL)
	if err != nil {
		return res, fmt.Errorf("failed to resolve npm schema package %s@%s from registry %s (metadata %s): %w", pkg, version, registry, res.MetadataURL, err)
	}

	var meta packageMetadata
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return res, fmt.Errorf("failed to parse npm package metadata for %s@%s (metadata %s): %w", pkg, version, res.MetadataURL, err)
	}
	if meta.Dist.Tarball == "" {
		return res, fmt.Errorf("npm package metadata for %s@%s (metadata %s) is missing dist.tarball", pkg, version, res.MetadataURL)
	}
	res.Resolved = meta.Version
	res.TarballURL = meta.Dist.Tarball
	shown := DisplayResolved(version, meta.Version)

	tarball, err := Get(ctx, client, meta.Dist.Tarball)
	if err != nil {
		return res, fmt.Errorf("failed to download npm schema tarball for %s@%s (tarball %s): %w", pkg, shown, meta.Dist.Tarball, err)
	}
	if err := verifyIntegrity(tarball, meta.Dist.Integrity, meta.Dist.Shasum); err != nil {
		return res, fmt.Errorf("failed to verify npm schema tarball for %s@%s (tarball %s): %w", pkg, shown, meta.Dist.Tarball, err)
	}

	schemas, err := extractSchemas(tarball)
	if err != nil {
		return res, fmt.Errorf("failed to extract dot-firestartr schemas from npm package %s@%s (tarball %s): %w", pkg, shown, meta.Dist.Tarball, err)
	}
	for _, contract := range Contracts {
		if _, ok := schemas[contract]; !ok {
			return res, fmt.Errorf("npm package %s@%s (tarball %s) is missing contract schema dot-firestartr/%s.schema.json", pkg, shown, meta.Dist.Tarball, contract)
		}
	}
	res.Schemas = schemas
	return res, nil
}

// Get performs an HTTP GET and returns the body for 2xx responses.
func Get(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		if len(body) > 0 {
			return nil, fmt.Errorf("unexpected HTTP status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		return nil, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func verifyIntegrity(data []byte, integrity, shasum string) error {
	integrity = strings.TrimSpace(integrity)
	if integrity != "" {
		return verifySRI(data, integrity)
	}
	shasum = strings.TrimSpace(shasum)
	if shasum == "" {
		return fmt.Errorf("missing dist.integrity and dist.shasum")
	}
	sum := sha1.Sum(data)
	got := hex.EncodeToString(sum[:])
	if !strings.EqualFold(got, shasum) {
		return fmt.Errorf("sha1 integrity mismatch: expected %s, got %s", shasum, got)
	}
	return nil
}

func verifySRI(data []byte, integrity string) error {
	parts := strings.Fields(integrity)
	if len(parts) == 0 {
		return fmt.Errorf("empty integrity value")
	}
	var verified bool
	var errs []string
	for _, part := range parts {
		alg, val, ok := strings.Cut(part, "-")
		if !ok || val == "" {
			errs = append(errs, fmt.Sprintf("malformed integrity entry %q", part))
			continue
		}
		var sum []byte
		switch strings.ToLower(alg) {
		case "sha512":
			h := sha512.Sum512(data)
			sum = h[:]
		case "sha256":
			h := sha256.Sum256(data)
			sum = h[:]
		case "sha1":
			h := sha1.Sum(data)
			sum = h[:]
		default:
			errs = append(errs, fmt.Sprintf("unsupported integrity algorithm %q", alg))
			continue
		}
		if base64.StdEncoding.EncodeToString(sum) == val || base64.RawStdEncoding.EncodeToString(sum) == val {
			verified = true
		} else {
			errs = append(errs, strings.ToLower(alg)+" mismatch")
		}
	}
	if verified {
		return nil
	}
	if len(errs) == 0 {
		return fmt.Errorf("no supported integrity hashes found")
	}
	return fmt.Errorf("integrity verification failed: %s", strings.Join(errs, "; "))
}

func extractSchemas(tarball []byte) (map[string][]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(tarball))
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	const prefix = "package/dot-firestartr/"

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr == nil {
			continue
		}
		name := strings.TrimPrefix(hdr.Name, "./")
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".schema.json") {
			continue
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != 0 {
			continue
		}
		contract := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".schema.json")
		wanted := false
		for _, c := range Contracts {
			if c == contract {
				wanted = true
				break
			}
		}
		if !wanted {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", name, err)
		}
		out[contract] = b
	}
	return out, nil
}

// rangeRe matches partial versions that select the newest stable release of a
// major (or major.minor) line: "3", "v3", "3.x", "3.*", "3.2", "3.2.x".
var rangeRe = regexp.MustCompile(`^v?(\d+)(?:\.(\d+|[xX*]))?(?:\.[xX*])?$`)

func isRange(version string) bool {
	return rangeRe.MatchString(strings.TrimSpace(version))
}

type semver struct{ major, minor, patch int }

var stableRe = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

func parseStable(v string) (semver, bool) {
	m := stableRe.FindStringSubmatch(v)
	if m == nil {
		return semver{}, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return semver{a, b, c}, true
}

func (a semver) less(b semver) bool {
	if a.major != b.major {
		return a.major < b.major
	}
	if a.minor != b.minor {
		return a.minor < b.minor
	}
	return a.patch < b.patch
}

// resolveRange picks the highest stable (non-prerelease) version in the
// package that matches the major (and optional minor) of spec.
func resolveRange(ctx context.Context, client *http.Client, packumentURL, spec string) (string, error) {
	m := rangeRe.FindStringSubmatch(strings.TrimSpace(spec))
	major, _ := strconv.Atoi(m[1])
	minor := -1
	if m[2] != "" && m[2] != "x" && m[2] != "X" && m[2] != "*" {
		minor, _ = strconv.Atoi(m[2])
	}

	body, err := Get(ctx, client, packumentURL)
	if err != nil {
		return "", err
	}
	var packument struct {
		Versions map[string]json.RawMessage `json:"versions"`
	}
	if err := json.Unmarshal(body, &packument); err != nil {
		return "", fmt.Errorf("failed to parse package versions: %w", err)
	}

	var best semver
	bestStr := ""
	for v := range packument.Versions {
		sv, ok := parseStable(v)
		if !ok || sv.major != major || (minor >= 0 && sv.minor != minor) {
			continue
		}
		if bestStr == "" || best.less(sv) {
			best, bestStr = sv, v
		}
	}
	if bestStr == "" {
		return "", fmt.Errorf("no stable release matches %q", spec)
	}
	return bestStr, nil
}
