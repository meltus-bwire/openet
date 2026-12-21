package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"

	providerapi "github.com/meltus-bwire/openet/internal/provider/api"
	workspaceapi "github.com/meltus-bwire/openet/internal/workspace/api"

	"github.com/meltus-bwire/openet"
	dialogueapi "github.com/meltus-bwire/openet/internal/dialogue/api"
	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	runnerapi "github.com/meltus-bwire/openet/internal/runner/api"
	"github.com/meltus-bwire/openet/internal/shared"
	speechapi "github.com/meltus-bwire/openet/internal/speech/api"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
	terminalapi "github.com/meltus-bwire/openet/internal/terminal/api"
)

// Run parses the command line, starts the local server and serves until interrupted.
// @returns an error when the options are invalid or the server cannot start, or nil after
// a clean stop.
func Run() error {
	var repos []string
	flag.Func(optionRepo, "Git repository, repeat for multiple projects (default current directory)", func(text string) error { repos = append(repos, text); return nil })
	port := flag.Int(optionPort, defaultPort, "local port, 0 for a free one")
	demo := flag.Bool(optionDemo, false, "use temporary simulated data")
	noOpen := flag.Bool(optionNoOpen, false, "only print the private link")
	jobs := flag.Int(optionJobs, defaultJobs, "simultaneous local jobs, 1–16")
	dir := flag.String(optionStateDir, "", "data directory outside the repository")
	preview := flag.String(optionPreview, "", "host simulator only, with release archive directory")
	otherFlag := flag.Bool(optionVersion, false, "print version")
	doctor := flag.Bool(optionDoctor, false, "check local executables")
	build := flag.Bool(optionBuildRunner, false, "build the optional local Docker provider image")
	discover := flag.Bool(optionScanStack, false, "inspect the selected Git project and print suggestions as JSON")
	adapters := flag.String(optionAdapters, "", "trusted local extension definitions (absolute JSON path)")
	reviewers := flag.String(optionReviewers, "", "trusted local reviewer definitions (absolute JSON path)")
	llama := flag.String(optionLlamaCli, "", "absolute path to the optional llama.cpp command")
	model := flag.String(optionDialogueModel, "", "optional local GGUF chat model for office conversations only")
	label := flag.String(optionDialogueLabel, "Local GGUF", "display name of the office conversation model")
	flag.Parse()
	dialogue, err := dialogueapi.Configure(*llama, *model, *label)
	if err != nil {
		return err
	}
	secrets := runnerapi.TakeSecrets()
	var registry extensionapi.Registry
	if *adapters != "" {
		if registry, err = extensionapi.Load(*adapters); err != nil {
			return err
		}
	}
	if *reviewers != "" {
		if err = reviewapi.LoadReviewers(*reviewers); err != nil {
			return err
		}
	}
	env := &projectapi.Env{Schedule: workspaceapi.Schedule, Extensions: registry, Dialogue: dialogue, Runner: &runnerapi.Runner{Extensions: registry, Secrets: secrets}}
	if *discover {
		if len(repos) > 1 || *demo {
			return errors.New("select one local repository")
		}
		root := "."
		if len(repos) == 1 {
			root = repos[0]
		}
		discovery, err := stackapi.Scan(context.Background(), root, false)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(discovery)
	}
	if *build {
		return runnerapi.BuildRunner()
	}
	if *otherFlag {
		fmt.Println(programName, openet.Version())
		return nil
	}
	if *doctor {
		fmt.Println("speech  built-in English voices")
		for _, name := range append(diagnosedTools(), speechapi.Tools()...) {
			path, err := exec.LookPath(name)
			if err != nil {
				path = pathMissing
			}
			fmt.Printf("%s  %s\n", name, path)
		}
		runnerapi.DiagnoseDocker()
		return nil
	}
	if flag.NArg() > 0 || *demo && len(repos) > 0 || *preview != "" && !*demo || *jobs < 1 || *jobs > maximumJobs {
		return errors.New("invalid options, see openet --help. Hosted preview requires --demo")
	}
	host := host127001
	if *preview != "" {
		host = host0000
	}
	listener, err := net.Listen(listenNetwork, fmt.Sprintf("%s:%d", host, *port))
	if err != nil {
		return err
	}
	defer listener.Close()
	currentServer := &server{env: env, host: listener.Addr().String(), downloads: *preview, sessions: map[string]*projectapi.Project{}, terminals: terminalapi.NewRegistry()}
	if !*demo {
		env.Runner.Sessions = currentServer.terminals
	}
	url := httpScheme + currentServer.host + "/"
	if !*demo {
		if len(repos) == 0 {
			repos = []string{"."}
		}
		if *dir == "" {
			home, failure := os.UserHomeDir()
			if failure != nil {
				return failure
			}
			*dir = filepath.Join(home, ".openet")
		}
		var ps []*projectapi.Project
		for _, path := range repos {
			otherProject, err := projectapi.OpenProject(env, path, *dir, *jobs)
			if err != nil {
				for _, nextProject := range ps {
					nextProject.Close()
				}
				return fmt.Errorf("%s: %w. Use --demo to explore without a project", path, err)
			}
			ps = append(ps, otherProject)
		}
		currentServer.project = projectapi.Connect(ps...)
		defer currentServer.project.CloseWorkspace()
		currentServer.token = shared.Nonce()
		url += "#" + currentServer.token
	}
	srv := &http.Server{Handler: currentServer.handler(), ReadHeaderTimeout: readHeaderTimeoutSeconds * time.Second, ReadTimeout: readTimeoutSeconds * time.Second, WriteTimeout: writeTimeoutSeconds * time.Second, IdleTimeout: idleTimeoutSeconds * time.Second, MaxHeaderBytes: maximumHeaderBytes}
	defer currentServer.terminals.Shutdown()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); srv.Close() }()
	fmt.Printf("Openet %s\n%s\nPress Ctrl+C to stop. Keep this link private.\n", openet.Version(), url)
	if !*noOpen && *preview == "" {
		go func() {
			if err := shared.OpenBrowser(url); err != nil {
				log.Print("Open the URL above in your browser.")
			}
		}()
	}
	if err = srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func diagnosedTools() []string {
	tools := []string{toolGit}
	for _, definition := range providerapi.All() {
		tools = append(tools, definition.Executable)
	}
	for _, definition := range environmentapi.All() {
		if definition.Executable != "" {
			tools = append(tools, definition.Executable)
		}
	}
	tools = append(tools, toolGh)
	for _, reviewer := range reviewapi.Reviewers() {
		if reviewer.Local != nil {
			tools = append(tools, reviewer.Local.Executable)
		}
	}
	return tools
}
