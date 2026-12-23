package main

import "testing"

func TestLatestOperatorVersionFromTags(t *testing.T) {
	tests := []struct {
		name    string
		tags    []string
		want    string
		wantErr bool
	}{
		{
			name: "picks highest semver, not lexical",
			tags: []string{"v1.9.0_slim", "v1.10.0_slim", "v1.9.5_full-aws"},
			want: "v1.10.0",
		},
		{
			name: "ignores sha, branch and other package tags",
			tags: []string{
				"237812c_slim", "slim", "run-aws",
				"features_renderer-v9.0.0_slim", "fs-forge-cli-v9.0.0_full-aws",
				"v3.0.2_slim", "v3.0.2_full-az",
			},
			want: "v3.0.2",
		},
		{
			name: "ignores tags without flavor suffix",
			tags: []string{"v4.0.0", "v3.0.0_slim"},
			want: "v3.0.0",
		},
		{name: "no release tags", tags: []string{"slim", "abc1234_slim"}, wantErr: true},
		{name: "empty", tags: nil, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := latestOperatorVersionFromTags(tt.tags)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error state: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
