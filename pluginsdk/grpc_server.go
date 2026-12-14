package pluginsdk

import (
	"context"
	"fmt"

	pb "github.com/akyriako/o7k/pluginsdk/proto"
	hplugin "github.com/hashicorp/go-plugin"
)

type grpcServer struct {
	pb.UnimplementedPluginServer

	impl   Plugin
	broker *hplugin.GRPCBroker
}

func (s *grpcServer) Initialize(ctx context.Context, request *pb.InitializeRequest) (*pb.Empty, error) {
	conn, err := s.broker.Dial(request.HostBrokerId)
	if err != nil {
		return nil, fmt.Errorf("dialing host: %w", err)
	}

	s.impl.SetHost(&grpcHostClient{
		client: pb.NewHostClient(conn),
	})

	return &pb.Empty{}, nil
}

func (s *grpcServer) GetMetadata(context.Context, *pb.Empty) (*pb.Metadata, error) {
	metadata := s.impl.Metadata()

	return &pb.Metadata{
		Name:    metadata.Name,
		Version: metadata.Version,
		Color:   metadata.Color,
		Url:     metadata.URL,
	}, nil
}

func (s *grpcServer) GetResources(context.Context, *pb.Empty) (*pb.Resources, error) {
	resources := s.impl.Resources()
	result := make([]*pb.Resource, 0, len(resources))

	for _, resource := range resources {
		columns := resource.Columns()
		pbColumns := make([]*pb.Column, 0, len(columns))

		for _, column := range columns {
			pbColumns = append(pbColumns, &pb.Column{
				Key:      column.Key,
				Title:    column.Title,
				MinWidth: int32(column.MinWidth),
				Flex:     int32(column.Flex),
			})
		}

		commands := resource.Commands()
		pbCommands := make([]*pb.Command, 0, len(commands))

		for _, command := range commands {
			pbCommands = append(pbCommands, &pb.Command{
				Key:                  command.Key,
				Description:          command.Description,
				Default:              command.Default,
				StatusLabel:          command.StatusLabel,
				RowIndependent:       command.RowIndependent,
				RequiresConfirmation: command.RequiresConfirmation,
				ConfirmationMessage:  command.ConfirmationMessage,
			})
		}

		result = append(result, &pb.Resource{
			Service:  resource.Service(),
			Kind:     resource.Kind(),
			Title:    resource.Title(),
			Aliases:  resource.Aliases(),
			Columns:  pbColumns,
			Commands: pbCommands,
		})
	}

	return &pb.Resources{Resources: result}, nil
}

func (s *grpcServer) resource(kind string) (Resource, error) {
	for _, resource := range s.impl.Resources() {
		if resource.Kind() == kind {
			return resource, nil
		}
	}

	return nil, fmt.Errorf("resource %q not found", kind)
}

func (s *grpcServer) List(ctx context.Context, request *pb.ListRequest) (*pb.ListResponse, error) {
	resource, err := s.resource(request.Resource)
	if err != nil {
		return nil, err
	}

	ctx = WithScope(ctx, request.Scope)

	rows, err := resource.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.Row, 0, len(rows))

	for _, row := range rows {
		result = append(result, &pb.Row{
			Id:     row.ID,
			Fields: row.Fields,
		})
	}

	return &pb.ListResponse{Rows: result}, nil
}

func (s *grpcServer) Execute(ctx context.Context, request *pb.ExecuteRequest) (*pb.ExecuteResponse, error) {
	if request.Command == nil {
		return nil, fmt.Errorf("command is required")
	}

	if request.Row == nil {
		return nil, fmt.Errorf("row is required")
	}

	resource, err := s.resource(request.Resource)
	if err != nil {
		return nil, err
	}

	ctx = WithScope(ctx, request.Scope)

	result, err := resource.Execute(ctx, Command{
		Key:                  request.Command.Key,
		Description:          request.Command.Description,
		Default:              request.Command.Default,
		StatusLabel:          request.Command.StatusLabel,
		RowIndependent:       request.Command.RowIndependent,
		RequiresConfirmation: request.Command.RequiresConfirmation,
		ConfirmationMessage:  request.Command.ConfirmationMessage,
	}, Row{
		ID:     request.Row.Id,
		Fields: request.Row.Fields,
	})
	if err != nil {
		return nil, err
	}

	response, err := encodeResult(result)
	if err != nil {
		return nil, err
	}

	return &pb.ExecuteResponse{Result: response}, nil
}

func (s *grpcServer) Submit(ctx context.Context, request *pb.SubmitRequest) (*pb.SubmitResponse, error) {
	if request.FormId == "" {
		return nil, fmt.Errorf("form ID is required")
	}

	resource, err := s.resource(request.Resource)
	if err != nil {
		return nil, err
	}

	submitter, ok := resource.(FormSubmitter)
	if !ok {
		return nil, fmt.Errorf(
			"resource %q does not support form submission",
			request.Resource,
		)
	}

	ctx = WithScope(ctx, request.Scope)

	values := make(FormValues, len(request.Values))

	for key, value := range request.Values {
		values[key] = value.GetValues()
	}

	result, err := submitter.Submit(ctx, request.FormId, values)
	if err != nil {
		return nil, err
	}

	response, err := encodeResult(result)
	if err != nil {
		return nil, err
	}

	return &pb.SubmitResponse{Result: response}, nil
}
