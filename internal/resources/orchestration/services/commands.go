package services

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
)

func (r *Resource) show(id string) tea.Cmd {
	return func() tea.Msg {
		items, err := r.list(context.Background())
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
