package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"

	providerapi "github.com/meltus-bwire/openet/internal/provider/api"

	"github.com/meltus-bwire/openet"
	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/shared"
)

const runnerImage = "openet-runner:2"
const SBXReady = "SBX ready"

const ReplyMinutes = 2

// DiagnoseDocker prints the Docker engine type, its CPU and memory limit support and
// whether the runner image exists. It prints nothing when Docker is not installed.
func DiagnoseDocker() {
	if !shared.Installed(toolDocker) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), diagnoseDockerTimeoutSeconds*time.Second)
	defer cancel()
	raw, err := shared.CLIAt(ctx, "", toolDocker, argumentInfo, flagFormat, "{{json .}}")
	var host dockerHost
	if err != nil || json.Unmarshal([]byte(raw), &host) != nil {
		fmt.Println("Docker daemon unavailable or timed out")
		return
	}
	fmt.Printf("Docker engine %s · CPU limits %t · memory limits %t\n", host.OSType, host.CpuCfsPeriod && host.CpuCfsQuota, host.MemoryLimit)
	if _, err := shared.CLIAt(ctx, "", toolDocker, argumentImage, argumentInspect, flagFormat, "{{.Id}}", runnerImage); err != nil {
		fmt.Println("Optional runner missing. Build it with openet --build-runner")
	} else {
		fmt.Println("Docker runner", runnerImage)
	}
}

// BuildRunner builds the local Docker provider image from the embedded recipe.
// @returns an error when the recipe cannot be written or docker build fails.
func BuildRunner() error {
	tmp, err := os.MkdirTemp("", buildFolderPattern)
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, name := range []string{argumentDockerfile, argumentGatewayCjs} {
		data, failure := openet.RunnerRecipe.ReadFile(recipeFolder + name)
		if failure != nil {
			return failure
		}
		if failure = os.WriteFile(filepath.Join(tmp, name), data, privateFileMode); failure != nil {
			return failure
		}
	}
	cmd := exec.Command(toolDocker, argumentBuild, flagTag, runnerImage, tmp)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type guest struct {
	image      string
	ctx        context.Context
	agent      agentapi.Agent
	base, name string
	write      bool
	terminal   bool
	cleanup    []func() error
	secrets    map[string]string
}

func (guest *guest) call(ctx context.Context, program string, args ...string) (string, error) {
	return shared.CLIAt(ctx, guest.base, program, args...)
}
func (guest *guest) later(program string, args ...string) {
	interruptedRemoval := program == programSbx && guest.ctx.Err() != nil &&
		slices.Equal(args, []string{flagNoInput, argumentRm, flagForce, guest.name})
	guest.cleanup = append(guest.cleanup, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), laterTimeoutSeconds*time.Second)
		defer cancel()
		_, err := guest.call(ctx, program, args...)
		if err == nil {
			return nil
		}
		if program == programDocker && strings.Contains(err.Error(), "No such container") {
			return nil
		}
		if interruptedRemoval &&
			strings.TrimSpace(err.Error()) == "sbx: exit status 1 error: sandbox '"+guest.name+"' not found" {
			return nil
		}
		return err
	})
}
func (guest *guest) finish() error {
	var err error
	for index := len(guest.cleanup) - 1; index >= 0; index-- {
		err = errors.Join(err, guest.cleanup[index]())
	}
	if err != nil {
		return fmt.Errorf("inspect %s, cleanup failed: %w", guest.name, err)
	}
	return nil
}

func (guest *guest) startupError(err error) error {
	switch guest.ctx.Err() {
	case context.DeadlineExceeded:
		return fmt.Errorf("SBX startup timed out at the %d min agent limit, before %s ran. A first kit download can take longer. Increase Limit (min) in Profile or test sbx create %s separately (%w)", guest.agent.Timeout, guest.agent.Provider, guest.agent.Provider, guest.ctx.Err())
	case context.Canceled:
		return fmt.Errorf("SBX startup canceled before %s ran: %w", guest.agent.Provider, guest.ctx.Err())
	}
	if strings.Contains(err.Error(), "signal: killed") {
		return fmt.Errorf("SBX was killed during startup before the Openet deadline. Check host memory and system logs: %w", err)
	}
	return fmt.Errorf("SBX create failed before %s ran: %w", guest.agent.Provider, err)
}

