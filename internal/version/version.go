// Package version holds build-time version metadata.
package version

import "runtime/debug"

// defaultVersion is the placeholder used when no version was injected.
const defaultVersion = "0.0.0"

// Version is the semantic version, set via ldflags. Builds without ldflags
// (such as `go install`) fall back to the module version recorded by the Go
// toolchain; see init.
var Version = defaultVersion

// Commit is the full git commit hash, set via ldflags.
var Commit = "0000000000000000000000000000000000000000"

// Date is the build date, set via ldflags.
var Date = "0000-00-00"

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		Version = resolveVersion(Version, info.Main.Version)
	}
}

// resolveVersion keeps an ldflags-injected version. Otherwise it returns the
// module version from the build info (e.g. "v0.1.3" for
// `go install ...@v0.1.3`), keeping the "v" prefix like the make, Docker, and
// goreleaser builds. An empty or "(devel)" module version leaves the default
// in place.
func resolveVersion(injected, module string) string {
	if injected != defaultVersion || module == "" || module == "(devel)" {
		return injected
	}
	return module
}

// ShortCommit returns the first 12 characters of the commit hash.
func ShortCommit() string {
	if len(Commit) >= 12 {
		return Commit[:12]
	}
	return Commit
}
