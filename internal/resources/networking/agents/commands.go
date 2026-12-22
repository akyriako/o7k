package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	networkagents "github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/agents"
)

func (r *Resource) show(ctx context.Context, id string) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.NetworkV2()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		agent, err := networkagents.Get(
			ctx,
			client,
			id,
		).Extract()
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("getting network agent %q: %w", id, err),
			}
		}

		return resource.DetailsMsg{
			ID: agent.ID,
			Content: struct {
				networkagents.Agent
				CreatedAt          time.Time `json:"created_at"`
				StartedAt          time.Time `json:"started_at"`
				HeartbeatTimestamp time.Time `json:"heartbeat_timestamp"`
			}{
				Agent:              *agent,
				CreatedAt:          agent.CreatedAt,
				StartedAt:          agent.StartedAt,
				HeartbeatTimestamp: agent.HeartbeatTimestamp,
			},
		}
	}
}