func (guest *guest) sbx(argv []string) ([]string, error) {
	sandbox := guest.agent.Sandbox
	flags := []string{flagNoInput, argumentCreate, flagName, guest.name, flagNoProgress, flagSkills, argumentOff, flagStaticMcp, argumentNone}
	var grants accessPlan
	if guest.write {
		var failure error
		grants, failure = planAccess(guest.agent, guest.secrets)
		if failure != nil {
			return nil, failure
		}
		if len(grants.servers) > 0 {
			flags[len(flags)-1] = strings.Join(grants.servers, ",")
		}
	}
	flags = append(flags, sandbox.Limits()...)
	flags = append(flags, guest.agent.Provider)
	source := filepath.Join(guest.base, folderSource)
	if strings.ContainsAny(filepath.ToSlash(source)[len(filepath.VolumeName(source)):], ":\r\n") {
		return nil, errors.New("unsupported SBX mount path")
	}
	run := []string{flagNoInput, argumentExec, flagI, flagNoProgress}
	if guest.terminal {
		run = append(run, flagT)
	}
	if guest.write {
		flags = append(flags, source)
	} else {
		scratch := filepath.Join(guest.base, folderScratch)
		if err := os.Mkdir(scratch, privateDirectoryMode); err != nil {
			return nil, err
		}
		flags = append(flags, scratch, source+":/project:ro")
		run = append(run, flagWorkdir, "/project")
	}
	if _, err := guest.call(guest.ctx, toolSbx, flags...); err != nil {
		if guest.ctx.Err() != nil {
			guest.later(toolSbx, flagNoInput, argumentRm, flagForce, guest.name)
		}
		return nil, guest.startupError(err)
	}
	if sandbox.Keep {
		guest.later(toolSbx, flagNoInput, argumentStop, guest.name)
	} else {
		guest.later(toolSbx, flagNoInput, argumentRm, flagForce, guest.name)
	}
	if err := guest.grant(grants); err != nil {
		return nil, err
	}
	return append(append(run, guest.name, "--", guest.agent.Provider), argv...), nil
}

type dockerHost struct {
	SecurityOptions                                   []string
	MemoryLimit, CpuCfsPeriod, CpuCfsQuota, PidsLimit bool
	OSType                                            string
}

func (dockerHost dockerHost) user() string {
	if runtime.GOOS == goosWindows || runtime.GOOS == goosDarwin {
		return unprivilegedUser
	}
	for _, text := range dockerHost.SecurityOptions {
		if strings.Contains(text, rootlessOption) && os.Getenv(variableOPENETDOCKERUSER) != hostUserSetting {
			return rootUser
		}
	}
	if os.Getuid() == 0 {
		return unprivilegedUser
	}
	return fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
}
func (dockerHost dockerHost) check(sandbox agentapi.Sandbox) error {
	if dockerHost.OSType != osTypeLinux {
		return errors.New("select a Docker engine running Linux containers")
	}
	if sandbox.Memory != 0 && !dockerHost.MemoryLimit || sandbox.CPU != 0 && (!dockerHost.CpuCfsPeriod || !dockerHost.CpuCfsQuota) {
		return errors.New("Docker cannot enforce the selected limits. Enable cgroups or explicitly select runtime defaults")
	}
	return nil
}

