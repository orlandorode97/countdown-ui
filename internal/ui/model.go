package ui

import (
	"time"

	"countdown-tui/internal/calendar"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/oauth2"
)

type AuthState int

const (
	AuthStateLoading AuthState = iota
	AuthStateNeedAuth
	AuthStateAuthenticated
	AuthStateError
)

type Model struct {
	// Auth state
	AuthState       AuthState
	UserCode        string
	VerificationURI string
	DeviceCode      string
	AuthExpiry      time.Time
	AuthInterval    int
	AuthError       string

	// Calendar data
	NextEvent    *calendar.Event
	TimeUntil    time.Duration
	CalendarSvc  interface{}
	Token        *oauth2.Token

	// UI
	Width       int
	Height      int
	LastError   string

	// Refresh timer
	LastRefresh time.Time
}

type AuthSuccessMsg struct {
	Token *oauth2.Token
}

type AuthErrorMsg struct {
	Error string
}

type TickMsg time.Time

type CalendarRefreshMsg struct {
	Event *calendar.Event
}

type CalendarErrorMsg struct {
	Error string
}

type CalendarFetchMsg struct{}

type AuthDataMsg struct {
	UserCode        string
	VerificationURI string
	DeviceCode      string
	Expiry          time.Time
	Interval        int
}

func InitialModel() Model {
	return Model{
		AuthState: AuthStateLoading,
	}
}

func (m Model) Init() tea.Cmd {
	// If not authenticated, start auth flow
	if m.AuthState != AuthStateAuthenticated {
		return startAuthFlow
	}
	// If authenticated and calendar service is available, fetch events + start tick
	if client, ok := m.CalendarSvc.(*calendar.Client); ok {
		return tea.Batch(
			fetchCalendarEvents(client),
			tickCmd(),
		)
	}
	// Fallback: just start tick (events will be fetched after auth)
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return Update(m, msg)
}

func (m Model) View() tea.View {
	return View(m)
}
