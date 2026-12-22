package services

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/internal/openstack"
	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
)

type Service struct {
	ID             string  `json:"id"`
	EngineID       string  `json:"engine_id"`
	Binary         string  `json:"binary"`
	Host           string  `json:"host"`
	Hostname       string  `json:"hostname"`
	Topic          string  `json:"topic"`
	Status         string  `json:"status"`
	ReportInterval int     `json:"report_interval"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	DeletedAt      *string `json:"deleted_at"`
}

type Resource struct {
	context *openstack.Context
}

func New(context *openstack.Context) *Resource {
	return &Resource{context: context}
}

func (r *Resource) Title() string {
	return "Orchestration Services"
}

func (r *Resource) Kind() string {
	return "orchestrationservices"
}

func (r *Resource) Aliases() []string {
	return []string{
		"orchestrationservice",
		"os",
	}
}

func (r *Resource) Columns() []resource.Column {
	return []resource.Column{
		{Key: "engine_id", Title: "ENGINE ID", MinWidth: 40, Flex: 0},
		{Key: "binary", Title: "BINARY", MinWidth: 20, Flex: 1},
		{Key: "host", Title: "HOST", MinWidth: 24, Flex: 5},
		{Key: "hostname", Title: "HOSTNAME", MinWidth: 24, Flex: 1},
		{Key: "topic", Title: "TOPIC", MinWidth: 16, Flex: 1},
		{Key: "status", Title: "STATUS", MinWidth: 10, Flex: 0},
		{Key: "updated_at", Title: "UPDATED AT", MinWidth: 26, Flex: 0},
	}
}

func (r *Resource) Commands() []resource.Command {
	return []resource.Command{
		{Key: "s", Description: "Show", Default: true},
	}
}

func (r *Resource) list(ctx context.Context) ([]Service, error) {
	client, err := r.context.OrchestrationV1()
	if err != nil {
		return nil, err
	}

	var response struct {
		Services []Service `json:"services"`
	}

	_, err = client.Get(
		ctx,
		client.ServiceURL("services"),
		&response,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("listing orchestration services: %w", err)
	}

	return response.Services, nil
}

func (r *Resource) List(ctx context.Context) ([]resource.Row, error) {
	items, err := r.list(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]resource.Row, 0, len(items))

	for _, service := range items {
		rows = append(rows, resource.Row{
			ID: service.ID,
			Fields: map[string]string{
				"engine_id":  service.EngineID,
				"binary":     service.Binary,
				"host":       service.Host,
				"hostname":   service.Hostname,
				"topic":      service.Topic,
				"status":     service.Status,
				"updated_at": service.UpdatedAt,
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
