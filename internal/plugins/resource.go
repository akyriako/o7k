package plugins

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/akyriako/o7k/internal/resource"
	"github.com/akyriako/o7k/pluginsdk"
	tea "github.com/charmbracelet/bubbletea"
)

type pluginResource struct {
	resource pluginsdk.Resource
	metadata pluginsdk.Metadata
}

var _ resource.FormSubmitter = (*pluginResource)(nil)

func newResource(r pluginsdk.Resource, metadata pluginsdk.Metadata) resource.Resource {
	return &pluginResource{resource: r, metadata: metadata}
}

func (r *pluginResource) Kind() string {
	return r.resource.Kind()
}

func (r *pluginResource) Title() string {
	return r.resource.Title()
}

func (r *pluginResource) Aliases() []string {
	return r.resource.Aliases()
}

func (r *pluginResource) Columns() []resource.Column {
	columns := r.resource.Columns()
	result := make([]resource.Column, 0, len(columns))

	for _, column := range columns {
		result = append(result, resource.Column{
			Key:      column.Key,
			Title:    column.Title,
			MinWidth: column.MinWidth,
			Flex:     column.Flex,
		})
	}

	return result
}

func (r *pluginResource) Color() string {
	return r.metadata.Color
}

func (r *pluginResource) Commands() []resource.Command {
	commands := r.resource.Commands()
	result := make([]resource.Command, 0, len(commands))

	for _, command := range commands {
		result = append(result, resource.Command{
			Key:                  command.Key,
			Description:          command.Description,
			Default:              command.Default,
			StatusLabel:          command.StatusLabel,
			RowIndependent:       command.RowIndependent,
			RequiresConfirmation: command.RequiresConfirmation,
			ConfirmationMessage:  command.ConfirmationMessage,
		})
	}

	return result
}

func (r *pluginResource) List(ctx context.Context) ([]resource.Row, error) {
	ctx = pluginsdk.WithScope(ctx, resource.Scope(ctx))

	rows, err := r.resource.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]resource.Row, 0, len(rows))

	for _, row := range rows {
		result = append(result, resource.Row{
			ID:     row.ID,
			Fields: row.Fields,
		})
	}

	return result, nil
}

func (r *pluginResource) Execute(ctx context.Context, command resource.Command, row resource.Row) tea.Cmd {
	return func() tea.Msg {
		result, err := r.resource.Execute(ctx, pluginsdk.Command{
			Key:                  command.Key,
			Description:          command.Description,
			Default:              command.Default,
			StatusLabel:          command.StatusLabel,
			RowIndependent:       command.RowIndependent,
			RequiresConfirmation: command.RequiresConfirmation,
			ConfirmationMessage:  command.ConfirmationMessage,
		}, pluginsdk.Row{
			ID:     row.ID,
			Fields: row.Fields,
		})
		if err != nil {
			return resource.DetailsMsg{Err: err}
		}

		return resultToMsg(result)
	}
}

func resultToMsg(result pluginsdk.Result) tea.Msg {
	if result.Details != nil {
		var content any

		if err := json.Unmarshal(result.Details.Content, &content); err != nil {
			return resource.DetailsMsg{
				Err: fmt.Errorf("decoding plugin details: %w", err),
			}
		}

		return resource.DetailsMsg{
			ID:      result.Details.ID,
			Content: content,
		}
	}

	if result.Navigate != nil {
		if len(result.Navigate.Scope) > 0 {
			return resource.NavigateScopedMsg{
				Resource: result.Navigate.Resource,
				Scope:    result.Navigate.Scope,
			}
		}

		if result.Navigate.Field != "" {
			return resource.NavigateFilteredMsg{
				Resource: result.Navigate.Resource,
				Field:    result.Navigate.Field,
				Value:    result.Navigate.Value,
			}
		}

		return resource.NavigateMsg{
			Resource: result.Navigate.Resource,
			ID:       result.Navigate.ID,
		}
	}

	if result.Terminal != nil {
		return resource.LaunchTerminalMsg{
			Command: result.Terminal.Command,
			Args:    result.Terminal.Args,
		}
	}

	if result.Form != nil {
		return resource.FormMsg{
			Form: convertForm(result.Form),
		}
	}

	if result.RefreshOnComplete {
		return resource.CommandCompletedMsg{
			RefreshOnCompletion: true,
		}
	}

	return nil
}

func convertForm(form *pluginsdk.Form) resource.Form {
	fields := make([]resource.FormField, 0, len(form.Fields))

	for _, field := range form.Fields {
		options := make([]resource.FormOption, 0, len(field.Options))

		for _, option := range field.Options {
			options = append(options, resource.FormOption{
				Label: option.Label,
				Value: option.Value,
			})
		}

		fields = append(fields, resource.FormField{
			Key:         field.Key,
			Title:       field.Title,
			Description: field.Description,
			Type:        resource.FormFieldType(field.Type),
			Values:      field.Values,
			Options:     options,
		})
	}

	return resource.Form{
		ID:          form.ID,
		Title:       form.Title,
		Description: form.Description,
		Fields:      fields,
	}
}

func (r *pluginResource) Submit(ctx context.Context, formID string, values resource.FormValues) tea.Cmd {
	return func() tea.Msg {
		submitter, ok := r.resource.(pluginsdk.FormSubmitter)
		if !ok {
			return resource.ErrorMsg{
				Err: fmt.Errorf(
					"resource %q does not support form submission",
					r.Kind(),
				),
			}
		}

		result, err := submitter.Submit(
			ctx,
			formID,
			pluginsdk.FormValues(values),
		)
		if err != nil {
			return resource.ErrorMsg{Err: err}
		}

		return resultToMsg(result)
	}
}

func ResourceColor(r resource.Resource) string {
	if r, ok := r.(*pluginResource); ok {
		return r.metadata.Color
	}

	return ""
}
