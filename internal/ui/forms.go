package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/akyriako/o7k/internal/config"
	"github.com/akyriako/o7k/internal/resource"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func buildForm(definition resource.Form, skin config.Skin) (
	*huh.Form, *huh.Group, []huh.Field, error,
) {
	fields := make([]huh.Field, 0, len(definition.Fields)+1)

	for _, field := range definition.Fields {
		switch field.Type {
		case resource.FormFieldInput:
			fields = append(fields, huh.NewInput().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Value(formStringValue(field.Values)))

		case resource.FormFieldText:
			fields = append(fields, huh.NewText().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Value(formStringValue(field.Values)))

		case resource.FormFieldList:
			value := strings.Join(field.Values, "\n")

			fields = append(fields, huh.NewText().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Value(&value))

		case resource.FormFieldSelect:
			fields = append(fields, huh.NewSelect[string]().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Options(formOptions(field.Options)...).
				Value(formStringValue(field.Values)))

		case resource.FormFieldMultiSelect:
			values := append([]string(nil), field.Values...)

			fields = append(fields, huh.NewMultiSelect[string]().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Options(formOptions(field.Options)...).
				Value(&values))

		case resource.FormFieldConfirm:
			value := false

			if len(field.Values) > 0 {
				value, _ = strconv.ParseBool(field.Values[0])
			}

			fields = append(fields, huh.NewConfirm().
				Key(field.Key).
				Title(field.Title).
				Description(field.Description).
				Value(&value))

		case resource.FormFieldHidden:
			continue

		default:
			return nil, nil, nil, fmt.Errorf(
				"unsupported form field type %q", field.Type,
			)
		}
	}

	if len(fields) == 0 {
		return nil, nil, nil, fmt.Errorf(
			"form %q has no fields", definition.ID,
		)
	}

	confirmed := true

	fields = append(fields, huh.NewConfirm().
		Key("__submit").
		Title("Submit form?").
		Affirmative("Submit").
		Negative("Cancel").
		Value(&confirmed))

	group := huh.NewGroup(fields...)

	form := huh.NewForm(group).
		WithTheme(formTheme(skin)).
		WithShowHelp(true)

	return form, group, fields, nil
}

func collectFormValues(
	form *huh.Form,
	definition resource.Form,
) resource.FormValues {
	values := make(resource.FormValues, len(definition.Fields))

	for _, field := range definition.Fields {
		switch field.Type {
		case resource.FormFieldInput,
			resource.FormFieldText,
			resource.FormFieldSelect:

			value := form.GetString(field.Key)
			if value == "" {
				values[field.Key] = []string{}
			} else {
				values[field.Key] = []string{value}
			}

		case resource.FormFieldList:
			items := make([]string, 0)

			for _, line := range strings.Split(
				form.GetString(field.Key), "\n",
			) {
				if line != "" {
					items = append(items, line)
				}
			}

			values[field.Key] = items

		case resource.FormFieldMultiSelect:
			selected, _ := form.Get(field.Key).([]string)
			values[field.Key] = append([]string{}, selected...)

		case resource.FormFieldConfirm:
			values[field.Key] = []string{
				strconv.FormatBool(form.GetBool(field.Key)),
			}

		case resource.FormFieldHidden:
			values[field.Key] = append([]string{}, field.Values...)
		}
	}

	return values
}

func formStringValue(values []string) *string {
	value := ""

	if len(values) > 0 {
		value = values[0]
	}

	return &value
}

func formOptions(options []resource.FormOption) []huh.Option[string] {
	result := make([]huh.Option[string], 0, len(options))

	for _, option := range options {
		result = append(result, huh.NewOption(
			option.Label,
			option.Value,
		))
	}

	return result
}

func (m *Model) closeForm() {
	m.formMode = false
	m.form = nil
	m.formGroup = nil
	m.formFields = nil
	m.formDefinition = resource.Form{}
	m.formSubmitter = nil
	m.pendingCommand = nil
}

func (m Model) formWidth() int {
	if m.pendingCommand != nil {
		return max(min(50, m.width-8), 1)
	}

	return max(min(70, m.width-8), 1)
}

