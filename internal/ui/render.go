package ui

import (
	"fmt"
	"strings"

	"github.com/akyriako/o7k/internal/resource"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const logo = `  ___   _____  _    
 / _ \ |___  || | __
| | | |   / / | |/ /
| |_| |  / /  |   < 
 \___/  /_/   |_|\_\`

const (
	minTerminalWidth  = 60
	minTerminalHeight = 15
	compactWidth      = 120
	logoWidth         = 23
)

func (m Model) renderHeader() string {
	if m.width < minTerminalWidth {
		return ""
	}

	// Compact mode: commands only, without context or logo.
	if m.width < compactWidth {
		return m.renderHeaderCommands(m.width)
	}

	context, contextWidth := m.renderHeaderContext()
	renderedLogo := logoStyle.Render(logo)

	leftWidth := contextWidth
	rightWidth := logoWidth

	// The logo is independently anchored to the right edge.
	// Hide the context if it would reduce the commands below their
	// preferred width.
	// m.showHeaderContext()
	showContext := true

	if !showContext {
		leftWidth = 0
	}

	centerWidth := max(m.width-leftWidth-rightWidth, 0)

	left := lipgloss.NewStyle().
		Width(leftWidth).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Render(context)

	center := m.renderHeaderCommands(centerWidth)
	center = lipgloss.NewStyle().
		Width(centerWidth).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Render(center)

	right := lipgloss.NewStyle().
		Width(rightWidth).
		Align(lipgloss.Right).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Render(renderedLogo)

	if !showContext {
		return lipgloss.JoinHorizontal(lipgloss.Top, center, right)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, left, center, right)
}

func (m Model) showHeaderContext() bool {
	if m.width < compactWidth {
		return false
	}

	const (
		commandsPerColumn  = 5
		commandColumnWidth = 28
	)

	commandCount := 5
	if !m.detailMode {
		commandCount++
	}

	if m.resource != nil {
		commandCount += len(m.resource.Commands())
	}

	columnCount := (commandCount + commandsPerColumn - 1) / commandsPerColumn
	preferredCommandsWidth := columnCount * commandColumnWidth

	_, contextWidth := m.renderHeaderContext()

	return m.width-logoWidth-preferredCommandsWidth >= contextWidth
}

func (m Model) renderHeaderContext() (string, int) {
	const labelWidth = 10
	const contextRightMargin = 4
	var contextWidth = 0

	ctxFields := []struct {
		label string
		value string
	}{
		{"Cloud", m.context.Cloud},
		{"Region", m.context.Region},
		{"Domain", m.context.Domain},
		{"Project", m.context.Project},
		{"Version", m.version},
	}

	for _, f := range ctxFields {
		width := labelWidth + len(f.value)
		contextWidth = max(contextWidth, width)
	}

	valueWidth := contextWidth - labelWidth

	field := func(label, value string) string {
		value = truncate(value, valueWidth)

		return headerLabelStyle.Width(labelWidth).Render(label) +
			headerValueStyle.Width(valueWidth).Render(value)
	}

	fields := make([]string, 0, len(ctxFields))
	for _, f := range ctxFields {
		fields = append(fields, field(fmt.Sprintf("%s:", f.label), f.value))
	}

	return strings.Join(fields, "\n"), contextWidth + contextRightMargin
}

func (m Model) renderHeaderCommands(availableWidth int) string {
	var commands []resource.Command

	if m.showHeaderContext() || m.width <= compactWidth || m.detailMode {
		commands = []resource.Command{
			{Key: "ctrl+x", Description: "Quit"},
			{Key: ":", Description: "Resource"},
			{Key: "r", Description: "Refresh"},
			{Key: "c", Description: "Copy"},
			{Key: "esc", Description: "Dismiss/Return"},
		}

		if !m.detailMode {
			commands = append(commands, resource.Command{
				Key:         "/",
				Description: "Filter",
			})
		}
	}

	if m.resource != nil && !m.detailMode {
		commands = append(commands, m.resource.Commands()...)
	}

	const (
		commandsPerColumn  = 5
		commandColumnWidth = 30
		keyWidth           = 10
	)

	if availableWidth <= 0 {
		return strings.Repeat("\n", commandsPerColumn-1)
	}

	columnCount := max(1, (len(commands)+commandsPerColumn-1)/commandsPerColumn)
	widths := make([]int, columnCount)
	baseWidth := availableWidth / columnCount
	remainder := availableWidth % columnCount

	for i := range widths {
		widths[i] = baseWidth
		if i < remainder {
			widths[i]++
		}

		widths[i] = min(widths[i], commandColumnWidth)
	}

	columns := make([]string, 0, columnCount)

	for column := range columnCount {
		start := column * commandsPerColumn
		end := min(start+commandsPerColumn, len(commands))
		width := widths[column]

		lines := make([]string, 0, commandsPerColumn)

		for _, command := range commands[start:end] {
			description := command.Description
			if command.Default {
				description += " (Default)"
			}

			// Preserve the original keybinding spacing.
			key := headerCommandKeyStyle.
				Width(keyWidth).
				Render("<" + command.Key + ">")

			text := headerCommandTextStyle.Render(description)

			// Truncate the description, not the spacing between
			// the keybinding and the description.
			if width <= keyWidth {
				lines = append(lines, ansi.Cut(key, 0, width))
				continue
			}

			text = ansi.Truncate(text, max(width-keyWidth-1, 0), "")
			line := key + text
			lineWidth := lipgloss.Width(line)
			if lineWidth < width {
				line += mainStyle.Render(strings.Repeat(" ", width-lineWidth))
			}
			lines = append(lines, line)
		}

		for len(lines) < commandsPerColumn {
			lines = append(lines, mainStyle.Render(strings.Repeat(" ", width)))
		}

		columns = append(columns, strings.Join(lines, "\n"))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

func (m Model) renderTable() string {
	title := ""
	if m.resource != nil {
		kindStyle := lipgloss.NewStyle().Foreground(navigationTagStyle.GetBackground())
		kind := kindStyle.Render(m.resource.Kind())

		itemCountStyle := lipgloss.NewStyle().Foreground(navigationTagStyle.GetBackground())

		count := fmt.Sprintf("[%d]", m.itemCount)

		if strings.TrimSpace(m.searchQuery) != "" {
			count = fmt.Sprintf("[%d/%d] (filter:%q)",
				len(m.visibleRows),
				len(m.resourceRows),
				m.searchQuery,
			)
		}

		itemCount := itemCountStyle.Render(count)

		title = fmt.Sprintf(" %s%s ", kind, itemCount)

		if len(m.navigation) > 0 {
			parent := m.navigation[len(m.navigation)-1]

			parentResourceStyle := lipgloss.NewStyle().Background(headerCommandKeyStyle.GetBackground()).Foreground(headerCommandKeyStyle.GetForeground())
			parentResource := parentResourceStyle.Render(fmt.Sprintf("%s/%s", parent.resource, parent.id))

			title = fmt.Sprintf(" %s(%s)%s ", kind, parentResource, itemCount)
		} else if !m.showHeaderContext() && m.context.Cloud != "" && m.resource.Kind() != "contexts" {
			openstackContextStyle := lipgloss.NewStyle().Foreground(headerCommandKeyStyle.GetForeground())
			openstackContext := openstackContextStyle.Render(fmt.Sprintf("%s", m.context.Cloud))

			title = openstackContextStyle.Render(fmt.Sprintf(" %s(%s)%s ", kind, openstackContext, itemCount))
		}
	}

	innerWidth := max(m.width-2, 1)
	title = ansi.Truncate(title, innerWidth, "…")
	titleWidth := lipgloss.Width(title)
	remaining := max(innerWidth-titleWidth, 0)

	left := remaining / 2
	right := remaining - left

	borderStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.skin.Main.Foreground)).
		Background(lipgloss.Color(m.skin.Main.Background))

	top := borderStyle.Render("┌"+repeat("─", left)) +
		preserveBackground(title, lipgloss.Color(m.skin.Main.Background)) +
		borderStyle.Render(repeat("─", right)+"┐")

	bottom := borderStyle.Render(
		"└" +
			repeat("─", innerWidth) +
			"┘",
	)

	body := horizontalSlice(
		m.table.View(),
		m.tableXOffset,
		innerWidth,
	)

	if !m.loading && m.itemCount == 0 {
		lines := strings.Split(body, "\n")

		if len(lines) > 1 {
			header := lines[0]
			contentHeight := len(lines) - 1

			emptyMessage := "No resources found"
			if !m.loaded {
				emptyMessage = "Failed to load resources"
			} else if strings.TrimSpace(m.searchQuery) != "" && len(m.resourceRows) > 0 {
				emptyMessage = "No matching resources found"
			}

			emptyContent := lipgloss.Place(
				innerWidth,
				contentHeight,
				lipgloss.Center,
				lipgloss.Center,
				emptyMessage,
			)

			emptyLines := strings.Split(emptyContent, "\n")
			for i, line := range emptyLines {
				emptyLines[i] = tableBodyStyle.Width(innerWidth).Align(lipgloss.Center).Render(line)
			}
			emptyContent = strings.Join(emptyLines, "\n")

			body = header + "\n" + emptyContent
		}
	}

	paddingStyle := lipgloss.NewStyle().
		Background(lipgloss.Color(m.skin.Table.Background))

	bodyLines := strings.Split(body, "\n")
	for i, line := range bodyLines {
		if i > 0 && strings.TrimSpace(ansi.Strip(line)) == "" {
			line = paddingStyle.Render(strings.Repeat(" ", innerWidth))
		}

		lineWidth := lipgloss.Width(line)
		if lineWidth < innerWidth {
			line += paddingStyle.Render(strings.Repeat(" ", innerWidth-lineWidth))
		}

		bodyLines[i] = borderStyle.Render("│") + line + borderStyle.Render("│")
	}

	return top +
		"\n" +
		strings.Join(bodyLines, "\n") +
		"\n" +
		bottom
}

func (m Model) renderDetails() string {
	title := " details "
	titleStyle := lipgloss.NewStyle().Background(headerCommandKeyStyle.GetBackground()).Foreground(headerCommandKeyStyle.GetForeground())

	if m.resource != nil {
		title = titleStyle.Render(fmt.Sprintf("%s details", m.resource.Kind()))
	}

	if m.resource != nil && m.detailID != "" {
		title = titleStyle.Render(fmt.Sprintf("%s/%s", m.resource.Kind(), m.detailID))
	}

	title = fmt.Sprintf(" %s ", title)
	innerWidth := max(m.width-2, 1)

	title = ansi.Truncate(title, innerWidth, "…")
	titleWidth := lipgloss.Width(title)
	remaining := max(innerWidth-titleWidth, 0)

	left := remaining / 2
	right := remaining - left

	borderStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.skin.Main.Foreground)).
		Background(lipgloss.Color(m.skin.Main.Background))

	top := borderStyle.Render("┌"+repeat("─", left)) +
		preserveBackground(title, lipgloss.Color(m.skin.Main.Background)) +
		borderStyle.Render(repeat("─", right)+"┐")

	bottom := borderStyle.Render(
		"└" +
			repeat("─", innerWidth) +
			"┘",
	)

	body := m.detailViewport.View()
	bodyLines := strings.Split(body, "\n")

	scrollbar := m.renderDetailScrollbar()
	var scrollbarLines []string

	if scrollbar != "" {
		scrollbarLines = strings.Split(scrollbar, "\n")
	}

	for i, line := range bodyLines {
		line = ansi.Truncate(line, innerWidth, "")
		lineWidth := lipgloss.Width(line)

		if lineWidth < innerWidth {
			line += strings.Repeat(" ", innerWidth-lineWidth)
		}

		rightBorder := borderStyle.Render("│")

		if i < len(scrollbarLines) {
			rightBorder = scrollbarLines[i]
		}

		bodyLines[i] =
			borderStyle.Render("│") +
				preserveBackground(detailBodyStyle.Render(line), lipgloss.Color(m.skin.Main.Background)) +
				rightBorder
	}

	return top +
		"\n" +
		strings.Join(bodyLines, "\n") +
		"\n" +
		bottom
}

func (m Model) renderDetailScrollbar() string {
	height := m.detailViewport.Height

	if height <= 0 || m.detailViewport.TotalLineCount() <= height {
		return ""
	}

	totalLines := m.detailViewport.TotalLineCount()
	maxOffset := max(totalLines-height, 1)

	thumbHeight := max(height*height/totalLines, 1)
	thumbHeight = min(thumbHeight, height)

	thumbTravel := height - thumbHeight
	thumbStart := m.detailViewport.YOffset * thumbTravel / maxOffset

	lines := make([]string, height)

	for i := range lines {
		if i >= thumbStart && i < thumbStart+thumbHeight {
			lines[i] = detailScrollbarThumbStyle.Render("█")
		} else {
			lines[i] = detailScrollbarTrackStyle.Render("│")
		}
	}

	return strings.Join(lines, "\n")
}

func overlayCenter(background, foreground string) string {
	bg := strings.Split(background, "\n")
	fg := strings.Split(foreground, "\n")

	bgWidth := 0
	for _, line := range bg {
		bgWidth = max(bgWidth, ansi.StringWidth(line))
	}

	fgWidth := 0
	for _, line := range fg {
		fgWidth = max(fgWidth, ansi.StringWidth(line))
	}

	x := max((bgWidth-fgWidth)/2, 0)
	y := max((len(bg)-len(fg))/2, 0)

	for i, fgLine := range fg {
		bgIndex := y + i
		if bgIndex >= len(bg) {
			break
		}

		width := ansi.StringWidth(fgLine)

		left := ansi.Cut(bg[bgIndex], 0, x)
		right := ansi.Cut(bg[bgIndex], x+width, bgWidth)

		bg[bgIndex] = left + fgLine + right
	}

	return strings.Join(bg, "\n")
}

func (m Model) renderErrorModal() string {
	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.skin.Main.Foreground)).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Faint(true)

	hint := hintStyle.Render("Press ") +
		modalButtonStyle.Render(" Esc ") +
		hintStyle.Render(" or ") +
		modalButtonStyle.Render(" Enter ") +
		hintStyle.Render(" to dismiss")

	content := errorTitleStyle.Render("Error") +
		"\n\n" +
		m.errorViewport.View() +
		"\n\n" +
		hint

	modal := errorModalStyle.Render(content)

	scrollbar := m.renderErrorScrollbar()
	if scrollbar == "" {
		return modal
	}

	lines := strings.Split(modal, "\n")
	scrollbarLines := strings.Split(scrollbar, "\n")

	// One border row, one padding row, title row,
	// one blank row, then the viewport.
	const viewportStartRow = 4

	for i, scrollbarLine := range scrollbarLines {
		row := viewportStartRow + i

		if row >= len(lines)-1 {
			break
		}

		line := lines[row]
		width := ansi.StringWidth(line)

		// Preserve everything except the final border cell.
		lines[row] = ansi.Cut(line, 0, width-1) + scrollbarLine
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderErrorScrollbar() string {
	height := m.errorViewport.Height

	if height <= 0 || m.errorViewport.TotalLineCount() <= height {
		return ""
	}

	totalLines := m.errorViewport.TotalLineCount()
	maxOffset := max(totalLines-height, 1)

	thumbHeight := max(height*height/totalLines, 1)
	thumbHeight = min(thumbHeight, height)

	thumbTravel := height - thumbHeight
	thumbStart := m.errorViewport.YOffset * thumbTravel / maxOffset

	lines := make([]string, height)

	for i := range lines {
		if i >= thumbStart && i < thumbStart+thumbHeight {
			lines[i] = errorScrollbarThumbStyle.Render("█")
		} else {
			lines[i] = errorScrollbarTrackStyle.Render("│")
		}
	}

	return strings.Join(lines, "\n")
}

func (m *Model) resizeErrorViewport() {
	const (
		modalWidth      = 60
		horizontalTrim  = 4
		scrollbarWidth  = 2
		verticalTrim    = 8
		maxVisibleLines = 12
	)

	contentWidth := modalWidth - horizontalTrim - scrollbarWidth
	m.errorViewport.Width = contentWidth

	if m.err == nil {
		m.errorViewport.Height = 1
		return
	}

	wrapped := lipgloss.NewStyle().
		Width(contentWidth).
		Render(m.err.Error())

	m.errorViewport.SetContent(wrapped)

	contentHeight := lipgloss.Height(wrapped)
	availableHeight := max(m.height-verticalTrim, 1)

	m.errorViewport.Height = max(
		min(contentHeight, availableHeight, maxVisibleLines),
		1,
	)

	m.errorViewport.SetYOffset(
		min(
			m.errorViewport.YOffset,
			max(contentHeight-m.errorViewport.Height, 0),
		),
	)
}

func (m Model) renderFormModal() string {
	if m.form == nil {
		return ""
	}

	const viewportStartRow = 1

	content := m.renderFormHeading() + "\n\n" + m.form.View()

	modal := formModalStyle.
		Width(m.formWidth()).
		Render(content)

	scrollbar := m.renderFormScrollbar(lipgloss.Height(modal) - 2)
	if scrollbar == "" {
		return restoreDefaultBackground(
			modal,
			lipgloss.Color(m.skin.Main.Background),
		)
	}

	lines := strings.Split(modal, "\n")
	scrollbarLines := strings.Split(scrollbar, "\n")

	for i, scrollbarLine := range scrollbarLines {
		row := viewportStartRow + i

		if row >= len(lines)-1 {
			break
		}

		line := lines[row]
		width := ansi.StringWidth(line)

		lines[row] = ansi.Cut(line, 0, width-1) + scrollbarLine
	}

	return restoreDefaultBackground(
		strings.Join(lines, "\n"),
		lipgloss.Color(m.skin.Main.Background),
	)
}

func (m Model) renderFormScrollbar(trackHeight int) string {
	height, totalLines, offset := m.formScrollMetrics()

	if trackHeight <= 0 || height <= 0 || totalLines <= height {
		return ""
	}

	maxOffset := totalLines - height

	thumbHeight := max(trackHeight*height/totalLines, 1)
	thumbHeight = min(thumbHeight, trackHeight)

	thumbTravel := trackHeight - thumbHeight
	thumbStart := offset * thumbTravel / maxOffset

	lines := make([]string, trackHeight)

	for i := range lines {
		if i >= thumbStart && i < thumbStart+thumbHeight {
			lines[i] = detailScrollbarThumbStyle.Render("█")
		} else {
			lines[i] = detailScrollbarTrackStyle.Render("│")
		}
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderFormHeading() string {
	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(m.skin.Main.Foreground)).
		Background(lipgloss.Color(m.skin.Main.Background)).
		Faint(true)

	content := formTitleStyle.Render(m.formDefinition.Title)

	if m.formDefinition.Description != "" {
		content += "\n" +
			hintStyle.Render(m.formDefinition.Description)
	}

	return content
}
