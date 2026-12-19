package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed runner/Dockerfile runner/gateway.cjs
var recipe embed.FS

const runnerImage = "bitcrew-runner:1"
const sbxReady = "SBX ready"

type Sandbox struct {
	Reuse             bool   `json:"reuse,omitempty"`
	Machine           string `json:"machine,omitempty"`
	Mode              string `json:"mode"`
	Network           string `json:"network"`
	CPU               int    `json:"cpus"`
	Memory            int    `json:"memory"`
	Keep              bool   `json:"keep"`
	ClaudePermissions string `json:"claudePermissions,omitempty"`
}

func (a Agent) claudeSBXEdit() bool {
	return a.Sandbox.Mode == "sbx" && a.Provider == "claude" && a.Access == "edit"
}

func (s Sandbox) check() error {
	if s.Reuse && (s.Mode != "sbx" || s.Keep) {
		return errors.New("dedicated machines require SBX edit mode without retention")
	}
	switch s.Mode {
	case "", "native":
		if s.Network != "" || s.CPU != 0 || s.Memory != 0 || s.Keep {
			return errors.New("native execution cannot enforce sandbox options")
		}
		return nil
	case "docker":
		if s.Network != "restricted" && s.Network != "offline" {
			return errors.New("choose restricted or offline Docker networking")
		}
	case "sbx":
		if s.Network != "policy" {
			return errors.New("SBX requires the installed Docker Sandboxes network policy")
		}
	default:
		if extensionID.MatchString(s.Mode) && s.CPU == 0 && s.Memory == 0 && s.Network == "" && !s.Keep {
			return nil
		}
		return errors.New("unknown execution mode")
	}
	if s.CPU < 0 || s.CPU > 64 || s.Memory < 0 || s.Memory > 65536 || s.Memory > 0 && s.Memory < 512 {
		return errors.New("use 1–64 CPUs and 512–65536 MiB, or zero for runtime defaults")
	}
	return nil
}
func (s Sandbox) isolated() bool { return s.Mode == "docker" || s.Mode == "sbx" }
func (s Sandbox) limits() []string {
	var a []string
	if s.CPU != 0 {
		a = append(a, "--cpus", strconv.Itoa(s.CPU))
	}
	if s.Memory != 0 {
		a = append(a, "--memory", strconv.Itoa(s.Memory)+"m")
	}
	return a
}

func diagnoseDocker() {
	if !installed("docker") {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := cliAt(ctx, "", "docker", "info", "--format", "{{json .}}")
	var host dockerHost
	if err != nil || json.Unmarshal([]byte(raw), &host) != nil {
		fmt.Println("Docker daemon unavailable or timed out")
		return
	}
	fmt.Printf("Docker engine %s · CPU limits %t · memory limits %t\n", host.OSType, host.CpuCfsPeriod && host.CpuCfsQuota, host.MemoryLimit)
	if _, err := cliAt(ctx, "", "docker", "image", "inspect", "--format", "{{.Id}}", runnerImage); err != nil {
		fmt.Println("Optional runner missing. Build it with bitcrew --build-runner")
	} else {
		fmt.Println("Docker runner", runnerImage)
	}
}
func buildRunner() error {
	tmp, err := os.MkdirTemp("", "bitcrew-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, name := range []string{"Dockerfile", "gateway.cjs"} {
		data, e := recipe.ReadFile("runner/" + name)
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(tmp, name), data, 0600); e != nil {
			return e
		}
	}
	cmd := exec.Command("docker", "build", "--tag", runnerImage, tmp)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Never bind a checkout, a linked .git pointer, the host home, or the Docker
// socket. Materialize HEAD with a private index even for lead calls in a dirty repo.
func snapshot(ctx context.Context, dir, base string) error {
	source := filepath.Join(base, "source")
	if err := os.Mkdir(source, 0700); err != nil {
		return err
	}
	for _, args := range [][]string{{"read-tree", "HEAD"}, {"checkout-index", "--all", "--prefix=" + filepath.ToSlash(source) + "/"}} {
		c := exec.CommandContext(ctx, "git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(base, "index"))
		prepareProcess(c)
		if err := c.Run(); err != nil {
			return fmt.Errorf("prepare sandbox snapshot: %w", err)
		}
	}
	return nil
}

// Only import a stopped guest's ordinary files and project-local symlinks.
// Build the replacement before changing the disposable task worktree.
func importSnapshot(ctx context.Context, dir, base string) error {
	source := filepath.Join(base, "source")
	next, old := filepath.Join(base, "next"), filepath.Join(base, "previous")
	dot, err := os.Lstat(filepath.Join(dir, ".git"))
	if err != nil || !dot.Mode().IsRegular() {
		return errors.New("expected a task worktree")
	}
	err = filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := strings.ToLower(strings.TrimRight(d.Name(), ". "))
		if name == ".git" || name == "git~1" || strings.Contains(d.Name(), ":") {
			return fmt.Errorf("unsafe sandbox entry %q", d.Name())
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(next, rel)
		if d.IsDir() {
			return os.Mkdir(target, 0700)
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, e := os.Readlink(path)
			if e != nil || filepath.IsAbs(link) || !filepath.IsLocal(filepath.Join(filepath.Dir(rel), link)) {
				return fmt.Errorf("unsafe sandbox symlink %s", rel)
			}
			return os.Symlink(link, target)
		}
		info, e := d.Info()
		if e != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported sandbox file %s", rel)
		}
		// Keep retained guest files independent from the new branch.
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		mode := os.FileMode(0600)
		if info.Mode().Perm()&0111 != 0 {
			mode = 0700
		}
		out, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if e != nil {
			return e
		}
		_, e = out.ReadFrom(f)
		return errors.Join(e, out.Close())
	})
	if err != nil {
		return err
	}
	if status, e := git(dir, "status", "--porcelain", "--ignored"); e != nil || status != "" {
		return errors.New("the host task worktree changed while isolated work ran. Inspect both copies")
	}
	gitfile, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(next, ".git"), gitfile, 0600); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err = os.Rename(dir, old); err != nil {
		return err
	}
	if err = os.Rename(next, dir); err != nil {
		return errors.Join(err, os.Rename(old, dir))
	}
	return os.RemoveAll(old)
}

