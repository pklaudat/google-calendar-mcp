package tools

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type GoogleCalendarAPI struct {
	context *context.Context
	client  *calendar.Service
}

type CalendarData struct {
	Id string `json:"id" jsonschema:"the google calendar id"`
}

type EmptyInput struct{}

type CalendarItem struct {
	Id          string `json:"id,omitempty"`
	Summary     string `json:"summary"`
	Description string `json:"description,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
	AccessRole  string `json:"accessRole,omitempty"`
}

type ListOutput struct {
	Result []CalendarItem `json:"id"`
}

func NewCalendarTool(ctx context.Context, credential string) *GoogleCalendarAPI {

	data, err := os.ReadFile("credentials.json")
	if err != nil {
		log.Fatal(err)
	}

	client, err := calendar.NewService(ctx, option.WithAuthCredentialsJSON(option.ServiceAccount, data))
	if err != nil {
		log.Fatalf("Failed to authenticate with Google Calendar API: %v", err)
	}

	return &GoogleCalendarAPI{
		context: &ctx,
		client:  client,
	}
}

func (g *GoogleCalendarAPI) ListCalendarsTool(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, ListOutput, error) {
	calendars, err := g.client.CalendarList.List().Do()
	if err != nil {
		return nil, ListOutput{}, fmt.Errorf("failed to list available calendars: %w", err)
	}

	result := make([]CalendarItem, 0)

	for _, c := range calendars.Items {
		result = append(result, CalendarItem{
			Id:          c.Id,
			Summary:     c.Summary,
			Description: c.Description,
			TimeZone:    c.TimeZone,
			AccessRole:  c.AccessRole,
		})
	}

	return nil, ListOutput{
		Result: result,
	}, nil
}

func (g *GoogleCalendarAPI) CreateCalendarTool(ctx context.Context, req *mcp.CallToolRequest, input CalendarItem) (*mcp.CallToolResult, *calendar.Calendar, error) {
	payload := calendar.Calendar{
		Summary:     input.Summary,
		Description: input.Description,
		Id:          input.Id,
		TimeZone:    input.TimeZone,
	}

	resp, err := g.client.Calendars.Insert(&payload).Do()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create the calendar: %w", err)
	}

	return nil, resp, nil
}

func (g *GoogleCalendarAPI) DeleteCalendarTool(ctx context.Context, req *mcp.CallToolRequest, input CalendarData) (*mcp.CallToolResult, EmptyInput, error) {
	err := g.client.Calendars.Delete(input.Id).Do()
	if err != nil {
		return nil, EmptyInput{}, fmt.Errorf("failed to delete the calendar with ID %s: %w", input.Id, err)
	}

	return nil, EmptyInput{}, nil
}
