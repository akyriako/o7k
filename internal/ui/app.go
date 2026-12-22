package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/akyriako/o7k/internal/config"
	"github.com/akyriako/o7k/internal/openstack"
	"github.com/akyriako/o7k/internal/plugins"
	"github.com/akyriako/o7k/internal/resource"
	"github.com/akyriako/o7k/internal/resources/contexts"
	pluginresource "github.com/akyriako/o7k/internal/resources/plugins"
	"github.com/akyriako/o7k/internal/terminal"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/patrickmn/go-cache"
)

const refreshInterval = 30 * time.Second

type Model struct {
	ctx     context.Context
	timeout time.Duration

	version  string
	skin     config.Skin
	terminal *string

	registry     *resource.Registry
	resource     resource.Resource
	resourceRows []resource.Row
	visibleRows  []resource.Row

	table        table.Model
	tableXOffset int

	err           error
	errorViewport viewport.Model

	cache      *cache.Cache
	useCache   bool
	cacheables map[string]bool

	itemCount    int
	status       string
	loading      bool
	loadingLabel string
	showLoading  bool
	loaded       bool
	loadID       uint64
	spinner      spinner.Model

	autoRefreshGeneration uint64
	autoRefreshScheduled  bool
	autoRefreshTimestamp  *time.Time
	autoRefreshPaused     bool
	autoRefreshInterval   time.Duration
	showRefreshTimestamp  bool

	width  int
	height int

	activatingContext bool
	context           *openstack.Context
	pluginHost        *plugins.Host

	navigation []navigationEntry
	navigateID string
	filter     *resourceFilter
	scope      resourceScope

	detailMode          bool
	detailViewport      viewport.Model
	detailID            string
	detailContent       string
	detailContentIsJson bool
	detailContentWrap   bool
	detailLabel         string

	commandMode    bool
	command        textinput.Model
	pendingCommand *pendingCommand

	searchMode  bool
	searchQuery string
	search      textinput.Model

	formMode       bool
	form           *huh.Form
	formDefinition resource.Form
	formSubmitter  resource.FormSubmitter
	formGroup      *huh.Group
	formFields     []huh.Field
}