func (guest *guest) gateway(common []string) (string, error) {
	definition, _ := providerapi.Lookup(guest.agent.Provider)
	key := definition.Credential(os.Getenv)
	if key == "" {
		return "", errors.New("set " + definition.CredentialHint() + " before launching Openet. Docker does not share your host login")
	}
	upstream, err := json.Marshal(definition.Upstream)
	if err != nil {
		return "", err
	}
	lan, out, gate := guest.name+internalNetworkSuffix, guest.name+egressNetworkSuffix, guest.name+gatewaySuffix
	for _, net := range []string{lan, out} {
		flags := []string{argumentNetwork, argumentCreate}
		if net == lan {
			flags = append(flags, flagInternal, flagOpt, argumentComDockerNetworkBridgeGatewayModeIpv4Isolated)
		}
		if _, err := guest.call(guest.ctx, toolDocker, append(flags, net)...); err != nil {
			return "", err
		}
		guest.later(toolDocker, argumentNetwork, argumentRm, net)
	}
	start := append([]string{argumentRun, flagD, flagRm, flagName, gate, flagNetwork, out, flagNetwork, lan}, common...)
	start = append(start, flagUser, argument10001000, flagEnv, argumentOPENETPROVIDERKEY, flagEntrypoint, toolNode, guest.image, "/opt/openet/gateway.cjs", string(upstream))
	command := exec.CommandContext(guest.ctx, toolDocker, start...)
	command.Dir = guest.base
	shared.PrepareProcess(command)
	command.Env = append(os.Environ(), providerKeyVariablePrefix+key)
	errOut := &shared.Capped{Max: maximumGatewayErrorBytes}
	command.Stderr = errOut
	guest.later(toolDocker, argumentRm, flagF, gate)
	if failure := command.Run(); failure != nil {
		return "", fmt.Errorf("provider gateway failed: %w %s", failure, errOut.Buf.String())
	}
	return lan, nil
}

var dockerHardening = []string{flagPull, argumentNever, flagReadOnly, flagCapDrop, argumentALL, flagSecurityOpt, argumentNoNewPrivileges, flagLogDriver, argumentNone}

func inspectDocker(ctx context.Context, folder, image string, sandbox agentapi.Sandbox) (dockerHost, error) {
	var host dockerHost
	raw, err := shared.CLIAt(ctx, folder, toolDocker, argumentInfo, flagFormat, "{{json .}}")
	if err != nil {
		return host, err
	}
	if err = json.Unmarshal([]byte(raw), &host); err != nil {
		return host, err
	}
	if err = host.check(sandbox); err != nil {
		return host, err
	}
	if _, err = shared.CLIAt(ctx, folder, toolDocker, argumentImage, argumentInspect, flagFormat, "{{.Id}}", image); err != nil {
		return host, errors.New("build the local provider image first with openet --build-runner")
	}
	return host, nil
}

func (guest *guest) docker(argv []string) ([]string, error) {
	sandbox := guest.agent.Sandbox
	host, err := inspectDocker(guest.ctx, guest.base, guest.image, sandbox)
	if err != nil {
		return nil, err
	}
	common := dockerHardening
	src := filepath.Join(guest.base, folderSource)
	if strings.ContainsAny(src, ",\r\n\"") {
		return nil, errors.New("unsupported Docker mount path")
	}
	mount := "type=bind,src=" + src + ",dst=/project"
	if !guest.write {
		mount += ",readonly"
	}
	net := netNone
	flags := append([]string{argumentRun, flagI, flagName, guest.name}, common...)
	if guest.terminal {
		flags = append(flags, flagT)
	}
	if host.PidsLimit {
		flags = append(flags, flagPidsLimit, argument256)
	}
	flags = append(flags, sandbox.Limits()...)
	if sandbox.Network == networkRestricted {
		net, err = guest.gateway(common)
		if err != nil {
			return nil, err
		}
		ip, failure := guest.call(guest.ctx, toolDocker, argumentInspect, flagFormat, `{{(index .NetworkSettings.Networks "`+net+`").IPAddress}}`, guest.name+gatewaySuffix)
		addr, parseErr := netip.ParseAddr(ip)
		if failure != nil || parseErr != nil || !addr.Is4() {
			return nil, errors.New("provider gateway unavailable on its private network")
		}
		endpoint := httpScheme + addr.String() + ":8642"
		definition, _ := providerapi.Lookup(guest.agent.Provider)
		for _, variable := range definition.GatewayEnvironment(endpoint) {
			flags = append(flags, flagE, variable)
		}
		argv = append(definition.GatewayArguments(endpoint), argv...)
	}
	if sandbox.Keep {
		guest.later(toolDocker, argumentStop, flagT, argument2, guest.name)
	} else {
		guest.later(toolDocker, argumentRm, flagForce, guest.name)
	}
	for _, text := range []string{argumentHTTPPROXY, argumentHTTPSPROXY, argumentALLPROXY, argumentNOPROXY, argumentHttpProxy, argumentHttpsProxy, argumentAllProxy, argumentNoProxy} {
		flags = append(flags, flagEnv, text+"=")
	}
	flags = append(flags, flagNetwork, net, flagMount, mount, flagUser, host.user(), flagWorkdir, "/project", flagTmpfs, "/tmp:rw,nosuid,nodev,size=256m,mode=1777", flagE, argumentHOMETmp, flagEntrypoint, guest.agent.Provider, guest.image)
	return append(flags, argv...), nil
}

