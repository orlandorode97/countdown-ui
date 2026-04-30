# Privacy Policy

**Last updated:** April 30, 2026

## Overview

Countdown TUI is a local command-line application that displays your Google Calendar upcoming events as a countdown timer. This privacy policy explains how the application accesses and handles your data.

## Data Accessed

The application requests read-only access to your Google Calendar events (`https://www.googleapis.com/auth/calendar.readonly`) to:
- Display upcoming events in your terminal
- Show event title, time, location, and description
- Calculate time remaining until your next event

## Data Storage

- **OAuth Token**: Your Google OAuth token is stored locally on your device at `~/.config/countdown-tui/token.json`
- **No cloud storage**: No data is transmitted to any server other than Google's APIs
- **No analytics**: The application does not collect usage data, crash reports, or telemetry

## Data Usage

- Calendar data is fetched directly from Google Calendar API and displayed locally in your terminal
- Event data is only held in memory while the application is running
- No calendar data is logged, saved to files, or shared with third parties

## Third-Party Services

The only third-party service used is the **Google Calendar API**. Your interaction with Google is governed by [Google's Privacy Policy](https://policies.google.com/privacy).

## Credentials

- **credentials.json**: Google OAuth client configuration (obtained from Google Cloud Console)
- This file is not included in the repository and must be provided by the user
- The file is only used to initiate the OAuth flow with Google

## Open Source

This application is open source and available at: https://github.com/yourusername/countdown

## Contact

For questions about this privacy policy or the application, please open an issue on the GitHub repository.

## Changes

Any changes to this privacy policy will be reflected in the application repository.