func New(ctx context.Context, registry *resource.Registry, openstackContext *openstack.Context, pluginHost *plugins.Host, version string, cfg config.Config) Model {
	initStyles(cfg.SkinColors)

	r, ok := registry.Get("contexts")
	if !ok {
		return Model{
			ctx:     ctx,
			timeout: time.Duration(cfg.Timeouts.Operation) * time.Second,

			version:  version,
			registry: registry,

			context:    openstackContext,
			pluginHost: pluginHost,

			err: fmt.Errorf("contexts resource not registered"),
		}
	}

	columns := make([]table.Column, 0, len(r.Columns()))

	for _, column := range r.Columns() {
		columns = append(columns, table.Column{
			Title: column.Title,
			Width: column.MinWidth,
		})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	t.SetStyles(tableStyles(cfg.SkinColors))

	command := textinput.New()
	command.Prompt = ":"
	command.CharLimit = 64
	command.ShowSuggestions = true

	command.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.SkinColors.Command.Foreground)).Background(lipgloss.Color(cfg.SkinColors.Command.Background))
	command.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.SkinColors.Command.Foreground)).Background(lipgloss.Color(cfg.SkinColors.Command.Background))
	command.Cursor.Style = lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.SkinColors.Command.Foreground)).Background(lipgloss.Color(cfg.SkinColors.Command.Background))
	command.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.SkinColors.CommandPlaceholder)).Background(lipgloss.Color(cfg.SkinColors.Command.Background))

	detailViewport := viewport.New(1, 1)
	detailViewport.SetHorizontalStep(4)

	errorViewport := viewport.New(1, 1)

	search := textinput.New()
	search.Prompt = "/"
	search.CharLimit = 256
	search.PromptStyle = command.PromptStyle
	search.TextStyle = command.TextStyle
	search.Cursor.Style = command.Cursor.Style
	search.PlaceholderStyle = command.PlaceholderStyle

	s := spinner.New()
	s.Spinner = spinner.Points

	cacheables := make(map[string]bool, len(cfg.Cache.Resources))
	for _, kind := range cfg.Cache.Resources {
		cacheables[kind] = true
	}

	ttl := time.Duration(cfg.Cache.TTL) * time.Second
	ttc := time.Duration(cfg.Cache.CleanupInterval) * time.Second

	m := Model{
		ctx:     ctx,
		timeout: time.Duration(cfg.Timeouts.Operation) * time.Second,

		version:  version,
		skin:     cfg.SkinColors,
		terminal: cfg.Terminal,

		registry: registry,
		resource: r,
		table:    t,
		command:  command,
		search:   search,

		context:    openstackContext,
		pluginHost: pluginHost,

		detailViewport: detailViewport,
		errorViewport:  errorViewport,

		cache:      cache.New(ttl, ttc),
		useCache:   cfg.Cache.Enabled,
		cacheables: cacheables,

		autoRefreshInterval:  time.Duration(cfg.Refresh.Interval) * time.Second,
		showRefreshTimestamp: cfg.Refresh.ShowTimestamp,

		loading:      true,
		showLoading:  true,
		loadingLabel: "Loading",
		loaded:       false,
		loadID:       1,

		spinner: s,
	}

	m.command.SetSuggestions(m.suggestions())
	return m
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadResource(true),
		m.scheduleAutoRefresh(),
		m.spinner.Tick,
	)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.err != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc", "enter":
				m.setError(nil)

				if !m.loaded && len(m.navigation) > 0 {
					m.autoRefreshPaused = false
					return m, tea.Batch(m.navigateBack(), m.scheduleAutoRefresh())
				}

				if m.loaded {
					m.autoRefreshPaused = false
					return m, m.scheduleAutoRefresh()
				}

				return m, nil

			case "ctrl+x":
				return m, tea.Quit
			}

		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.Resize()
			m.resizeErrorViewport()
			return m, nil
		}

		var cmd tea.Cmd
		m.errorViewport, cmd = m.errorViewport.Update(msg)

		return m, cmd
	}

	switch msg := msg.(type) {
	case errMsg:
		if msg.loadID != 0 && msg.loadID != m.loadID {
			return m, nil
		}

		m.loading = false
		m.showLoading = false
		m.loadingLabel = ""

		m.setError(msg.err)

		slog.Error(msg.err.Error(), "cloud", m.context.Cloud)
		return m, nil

	case resource.ErrorMsg:
		m.loading = false
		m.showLoading = false
		m.loadingLabel = ""

		m.setError(msg.Err)

		slog.Error(msg.Err.Error(), "cloud", m.context.Cloud)
		return m, nil

	case clipboardResultMsg:
		m.status = "copied to clipboard"
		return m, clearStatus(m.status)

	case clearStatusMsg:
		if m.status == msg.status {
			m.status = ""
		}
		return m, nil

	case resource.FormMsg:
		submitter, ok := m.resource.(resource.FormSubmitter)
		if !ok {
			m.setError(fmt.Errorf(
				"resource %q does not support form submission",
				m.resource.Kind(),
			))
			return m, nil
		}

		form, group, fields, err := buildForm(msg.Form, m.skin)
		if err != nil {
			m.setError(err)
			return m, nil
		}

		m.form = form
		m.formGroup = group
		m.formFields = fields
		m.formDefinition = msg.Form
		m.formSubmitter = submitter
		m.formMode = true

		m.resizeForm()

		return m, m.form.Init()

	case resource.FormResultMsg:
		submitter := m.formSubmitter
		m.closeForm()

		if submitter == nil {
			return m, nil
		}

		m.showLoading = true
		m.loadingLabel = "Submitting"

		loadID := m.loadID

		return m, tea.Batch(
			m.spinner.Tick,
			tea.Sequence(
				m.commandWithTimeout(func(ctx context.Context) tea.Cmd {
					return submitter.Submit(ctx, msg.ID, msg.Values)
				}),
				func() tea.Msg {
					return resource.CommandCompletedMsg{
						LoadID: loadID,
					}
				},
			),
		)
	}

	if m.formMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				m.closeForm()
				return m, nil

			case "ctrl+x":
				return m, tea.Quit
			}

		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.Resize()
			return m, nil

		case autoRefreshMsg:
			if msg.generation != m.autoRefreshGeneration {
				return m, nil
			}

			m.autoRefreshScheduled = false
			return m, m.scheduleAutoRefresh()

		case resource.CommandCompletedMsg:
			if msg.LoadID == m.loadID {
				m.showLoading = false
				m.loadingLabel = ""
			}

			return m, nil
		}

		updated, cmd := m.form.Update(msg)
		m.form = updated.(*huh.Form)

		switch m.form.State {
		case huh.StateCompleted:
			if !m.form.GetBool("__submit") {
				m.closeForm()
				return m, nil
			}

			if m.pendingCommand != nil {
				pending := m.pendingCommand
				m.closeForm()

				return m, m.runResourceCommand(
					pending.command,
					pending.row,
				)
			}

			result := resource.FormResultMsg{
				ID:     m.formDefinition.ID,
				Values: collectFormValues(m.form, m.formDefinition),
			}

			m.formMode = false

			return m, func() tea.Msg {
				return result
			}

		case huh.StateAborted:
			m.closeForm()
			return m, nil
		}

		return m, cmd
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {

		if m.detailMode {
			m.detailContentIsJson = false
			m.detailContentWrap = false
			m.detailMode = false
			m.detailContent = ""
			m.detailID = ""
			return m, nil
		}

		if m.searchMode || (!m.commandMode && m.searchQuery != "") {
			m.searchMode = false
			m.search.Blur()
			m.search.SetValue("")
			m.searchQuery = ""
			m.populateTable("", 0)
			m.table.GotoTop()
			return m, nil
		}

		m.status = ""
		m.commandMode = false
		m.command.Blur()
		m.command.SetValue("")

		if len(m.navigation) > 0 {
			return m, m.navigateBack()
		}

		return m, nil
	}

	if m.detailMode {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "ctrl+x":
				return m, tea.Quit
			case "c":
				return m, m.copyDetailsViewport()
			case "ctrl+up", "home":
				m.detailViewport.GotoTop()
				return m, nil
			case "ctrl+down", "end":
				m.detailViewport.GotoBottom()
				return m, nil
			}
		}

		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.Resize()
			return m, nil

		case autoRefreshMsg:
			if msg.generation != m.autoRefreshGeneration {
				return m, nil
			}

			m.autoRefreshScheduled = false
			return m, m.scheduleAutoRefresh()
		}

		var cmd tea.Cmd
		m.detailViewport, cmd = m.detailViewport.Update(msg)

		return m, cmd
	}

	if m.searchMode {
		switch msg := msg.(type) {
		case cursor.BlinkMsg:
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			return m, cmd

		case tea.KeyMsg:
			if msg.String() == "enter" {
				m.searchMode = false
				m.search.Blur()
				return m, nil
			}

			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)

			if m.searchQuery != m.search.Value() {
				m.searchQuery = m.search.Value()
				m.populateTable("", 0)
				m.table.GotoTop()
			}

			return m, cmd
		}
	}

	if m.commandMode {
		switch msg := msg.(type) {
		case autoRefreshMsg:
			if msg.generation != m.autoRefreshGeneration {
				return m, nil
			}

			m.autoRefreshScheduled = false
			return m, m.scheduleAutoRefresh()
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				command := m.command.Value()

				m.commandMode = false
				m.command.Blur()
				m.command.SetValue("")

				if m.registry.IsNavigationOnly(command) {
					res, _ := m.registry.Get(command)
					m.status = fmt.Sprintf("resource '%s' is accessible only through its parents", res.Kind())
					return m, nil
				}

				return m, m.switchResource(command, nil)
			}
		}

		var cmd tea.Cmd
		m.command, cmd = m.command.Update(msg)

		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.activatingContext {
			return m, nil
		}

		switch msg.String() {
		case "ctrl+x":
			return m, tea.Quit

		case "/":
			m.searchMode = true
			m.search.SetValue(m.searchQuery)
			return m, m.search.Focus()

		case ":":
			m.status = ""
			m.commandMode = true
			m.command.SetValue("")
			m.command.Focus()

			return m, textinput.Blink

		case "r":
			return m, m.refreshResource()

		case "c":
			if m.detailMode {

				return m, m.copyDetailsViewport()
			}

			return m, m.copyTableViewport()

		case "enter":
			return m, m.executeDefaultCommand()

		case "left":
			m.tableXOffset = max(m.tableXOffset-4, 0)
			return m, nil

		case "right":
			m.tableXOffset = min(
				m.tableXOffset+4,
				m.maxTableXOffset(),
			)
			return m, nil

		case "ctrl+up", "home":
			m.table.GotoTop()
			return m, nil

		case "ctrl+down", "end":
			m.table.GotoBottom()
			return m, nil

		}

		if cmd := m.executeResourceCommand(commandKey(msg)); cmd != nil {
			return m, cmd
		}

	case spinner.TickMsg:
		if !m.showLoading {
			return m, nil
		}

		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case resourcesLoadedMsg:
		if msg.loadID != m.loadID {
			return m, nil
		}

		m.loading = false
		m.showLoading = false

		m.loaded = true
		m.autoRefreshPaused = false

		if m.resource == nil {
			m.status = "no active resource"
			m.autoRefreshPaused = true
			return m, nil
		}

		m.resourceRows = filterResourceRows(msg.rows, m.filter)

		if m.navigateID != "" {
			msg.selectedID = m.navigateID
			m.navigateID = ""
		}

		m.populateTable(msg.selectedID, msg.cursor)

		t := time.Now()
		m.autoRefreshTimestamp = &t

		return m, m.scheduleAutoRefresh()

	case autoRefreshMsg:
		if msg.generation != m.autoRefreshGeneration {
			return m, nil
		}

		m.autoRefreshScheduled = false

		cmd := m.autoRefreshResource()

		t := time.Now()
		m.autoRefreshTimestamp = &t

		return m, tea.Batch(
			cmd,
			m.scheduleAutoRefresh(),
		)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		m.Resize()

		return m, nil

	case contexts.ActivatedMsg:
		m.activatingContext = false
		m.showLoading = false
		m.loadingLabel = ""

		if msg.Err != nil {
			m.setError(fmt.Errorf("context activation failed: %v", msg.Err))
			slog.Error(msg.Err.Error(), "cloud", msg.Context.Cloud)
			return m, nil
		}

		m.context.Activate(msg.Context)
		m.pluginHost.ContextChanged(m.context)
		m.status = fmt.Sprintf("connected to %s", m.context.Cloud)

		m.loadingLabel = "Loading"
		cmd := m.refreshResource()

		return m, tea.Batch(
			clearStatus(m.status),
			cmd,
		)

	case resource.NavigateMsg:
		cursor := m.table.Cursor()

		if cursor >= 0 && cursor < len(m.resourceRows) {
			m.navigation = append(m.navigation, navigationEntry{
				resource:    m.resource.Kind(),
				id:          m.visibleRows[cursor].ID,
				filter:      m.filter,
				scope:       m.scope,
				rows:        m.resourceRows,
				searchQuery: m.searchQuery,
			})
		}

		m.navigateID = msg.ID

		return m, m.navigateResource(msg.Resource)

	case resource.NavigateFilteredMsg:
		cursor := m.table.Cursor()

		if cursor >= 0 && cursor < len(m.resourceRows) {
			m.navigation = append(m.navigation, navigationEntry{
				resource:    m.resource.Kind(),
				id:          m.visibleRows[cursor].ID,
				filter:      m.filter,
				scope:       m.scope,
				rows:        m.resourceRows,
				searchQuery: m.searchQuery,
			})
		}

		m.navigateID = ""
		m.filter = &resourceFilter{
			field: msg.Field,
			value: msg.Value,
		}

		return m, m.navigateFilteredResource(msg.Resource)

	case resource.NavigateScopedMsg:
		cursor := m.table.Cursor()

		if cursor >= 0 && cursor < len(m.resourceRows) {
			m.navigation = append(m.navigation, navigationEntry{
				resource:    m.resource.Kind(),
				id:          m.visibleRows[cursor].ID,
				filter:      m.filter,
				scope:       m.scope,
				rows:        m.resourceRows,
				searchQuery: m.searchQuery,
			})
		}

		m.navigateID = ""
		m.filter = nil
		m.scope = msg.Scope

		return m, m.navigateScopedResource(msg.Resource)

	case resource.NavigateFilteredMultiMsg:
		cursor := m.table.Cursor()

		if cursor >= 0 && cursor < len(m.resourceRows) {
			m.navigation = append(m.navigation, navigationEntry{
				resource:    m.resource.Kind(),
				id:          m.visibleRows[cursor].ID,
				filter:      m.filter,
				scope:       m.scope,
				rows:        m.resourceRows,
				searchQuery: m.searchQuery,
			})
		}

		m.navigateID = ""
		m.filter = &resourceFilter{
			field:  msg.Field,
			values: msg.Values,
		}

		return m, m.navigateFilteredResource(msg.Resource)

	case resource.DetailsMsg:
		m.showLoading = false
		m.loadingLabel = ""

		if msg.Err != nil {
			m.setError(fmt.Errorf("loading resource details failed: %v", msg.Err))
			slog.Error(msg.Err.Error(), "cloud", m.context.Cloud)
			return m, nil
		}

		var displayContent string
		isJson := true
		wrap := false

		switch content := msg.Content.(type) {
		case string:
			m.detailContent = content
			displayContent = content
			isJson = false
			wrap = true

		default:
			data, err := json.MarshalIndent(content, "", "  ")
			if err != nil {
				m.setError(fmt.Errorf("encoding details: %v", err))
				return m, nil
			}

			m.detailContent = string(data)
			displayContent = colorizeJSON(data)
		}

		if msg.WrapContent != nil {
			wrap = *msg.WrapContent
		}

		m.detailContentIsJson = isJson
		m.detailContentWrap = wrap
		m.detailMode = true
		m.detailID = msg.ID
		m.detailViewport.SetContent(displayContent)

		if isJson {
			m.detailViewport.GotoTop()
		} else {
			m.detailViewport.GotoBottom()
		}

		m.Resize()

		return m, nil

	case resource.CommandCompletedMsg:
		if msg.LoadID != m.loadID {
			if msg.RefreshOnCompletion {
				return m, m.refreshResource()
			}
			return m, nil
		}

		m.showLoading = false
		m.loadingLabel = ""

		if msg.RefreshOnCompletion {
			return m, m.refreshResource()
		}
		return m, nil

	case pluginresource.UpdatedMsg:
		if msg.Err != nil {
			m.setError(fmt.Errorf("updating plugin failed: %v", msg.Err))
			slog.Error(msg.Err.Error(), "cloud", m.context.Cloud)
			return m, nil
		}

		if !msg.Result.Updated {
			m.status = fmt.Sprintf("plugin is already up to date (%s)", msg.Result.FromVersion)
			return m, clearStatus(m.status)
		}

		m.status = fmt.Sprintf(
			"plugin updated from %s to %s; restart o7k to use the new version",
			msg.Result.FromVersion,
			msg.Result.ToVersion,
		)

		return m, clearStatus(m.status)

	case resource.LaunchTerminalMsg:
		return m, func() tea.Msg {
			if err := terminal.Open(msg.Command, msg.Args, m.terminal); err != nil {
				return resource.ErrorMsg{Err: err}
			}
			return nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	return m, cmd
}

