package ui

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/akyriako/o7k/internal/resource"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"golang.design/x/clipboard"
)

type resourcesLoadedMsg struct {
	loadID     uint64
	rows       []resource.Row
	selectedID string
	cursor     int
	//err        error
}

type errMsg struct {
	err    error
	op     string
	loadID uint64
}

type clearStatusMsg struct {
	status string
}

type clipboardResultMsg struct {
	//err error
}

type pendingCommand struct {
	command resource.Command
	row     resource.Row
	message string
}

type resourceScope map[string]string

type navigationEntry struct {
	resource    string
	id          string
	filter      *resourceFilter
	scope       resourceScope
	rows        []resource.Row
	searchQuery string
}

type resourceFilter struct {
	field  string
	value  string
	values []string
}

type autoRefreshMsg struct {
	generation uint64
}

func commandKey(msg tea.KeyMsg) string {
	key := msg.String()

	if len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
		return "shift-" + strings.ToLower(key)
	}

	return key
}

func clearStatus(status string) tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return clearStatusMsg{status: status}
	})
}

func autoRefresh(interval time.Duration, generation uint64) tea.Cmd {
	return tea.Tick(
		interval,
		func(time.Time) tea.Msg {
			return autoRefreshMsg{generation: generation}
		},
	)
}

func (m *Model) executeDefaultCommand() tea.Cmd {
	if m.resource == nil {
		return nil
	}

	for _, command := range m.resource.Commands() {
		if command.Default {
			return m.executeResourceCommand(command.Key)
		}
	}

	return nil
}

func (m *Model) executeResourceCommand(key string) tea.Cmd {
	if m.resource == nil {
		return nil
	}

	for _, command := range m.resource.Commands() {
		if command.Key != key {
			continue
		}

		var row resource.Row

		if !command.RowIndependent {
			cursor := m.table.Cursor()
			if cursor < 0 || cursor >= len(m.visibleRows) {
				return nil
			}

			row = m.visibleRows[cursor]
		}

		if command.RowIndependent && m.filter != nil {
			if m.filter.value != "" {
				row.Fields = map[string]string{
					m.filter.field: m.filter.value,
				}
			}
		}

		if command.RequiresConfirmation {
			if m.loading || m.showLoading {
				return nil
			}

			return m.confirmCommand(command, row)
		}

		return m.runResourceCommand(command, row)
	}

	return nil
}

func (m *Model) runResourceCommand(
	command resource.Command,
	row resource.Row,
) tea.Cmd {
	m.detailLabel = command.Description

	m.showLoading = true
	m.loadingLabel = command.StatusLabel
	if m.loadingLabel == "" {
		m.loadingLabel = "Loading"
	}

	if m.resource.Kind() == "contexts" && command.Key == "a" {
		m.activatingContext = true
		m.showLoading = true

		m.loadingLabel = "Connecting"
		if m.width > compactWidth {
			m.loadingLabel += " to " + row.ID
		}
	}

	loadID := m.loadID

	r := m.resource
	cmd := m.commandWithTimeout(func(ctx context.Context) tea.Cmd {
		return r.Execute(ctx, command, row)
	})

	return tea.Batch(
		m.spinner.Tick,
		tea.Sequence(
			cmd,
			func() tea.Msg {
				return resource.CommandCompletedMsg{
					LoadID: loadID,
				}
			},
		),
	)
}

func (m Model) commandWithTimeout(execute func(ctx context.Context) tea.Cmd) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, m.timeout)
		defer cancel()

		cmd := execute(ctx)
		if cmd == nil {
			return nil
		}

		return cmd()
	}
}

func (m *Model) switchResource(name string, scope resourceScope) tea.Cmd {
	m.navigation = nil
	m.navigateID = ""
	m.filter = nil
	m.scope = scope

	m.detailMode = false
	m.detailID = ""
	m.detailContent = ""
	m.detailLabel = ""
	m.autoRefreshPaused = false

	r, ok := m.registry.Get(name)
	if !ok {
		m.status = fmt.Sprintf("unknown resource: %s", name)
		return nil
	}

	m.resource = r
	m.err = nil
	m.status = ""

	m.loading = true
	m.showLoading = true
	m.loadingLabel = "Loading"
	m.loaded = false
	m.itemCount = 0
	m.loadID++

	m.table.SetRows(nil)
	m.table.SetCursor(0)
	m.resourceRows = nil
	m.visibleRows = nil
	m.searchQuery = ""
	m.tableXOffset = 0

	m.Resize()

	return tea.Batch(
		m.loadResource(false),
		m.spinner.Tick,
	)
}

