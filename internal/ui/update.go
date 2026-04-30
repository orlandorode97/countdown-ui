package ui

import (
	"context"
	"fmt"
	"time"

	"countdown-tui/internal/auth"
	"countdown-tui/internal/calendar"
	"countdown-tui/internal/config"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/oauth2"
)

func Update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
	case "r":
		client, ok := m.CalendarSvc.(*calendar.Client)
		if !ok {
			return m, nil
		}
		return m, fetchCalendarEvents(client)
		case "up", "k":
			if m.ScrollPos > 0 {
				m.ScrollPos--
			}
	case "down", "j":
		if len(m.DescLines) > 0 {
			descHeight := m.getDescHeight()
			maxScroll := len(m.DescLines) - descHeight
			if maxScroll < 0 {
				maxScroll = 0
			}
			if m.ScrollPos < maxScroll {
				m.ScrollPos++
			}
		}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		if m.NextEvent != nil && m.NextEvent.Description != "" {
			desc := renderHTMLToText(m.NextEvent.Description)
			availWidth := m.Width - 4
			if availWidth < 20 {
				availWidth = 20
			}
			m.DescLines = wrapLines(desc, availWidth)
			descHeight := m.getDescHeight()
			maxScroll := len(m.DescLines) - descHeight
			if maxScroll < 0 {
				maxScroll = 0
			}
			if m.ScrollPos > maxScroll {
				m.ScrollPos = maxScroll
			}
		}

	case AuthDataMsg:
		m.UserCode = msg.UserCode
		m.VerificationURI = msg.VerificationURI
		m.DeviceCode = msg.DeviceCode
		m.AuthExpiry = msg.Expiry
		m.AuthInterval = msg.Interval
		m.AuthState = AuthStateNeedAuth
		return m, pollForToken(m)

	case AuthSuccessMsg:
		m.Token = msg.Token
		m.AuthState = AuthStateAuthenticated
		if err := saveTokenAndInit(msg.Token, &m); err != nil {
			m.AuthState = AuthStateError
			m.AuthError = err.Error()
			return m, nil
		}
		client, ok := m.CalendarSvc.(*calendar.Client)
		if !ok {
			return m, nil
		}
		return m, tea.Batch(
			fetchCalendarEvents(client),
			tickCmd(),
		)

	case AuthErrorMsg:
		m.AuthState = AuthStateError
		m.AuthError = msg.Error

	case CalendarRefreshMsg:
		m.NextEvent = msg.Event
		m.LastRefresh = time.Now()
		m.ScrollPos = 0
		if msg.Event != nil && msg.Event.Description != "" {
			desc := renderHTMLToText(msg.Event.Description)
			availWidth := m.Width
			if availWidth == 0 {
				availWidth = 80
			}
			availWidth -= 4
			if availWidth < 20 {
				availWidth = 20
			}
			m.DescLines = wrapLines(desc, availWidth)
		} else {
			m.DescLines = nil
		}
		return m, tea.Tick(15*time.Second, func(t time.Time) tea.Msg {
			return CalendarFetchMsg{}
		})

	case CalendarErrorMsg:
		m.LastError = msg.Error
		return m, tea.Tick(15*time.Second, func(t time.Time) tea.Msg {
			return CalendarFetchMsg{}
		})

	case CalendarFetchMsg:
		client, ok := m.CalendarSvc.(*calendar.Client)
		if !ok {
			return m, nil
		}
		return m, fetchCalendarEvents(client)

	case TickMsg:
		if m.NextEvent == nil {
			return m, tickCmd()
		}
		now := time.Now()
		if now.After(m.NextEvent.EndTime) {
			m.TimeUntil = 0
			m.NextEvent = nil
			client, ok := m.CalendarSvc.(*calendar.Client)
			if ok {
				return m, fetchCalendarEvents(client)
			}
		} else if now.Before(m.NextEvent.StartTime) {
			m.TimeUntil = m.NextEvent.StartTime.Sub(now)
		} else {
			m.TimeUntil = -now.Sub(m.NextEvent.StartTime)
		}
		return m, tickCmd()
	}

	return m, nil
}

func fetchCalendarEvents(client *calendar.Client) tea.Cmd {
	return func() tea.Msg {
		event, err := client.GetNextEvent()
		if err != nil {
			return CalendarErrorMsg{Error: err.Error()}
		}
		return CalendarRefreshMsg{Event: event}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func startAuthFlow() tea.Msg {
	a, err := auth.New("credentials.json")
	if err != nil {
		return AuthErrorMsg{Error: fmt.Errorf("auth: %w", err).Error()}
	}
	ctx := context.Background()
	data, err := a.StartDeviceAuth(ctx)
	if err != nil {
		return AuthErrorMsg{Error: fmt.Errorf("device auth: %w", err).Error()}
	}
	return AuthDataMsg{
		UserCode:        data.UserCode,
		VerificationURI: data.VerificationURI,
		DeviceCode:      data.DeviceCode,
		Expiry:          data.Expiry,
		Interval:        data.Interval,
	}
}

func saveTokenAndInit(token *oauth2.Token, m *Model) error {
	if token == nil {
		return fmt.Errorf("cannot initialize: token is nil")
	}
	store, err := config.NewTokenStore()
	if err != nil {
		return fmt.Errorf("token store: %w", err)
	}
	if err := store.Save(token); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	a, err := auth.New("credentials.json")
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	srv, err := a.CreateCalendarClient(token)
	if err != nil {
		return fmt.Errorf("calendar client: %w", err)
	}
	client := calendar.NewClient(srv)
	m.CalendarSvc = client
	return nil
}

func pollForToken(m Model) tea.Cmd {
	return func() tea.Msg {
		a, err := auth.New("credentials.json")
		if err != nil {
			return AuthErrorMsg{Error: fmt.Errorf("auth: %w", err).Error()}
		}
		data := &auth.DeviceAuthData{
			UserCode:        m.UserCode,
			DeviceCode:      m.DeviceCode,
			VerificationURI: m.VerificationURI,
			Expiry:          m.AuthExpiry,
			Interval:        m.AuthInterval,
		}
		ctx := context.Background()
		token, err := a.WaitForToken(ctx, data)
		if err != nil {
			return AuthErrorMsg{Error: fmt.Errorf("token polling: %w", err).Error()}
		}
		if token == nil {
			return AuthErrorMsg{Error: "token polling returned nil token"}
		}
		return AuthSuccessMsg{Token: token}
	}
}