func (m Model) formHeight() int {
	tableHeight := lipgloss.Height(m.renderTable())
	tableTop := lipgloss.Height(m.renderHeader()+"\n\n") - 1
	tableBottom := tableTop + tableHeight - 1

	const borderClearance = 3

	maxModalHeight := min(
		m.height-2*(tableTop+1+borderClearance),
		2*(tableBottom-borderClearance)-m.height,
	)

	modalOverhead := lipgloss.Height(
		formModalStyle.
			Width(m.formWidth()).
			Render(m.renderFormHeading()+"\n\n "),
	) - 1

	maxHeight := max(maxModalHeight-modalOverhead, 1)

	if m.formGroup == nil {
		return maxHeight
	}

	height := lipgloss.Height(m.formGroup.Content())

	if header := m.formGroup.Header(); header != "" {
		height += lipgloss.Height(header)
	}

	if footer := m.formGroup.Footer(); footer != "" {
		height += lipgloss.Height(footer)
		height++
	}

	return max(min(height, maxHeight), 1)
}

//func (m Model) formHeight() int {
//	const (
//		formModalOverhead = 9
//		formModalClearance = 2
//	)
//
//	maxHeight := max(m.height-formModalOverhead-formModalClearance, 1)
//
//	if m.pendingCommand != nil {
//		return min(formModalOverhead, maxHeight)
//	}
//
//	if m.formGroup == nil {
//		return maxHeight
//	}
//
//	height := lipgloss.Height(m.formGroup.Content())
//
//	if header := m.formGroup.Header(); header != "" {
//		height += lipgloss.Height(header)
//	}
//
//	if footer := m.formGroup.Footer(); footer != "" {
//		height += lipgloss.Height(footer)
//		height++
//	}
//
//	return max(min(height, maxHeight), 1)
//}

func (m *Model) resizeForm() {
	if m.form == nil {
		return
	}

	width := m.formWidth()

	if m.pendingCommand != nil {
		if field, ok := m.formFields[0].(*huh.Confirm); ok {
			theme := formTheme(m.skin)

			contentWidth := max(
				width-
					theme.Focused.Base.GetHorizontalFrameSize()-
					theme.Focused.Title.GetHorizontalFrameSize()-2,
				1,
			)

			field.Title(ansi.Wrap(
				m.pendingCommand.message,
				contentWidth,
				"",
			))
		}
	}

	m.form.WithWidth(width)
	m.form.WithHeight(m.formHeight())
}

func (m Model) formScrollMetrics() (height, totalLines, offset int) {
	if m.form == nil || m.formGroup == nil {
		return 0, 0, 0
	}

	focused := m.form.GetFocusedField()

	if focused == nil || focused.Zoom() {
		return 0, 0, 0
	}

	height = m.formHeight()

	if header := m.formGroup.Header(); header != "" {
		height -= lipgloss.Height(header)
	}

	if footer := m.formGroup.Footer(); footer != "" {
		height -= lipgloss.Height(footer)
	}

	if height <= 0 {
		return 0, 0, 0
	}

	totalLines = lipgloss.Height(m.formGroup.Content())

	gap := formTheme(m.skin).FieldSeparator.Render()

	var preceding strings.Builder

	for _, field := range m.formFields {
		if field.GetKey() == focused.GetKey() {
			break
		}

		preceding.WriteString(field.View())
		preceding.WriteString(gap)
	}

	offset = strings.Count(preceding.String(), "\n")
	offset = max(0, min(offset, totalLines-height))

	return height, totalLines, offset
}

func (m *Model) confirmCommand(
	command resource.Command,
	row resource.Row,
) tea.Cmd {
	message := command.ConfirmationMessage
	if message == "" {
		message = fmt.Sprintf(
			"Are you sure you want to proceed with %s?",
			command.Description,
		)
	}

	if !command.RowIndependent {
		if name := row.Fields["name"]; name != "" {
			message += "\n\nName: " + name
		}

		message += "\nID: " + row.ID
	}

	confirmed := false

	fields := []huh.Field{
		huh.NewConfirm().
			Key("__submit").
			Title(message).
			Affirmative("Confirm").
			Negative("Cancel").
			Value(&confirmed),
	}

	group := huh.NewGroup(fields...)

	form := huh.NewForm(group).
		WithTheme(formTheme(m.skin)).
		WithShowHelp(true)

	m.form = form
	m.formGroup = group
	m.formFields = fields
	m.formDefinition = resource.Form{
		Title: "Confirm " + command.Description,
	}
	m.formSubmitter = nil
	m.formMode = true

	m.pendingCommand = &pendingCommand{
		command: command,
		row:     row,
		message: message,
	}

	m.resizeForm()

	return m.form.Init()
}
