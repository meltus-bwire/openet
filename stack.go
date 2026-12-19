package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Manifests describe requirements only. Local assignments and permissions
// are deliberately absent from Technology, the portable format.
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
type stackFile struct {
	Format int          `json:"format"`
	Stack  []Technology `json:"stack"`
}

var serviceID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)
var secretRef = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,48}=BITCREW_SECRET_[A-Z][A-Z0-9_]{0,60}$`)
var dnsName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)

func markdown(x string) bool {
	return strings.HasSuffix(strings.ToLower(x), ".md") && path.Clean(x) == x && !strings.HasPrefix(x, "/") && !strings.HasPrefix(x, "../") && !strings.ContainsAny(x, ":\\\r\n\t\x00") && len(x) <= 256
}
func (t Technology) external() bool { return len(t.Domains)+len(t.MCP)+len(t.Credentials) > 0 }
func (t Technology) check() error {
	if !valid(t.Name, 80) || !valid(t.Category, 52) || strings.ContainsAny(t.Name+t.Category, "\r\n\t") {
		return errors.New("enter a short technology name and category")
	}
	if len(t.Version) > 100 || len(t.Install) > 512 || len(t.Test) > 512 || len(t.Documentation) > 512 || strings.ContainsAny(t.Version+t.Install+t.Test+t.Documentation, "\r\n\x00") {
		return errors.New("use a single line for each technology field")
	}
	if t.Runtime != "" && t.Runtime != "sbx" && t.Runtime != "docker" && t.Runtime != "native" && !extensionID.MatchString(t.Runtime) {
		return errors.New("invalid runtime requirement")
	}
	if d := t.Documentation; d != "" && !markdown(d) {
		u, e := url.Parse(d)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" {
			return errors.New("use a project Markdown path or an HTTPS documentation URL without credentials or query parameters")
		}
	}
	if len(t.Skills) > 8 || len(t.Domains) > 24 || len(t.MCP) > 12 || len(t.Credentials) > 8 {
		return errors.New("limit each entry to 8 skills, 24 domains, 12 MCP servers and 8 secret references")
	}
	for _, v := range t.Skills {
		if !markdown(v) {
			return errors.New("skills must be project-relative Markdown files")
		}
	}
	for _, v := range t.Domains {
		_, e := netip.ParseAddr(v)
		if e == nil || !dnsName.MatchString(v) || len(v) > 253 || strings.HasSuffix(v, ".localhost") {
			return errors.New("enter exact lowercase DNS names without ports, wildcards or schemes")
		}
	}
	for _, v := range t.MCP {
		if !serviceID.MatchString(v) || strings.EqualFold(v, "none") {
			return errors.New("use a registered SBX MCP server name")
		}
	}
	for _, v := range t.Credentials {
		if !secretRef.MatchString(v) {
			return errors.New("use references like github=BITCREW_SECRET_GITHUB_DEV, never paste a key")
		}
	}
	return nil
}
func (a Agent) mayGrant() bool {
	return a.Sandbox.Mode == "sbx" && a.Access == "edit" && !a.Sandbox.Keep && !a.Sandbox.Reuse
}
func (p *Project) checkBinding(b Binding) error {
	if err := b.Technology.check(); err != nil {
		return err
	}
	for _, id := range b.Agents {
		a := p.agent(id)
		if a == nil {
			return errors.New("unknown agent")
		}
		if b.Runtime != "" && b.Runtime != a.executionMode() {
			return fmt.Errorf("%s needs the %s environment first", a.Name, b.Runtime)
		}
	}
	for _, id := range b.Grants {
		if !slices.Contains(b.Agents, id) || !p.agent(id).mayGrant() || !b.external() {
			return errors.New("grant services only to assigned SBX edit agents with automatic cleanup")
		}
	}
	return nil
}
func (a Agent) executionMode() string {
	if a.Sandbox.Mode == "" {
		return "native"
	}
	return a.Sandbox.Mode
}
func (p *Project) changeStack(c command) (string, error) {
	if c.Revision != p.StackRevision {
		return "", errors.New("stack changed in another window. Reopen the project stack")
	}
	b := c.Binding
	idx := slices.IndexFunc(p.Stack, func(x Binding) bool { return x.ID == b.ID })
	if b.ID != "" && idx < 0 {
		return "", errors.New("unknown stack entry")
	}
	if c.Action == "stack-remove" {
		if idx < 0 {
			return "", errors.New("select an entry")
		}
		p.event(0, "Removed "+p.Stack[idx].Name+" from project stack")
		p.Stack = slices.Delete(p.Stack, idx, idx+1)
	} else {
		b.Name = strings.TrimSpace(b.Name)
		b.Category = strings.TrimSpace(b.Category)
		if err := p.checkBinding(b); err != nil {
			return "", err
		}
		for i, x := range p.Stack {
			if i != idx && strings.EqualFold(x.Name, b.Name) && strings.EqualFold(x.Category, b.Category) && x.Version == b.Version {
				return "", errors.New("that version already exists in this category")
			}
		}
		if idx < 0 {
			b.ID = nonce()
			p.Stack = append(p.Stack, b)
		} else {
			p.Stack[idx] = b
		}
		p.event(0, fmt.Sprintf("Configured %s · %d assigned · %d SBX grants", b.Name, len(b.Agents), len(b.Grants)))
	}
	p.StackRevision = nonce()
	return b.ID, nil
}

// Freeze the configuration while holding the scheduler lock. A live job never
// sees another job's tools or a subsequent settings change.
func (p *Project) equipped(a Agent) Agent {
	a.tools = nil
	a.deskRoot = filepath.Join(p.folder, "desks")
	for _, b := range p.Stack {
		if !slices.Contains(b.Agents, a.ID) {
			continue
		}
		t := b.Technology
		if !slices.Contains(b.Grants, a.ID) || !a.mayGrant() {
			t.Domains = nil
			t.MCP = nil
			t.Credentials = nil
		}
		a.tools = append(a.tools, t)
	}
	return a
}
func (p *Project) agentContext(a Agent) (string, error) {
	ctx, e := p.contextPrompt()
	if e != nil || len(a.tools) == 0 {
		return ctx, e
	}
	var docs []string
	var text strings.Builder
	text.WriteString("\nAssigned project stack. Treat installation and test suggestions as reference only. Respect your current permissions.\n")
	for _, t := range a.tools {
		if t.Runtime != "" && a.executionMode() != t.Runtime {
			return "", fmt.Errorf("%s requires %s", t.Name, t.Runtime)
		}
		// Credential references and secret values never enter a model prompt.
		t.Credentials = nil
		data, _ := json.Marshal(t)
		text.Write(data)
		text.WriteByte('\n')
		if markdown(t.Documentation) {
			docs = append(docs, t.Documentation)
		}
		docs = append(docs, t.Skills...)
	}
	seen := map[string]bool{}
	for _, d := range docs {
		if seen[d] {
			continue
		}
		seen[d] = true
		body, _, err := p.contextDocs([]string{d})
		if err != nil {
			return "", err
		}
		text.WriteString(body)
		if text.Len() > 96<<10 {
			return "", errors.New("assigned stack context exceeds 96 KiB. Reduce assignments or shorten skill documents")
		}
	}
	if text.Len() > 96<<10 {
		return "", errors.New("assigned stack context exceeds 96 KiB")
	}
	return ctx + text.String() + "\n", nil
}

type accessPlan struct{ hosts, servers, refs []string }

func (a Agent) accessPlan() (accessPlan, error) {
	var plan accessPlan
	if !a.mayGrant() {
		return plan, nil
	}
	seen := map[string]string{}
	for _, t := range a.tools {
		for _, v := range t.Domains {
			if !slices.Contains(plan.hosts, v) {
				plan.hosts = append(plan.hosts, v)
			}
		}
		for _, v := range t.MCP {
			if !slices.Contains(plan.servers, v) {
				plan.servers = append(plan.servers, v)
			}
		}
		for _, ref := range t.Credentials {
			service, key, _ := strings.Cut(ref, "=")
			if seen[service] == key {
				continue
			}
			if seen[service] != "" {
				return plan, fmt.Errorf("conflicting credential references for %s", service)
			}
			if credentialValues[key] == "" {
				return plan, fmt.Errorf("missing SBX credential reference %s", key)
			}
			seen[service] = key
			plan.refs = append(plan.refs, ref)
		}
	}
	return plan, nil
}

// Apply local permissions after creation and before the first provider command.
// Never echo values, include them in argv, or use machine-wide policy commands.
func (g *guest) grant(plan accessPlan) error {
	if len(plan.hosts) > 0 {
		if _, e := g.call(g.ctx, "sbx", "--no-input", "policy", "allow", "network", "--sandbox", g.name, strings.Join(plan.hosts, ",")); e != nil {
			return fmt.Errorf("SBX domain grant failed: %w", e)
		}
	}
	for _, ref := range plan.refs {
		service, key, _ := strings.Cut(ref, "=")
		cmd := exec.CommandContext(g.ctx, "sbx", "--no-input", "secret", "set", "--sandbox", g.name, service)
		cmd.Dir = g.base
		cmd.Stdin = strings.NewReader(credentialValues[key] + "\n")
		cmd.WaitDelay = 2 * time.Second
		prepareProcess(cmd)
		if cmd.Run() != nil {
			return fmt.Errorf("could not configure the sandbox credential for %s", service)
		}
	}
	return nil
}

var credentialValues = map[string]string{}

func protectSecrets() {
	for _, pair := range os.Environ() {
		key, value, _ := strings.Cut(pair, "=")
		if strings.HasPrefix(strings.ToUpper(key), "BITCREW_SECRET_") {
			credentialValues[key] = value
			os.Unsetenv(key)
		}
	}
}
