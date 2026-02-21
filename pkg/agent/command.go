package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/sipeed/picoclaw/pkg/bus"
)

// handleCommand checks for commands starting with / and executes them.
func (al *AgentLoop) handleCommand(ctx context.Context, msg bus.InboundMessage) (string, bool) {
	content := strings.TrimSpace(msg.Content)
	if !strings.HasPrefix(content, "/") {
		return "", false
	}

	parts := strings.Fields(content)
	if len(parts) == 0 {
		return "", false
	}

	cmd := parts[0]
	args := parts[1:]

	switch cmd {
	case "/show":
		return al.handleShowCommand(args, msg)
	case "/list":
		return al.handleListCommand(args)
	case "/switch":
		return al.handleSwitchCommand(args)
	}

	return "", false
}

func (al *AgentLoop) handleShowCommand(args []string, msg bus.InboundMessage) (string, bool) {
	if len(args) < 1 {
		return "Usage: /show [model|channel|agents]", true
	}
	switch args[0] {
	case "model":
		defaultAgent := al.registry.GetDefaultAgent()
		if defaultAgent == nil {
			return "No default agent configured", true
		}
		return fmt.Sprintf("Current model: %s", defaultAgent.Model), true
	case "channel":
		return fmt.Sprintf("Current channel: %s", msg.Channel), true
	case "agents":
		agentIDs := al.registry.ListAgentIDs()
		return fmt.Sprintf("Registered agents: %s", strings.Join(agentIDs, ", ")), true
	default:
		return fmt.Sprintf("Unknown show target: %s", args[0]), true
	}
}

func (al *AgentLoop) handleListCommand(args []string) (string, bool) {
	if len(args) < 1 {
		return "Usage: /list [models|channels|agents]", true
	}
	switch args[0] {
	case "models":
		return "Available models: configured in config.json per agent", true
	case "channels":
		if al.channelManager == nil {
			return "Channel manager not initialized", true
		}
		channels := al.channelManager.GetEnabledChannels()
		if len(channels) == 0 {
			return "No channels enabled", true
		}
		return fmt.Sprintf("Enabled channels: %s", strings.Join(channels, ", ")), true
	case "agents":
		agentIDs := al.registry.ListAgentIDs()
		return fmt.Sprintf("Registered agents: %s", strings.Join(agentIDs, ", ")), true
	default:
		return fmt.Sprintf("Unknown list target: %s", args[0]), true
	}
}

func (al *AgentLoop) handleSwitchCommand(args []string) (string, bool) {
	if len(args) < 3 || args[1] != "to" {
		return "Usage: /switch [model|channel] to <name>", true
	}
	target := args[0]
	value := args[2]

	switch target {
	case "model":
		defaultAgent := al.registry.GetDefaultAgent()
		if defaultAgent == nil {
			return "No default agent configured", true
		}
		oldModel := defaultAgent.Model
		defaultAgent.Model = value
		return fmt.Sprintf("Switched model from %s to %s", oldModel, value), true
	case "channel":
		if al.channelManager == nil {
			return "Channel manager not initialized", true
		}
		if _, exists := al.channelManager.GetChannel(value); !exists && value != "cli" {
			return fmt.Sprintf("Channel '%s' not found or not enabled", value), true
		}
		return fmt.Sprintf("Switched target channel to %s", value), true
	default:
		return fmt.Sprintf("Unknown switch target: %s", target), true
	}
}