func (m Model) View() string {
	if m.width < minTerminalWidth || m.height < minTerminalHeight {
		return lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			"Terminal window too small",
		)
	}

	compactMode := false
	if m.width <= compactWidth {
		compactMode = true
	}

	header := m.renderHeader()

	contentView := m.renderTable()

	if m.detailMode {
		contentView = m.renderDetails()
	}

	resourceLine := ""

	if m.resource != nil {
		var resourceTags strings.Builder

		if !compactMode {
			for _, entry := range m.navigation {
				resourceTags.WriteString(
					navigationTagStyle.Render(" <"+entry.resource+"> ") + mainStyle.Render(" "),
				)
			}
		}

		activeResourceStyle := resourceTagStyle
		if color := plugins.ResourceColor(m.resource); color != "" {
			activeResourceStyle = activeResourceStyle.Background(lipgloss.Color(color)).Foreground(lipgloss.Color("#FFFFFF"))
		}

		if m.detailMode {
			resourceTags.WriteString(
				navigationTagStyle.Render(" <"+m.resource.Kind()+"> ") + mainStyle.Render(" "),
			)
			resourceTags.WriteString(
				activeResourceStyle.Render(" <" + strings.ToLower(m.detailLabel) + "> "),
			)
		} else {
			resourceTags.WriteString(
				activeResourceStyle.Render(" <" + m.resource.Kind() + "> "),
			)
		}

		cacheTag := infoStyle.Render(" Cache ")
		useCachedState := autoRefreshStateOnStyle.Render(" ON ")
		if !m.useCache {
			useCachedState = autoRefreshStateOffStyle.Render(" OFF ")
		}

		autoRefreshTag := infoStyle.Render(" AutoRefresh ")
		autoRefreshMsgState := autoRefreshStateOnStyle.Render(fmt.Sprintf(" ON/%ds ", int(m.autoRefreshInterval.Seconds())))
		if m.autoRefreshPaused {
			autoRefreshMsgState = autoRefreshStateOffStyle.Render(" OFF ")
		}

		timeTag := ""
		if m.showRefreshTimestamp {
			if m.autoRefreshTimestamp != nil {
				timeTag = infoStyle.Render(fmt.Sprintf(" %s ", m.autoRefreshTimestamp.Format(time.RFC3339)))
			}
		}

		debugTag := ""
		debugState := ""
		if slog.Default().Enabled(context.Background(), slog.LevelDebug) {
			debugTag = infoStyle.Render(" Debug ")
			debugState = autoRefreshStateOnStyle.Render(" ON ")
		}

		rightTag := lipgloss.JoinHorizontal(lipgloss.Left, debugTag, debugState, cacheTag, useCachedState, autoRefreshTag, autoRefreshMsgState, timeTag)
		if compactMode {
			rightTag = lipgloss.JoinHorizontal(lipgloss.Left, timeTag)
		}

		if m.showLoading {
			loadingLabelTag := infoStyle.Render(fmt.Sprintf(" %s ", m.loadingLabel))
			spinnerTag := loadingStyle.Render(fmt.Sprintf(" %s ", m.spinner.View()))
			loadingTag := lipgloss.JoinHorizontal(lipgloss.Left, loadingLabelTag, spinnerTag)
			rightTag = lipgloss.JoinHorizontal(lipgloss.Left, loadingTag, rightTag)
		}

		resourceLine = lipgloss.JoinHorizontal(
			lipgloss.Top,
			lipgloss.NewStyle().
				Width(max(m.width-lipgloss.Width(rightTag), 1)).
				Background(lipgloss.Color(m.skin.Main.Background)).
				Render(resourceTags.String()),
			rightTag,
		)
	}

	commandLine := ""

	if m.status != "" {
		commandLine = statusStyle.
			Width(m.width).
			Render(m.status)
	}

	if m.commandMode {
		commandLine = m.command.View()
	} else if m.searchMode {
		commandLine = m.search.View()
	}

	commandLine = lipgloss.NewStyle().
		Width(m.width).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Render(commandLine)

	if commandLine == "" {
		commandLine = mainStyle.Render(strings.Repeat(" ", m.width))
	}

	view := header +
		"\n\n" +
		contentView +
		"\n" +
		resourceLine +
		"\n" +
		commandLine

	view = lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Render(view)

	if m.formMode && m.form != nil {
		view = overlayCenter(view, m.renderFormModal())
	}

	if m.err != nil {
		view = overlayCenter(view, m.renderErrorModal())
	}

	return view
}