func (m *Model) navigateResource(name string) tea.Cmd {
	navigation := m.navigation
	navigateID := m.navigateID

	cmd := m.switchResource(name, nil)

	m.navigation = navigation
	m.navigateID = navigateID

	return cmd
}

func (m *Model) navigateFilteredResource(name string) tea.Cmd {
	navigation := m.navigation
	filter := m.filter

	cmd := m.switchResource(name, nil)

	m.navigation = navigation
	m.filter = filter

	return cmd
}

func (m *Model) navigateScopedResource(name string) tea.Cmd {
	navigation := m.navigation
	scope := m.scope

	cmd := m.switchResource(name, scope)

	m.navigation = navigation
	m.scope = scope

	return cmd
}

func (m *Model) navigateBack() tea.Cmd {
	if len(m.navigation) == 0 {
		return nil
	}

	last := len(m.navigation) - 1
	entry := m.navigation[last]

	r, ok := m.registry.Get(entry.resource)
	if !ok {
		return nil
	}

	// I have to clear rows before switching resource schema.
	// Resize() will bring the new-old resource's columns in correct dimensions.
	m.table.SetRows(nil)

	m.navigation = m.navigation[:last]
	m.resource = r
	m.filter = entry.filter
	m.scope = entry.scope
	m.resourceRows = entry.rows
	m.searchQuery = entry.searchQuery
	m.search.SetValue(m.searchQuery)

	m.Resize()
	m.populateTable(entry.id, 0)

	cursor := m.table.Cursor()
	m.table.GotoTop()
	m.table.MoveDown(cursor)

	m.tableXOffset = 0

	m.err = nil
	m.status = ""
	m.loading = false
	m.showLoading = false

	return nil
}

func filterResourceRows(rows []resource.Row, filter *resourceFilter) []resource.Row {
	if filter == nil {
		return rows
	}

	filtered := make([]resource.Row, 0, len(rows))

	for _, row := range rows {
		value := row.Fields[filter.field]

		if len(filter.values) > 0 {
			if slices.Contains(filter.values, value) {
				filtered = append(filtered, row)
			}

			continue
		}

		if value == filter.value {
			filtered = append(filtered, row)
		}
	}

	return filtered
}

func filterInteractiveRows(rows []resource.Row, columns []resource.Column, query string) []resource.Row {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return rows
	}

	filtered := make([]resource.Row, 0, len(rows))

	for _, row := range rows {
		for _, column := range columns {
			if strings.Contains(strings.ToLower(row.Fields[column.Key]), query) {
				filtered = append(filtered, row)
				break
			}
		}
	}

	return filtered
}

func (m *Model) refreshResource() tea.Cmd {
	if m.resource == nil || m.loading {
		return nil
	}

	m.err = nil
	m.status = ""

	m.loading = true
	m.showLoading = true
	m.spinner.Tick()
	m.loadingLabel = "Loading"
	m.loadID++

	return tea.Batch(
		m.loadResource(true),
		m.spinner.Tick,
	)
}

func (m *Model) autoRefreshResource() tea.Cmd {
	if m.resource == nil ||
		m.loading ||
		m.autoRefreshPaused ||
		m.formMode ||
		m.detailMode {
		return nil
	}

	m.loading = true
	m.showLoading = true
	m.spinner.Tick()
	m.loadingLabel = "Refreshing"
	m.loadID++

	return tea.Batch(
		m.loadResource(false),
		m.spinner.Tick,
	)
}

