package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"countdown-tui/internal/config"
	"golang.org/x/oauth2"
	calendar "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

const (
	calendarReadonlyScope = calendar.CalendarReadonlyScope
	deviceAuthURL        = "https://oauth2.googleapis.com/device/code"
)

type Auth struct {
	config *oauth2.Config
}

type credentialsFile struct {
	Installed struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
		AuthURI      string `json:"auth_uri"`
		TokenURI     string `json:"token_uri"`
	} `json:"installed"`
}

func New(credentialsPath string) (*Auth, error) {
	b, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read credentials file: %w", err)
	}

	var creds credentialsFile
	if err := json.Unmarshal(b, &creds); err != nil {
		return nil, fmt.Errorf("cannot parse credentials: %w", err)
	}

	config := &oauth2.Config{
		ClientID:     creds.Installed.ClientID,
		ClientSecret: creds.Installed.ClientSecret,
		Scopes:       []string{calendarReadonlyScope},
		Endpoint: oauth2.Endpoint{
			AuthURL:  creds.Installed.AuthURI,
			TokenURL: creds.Installed.TokenURI,
		},
	}

	return &Auth{config: config}, nil
}

func (a *Auth) StartDeviceAuth(ctx context.Context) (*DeviceAuthData, error) {
	resp, err := http.PostForm(deviceAuthURL, map[string][]string{
		"client_id": {a.config.ClientID},
		"scope":     {calendarReadonlyScope},
	})
	if err != nil {
		return nil, fmt.Errorf("device auth request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("cannot read error response: %w", readErr)
		}
		return nil, fmt.Errorf("device auth failed: %s", string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read response: %w", err)
	}

	var data struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_url"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("cannot parse response: %w", err)
	}

	return &DeviceAuthData{
		UserCode:        data.UserCode,
		DeviceCode:      data.DeviceCode,
		VerificationURI: data.VerificationURI,
		Expiry:          time.Now().Add(time.Duration(data.ExpiresIn) * time.Second),
		Interval:        data.Interval,
	}, nil
}

func (a *Auth) WaitForToken(ctx context.Context, data *DeviceAuthData) (*oauth2.Token, error) {
	ticker := time.NewTicker(time.Duration(data.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			token, err := a.pollForToken(data)
			if err != nil {
				return nil, err
			}
			if token != nil {
				return token, nil
			}
			// token is nil, still pending, continue polling
		}
	}
}

func (a *Auth) pollForToken(data *DeviceAuthData) (*oauth2.Token, error) {
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", map[string][]string{
		"client_id":     {a.config.ClientID},
		"client_secret": {a.config.ClientSecret},
		"device_code":   {data.DeviceCode},
		"grant_type":    {"urn:ietf:params:oauth:grant-type:device_code"},
	})
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read token response: %w", err)
	}

	if resp.StatusCode == http.StatusOK {
		return parseTokenResponse(body)
	}

	if !strings.Contains(string(body), "authorization_pending") {
		return nil, fmt.Errorf("token exchange failed: %s", string(body))
	}

	// Still pending, return nil to retry
	return nil, nil
}

func parseTokenResponse(body []byte) (*oauth2.Token, error) {
	var respData struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &respData); err != nil {
		return nil, fmt.Errorf("cannot parse token response: %w", err)
	}

	return &oauth2.Token{
		AccessToken:  respData.AccessToken,
		TokenType:    respData.TokenType,
		RefreshToken: respData.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(respData.ExpiresIn) * time.Second),
	}, nil
}

func (a *Auth) CreateCalendarClient(token *oauth2.Token) (*calendar.Service, error) {
	ctx := context.Background()

	// Create a custom token source that uses device flow refresh
	tokenSource := &deviceTokenSource{
		config:         a.config,
		token:          token,
		refreshTokenStr: token.RefreshToken,
	}

	client := oauth2.NewClient(ctx, tokenSource)

	srv, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("cannot create calendar service: %w", err)
	}

	return srv, nil
}

// deviceTokenSource handles token refresh using the device flow
type deviceTokenSource struct {
	config         *oauth2.Config
	token          *oauth2.Token
	refreshTokenStr string
	mu             sync.Mutex
}

func (s *deviceTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.token.Valid() && time.Until(s.token.Expiry) > 5*time.Minute {
		return s.token, nil
	}

	return s.refreshToken()
}

func (s *deviceTokenSource) refreshToken() (*oauth2.Token, error) {
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", map[string][]string{
		"client_id":     {s.config.ClientID},
		"client_secret": {s.config.ClientSecret},
		"refresh_token": {s.refreshTokenStr},
		"grant_type":    {"refresh_token"},
	})
	if err != nil {
		return nil, fmt.Errorf("token refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read refresh response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed: %s", string(body))
	}

	var respData struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &respData); err != nil {
		return nil, fmt.Errorf("cannot parse refresh response: %w", err)
	}

	token := &oauth2.Token{
		AccessToken:  respData.AccessToken,
		TokenType:    respData.TokenType,
		RefreshToken: s.refreshTokenStr,
		Expiry:       time.Now().Add(time.Duration(respData.ExpiresIn) * time.Second),
	}

	if err := s.saveToken(token); err != nil {
		return nil, err
	}

	return token, nil
}

func (s *deviceTokenSource) saveToken(token *oauth2.Token) error {
	store, err := config.NewTokenStore()
	if err != nil {
		return fmt.Errorf("cannot create token store: %w", err)
	}
	if err := store.Save(token); err != nil {
		return fmt.Errorf("cannot save token: %w", err)
	}
	s.token = token
	return nil
}

type DeviceAuthData struct {
	UserCode        string
	DeviceCode      string
	VerificationURI string
	Expiry          time.Time
	Interval        int
}
