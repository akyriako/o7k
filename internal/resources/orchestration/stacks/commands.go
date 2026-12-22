package stacks

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/dc9-dev/promptveil"
	"github.com/gophercloud/gophercloud/v2/openstack/orchestration/v1/stackresources"
	orchestrationstacks "github.com/gophercloud/gophercloud/v2/openstack/orchestration/v1/stacks"
)

func (r *Resource) show(ctx context.Context, row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.OrchestrationV1()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		stack, err := orchestrationstacks.Get(
			ctx,
			client,
			row.Fields["name"],
			row.ID,
		).Extract()
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("getting stack %q: %w", row.ID, err),
			}
		}

		return resource.DetailsMsg{
			ID:      stack.ID,
			Content: stack,
		}
	}
}

func (r *Resource) resources(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		return resource.NavigateScopedMsg{
			Resource: "stack-resources",
			Scope: map[string]string{
				"stack_name": row.Fields["name"],
				"stack_id":   row.ID,
			},
		}
	}
}

func (r *Resource) events(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		return resource.NavigateScopedMsg{
			Resource: "stack-events",
			Scope: map[string]string{
				"stack_name": row.Fields["name"],
				"stack_id":   row.ID,
			},
		}
	}
}

func (r *Resource) deployments(ctx context.Context, row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.OrchestrationV1()
		if err != nil {
			return resource.ErrorMsg{Err: err}
		}

		pages, err := stackresources.List(client, row.Fields["name"], row.ID, &stackresources.ListOpts{Depth: 99}).AllPages(ctx)
		if err != nil {
			return resource.ErrorMsg{Err: fmt.Errorf("listing stack resources: %w", err)}
		}

		items, err := stackresources.ExtractResources(pages)
		if err != nil {
			return resource.ErrorMsg{Err: fmt.Errorf("extracting stack resources: %w", err)}
		}

		ids := make([]string, 0)
		for _, item := range items {
			if item.Type == "OS::Heat::SoftwareDeployment" && item.PhysicalID != "" {
				ids = append(ids, item.PhysicalID)
			}
		}

		return resource.NavigateFilteredMultiMsg{
			Resource: "software-deployments",
			Field:    "id",
			Values:   ids,
		}
	}
}

func (r *Resource) environment(ctx context.Context, row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.OrchestrationV1()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		var environment map[string]any
		_, err = client.Get(ctx, client.ServiceURL("stacks", row.Fields["name"], row.ID, "environment"), &environment, nil)
		if err != nil {
			return resource.DetailsMsg{Err: fmt.Errorf("getting stack environment %q: %w", row.ID, err)}
		}

		content, err := json.MarshalIndent(environment, "", "  ")
		if err != nil {
			return resource.DetailsMsg{Err: fmt.Errorf("marshalling stack environment %q: %w", row.ID, err)}
		}

		redacted := promptveil.Redact(string(content))
		return resource.DetailsMsg{
			ID:      row.ID,
			Content: redacted.Text,
		}
	}
}