func (runner *Runner) sandbox(ctx context.Context, agent agentapi.Agent, dir, prompt string, write bool, log func(string)) (result string, err error) {
	tool := agent.Sandbox.Mode
	if !shared.Installed(tool) {
		return "", fmt.Errorf("install %s or change agent execution settings. No native fallback", tool)
	}
	if write && agent.Sandbox.Reuse {
		return runner.desk(ctx, agent, dir, prompt, log)
	}
	name := sandboxNamePrefix + strconv.Itoa(agent.ID) + "-" + shared.Nonce()[:sandboxNameIDLength]
	parent := ""
	if write {
		parent = filepath.Dir(dir)
	}
	base, err := os.MkdirTemp(parent, name+"-")
	if err != nil {
		return "", err
	}
	currentGuest := guest{image: runnerImage, ctx: ctx, agent: agent, base: base, name: name, write: write, secrets: runner.Secrets}
	log(tool + " · " + name + " · " + agent.Sandbox.Network)
	keep := false
	defer func() {
		if !keep {
			err = errors.Join(err, os.RemoveAll(base))
		} else {
			log("Inspect " + name + " · " + base)
		}
	}()
	if err = infrastructure.Snapshot(ctx, dir, base); err != nil {
		return "", err
	}
	if !write {
		agent.Sandbox.Keep = false
		currentGuest.agent.Sandbox.Keep = false
	}
	argv := args(agent, write, true)
	attended := runner.attended(agent, write)
	var session providerapi.Launch
	if attended {
		session = interactiveLaunch(agent, true)
		argv = session.Arguments
		currentGuest.terminal = true
	}
	launch, supported := launchers[tool]
	if !supported {
		return "", fmt.Errorf("no launcher is registered for the %s environment", tool)
	}
	argv, err = launch(&currentGuest, argv)
	if err == nil {
		keep = agent.Sandbox.Keep
		if write {
			logPermission(agent, log)
		}
		if attended {
			result, err = runner.attend(ctx, agent, tool, argv, base, filepath.Join(base, folderSource), prompt, session.Files, log)
		} else if environmentOf(agent).SlowStart && agent.Conversation {
			log(SBXReady)
			replyCtx, cancel := context.WithTimeout(ctx, ReplyMinutes*time.Minute)
			result, err = infrastructure.RunStream(replyCtx, tool, argv, base, prompt, log)
			cancel()
			if errors.Is(err, context.DeadlineExceeded) {
				if ctx.Err() == context.DeadlineExceeded {
					err = fmt.Errorf("The %d min agent limit expired during the reply after SBX startup: %w", agent.Timeout, err)
				} else {
					err = fmt.Errorf("SBX started, but %s did not reply within %d minutes: %w", agent.Provider, ReplyMinutes, err)
				}
			}
		} else {
			result, err = infrastructure.RunStream(ctx, tool, argv, base, prompt, log)
		}
	}
	if cleanup := currentGuest.finish(); cleanup != nil {
		keep = true
		return "", errors.Join(err, cleanup)
	}
	if err != nil {
		return "", err
	}
	if write {
		if err = infrastructure.ImportSnapshot(ctx, dir, base); err != nil {
			keep = true
			return "", fmt.Errorf("inspect isolated output at %s: %w", base, err)
		}
	}
	return result, nil
}

var launchers = map[string]func(*guest, []string) ([]string, error){
	"sbx":    (*guest).sbx,
	"docker": (*guest).docker,
}

func environmentOf(agent agentapi.Agent) environmentapi.Definition {
	definition, _ := environmentapi.Lookup(agent.Sandbox.Mode)
	return definition
}
