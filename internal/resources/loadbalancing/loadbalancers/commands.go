package loadbalancers

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gophercloud/gophercloud/v2/openstack/loadbalancer/v2/loadbalancers"
)

func (r *Resource) show(ctx context.Context, row resource.Row) tea.Cmd {
	return func() tea.Msg {
		client, err := r.context.LoadBalancerV2()
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		loadbalancer, err := loadbalancers.Get(
			ctx,
			client,
			row.ID,
		).Extract()
		if err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("getting load balancer %q: %w", row.ID, err),
			}
		}

		return resource.DetailsMsg{
			ID:      loadbalancer.ID,
			Content: loadbalancer,
		}
	}
}

func (r *Resource) listeners(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		return resource.NavigateScopedMsg{
			Resource: "listeners",
			Scope: map[string]string{
				"loadbalancer_id": row.ID,
			},
		}
	}
}

func (r *Resource) pools(row resource.Row) tea.Cmd {
	return func() tea.Msg {
		return resource.NavigateScopedMsg{
			Resource: "pools",
			Scope: map[string]string{
				"loadbalancer_id": row.ID,
			},
		}
	}
}

func (r *Resource) network(row resource.Row) tea.Cmd {
	networkID := row.Fields["vip_network_id"]

	return func() tea.Msg {
		return resource.NavigateFilteredMsg{
			Resource: "networks",
			Field:    "id",
			Value:    networkID,
		}
	}
}

func (r *Resource) subnet(row resource.Row) tea.Cmd {
	subnetID := row.Fields["vip_subnet_id"]

	return func() tea.Msg {
		return resource.NavigateFilteredMsg{
			Resource: "subnets",
			Field:    "id",
			Value:    subnetID,
		}
	}
}
