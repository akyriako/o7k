package pluginsdk

import (
	"context"

	pb "github.com/akyriako/o7k/pluginsdk/proto"
)

type grpcClient struct {
	client pb.PluginClient
}

func (c *grpcClient) Metadata() (Metadata, error) {
	response, err := c.client.GetMetadata(context.Background(), &pb.Empty{})
	if err != nil {
		return Metadata{}, err
	}

	return Metadata{
		Name:    response.Name,
		Version: response.Version,
		Color:   response.Color,
		URL:     response.Url,
	}, nil
}

func (c *grpcClient) Resources() ([]Resource, error) {
	response, err := c.client.GetResources(context.Background(), &pb.Empty{})
	if err != nil {
		return nil, err
	}

	resources := make([]Resource, 0, len(response.Resources))

	for _, resource := range response.Resources {
		resources = append(resources, &grpcResource{
			client:   c.client,
			resource: resource,
		})
	}

	return resources, nil
}

type grpcResource struct {
	client   pb.PluginClient
	resource *pb.Resource
}

var _ FormSubmitter = (*grpcResource)(nil)

func (r *grpcResource) Service() string {
	return r.resource.Service
}

func (r *grpcResource) Kind() string {
	return r.resource.Kind
}

func (r *grpcResource) Title() string {
	return r.resource.Title
}

func (r *grpcResource) Aliases() []string {
	return r.resource.Aliases
}

func (r *grpcResource) Columns() []Column {
	columns := make([]Column, 0, len(r.resource.Columns))

	for _, column := range r.resource.Columns {
		columns = append(columns, Column{
			Key:      column.Key,
			Title:    column.Title,
			MinWidth: int(column.MinWidth),
			Flex:     int(column.Flex),
		})
	}

	return columns
}

func (r *grpcResource) Commands() []Command {
	commands := make([]Command, 0, len(r.resource.Commands))

	for _, command := range r.resource.Commands {
		commands = append(commands, Command{
			Key:                  command.Key,
			Description:          command.Description,
			Default:              command.Default,
			StatusLabel:          command.StatusLabel,
			RowIndependent:       command.RowIndependent,
			RequiresConfirmation: command.RequiresConfirmation,
			ConfirmationMessage:  command.ConfirmationMessage,
		})
	}

	return commands
}

func (r *grpcResource) List(ctx context.Context) ([]Row, error) {
	response, err := r.client.List(ctx, &pb.ListRequest{
		Resource: r.Kind(),
		Scope:    Scope(ctx),
	})
	if err != nil {
		return nil, err
	}

	rows := make([]Row, 0, len(response.Rows))

	for _, row := range response.Rows {
		rows = append(rows, Row{
			ID:     row.Id,
			Fields: row.Fields,
		})
	}

	return rows, nil
}

func (r *grpcResource) Execute(ctx context.Context, command Command, row Row) (Result, error) {
	response, err := r.client.Execute(ctx, &pb.ExecuteRequest{
		Resource: r.Kind(),
		Command: &pb.Command{
			Key:                  command.Key,
			Description:          command.Description,
			Default:              command.Default,
			StatusLabel:          command.StatusLabel,
			RowIndependent:       command.RowIndependent,
			RequiresConfirmation: command.RequiresConfirmation,
			ConfirmationMessage:  command.ConfirmationMessage,
		},
		Row: &pb.Row{
			Id:     row.ID,
			Fields: row.Fields,
		},
		Scope: Scope(ctx),
	})
	if err != nil {
		return Result{}, err
	}

	return decodeResult(response.Result)
}

func (r *grpcResource) Submit(ctx context.Context, formID string, values FormValues) (Result, error) {
	pbValues := make(map[string]*pb.FormValue, len(values))

	for key, value := range values {
		pbValues[key] = &pb.FormValue{
			Values: value,
		}
	}

	response, err := r.client.Submit(ctx, &pb.SubmitRequest{
		Resource: r.Kind(),
		FormId:   formID,
		Values:   pbValues,
		Scope:    Scope(ctx),
	})
	if err != nil {
		return Result{}, err
	}

	return decodeResult(response.Result)
}
