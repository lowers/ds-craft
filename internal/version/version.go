package version

import (
	"fmt"
	"runtime"
)

// Build-time variables injected via ldflags.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
	GoVersion = runtime.Version()
)

// Info holds structured version information.
type Info struct {
	Version   string
	Commit    string
	BuildTime string
	GoVersion string
	OS        string
	Arch      string
}

// Get returns the current version info.
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildTime: BuildTime,
		GoVersion: GoVersion,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
}

// Short returns a short version string like "ds-craft v0.1.0 (abc1234)".
func Short() string {
	if Version == "dev" {
		return "ds-craft dev"
	}
	shortCommit := Commit
	if len(shortCommit) > 7 {
		shortCommit = shortCommit[:7]
	}
	return fmt.Sprintf("ds-craft v%s (%s)", Version, shortCommit)
}

// Full returns a detailed version string for --version flag.
func Full() string {
	info := Get()
	return fmt.Sprintf("ds-craft %s\n  commit:    %s\n  built:     %s\n  go:        %s\n  os/arch:   %s/%s",
		info.Version, info.Commit, info.BuildTime, info.GoVersion, info.OS, info.Arch)
}