type guest struct {
	image      string
	ctx        context.Context
	a          Agent
	base, name string
	write      bool
	cleanup    []func() error
}

func (g *guest) call(ctx context.Context, program string, args ...string) (string, error) {
	return cliAt(ctx, g.base, program, args...)
}
func (g *guest) later(program string, args ...string) {
	interruptedRemoval := program == "sbx" && g.ctx.Err() != nil &&
		slices.Equal(args, []string{"--no-input", "rm", "--force", g.name})
	g.cleanup = append(g.cleanup, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		_, err := g.call(ctx, program, args...)
		if err == nil {
			return nil
		}
		if program == "docker" && strings.Contains(err.Error(), "No such container") {
			return nil
		}
		// A canceled create can exit before registering a sandbox. Only
		// accept absence of this exact target during a forced removal.
		if interruptedRemoval &&
			strings.TrimSpace(err.Error()) == "sbx: exit status 1 error: sandbox '"+g.name+"' not found" {
			return nil
		}
		return err
	})
}
func (g *guest) finish() error {
	var err error
	for i := len(g.cleanup) - 1; i >= 0; i-- {
		err = errors.Join(err, g.cleanup[i]())
	}
	if err != nil {
		return fmt.Errorf("inspect %s, cleanup failed: %w", g.name, err)
	}
	return nil
}

func (g *guest) startupError(err error) error {
	switch g.ctx.Err() {
	case context.DeadlineExceeded:
		return fmt.Errorf("SBX startup timed out at the %d min agent limit, before %s ran. A first kit download can take longer. Increase Limit (min) in Profile or test sbx create %s separately (%w)", g.a.Timeout, g.a.Provider, g.a.Provider, g.ctx.Err())
	case context.Canceled:
		return fmt.Errorf("SBX startup canceled before %s ran: %w", g.a.Provider, g.ctx.Err())
	}
	if strings.Contains(err.Error(), "signal: killed") {
		return fmt.Errorf("SBX was killed during startup before the Bitcrew deadline. Check host memory and system logs: %w", err)
	}
	return fmt.Errorf("SBX create failed before %s ran: %w", g.a.Provider, err)
}

