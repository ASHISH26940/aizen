package gmail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Event struct {
	ID          string
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
}

type CalendarSummary struct {
	Account    Account
	TodayCount int
	Events     []Event
}

func (s *Service) AnalyzeCalendarToday(ctx context.Context, account Account, tz *time.Location) (CalendarSummary, error) {
	if tz == nil {
		tz = time.Local
	}

	s.reportProgress("Refreshing Google Calendar access token...")
	token, err := s.refreshAccessToken(ctx, account, calendarScope)
	if err != nil {
		return CalendarSummary{}, err
	}

	now := time.Now().In(tz)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tz)
	endOfDay := startOfDay.Add(24 * time.Hour)

	s.reportProgress("Pulling today's calendar events...")
	events, err := s.listCalendarEvents(ctx, account.Email, token, startOfDay, endOfDay)
	if err != nil {
		return CalendarSummary{}, err
	}

	return CalendarSummary{
		Account:    account,
		TodayCount: len(events),
		Events:     events,
	}, nil
}

func (s *Service) listCalendarEvents(ctx context.Context, userEmail, accessToken string, start, end time.Time) ([]Event, error) {
	values := url.Values{}
	values.Set("singleEvents", "true")
	values.Set("orderBy", "startTime")
	values.Set("timeMin", start.Format(time.RFC3339))
	values.Set("timeMax", end.Format(time.RFC3339))
	values.Set("maxResults", "100")

	endpoint := fmt.Sprintf("https://www.googleapis.com/calendar/v3/calendars/%s/events?%s", url.PathEscape("primary"), values.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar list failed for %s: %s", userEmail, string(body))
	}

	var calendarResp struct {
		Items []struct {
			ID          string `json:"id"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Location    string `json:"location"`
			Start       struct {
				Date     string `json:"date"`
				DateTime string `json:"dateTime"`
			} `json:"start"`
			End struct {
				Date     string `json:"date"`
				DateTime string `json:"dateTime"`
			} `json:"end"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &calendarResp); err != nil {
		return nil, err
	}

	events := make([]Event, 0, len(calendarResp.Items))
	for _, item := range calendarResp.Items {
		event, err := parseCalendarEvent(item.ID, item.Summary, item.Description, item.Location, item.Start.DateTime, item.Start.Date, item.End.DateTime, item.End.Date)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

func parseCalendarEvent(id, summary, description, location, startDateTime, startDate, endDateTime, endDate string) (Event, error) {
	event := Event{
		ID:          id,
		Summary:     strings.TrimSpace(summary),
		Description: strings.TrimSpace(description),
		Location:    strings.TrimSpace(location),
	}

	if startDateTime != "" {
		start, err := time.Parse(time.RFC3339, startDateTime)
		if err != nil {
			return Event{}, err
		}
		event.Start = start

		end, err := time.Parse(time.RFC3339, endDateTime)
		if err != nil {
			return Event{}, err
		}
		event.End = end
		return event, nil
	}

	if startDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return Event{}, err
		}
		event.Start = start
		event.AllDay = true

		if endDate != "" {
			end, err := time.Parse("2006-01-02", endDate)
			if err != nil {
				return Event{}, err
			}
			event.End = end
		}

		return event, nil
	}

	return Event{}, errors.New("calendar event is missing a start time")
}
