package services

import (
	"context"
	"fmt"
	"time"

	"github.com/akyriako/o7k/internal/openstack"
	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	computeservices "github.com/gophercloud/gophercloud/v2/openstack/compute/v2/services"
)

type Resource struct {
	context *openstack.Context
}

func New(context *openstack.Context) *Resource {
	return &Resource{context: context}
}

func (r *Resource) Title() string {
	return "Compute Services"
}

func (r *Resource) Kind() string {
	return "computeservices"
}

func (r *Resource) Aliases() []string {
	return []string{
		"computeservice",
		"cs",
	}
}

func (r *Resource) Columns() []resource.Column {
	return []resource.Column{
		{Key: "id", Title: "ID", MinWidth: 8, Flex: 1},
		{Key: "binary", Title: "BINARY", MinWidth: 20, Flex: 1},
		{Key: "host", Title: "HOST", MinWidth: 24, Flex: 5},
		{Key: "zone", Title: "AZ", MinWidth: 10, Flex: 1},
		{Key: "status", Title: "STATUS", MinWidth: 10, Flex: 0},
		{Key: "state", Title: "STATE", MinWidth: 8, Flex: 0},
		{Key: "updated_at", Title: "UPDATED AT", MinWidth: 25, Flex: 0},
	}
}

func (r *Resource) Commands() []resource.Command {
	return []resource.Command{
		{Key: "s", Description: "Show", Default: true},
	}
}

func (r *Resource) List(ctx context.Context) ([]resource.Row, error) {
	client, err := r.context.ComputeV2()
	if err != nil {
		return nil, err
	}

	pages, err := computeservices.List(
		client,
		computeservices.ListOpts{},
	).AllPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing compute services: %w", err)
	}

	items, err := computeservices.ExtractServices(pages)
	if err != nil {
		return nil, fmt.Errorf("extracting compute services: %w", err)
	}

	rows := make([]resource.Row, 0, len(items))

	for _, service := range items {
		updatedAt := ""
		if !service.UpdatedAt.IsZero() {
			updatedAt = service.UpdatedAt.Format(time.RFC3339)
		}

		rows = append(rows, resource.Row{
			ID: service.ID,
			Fields: map[string]string{
				"id":         service.ID,
				"binary":     service.Binary,
				"host":       service.Host,
				"zone":       service.Zone,
				"status":     service.Status,
				"state":      service.State,
				"updated_at": updatedAt,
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