func (g *guest) sbx(argv []string) ([]string, error) {
	s := g.a.Sandbox
	flags := []string{"--no-input", "create", "--name", g.name, "--no-progress", "--skills", "off", "--static-mcp", "none"}
	var grants accessPlan
	if g.write {
		var e error
		grants, e = g.a.accessPlan()
		if e != nil {
			return nil, e
		}
		if len(grants.servers) > 0 {
			flags[len(flags)-1] = strings.Join(grants.servers, ",")
		}
	}
	flags = append(flags, s.limits()...)
	flags = append(flags, g.a.Provider)
	source := filepath.Join(g.base, "source")
	if strings.ContainsAny(filepath.ToSlash(source)[len(filepath.VolumeName(source)):], ":\r\n") {
		return nil, errors.New("unsupported SBX mount path")
	}
	run := []string{"--no-input", "exec", "-i", "--no-progress"}
	if g.write {
		flags = append(flags, source)
	} else {
		scratch := filepath.Join(g.base, "scratch")
		if err := os.Mkdir(scratch, 0700); err != nil {
			return nil, err
		}
		flags = append(flags, scratch, source+":/project:ro")
		run = append(run, "--workdir", "/project")
	}
	if _, err := g.call(g.ctx, "sbx", flags...); err != nil {
		// An interrupted create may still leave an allocated microVM.
		if g.ctx.Err() != nil {
			g.later("sbx", "--no-input", "rm", "--force", g.name)
		}
		return nil, g.startupError(err)
	}
	if s.Keep {
		g.later("sbx", "--no-input", "stop", g.name)
	} else {
		g.later("sbx", "--no-input", "rm", "--force", g.name)
	}
	if err := g.grant(grants); err != nil {
		return nil, err
	}
	return append(append(run, g.name, "--", g.a.Provider), argv...), nil
}

type dockerHost struct {
	SecurityOptions                                   []string
	MemoryLimit, CpuCfsPeriod, CpuCfsQuota, PidsLimit bool
	OSType                                            string
}

func (d dockerHost) user() string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return "1000:1000"
	}
	for _, x := range d.SecurityOptions {
		if strings.Contains(x, "rootless") && os.Getenv("BITCREW_DOCKER_USER") != "host" {
			return "0:0"
		}
	}
	if os.Getuid() == 0 {
		return "1000:1000"
	}
	return fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
}
func (d dockerHost) check(s Sandbox) error {
	if d.OSType != "linux" {
		return errors.New("select a Docker engine running Linux containers")
	}
	if s.Memory != 0 && !d.MemoryLimit || s.CPU != 0 && (!d.CpuCfsPeriod || !d.CpuCfsQuota) {
		return errors.New("Docker cannot enforce the selected limits. Enable cgroups or explicitly select runtime defaults")
	}
	return nil
}

func (g *guest) gateway(common []string) (string, error) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if g.a.Provider == "codex" {
		key = os.Getenv("CODEX_API_KEY")
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
	}
	if key == "" {
		return "", errors.New("set " + map[string]string{"codex": "CODEX_API_KEY or OPENAI_API_KEY", "claude": "ANTHROPIC_API_KEY"}[g.a.Provider] + " before launching Bitcrew. Docker does not share your host login")
	}
	lan, out, gate := g.name+"-lan", g.name+"-out", g.name+"-api"
	for _, net := range []string{lan, out} {
		flags := []string{"network", "create"}
		if net == lan {
			flags = append(flags, "--internal", "--opt", "com.docker.network.bridge.gateway_mode_ipv4=isolated")
		}
		if _, e := g.call(g.ctx, "docker", append(flags, net)...); e != nil {
			return "", e
		}
		g.later("docker", "network", "rm", net)
	}
	start := append([]string{"run", "-d", "--rm", "--name", gate, "--network", out, "--network", lan}, common...)
	start = append(start, "--user", "1000:1000", "--env", "BITCREW_PROVIDER_KEY", "--entrypoint", "node", g.image, "/opt/bitcrew/gateway.cjs", g.a.Provider)
	c := exec.CommandContext(g.ctx, "docker", start...)
	c.Dir = g.base
	prepareProcess(c)
	c.Env = append(os.Environ(), "BITCREW_PROVIDER_KEY="+key)
	errOut := &capped{max: 700}
	c.Stderr = errOut
	g.later("docker", "rm", "-f", gate)
	if e := c.Run(); e != nil {
		return "", fmt.Errorf("provider gateway failed: %w %s", e, errOut.buf.String())
	}
	return lan, nil
}