func (m Model) loadResource(force bool) tea.Cmd {
	loadID := m.loadID
	r := m.resource

	selectedID := ""
	cursor := m.table.Cursor()

	if cursor >= 0 && cursor < len(m.visibleRows) {
		selectedID = m.visibleRows[cursor].ID
	}

	return func() tea.Msg {
		if r == nil {
			return resourcesLoadedMsg{
				loadID:     loadID,
				selectedID: selectedID,
				cursor:     cursor,
			}
		}

		ctx, cancel := context.WithTimeout(m.ctx, m.timeout)
		defer cancel()

		if m.scope != nil {
			ctx = resource.WithScope(ctx, m.scope)
		}

		cacheKey := m.buildCacheKey(r.Kind())
		if !force && m.useCache && m.cacheables[r.Kind()] {
			if v, ok := m.cache.Get(cacheKey); ok {
				slog.Debug("getting resource from cache", "cacheKey", cacheKey)
				return resourcesLoadedMsg{
					loadID:     loadID,
					rows:       v.([]resource.Row),
					selectedID: selectedID,
					cursor:     cursor,
				}
			}
		}

		rows, err := r.List(ctx)
		if err != nil {
			return errMsg{
				err:    err,
				loadID: loadID,
			}
		}

		if m.useCache && m.cacheables[r.Kind()] {
			slog.Debug("saving resource to cache", "cacheKey", cacheKey)
			m.cache.SetDefault(cacheKey, rows)
		}

		return resourcesLoadedMsg{
			loadID:     loadID,
			rows:       rows,
			selectedID: selectedID,
			cursor:     cursor,
		}
	}
}

func (m *Model) scheduleAutoRefresh() tea.Cmd {
	if m.autoRefreshScheduled {
		return nil
	}

	m.autoRefreshScheduled = true
	return autoRefresh(m.autoRefreshInterval, m.autoRefreshGeneration)
}

func (m *Model) copyDetailsViewport() tea.Cmd {
	if m.detailContent == "" {
		return nil
	}

	content := m.detailContent

	return func() tea.Msg {
		if err := clipboard.Init(); err != nil {
			return errMsg{err: fmt.Errorf("initializing clipboard failed: %v", err)}
		}

		_, err := clipboard.Write(
			context.Background(),
			clipboard.FmtText,
			[]byte(content),
		)
		if err != nil {
			return errMsg{err: fmt.Errorf("writing to clipboard failed: %v", err)}
		}

		return clipboardResultMsg{}
	}
}

func (m *Model) copyTableViewport() tea.Cmd {
	if m.detailMode {
		return nil
	}

	var content strings.Builder
	columns := m.table.Columns()
	headers := make([]string, len(columns))

	for i, column := range columns {
		headers[i] = column.Title
	}

	content.WriteString(strings.Join(headers, "\t"))
	content.WriteByte('\n')

	for _, row := range m.table.Rows() {
		content.WriteString(strings.Join(row, "\t"))
		content.WriteByte('\n')
	}

	data := content.String()

	return func() tea.Msg {
		if err := clipboard.Init(); err != nil {
			return errMsg{err: fmt.Errorf("initializing clipboard failed: %v", err)}
		}

		_, err := clipboard.Write(
			context.Background(),
			clipboard.FmtText,
			[]byte(data),
		)
		if err != nil {
			return errMsg{err: fmt.Errorf("writing to clipboard failed: %v", err)}
		}

		return clipboardResultMsg{}
	}
}

func (m *Model) populateTable(selectedID string, fallbackCursor int) {
	columns := m.resource.Columns()
	m.visibleRows = filterInteractiveRows(m.resourceRows, columns, m.searchQuery)
	rows := make([]table.Row, 0, len(m.visibleRows))

	cursor := 0
	found := false

	for i, row := range m.visibleRows {
		values := make(table.Row, 0, len(columns))

		for _, column := range columns {
			value := row.Fields[column.Key]

			if m.resource.Kind() == "contexts" &&
				column.Key == "active" &&
				row.ID == m.context.Cloud {
				value = "true"
			}

			values = append(values, value)
		}

		rows = append(rows, values)

		if selectedID != "" && row.ID == selectedID {
			cursor = i
			found = true
		}
	}

	m.table.SetRows(rows)
	m.itemCount = len(rows)

	if len(rows) == 0 {
		return
	}

	if !found {
		cursor = max(0, min(fallbackCursor, len(rows)-1))
	}

	m.table.SetCursor(cursor)
}
