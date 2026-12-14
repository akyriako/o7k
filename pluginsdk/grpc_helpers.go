package pluginsdk

import (
	"fmt"

	pb "github.com/akyriako/o7k/pluginsdk/proto"
)

func encodeResult(result Result) (*pb.Result, error) {
	if err := result.isValid(); err != nil {
		return nil, fmt.Errorf("invalid result: %w", err)
	}

	response := &pb.Result{
		RefreshOnComplete: result.RefreshOnComplete,
	}

	if result.Details != nil {
		response.Details = &pb.Details{
			Id:      result.Details.ID,
			Content: result.Details.Content,
		}
	}

	if result.Navigate != nil {
		response.Navigate = &pb.Navigate{
			Resource: result.Navigate.Resource,
			Id:       result.Navigate.ID,
			Field:    result.Navigate.Field,
			Value:    result.Navigate.Value,
			Scope:    result.Navigate.Scope,
		}
	}

	if result.Terminal != nil {
		response.Terminal = &pb.Terminal{
			Command: result.Terminal.Command,
			Args:    result.Terminal.Args,
		}
	}

	if result.Form != nil {
		response.Form = encodeForm(result.Form)
	}

	return response, nil
}

func encodeForm(form *Form) *pb.Form {
	fields := make([]*pb.FormField, 0, len(form.Fields))

	for _, field := range form.Fields {
		options := make([]*pb.FormOption, 0, len(field.Options))

		for _, option := range field.Options {
			options = append(options, &pb.FormOption{
				Label: option.Label,
				Value: option.Value,
			})
		}

		fields = append(fields, &pb.FormField{
			Key:         field.Key,
			Title:       field.Title,
			Description: field.Description,
			Type:        string(field.Type),
			Values:      field.Values,
			Options:     options,
		})
	}

	return &pb.Form{
		Id:          form.ID,
		Title:       form.Title,
		Description: form.Description,
		Fields:      fields,
	}
}

func decodeResult(response *pb.Result) (Result, error) {
	if response == nil {
		return Result{}, nil
	}

	result := Result{
		RefreshOnComplete: response.RefreshOnComplete,
	}

	if response.Details != nil {
		result.Details = &Details{
			ID:      response.Details.Id,
			Content: response.Details.Content,
		}
	}

	if response.Navigate != nil {
		result.Navigate = &Navigate{
			Resource: response.Navigate.Resource,
			ID:       response.Navigate.Id,
			Field:    response.Navigate.Field,
			Value:    response.Navigate.Value,
			Scope:    response.Navigate.Scope,
		}
	}

	if response.Terminal != nil {
		result.Terminal = &Terminal{
			Command: response.Terminal.Command,
			Args:    response.Terminal.Args,
		}
	}

	if response.Form != nil {
		result.Form = decodeForm(response.Form)
	}

	if err := result.isValid(); err != nil {
		return Result{}, err
	}

	return result, nil
}

func decodeForm(form *pb.Form) *Form {
	fields := make([]FormField, 0, len(form.Fields))

	for _, field := range form.Fields {
		options := make([]FormOption, 0, len(field.Options))

		for _, option := range field.Options {
			options = append(options, FormOption{
				Label: option.Label,
				Value: option.Value,
			})
		}

		fields = append(fields, FormField{
			Key:         field.Key,
			Title:       field.Title,
			Description: field.Description,
			Type:        FormFieldType(field.Type),
			Values:      field.Values,
			Options:     options,
		})
	}

	return &Form{
		ID:          form.Id,
		Title:       form.Title,
		Description: form.Description,
		Fields:      fields,
	}
}
