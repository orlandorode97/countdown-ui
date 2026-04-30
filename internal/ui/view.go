package ui

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"countdown-tui/internal/calendar"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	s = htmlTagRegex.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7C3AED")).
		Background(lipgloss.Color("#1E1E2E")).
		Padding(0, 1)

	countdownStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#06B6D4")).
		Bold(true)

	countdownLabelStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#94A3B8")).
		Align(lipgloss.Center)

	eventBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.HiddenBorder()).
		Padding(1, 2).
		Background(lipgloss.Color("#1E1E2E")).
		Foreground(lipgloss.Color("#E2E8F0"))

	eventTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F472B6")).
		Bold(true).
		MarginBottom(1)

	eventTimeStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#34D399"))

	eventLocationStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FB923C"))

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
	s.WriteString("\n\n")

	// Countdown in large text
	if m.NextEvent != nil {
		if m.TimeUntil > 0 {
			// Event hasn't started yet
			countdownStr := formatDuration(m.TimeUntil)
			largeText := RenderLargeText(countdownStr)
			s.WriteString(countdownStyle.Render(largeText))
			s.WriteString("\n")
			s.WriteString(countdownLabelStyle.Render("time remaining"))
		} else {
			// Event is in progress - show elapsed time
			elapsed := formatDuration(-m.TimeUntil)
			largeText := RenderLargeText(elapsed)
			s.WriteString(countdownStyle.Render(largeText))
			s.WriteString("\n")
			s.WriteString(inProgressStyle.Render("● IN PROGRESS"))
		}
		s.WriteString("\n\n")
	} else {
		s.WriteString(noEventsStyle.Render("— No more events today —"))
		s.WriteString("\n\n")
	}

	// Event details
	if m.NextEvent != nil {
		eventDetails := renderEventDetails(m.NextEvent, m.Width)
		s.WriteString(eventBoxStyle.Render(eventDetails))
	}

	// Error message if any
	if m.LastError != "" {
		s.WriteString("\n")
		s.WriteString(errorStyle.Render("⚠ " + m.LastError))
	}

	// Help
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("q quit • r refresh"))
	
	return s.String()
}

func renderEventDetails(event *calendar.Event, width int) string {
	var s strings.Builder

	s.WriteString(eventTitleStyle.Render("📅 " + event.Summary))

	if !event.IsAllDay {
		startTime := event.StartTime.Format("3:04 PM")
		endTime := event.EndTime.Format("3:04 PM")
		s.WriteString(eventTimeStyle.Render(fmt.Sprintf("🕐 %s – %s", startTime, endTime)))
	} else {
		s.WriteString(eventTimeStyle.Render("📆 All Day Event"))
	}

	if event.Location != "" {
		s.WriteString("\n")
		s.WriteString(eventLocationStyle.Render("📍 " + event.Location))
	}

	if event.Description != "" {
		s.WriteString("\n")
		desc := stripHTML(event.Description)
		// eventBoxStyle has Padding(1, 2), so available width is width - 4
		availWidth := width - 4
		if availWidth < 20 {
			availWidth = 20
		}
		descStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Width(availWidth)
		s.WriteString(descStyle.Render(desc))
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
