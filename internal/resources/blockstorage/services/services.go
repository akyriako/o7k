package services

import (
	"context"
	"fmt"
	"time"

	"github.com/akyriako/o7k/internal/openstack"
	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	volumeservices "github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/services"
)

type Resource struct {
	context *openstack.Context
}

func New(context *openstack.Context) *Resource {
	return &Resource{context: context}
}

func (r *Resource) Title() string {
	return "Block Storage Services"
}

func (r *Resource) Kind() string {
	return "volumeservices"
}

func (r *Resource) Aliases() []string {
	return []string{
		"volumeservice",
		"vs",
	}
}

func (r *Resource) Columns() []resource.Column {
	return []resource.Column{
		{Key: "binary", Title: "BINARY", MinWidth: 20, Flex: 1},
		{Key: "host", Title: "HOST", MinWidth: 32, Flex: 5},
		{Key: "zone", Title: "AZ", MinWidth: 10, Flex: 1},
		{Key: "status", Title: "STATUS", MinWidth: 12, Flex: 0},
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
	client, err := r.context.BlockStorageV3()
	if err != nil {
		return nil, err
	}

	pages, err := volumeservices.List(
		client,
		volumeservices.ListOpts{},
	).AllPages(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing volume services: %w", err)
	}

	items, err := volumeservices.ExtractServices(pages)
	if err != nil {
		return nil, fmt.Errorf("extracting volume services: %w", err)
	}

	rows := make([]resource.Row, 0, len(items))

	for _, service := range items {
		updatedAt := ""
		if !service.UpdatedAt.IsZero() {
			updatedAt = service.UpdatedAt.Format(time.RFC3339)
		}

		rows = append(rows, resource.Row{
			ID: serviceID(service),
			Fields: map[string]string{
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

func serviceID(service volumeservices.Service) string {
	return service.Binary + "@" + service.Host
}

func (r *Resource) Execute(ctx context.Context, command resource.Command, row resource.Row) tea.Cmd {
	switch command.Key {
	case "s":
		return r.show(ctx, row.ID)
	}

	return nil
}
