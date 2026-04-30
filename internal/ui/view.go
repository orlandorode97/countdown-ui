package ui

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"countdown-tui/internal/calendar"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func renderHTMLToText(s string) string {
	// Check if content looks like HTML (contains tags)
	if !strings.ContainsAny(s, "<>") {
		return strings.TrimSpace(s)
	}

	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return strings.TrimSpace(s)
	}

	var b strings.Builder
	renderNode(&b, doc, 0)
	result := strings.TrimSpace(b.String())
	// Collapse multiple newlines
	lines := strings.Split(result, "\n")
	var out []string
	for i, line := range lines {
		if i > 0 && strings.TrimSpace(line) == "" && strings.TrimSpace(lines[i-1]) == "" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func wrapLines(text string, width int) []string {
	lines := strings.Split(text, "\n")
	var result []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			result = append(result, "")
			continue
		}

		// Wrap long lines
		for len(line) > width {
			// Find last space within width
			split := width
			if idx := strings.LastIndex(line[:width], " "); idx > 0 {
				split = idx
			}
			result = append(result, strings.TrimSpace(line[:split]))
			line = strings.TrimSpace(line[split:])
		}
		if line != "" {
			result = append(result, line)
		}
	}

	return result
}

func renderNode(b *strings.Builder, n *html.Node, depth int) {
	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			indent := strings.Repeat("  ", depth)
			b.WriteString(indent + text + " ")
		}
	}

	if n.Type == html.ElementNode {
		switch n.DataAtom {
		case atom.Br:
			b.WriteString("\n")
		case atom.Li:
			b.WriteString("\n")
		case atom.Ul, atom.Ol:
			b.WriteString("\n")
			depth++
		case atom.Blockquote:
			depth++
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(b, c, depth)
	}

	if n.Type == html.ElementNode {
		switch n.DataAtom {
		case atom.Ul, atom.Ol:
			depth--
		case atom.Blockquote:
			depth--
		}
	}
}

	var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7C3AED")).
		Padding(0, 1)

	countdownStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#06B6D4")).
		Bold(true)

	countdownLabelStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#94A3B8")).
		Align(lipgloss.Center)

	eventBoxStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E2E8F0"))

	eventTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F472B6")).
		Bold(true)

	eventTimeStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#34D399"))

	eventLocationStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FB923C"))

	descStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#94A3B8"))

	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EF4444")).
		Bold(true)

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Align(lipgloss.Center)

	noEventsStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Italic(true).
		Align(lipgloss.Center)

	inProgressStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F59E0B")).
		Bold(true)
)

func View(m Model) tea.View {
	var content string

	switch m.AuthState {
	case AuthStateLoading:
		content = "Loading..."

	case AuthStateNeedAuth:
		content = renderAuthScreen(m)

	case AuthStateAuthenticated:
		content = renderMainScreen(m)

	case AuthStateError:
		content = renderErrorScreen(m)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func renderAuthScreen(m Model) string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("Google Calendar Countdown TUI"))
	s.WriteString("\n\n")
	s.WriteString("Please authenticate with Google:\n\n")
	s.WriteString(fmt.Sprintf("1. Visit: %s\n", m.VerificationURI))
	s.WriteString(fmt.Sprintf("2. Enter code: %s\n\n", m.UserCode))
	s.WriteString("Waiting for authentication...")
	s.WriteString("\n(The app is polling for authorization)")

	return s.String()
}

func renderMainScreen(m Model) string {
	var s strings.Builder

	// Title
	s.WriteString(titleStyle.Render("⏱ Google Calendar Countdown"))
	s.WriteString("\n")

	// Countdown or no events
	if m.NextEvent == nil {
		s.WriteString(noEventsStyle.Render("— No more events today —"))
		s.WriteString("\n")
	} else {
		renderCountdown(&s, m.TimeUntil)
	}

	// Event details
	if m.NextEvent != nil {
		descHeight := m.getDescHeight()
		eventDetails := renderEventDetails(m.NextEvent, m.Width, m.DescLines, m.ScrollPos, descHeight)
		s.WriteString(eventDetails)
	}

	// Error message if any
	if m.LastError != "" {
		s.WriteString("\n")
		s.WriteString(errorStyle.Render("⚠ " + m.LastError))
	}

	// Help - only show if terminal is tall enough
	renderHelp(&s, m.Height)

	return s.String()
}

func renderCountdown(s *strings.Builder, timeUntil time.Duration) {
	if timeUntil > 0 {
		// Event hasn't started yet
		countdownStr := formatDuration(timeUntil)
		largeText := RenderLargeText(countdownStr)
		s.WriteString(countdownStyle.Render(largeText))
		s.WriteString("\n")
		s.WriteString(countdownLabelStyle.Render("time remaining"))
	} else {
		// Event is in progress - show elapsed time
		elapsed := formatDuration(-timeUntil)
		largeText := RenderLargeText(elapsed)
		s.WriteString(countdownStyle.Render(largeText))
		s.WriteString("\n")
		s.WriteString(inProgressStyle.Render("● IN PROGRESS"))
	}
	s.WriteString("\n")
}

func renderHelp(s *strings.Builder, height int) {
	if height > 20 {
		s.WriteString("\n\n")
		s.WriteString(helpStyle.Render("q quit • r refresh"))
	} else if height > 15 {
		s.WriteString("\n")
		s.WriteString(helpStyle.Render("q quit • r refresh"))
	}
}

func renderEventDetails(event *calendar.Event, width int, descLines []string, scrollPos int, descHeight int) string {
	var s strings.Builder

	// Title and time on same line
	title := eventTitleStyle.Render(event.Summary)

	var timeStr string
	if !event.IsAllDay {
		startTime := event.StartTime.Format("3:04 PM")
		endTime := event.EndTime.Format("3:04 PM")
		timeStr = eventTimeStyle.Render(fmt.Sprintf("· %s – %s", startTime, endTime))
	} else {
		timeStr = eventTimeStyle.Render("· All Day")
	}

	s.WriteString(title + " " + timeStr)

	if event.Location != "" {
		s.WriteString("\n")
		s.WriteString(eventLocationStyle.Render("📍 " + event.Location))
	}

	if len(descLines) > 0 {
		s.WriteString("\n")
		availWidth := width - 4
		if availWidth < 20 {
			availWidth = 20
		}

	// Show visible lines based on scroll position
	end := scrollPos + descHeight
	if end > len(descLines) {
		end = len(descLines)
	}

	for i := scrollPos; i < end; i++ {
		s.WriteString(descStyle.Width(availWidth).Render(descLines[i]))
		if i < end-1 {
			s.WriteString("\n")
		}
	}

	// Show scroll indicator if content is scrollable
	if len(descLines) > descHeight {
		s.WriteString("\n")
		s.WriteString(errorStyle.Render(fmt.Sprintf("↓ %d/%d ↓", scrollPos+descHeight, len(descLines))))
	}
	}

	return s.String()
}

func renderErrorScreen(m Model) string {
	var s strings.Builder

	s.WriteString(errorStyle.Render("Error"))
	s.WriteString("\n\n")
	s.WriteString(m.AuthError)
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("Press q to quit"))

	return s.String()
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		return "00:00:00"
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}