func (g *guest) docker(argv []string) ([]string, error) {
	s := g.a.Sandbox
	raw, err := g.call(g.ctx, "docker", "info", "--format", "{{json .}}")
	if err != nil {
		return nil, err
	}
	var host dockerHost
	if err = json.Unmarshal([]byte(raw), &host); err != nil {
		return nil, err
	}
	if err = host.check(s); err != nil {
		return nil, err
	}
	if _, err = g.call(g.ctx, "docker", "image", "inspect", "--format", "{{.Id}}", g.image); err != nil {
		return nil, errors.New("build the local provider image first with bitcrew --build-runner")
	}
	common := []string{"--pull", "never", "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--log-driver", "none"}
	src := filepath.Join(g.base, "source")
	if strings.ContainsAny(src, ",\r\n\"") {
		return nil, errors.New("unsupported Docker mount path")
	}
	mount := "type=bind,src=" + src + ",dst=/project"
	if !g.write {
		mount += ",readonly"
	}
	net := "none"
	flags := append([]string{"run", "-i", "--name", g.name}, common...)
	if host.PidsLimit {
		flags = append(flags, "--pids-limit", "256")
	}
	flags = append(flags, s.limits()...)
	if s.Network == "restricted" {
		net, err = g.gateway(common)
		if err != nil {
			return nil, err
		}
		ip, e := g.call(g.ctx, "docker", "inspect", "--format", `{{(index .NetworkSettings.Networks "`+net+`").IPAddress}}`, g.name+"-api")
		addr, parseErr := netip.ParseAddr(ip)
		if e != nil || parseErr != nil || !addr.Is4() {
			return nil, errors.New("provider gateway unavailable on its private network")
		}
		endpoint := "http://" + addr.String() + ":8642"
		if g.a.Provider == "claude" {
			flags = append(flags, "-e", "ANTHROPIC_BASE_URL="+endpoint, "-e", "ANTHROPIC_API_KEY=bitcrew-proxy", "-e", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1")
		} else {
			flags = append(flags, "-e", "OPENAI_BASE_URL="+endpoint+"/v1", "-e", "CODEX_API_KEY=bitcrew-proxy")
			argv = append([]string{"-c", `openai_base_url="` + endpoint + `/v1"`}, argv...)
		}
	}
	if s.Keep {
		g.later("docker", "stop", "-t", "2", g.name)
	} else {
		g.later("docker", "rm", "--force", g.name)
	}
	for _, v := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "all_proxy", "no_proxy"} {
		flags = append(flags, "--env", v+"=")
	}
	flags = append(flags, "--network", net, "--mount", mount, "--user", host.user(), "--workdir", "/project", "--tmpfs", "/tmp:rw,nosuid,nodev,size=256m,mode=1777", "-e", "HOME=/tmp", "--entrypoint", g.a.Provider, g.image)
	return append(flags, argv...), nil
}

func sandboxProvider(ctx context.Context, a Agent, dir, prompt string, write bool, log func(string)) (result string, err error) {
	tool := a.Sandbox.Mode
	if !installed(tool) {
		return "", fmt.Errorf("install %s or change agent execution settings. No native fallback", tool)
	}
	if write && a.Sandbox.Reuse {
		return deskProvider(ctx, a, dir, prompt, log)
	}
	name := "bitcrew-" + strconv.Itoa(a.ID) + "-" + nonce()[:12]
	parent := ""
	if write {
		parent = filepath.Dir(dir)
	}
	base, err := os.MkdirTemp(parent, name+"-")
	if err != nil {
		return "", err
	}
	g := guest{image: runnerImage, ctx: ctx, a: a, base: base, name: name, write: write}
	log(tool + " · " + name + " · " + a.Sandbox.Network)
	keep := false
	defer func() {
		if !keep {
			err = errors.Join(err, os.RemoveAll(base))
		} else {
			log("Inspect " + name + " · " + base)
		}
	}()
	if err = snapshot(ctx, dir, base); err != nil {
		return "", err
	}
	if !write {
		a.Sandbox.Keep = false
		g.a.Sandbox.Keep = false
	}
	argv := args(a, write)
	if a.Provider == "codex" {
		argv = append(argv[:len(argv)-1], "--skip-git-repo-check", "-")
	}
	if tool == "sbx" {
		argv, err = g.sbx(argv)
	} else {
		argv, err = g.docker(argv)
	}
	if err == nil {
		keep = a.Sandbox.Keep
		if write && a.claudeSBXEdit() {
			log("Claude Code · SBX permissions · " + a.Sandbox.ClaudePermissions)
		}
		if tool == "sbx" && a.conversation {
			log(sbxReady)
			replyCtx, cancel := context.WithTimeout(ctx, replyMinutes*time.Minute)
			result, err = runStream(replyCtx, tool, argv, base, prompt, log)
			cancel()
			if errors.Is(err, context.DeadlineExceeded) {
				if ctx.Err() == context.DeadlineExceeded {
					err = fmt.Errorf("The %d min agent limit expired during the reply after SBX startup: %w", a.Timeout, err)
				} else {
					err = fmt.Errorf("SBX started, but %s did not reply within %d minutes: %w", a.Provider, replyMinutes, err)
				}
			}
		} else {
			result, err = runStream(ctx, tool, argv, base, prompt, log)
		}
	}
	if cleanup := g.finish(); cleanup != nil {
		keep = true
		return "", errors.Join(err, cleanup)
	}
	if err != nil {
		return "", err
	}
	if write {
		if err = importSnapshot(ctx, dir, base); err != nil {
			keep = true
			return "", fmt.Errorf("inspect isolated output at %s: %w", base, err)
		}
	}
	return result, nil
}
