package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var conventionalSubject = regexp.MustCompile(`^([a-z]+)(\([^)]*\))?(!)?: \S`)
var breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: `)
var semanticVersion = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

const (
	noRelease = iota
	patchRelease
	minorRelease
	majorRelease
)

func releaseLevel(message string) int {
	subject, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	parts := conventionalSubject.FindStringSubmatch(subject)
	if parts == nil {
		return noRelease
	}
	if parts[breakingMarkerGroup] == "!" || breakingFooter.MatchString(message) {
		return majorRelease
	}
	switch parts[1] {
	case partsFeat:
		return minorRelease
	case partsFix, partsPerf:
		return patchRelease
	}
	return noRelease
}

// nextVersion computes the version that follows a release for a set of conventional
// commits.
// @param previous the last version, with or without a leading v
// @param messages full commit messages
// @returns the next version, an empty string when no commit calls for a release, and an
// error when previous is not a semantic version.
func nextVersion(previous string, messages []string) (string, error) {
	parts := semanticVersion.FindStringSubmatch(previous)
	if parts == nil {
		return "", fmt.Errorf("%q is not a version like 1.2.3", previous)
	}
	major, _ := strconv.Atoi(parts[1])
	minor, _ := strconv.Atoi(parts[minorGroup])
	patch, _ := strconv.Atoi(parts[patchGroup])
	level := noRelease
	for _, message := range messages {
		level = max(level, releaseLevel(message))
	}
	if level == majorRelease && major == 0 {
		level = minorRelease
	}
	switch level {
	case majorRelease:
		return fmt.Sprintf("%d.0.0", major+1), nil
	case minorRelease:
		return fmt.Sprintf("%d.%d.0", major, minor+1), nil
	case patchRelease:
		return fmt.Sprintf("%d.%d.%d", major, minor, patch+1), nil
	}
	return "", nil
}

func gitOutput(args ...string) (string, error) {
	out, err := exec.Command(toolGit, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// pendingRelease computes the next version from the commits since the latest v* tag in
// the current repository.
// @param initial the version to count from when no release tag exists
// @returns the next version, an empty string when no release is due, and an error when
// Git fails or the starting version is malformed.
func pendingRelease(initial string) (string, error) {
	previous, span := initial, spanHEAD
	if tag, err := gitOutput(argumentDescribe, flagTags, flagAbbrev0, flagMatch, "v[0-9]*"); err == nil && tag != "" {
		previous, span = tag, tag+"..HEAD"
	}
	log, err := gitOutput(argumentLog, span, "--format=%B%x00")
	if err != nil {
		return "", err
	}
	return nextVersion(previous, strings.Split(log, "\x00"))
}
