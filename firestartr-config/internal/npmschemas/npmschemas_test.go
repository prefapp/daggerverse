package npmschemas

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func packumentServer(t *testing.T, versions ...string) *httptest.Server {
	t.Helper()
	var entries []string
	for _, v := range versions {
		entries = append(entries, `"`+v+`":{}`)
	}
	body := `{"versions":{` + strings.Join(entries, ",") + `}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestResolveRange(t *testing.T) {
	ctx := context.Background()
	srv := packumentServer(t,
		"0.1.0", "3.0.0", "3.0.2", "3.1.1", "3.2.0-snapshot.3", "3.2.0", "3.10.0", "3.2.10", "4.0.0", "4.1.0-beta.1")

	for _, tc := range []struct{ spec, want string }{
		{"v3", "3.10.0"},
		{"3", "3.10.0"},
		{"3.x", "3.10.0"},
		{"v3.*", "3.10.0"},
		{"3.2", "3.2.10"},
		{"v3.2.x", "3.2.10"},
		{"v4", "4.0.0"},
	} {
		got, err := resolveRange(ctx, srv.Client(), srv.URL, tc.spec)
		if err != nil || got != tc.want {
			t.Errorf("%s: expected %s, got %q (%v)", tc.spec, tc.want, got, err)
		}
	}

	if _, err := resolveRange(ctx, srv.Client(), srv.URL, "v5"); err == nil {
		t.Error("expected an error when no stable release matches")
	}
	if _, err := resolveRange(ctx, srv.Client(), srv.URL, "4.1"); err == nil {
		t.Error("expected prereleases to be ignored")
	}
}

func TestIsRange(t *testing.T) {
	for spec, want := range map[string]bool{
		"v3": true, "3": true, "3.x": true, "3.2": true, "3.2.x": true,
		"v3.2.0": false, "3.2.0": false, "latest": false, "3.2.0-snapshot.1": false, "": false,
	} {
		if got := isRange(spec); got != want {
			t.Errorf("isRange(%q) = %v, want %v", spec, got, want)
		}
	}
}
