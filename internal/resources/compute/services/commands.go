package services

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	computeservices "github.com/gophercloud/gophercloud/v2/openstack/compute/v2/services"
)

func (r *Resource) show(ctx context.Context, id string) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.ComputeV2()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		pages, err := computeservices.List(
			client,
			computeservices.ListOpts{},
		).AllPages(ctx)
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("listing compute services: %w", err),
			}
		}

		items, err := computeservices.ExtractServices(pages)
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("extracting compute services: %w", err),
			}
		}

		for _, service := range items {
			if service.ID != id {
				continue
			}

			return resource.DetailsMsg{
				ID: service.ID,
				Content: struct {
					computeservices.Service
					ID        string `json:"id"`
					UpdatedAt any    `json:"updated_at"`
				}{
					Service:   service,
					ID:        service.ID,
					UpdatedAt: service.UpdatedAt,
				},
			}
		}

		return resource.DetailsMsg{
			Err: fmt.Errorf("compute service %q not found", id),
		}
	}
}
