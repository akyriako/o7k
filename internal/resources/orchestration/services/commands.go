package services

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
)

func (r *Resource) show(ctx context.Context, id string) tea.Cmd {
	return func() tea.Msg {
		items, err := r.list(ctx)
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		for _, service := range items {
			if service.ID != id {
				continue
			}

			return resource.DetailsMsg{
				ID:      service.ID,
				Content: service,
			}
		}

		return resource.DetailsMsg{
			Err: fmt.Errorf("orchestration service %q not found", id),
		}
	}
}
