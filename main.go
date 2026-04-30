package main

import (
	"fmt"
	"os"

	"countdown-tui/internal/auth"
	"countdown-tui/internal/calendar"
	"countdown-tui/internal/config"
	"countdown-tui/internal/ui"
	tea "charm.land/bubbletea/v2"
	"golang.org/x/oauth2"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	model := ui.InitialModel()

	store, err := config.NewTokenStore()
	if err != nil {
		return fmt.Errorf("token store: %w", err)
	}

	if !store.Exists() {
		return runAuthFlow(model)
	}

	token, err := store.Load()
	if err != nil || !token.Valid() {
		return runAuthFlow(model)
	}

	return runAuthenticated(model, token)
}

func runAuthFlow(model ui.Model) error {
	p := tea.NewProgram(model)
	_, err := p.Run()
	return err
}

func runAuthenticated(model ui.Model, token *oauth2.Token) error {
	model.Token = token
	model.AuthState = ui.AuthStateAuthenticated

	a, err := auth.New("credentials.json")
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}

	srv, err := a.CreateCalendarClient(token)
	if err != nil {
		return fmt.Errorf("calendar client: %w", err)
	}

	client := calendar.NewClient(srv)
	model.CalendarSvc = client

	p := tea.NewProgram(model)
	_, err = p.Run()
	return err
}
