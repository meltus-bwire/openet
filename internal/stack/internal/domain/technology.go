package domain

import (
	"errors"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strings"

	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"

	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type Technology struct {
	Name          string   `json:"name"`
	Category      string   `json:"category"`
	Version       string   `json:"version,omitempty"`
	Documentation string   `json:"documentation,omitempty"`
	Skills        []string `json:"skills,omitempty"`
	Install       string   `json:"install,omitempty"`
	Test          string   `json:"test,omitempty"`
	Runtime       string   `json:"runtime,omitempty"`
	Domains       []string `json:"domains,omitempty"`
	MCP           []string `json:"mcp,omitempty"`
	Credentials   []string `json:"credentials,omitempty"`
}

type Binding struct {
	Technology
	ID     string `json:"id"`
	Agents []int  `json:"agents,omitempty"`
	Grants []int  `json:"grants,omitempty"`
}

type StackFile struct {
	Format int          `json:"format"`
	Stack  []Technology `json:"stack"`
}

var ServiceID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)
var secretRef = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,48}=OPENET_SECRET_[A-Z][A-Z0-9_]{0,60}$`)
var dnsName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)

// Markdown checks whether a path is a clean project-relative Markdown path.
// @param text the path
// @returns true when it ends in .md, stays inside the project and has no unsafe
// characters.
func Markdown(text string) bool {
	return strings.HasSuffix(strings.ToLower(text), ".md") && path.Clean(text) == text && !strings.HasPrefix(text, "/") && !strings.HasPrefix(text, "../") && !strings.ContainsAny(text, ":\\\r\n\t\x00") && len(text) <= minimumTextLength
}

// External reports whether the entry asks for access outside the sandbox.
// @returns true when the entry lists domains, MCP servers or credentials.
func (technology Technology) External() bool {
	return len(technology.Domains)+len(technology.MCP)+len(technology.Credentials) > 0
}

// Check validates every field of the stack entry.
// @returns an error describing the first invalid field, or nil when the entry is valid.
func (technology Technology) Check() error {
	if !shared.Valid(technology.Name, maximumNameCharacters) || !shared.Valid(technology.Category, maximumCategoryCharacters) || strings.ContainsAny(technology.Name+technology.Category, "\r\n\t") {
		return errors.New("enter a short technology name and category")
	}
	if len(technology.Version) > maximumVersionLength || len(technology.Install) > maximumInstallLength || len(technology.Test) > maximumTestLength || len(technology.Documentation) > maximumDocumentationLength || strings.ContainsAny(technology.Version+technology.Install+technology.Test+technology.Documentation, "\r\n\x00") {
		return errors.New("use a single line for each technology field")
	}
	if _, builtIn := environmentapi.Lookup(technology.Runtime); !builtIn && !extensionapi.IDPattern.MatchString(technology.Runtime) {
		return errors.New("invalid runtime requirement")
	}
	if documentation := technology.Documentation; documentation != "" && !Markdown(documentation) {
		address, err := url.Parse(documentation)
		if err != nil || address.Scheme != schemeHttps || address.Hostname() == "" || address.User != nil || address.RawQuery != "" {
			return errors.New("use a project Markdown path or an HTTPS documentation URL without credentials or query parameters")
		}
	}
	if len(technology.Skills) > maximumSkillsLength || len(technology.Domains) > maximumDomainsLength || len(technology.MCP) > maximumMCPLength || len(technology.Credentials) > maximumCredentialsLength {
		return errors.New("limit each entry to 8 skills, 24 domains, 12 MCP servers and 8 secret references")
	}
	for _, text := range technology.Skills {
		if !Markdown(text) {
			return errors.New("skills must be project-relative Markdown files")
		}
	}
	for _, otherText := range technology.Domains {
		_, failure := netip.ParseAddr(otherText)
		if failure == nil || !dnsName.MatchString(otherText) || len(otherText) > maximumOtherTextLength || strings.HasSuffix(otherText, ".localhost") {
			return errors.New("enter exact lowercase DNS names without ports, wildcards or schemes")
		}
	}
	for _, nextText := range technology.MCP {
		if !ServiceID.MatchString(nextText) || strings.EqualFold(nextText, noServer) {
			return errors.New("use a registered SBX MCP server name")
		}
	}
	for _, extraText := range technology.Credentials {
		if !secretRef.MatchString(extraText) {
			return errors.New("use references like github=OPENET_SECRET_GITHUB_DEV, never paste a key")
		}
	}
	return nil
}
