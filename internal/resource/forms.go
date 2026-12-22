package resource

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

type FormFieldType string

const (
	FormFieldInput       FormFieldType = "input"
	FormFieldText        FormFieldType = "text"
	FormFieldSelect      FormFieldType = "select"
	FormFieldMultiSelect FormFieldType = "multiselect"
	FormFieldConfirm     FormFieldType = "confirm"
	FormFieldList        FormFieldType = "list"
	FormFieldHidden      FormFieldType = "hidden"
)

type FormValues map[string][]string

func (v FormValues) GetString(key string) string {
	if items := v[key]; len(items) > 0 {
		return items[0]
	}

	return ""
}

type FormOption struct {
	Label string
	Value string
}

type FormField struct {
	Key         string
	Title       string
	Description string
	Type        FormFieldType
	Values      []string
	Options     []FormOption
}

type Form struct {
	ID          string
	Title       string
	Description string
	Fields      []FormField
}

type FormSubmitter interface {
	Submit(ctx context.Context, formID string, values FormValues) tea.Cmd
}
