package version

import "testing"

func TestShortCommit(t *testing.T) {
	got := ShortCommit()
	if got != "000000000000" {
		t.Errorf("ShortCommit() = %q, want %q", got, "000000000000")
	}
	if len(got) != 12 {
		t.Errorf("len = %d, want 12", len(got))
	}
}

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name     string
		injected string
		module   string
		want     string
	}{
		{"go install tagged version", defaultVersion, "v0.1.3", "v0.1.3"},
		{"go install pseudo-version", defaultVersion, "v0.1.3-0.20261128000000-a34585b7901b", "v0.1.3-0.20261128000000-a34585b7901b"},
		{"ldflags injected wins", "v0.1.2", "v0.1.3", "v0.1.2"},
		{"devel build keeps default", defaultVersion, "(devel)", defaultVersion},
		{"no module version keeps default", defaultVersion, "", defaultVersion},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.injected, tt.module); got != tt.want {
				t.Errorf("resolveVersion(%q, %q) = %q, want %q", tt.injected, tt.module, got, tt.want)
			}
		})
	}
}

func TestShortCommitShortValue(t *testing.T) {
	orig := Commit
	Commit = "abc"
	defer func() { Commit = orig }()

	got := ShortCommit()
	if got != "abc" {
		t.Errorf("ShortCommit() = %q, want %q", got, "abc")
	}
}