func (m *Model) Resize() {
	const (
		headerHeight         = 7
		footerHeight         = 2
		tableContainerBorder = 2
	)

	contentHeight := max(
		m.height-
			headerHeight-
			footerHeight-
			tableContainerBorder,
		1,
	)

	m.table.SetHeight(contentHeight)

	if m.formMode {
		m.resizeForm()
	}

	wasAtBottom := m.detailViewport.AtBottom()
	m.detailViewport.Width = max(m.width-2, 1)
	m.detailViewport.Height = contentHeight

	if m.detailMode {
		m.wrapDetailContent()

		if !m.detailContentIsJson && wasAtBottom {
			m.detailViewport.GotoBottom()
		}
	}

	if m.resource == nil {
		return
	}

	resourceColumns := m.resource.Columns()

	minWidth := 0
	totalFlex := 0

	for _, column := range resourceColumns {
		minWidth += column.MinWidth
		totalFlex += column.Flex
	}

	tableWidth := max(m.width-2, 1)

	const tableHorizontalPadding = 2

	contentWidth := max(
		tableWidth-(len(resourceColumns)*tableHorizontalPadding),
		1,
	)

	extra := max(contentWidth-minWidth, 0)

	columns := make([]table.Column, 0, len(resourceColumns))

	for _, column := range resourceColumns {
		width := column.MinWidth

		if totalFlex > 0 {
			width += extra * column.Flex / totalFlex
		}

		columns = append(columns, table.Column{
			Title: column.Title,
			Width: width,
		})
	}

	m.table.SetColumns(columns)

	m.tableXOffset = min(
		m.tableXOffset,
		m.maxTableXOffset(),
	)
}
