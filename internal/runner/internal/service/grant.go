package service

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type accessPlan struct{ hosts, servers, refs []string }

func planAccess(agent agentapi.Agent, secrets map[string]string) (accessPlan, error) {
	var plan accessPlan
	if !agent.MayGrant() {
		return plan, nil
	}
	seen := map[string]string{}
	for _, technology := range agent.Tools {
		for _, text := range technology.Domains {
			if !slices.Contains(plan.hosts, text) {
				plan.hosts = append(plan.hosts, text)
			}
		}
		for _, otherText := range technology.MCP {
			if !slices.Contains(plan.servers, otherText) {
				plan.servers = append(plan.servers, otherText)
			}
		}
		for _, ref := range technology.Credentials {
			service, key, _ := strings.Cut(ref, "=")
			if seen[service] == key {
				continue
			}
			if seen[service] != "" {
				return plan, fmt.Errorf("conflicting credential references for %s", service)
			}
			if secrets[key] == "" {
				return plan, fmt.Errorf("missing SBX credential reference %s", key)
			}
			seen[service] = key
			plan.refs = append(plan.refs, ref)
		}
	}
	return plan, nil
}

func (guest *guest) grant(plan accessPlan) error {
	if len(plan.hosts) > 0 {
		if _, err := guest.call(guest.ctx, toolSbx, flagNoInput, argumentPolicy, argumentAllow, argumentNetwork, flagSandbox, guest.name, strings.Join(plan.hosts, ",")); err != nil {
			return fmt.Errorf("SBX domain grant failed: %w", err)
		}
	}
	for _, ref := range plan.refs {
		service, key, _ := strings.Cut(ref, "=")
		cmd := exec.CommandContext(guest.ctx, toolSbx, flagNoInput, argumentSecret, argumentSet, flagSandbox, guest.name, service)
		cmd.Dir = guest.base
		cmd.Stdin = strings.NewReader(guest.secrets[key] + "\n")
		cmd.WaitDelay = waitDelaySeconds * time.Second
		shared.PrepareProcess(cmd)
		if cmd.Run() != nil {
			return fmt.Errorf("could not configure the sandbox credential for %s", service)
		}
	}
	return nil
}
