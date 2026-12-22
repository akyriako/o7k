package services

import (
	"context"
	"fmt"
	"time"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	volumeservices "github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/services"
)

func (r *Resource) show(ctx context.Context, id string) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.BlockStorageV3()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		pages, err := volumeservices.List(
			client,
			volumeservices.ListOpts{},
		).AllPages(ctx)
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("listing volume services: %w", err),
			}
		}

		items, err := volumeservices.ExtractServices(pages)
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("extracting volume services: %w", err),
			}
		}

		for _, service := range items {
			if serviceID(service) != id {
				continue
			}

			return resource.DetailsMsg{
				ID: id,
				Content: struct {
					volumeservices.Service
					UpdatedAt time.Time `json:"updated_at"`
				}{
					Service:   service,
					UpdatedAt: service.UpdatedAt,
				},
			}
		}

		return resource.DetailsMsg{
			Err: fmt.Errorf("volume service %q not found", id),
		}
	}
}
