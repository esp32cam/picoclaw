package version

import (
	"fmt"
	"runtime"
)

var (
	Version   = "dev"
	GitCommit string
	BuildTime string
	GoVersion string
)

// FormatVersion returns the version string with optional git commit
func FormatVersion() string {
	v := Version
	if GitCommit != "" {
		v += fmt.Sprintf(" (git: %s)", GitCommit)
	}
	return v
}

// FormatBuildInfo returns build time and go version info
func FormatBuildInfo() (build string, goVer string) {
	if BuildTime != "" {
		build = BuildTime
	}
	goVer = GoVersion
	if goVer == "" {
		goVer = runtime.Version()
	}
	return
}
