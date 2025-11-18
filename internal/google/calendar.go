package google

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type CalendarService struct {
	service *calendar.Service
	ctx     context.Context
}

type Event struct {
	ID          string
	Summary     string
	Description string
	Start       string
	End         string
	HtmlLink    string
}

func NewCalendarService() (*CalendarService, error) {
	ctx := context.Background()
	client, err := getClient(ctx, calendar.CalendarScope)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	srv, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create calendar service: %w", err)
	}

	return &CalendarService{
		service: srv,
		ctx:     ctx,
	}, nil
}

func (cs *CalendarService) ListUpcomingEvents(maxResults int64) ([]Event, error) {
	t := time.Now().Format(time.RFC3339)

	events, err := cs.service.Events.List("primary").
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(t).
		MaxResults(maxResults).
		OrderBy("startTime").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve events: %w", err)
	}

	result := make([]Event, 0, len(events.Items))
	for _, item := range events.Items {
		start := item.Start.DateTime
		if start == "" {
			start = item.Start.Date
		}

		end := item.End.DateTime
		if end == "" {
			end = item.End.Date
		}

		result = append(result, Event{
			ID:          item.Id,
			Summary:     item.Summary,
			Description: item.Description,
			Start:       start,
			End:         end,
			HtmlLink:    item.HtmlLink,
		})
	}

	return result, nil
}

func (cs *CalendarService) CreateEvent(summary, description, startTime, endTime string) (*Event, error) {
	event := &calendar.Event{
		Summary:     summary,
		Description: description,
		Start: &calendar.EventDateTime{
			DateTime: startTime,
			TimeZone: "Asia/Seoul",
		},
		End: &calendar.EventDateTime{
			DateTime: endTime,
			TimeZone: "Asia/Seoul",
		},
	}

	createdEvent, err := cs.service.Events.Insert("primary", event).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return &Event{
		ID:          createdEvent.Id,
		Summary:     createdEvent.Summary,
		Description: createdEvent.Description,
		Start:       createdEvent.Start.DateTime,
		End:         createdEvent.End.DateTime,
		HtmlLink:    createdEvent.HtmlLink,
	}, nil
}

func (cs *CalendarService) GetFreeBusy(timeMin, timeMax time.Time) ([]*calendar.TimePeriod, error) {
	req := &calendar.FreeBusyRequest{
		TimeMin: timeMin.Format(time.RFC3339),
		TimeMax: timeMax.Format(time.RFC3339),
		Items: []*calendar.FreeBusyRequestItem{
			{Id: "primary"},
		},
	}

	resp, err := cs.service.Freebusy.Query(req).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to query free/busy: %w", err)
	}

	if calData, ok := resp.Calendars["primary"]; ok {
		return calData.Busy, nil
	}

	return nil, nil
}
