# Countdown UI

A terminal user interface (TUI) application that shows a real-time countdown to your next Google Calendar meeting with large text display.

[Privacy Policy](https://orlandorode97.github.io/countdown-ui/privacy.html)

## Features

- **Device Authorization Flow**: Secure Google OAuth2 authentication without embedding a browser
- **Large Text Countdown**: Hours, minutes, and seconds displayed in big characters
- **Meeting Details**: Shows meeting name, time, location, and description
- **Auto-Refresh**: Calendar events refresh every 60 seconds
- **Token Persistence**: OAuth tokens are saved to `~/.config/countdown-tui/token.json`

## Prerequisites

1. **Go 1.21+** installed
2. **Google Cloud Project** with Calendar API enabled
3. **OAuth 2.0 Credentials** (Desktop app type)

## Google Cloud Setup

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Navigate to **APIs & Services** → **Library**
4. Search for "Google Calendar API" and click **Enable**
5. Go to **APIs & Services** → **Credentials**
6. Click **Create Credentials** → **OAuth client ID**
7. Application type: **Desktop app**
8. Name it (e.g., "Countdown TUI")
9. Download the JSON file
10. Rename it to `credentials.json` and place it in the project root

## Quick Install

```bash
git clone <repo-url> countdown
cd countdown
go build -o countdown-tui .
./countdown-tui
```

## Installation

```bash
# Navigate to the project directory
cd countdown

# Build the application
go build -o countdown-tui .

# Run the application
./countdown-tui
```

## First Run

1. Start the application: `./countdown-tui`
2. You'll see a prompt with a URL and a code
3. Visit the URL in your browser
4. Enter the code shown in the TUI
5. Authorize the application to access your Google Calendar
6. The TUI will automatically proceed to show your countdown

## In action
<img width="600" alt="Screen Shot 2022-02-14 at 15 43 03" src="countdown-ui.gif">

## Usage

- The countdown displays time remaining to your next meeting today
- Meeting details appear below the countdown
- Press `q` or `Ctrl+C` to quit the application

## Token Storage

OAuth tokens are stored in `~/.config/countdown-tui/token.json`. Delete this file to force re-authentication.

## Project Structure

```
countdown-tui/
├── main.go                 # Entry point
├── internal/
│   ├── auth/             # Google OAuth2 authentication
│   ├── calendar/         # Google Calendar API client
│   ├── config/           # Token persistence
│   └── ui/               # Bubble Tea TUI components
│       ├── model.go       # Application state
│       ├── update.go      # Message handling
│       ├── view.go        # UI rendering
│       └── bigtext.go     # Large text rendering
├── credentials.json       # Google OAuth credentials (gitignored)
└── README.md
```

## License

MIT
