package openet

import (
	"embed"
	"regexp"
	"runtime/debug"
	"strings"
)

var release string

var taggedVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

//go:embed web
var Web embed.FS

//go:embed runner/Dockerfile runner/gateway.cjs
var RunnerRecipe embed.FS

// Version reports the release this binary was built from.
// @returns the version set at build time, else the module tag, else "dev".
func Version() string {
	if release != "" {
		return release
	}
	if info, ok := debug.ReadBuildInfo(); ok && taggedVersion.MatchString(info.Main.Version) {
		return strings.TrimPrefix(info.Main.Version, prefixV)
	}
	return developmentVersion
}
