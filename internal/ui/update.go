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
			// Manual refresh
			if m.CalendarSvc != nil {
				return m, fetchCalendarEvents(m.CalendarSvc.(*calendar.Client))
			}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case AuthDataMsg:
		m.UserCode = msg.UserCode
		m.VerificationURI = msg.VerificationURI
		m.DeviceCode = msg.DeviceCode
		m.AuthExpiry = msg.Expiry
		m.AuthInterval = msg.Interval
		m.AuthState = AuthStateNeedAuth

		// Start polling for token
		return m, pollForToken(m)

	case AuthSuccessMsg:
		m.Token = msg.Token
		m.AuthState = AuthStateAuthenticated

		if err := saveTokenAndInit(msg.Token, &m); err != nil {
			m.AuthState = AuthStateError
			m.AuthError = err.Error()
			return m, nil
		}

		// Start calendar refresh and tick
		if client, ok := m.CalendarSvc.(*calendar.Client); ok {
			return m, tea.Batch(
				fetchCalendarEvents(client),
				tickCmd(),
			)
		}
		return m, nil

	case AuthErrorMsg:
		m.AuthState = AuthStateError
		m.AuthError = msg.Error

	case CalendarRefreshMsg:
		m.NextEvent = msg.Event
		m.LastRefresh = time.Now()

		// Schedule next refresh in 15 seconds
		return m, tea.Tick(time.Second*15, func(t time.Time) tea.Msg {
			return CalendarFetchMsg{}
		})

	case CalendarErrorMsg:
		m.LastError = msg.Error
		// Schedule next refresh even on error to keep the cycle going
		return m, tea.Tick(time.Second*15, func(t time.Time) tea.Msg {
			return CalendarFetchMsg{}
		})

	case CalendarFetchMsg:
		if client, ok := m.CalendarSvc.(*calendar.Client); ok {
			return m, fetchCalendarEvents(client)
		}

	case TickMsg:
		// Update countdown
		if m.NextEvent != nil {
			now := time.Now()

			// Check if event has ended
			if now.After(m.NextEvent.EndTime) {
				// Event has ended, clear it and refresh calendar
				m.TimeUntil = 0
				m.NextEvent = nil
				if m.CalendarSvc != nil {
					return m, fetchCalendarEvents(m.CalendarSvc.(*calendar.Client))
				}
			} else if now.Before(m.NextEvent.StartTime) {
				// Event hasn't started yet
				m.TimeUntil = m.NextEvent.StartTime.Sub(now)
			} else {
				// Event is in progress
				m.TimeUntil = -now.Sub(m.NextEvent.StartTime) // negative = elapsed
			}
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

	// Start device auth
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
