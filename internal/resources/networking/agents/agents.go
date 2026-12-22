package agents

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/openstack"
	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	networkagents "github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/agents"
)

type Resource struct {
	context *openstack.Context
}

func New(context *openstack.Context) *Resource {
	return &Resource{context: context}
}

func (r *Resource) Title() string {
	return "Network Agents"
}

func (r *Resource) Kind() string {
	return "networkagents"
}

func (r *Resource) Aliases() []string {
	return []string{
		"networkagent",
		"agents",
		"agent",
	}
}

func (r *Resource) Columns() []resource.Column {
	return []resource.Column{
		{Key: "id", Title: "ID", MinWidth: 40, Flex: 0},
		{Key: "agent_type", Title: "AGENT TYPE", MinWidth: 24, Flex: 1},
		{Key: "host", Title: "HOST", MinWidth: 24, Flex: 5},
		{Key: "zone", Title: "AZ", MinWidth: 10, Flex: 1},
		{Key: "status", Title: "STATUS", MinWidth: 10, Flex: 0},
		{Key: "state", Title: "STATE", MinWidth: 8, Flex: 0},
		{Key: "binary", Title: "BINARY", MinWidth: 24, Flex: 1},
	}
}

func (r *Resource) Commands() []resource.Command {
	return []resource.Command{
		{Key: "s", Description: "Show", Default: true},
	}
}

func (r *Resource) List(ctx context.Context) ([]resource.Row, error) {
	client, err := r.context.NetworkV2()
	if err != nil {
		return nil, err
	}

	pages, err := networkagents.List(
		client,
		networkagents.ListOpts{},
	).AllPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing network agents: %w", err)
	}

	items, err := networkagents.ExtractAgents(pages)
	if err != nil {
		return nil, fmt.Errorf("extracting network agents: %w", err)
	}

	rows := make([]resource.Row, 0, len(items))

	for _, agent := range items {
		status := "disabled"
		if agent.AdminStateUp {
			status = "enabled"
		}

		state := "down"
		if agent.Alive {
			state = "up"
		}

		rows = append(rows, resource.Row{
			ID: agent.ID,
			Fields: map[string]string{
				"id":         agent.ID,
				"agent_type": agent.AgentType,
				"host":       agent.Host,
				"zone":       agent.AvailabilityZone,
				"status":     status,
				"state":      state,
				"binary":     agent.Binary,
			},
		})
	}

	return rows, nil
}

func (r *Resource) Execute(ctx context.Context, command resource.Command, row resource.Row) tea.Cmd {
	switch command.Key {
	case "s":
		return r.show(ctx, row.ID)
	}

	return nil
}
