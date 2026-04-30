package calendar

import (
	"time"

	calendar "google.golang.org/api/calendar/v3"
)

type Event struct {
	Summary     string
	Description string
	Location    string
	StartTime   time.Time
	EndTime     time.Time
	IsAllDay    bool
}

type Client struct {
	srv *calendar.Service
}

func NewClient(srv *calendar.Service) *Client {
	return &Client{srv: srv}
}

func (c *Client) GetNextEvent() (*Event, error) {
	now := time.Now()

	startOfWindow := now.Add(-24 * time.Hour)
	endOfWindow := now.AddDate(0, 0, 7)

	// List all calendars
	calendarList, err := c.srv.CalendarList.List().Do()
	if err != nil {
		return nil, err
	}

	// Collect events from all calendars
	var allEvents []*calendar.Event
	for _, cal := range calendarList.Items {
		// Only show events from primary calendar
		if !cal.Primary {
			continue
		}

		// Fetch events with TimeMin filter
		events, err := c.srv.Events.List(cal.Id).
			ShowDeleted(false).
			SingleEvents(true).
			TimeMin(startOfWindow.Format(time.RFC3339)).
			TimeMax(endOfWindow.Format(time.RFC3339)).
			OrderBy("startTime").
			MaxResults(100).
			Do()
		if err != nil {
			continue
		}

		allEvents = append(allEvents, events.Items...)
	}

	// Sort all events by start time (insertion sort)
	for i := 0; i < len(allEvents)-1; i++ {
		for j := i + 1; j < len(allEvents); j++ {
			evI := convertEvent(allEvents[i])
			evJ := convertEvent(allEvents[j])
			if evI.StartTime.After(evJ.StartTime) {
				allEvents[i], allEvents[j] = allEvents[j], allEvents[i]
			}
		}
	}

	for _, item := range allEvents {
		ev := convertEvent(item)
		duration := ev.EndTime.Sub(ev.StartTime)

		// Skip all-day events and events longer than 24 hours
		if ev.IsAllDay || duration >= 24*time.Hour {
			continue
		}

		if ev.EndTime.After(now) {
			return ev, nil
		}
	}

	return nil, nil
}

func convertEvent(e *calendar.Event) *Event {
	event := &Event{
		Summary:     e.Summary,
		Description: e.Description,
		Location:    e.Location,
	}

	if e.Start.DateTime != "" {
		if t, err := time.Parse(time.RFC3339, e.Start.DateTime); err == nil {
			event.StartTime = t
		}
		if t, err := time.Parse(time.RFC3339, e.End.DateTime); err == nil {
			event.EndTime = t
		}
		event.IsAllDay = false
	} else if e.Start.Date != "" {
		if t, err := time.Parse("2006-01-02", e.Start.Date); err == nil {
			event.StartTime = t
		}
		if t, err := time.Parse("2006-01-02", e.End.Date); err == nil {
			event.EndTime = t
		}
		event.IsAllDay = true
	}

	return event
}
