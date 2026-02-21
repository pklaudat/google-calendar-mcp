package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pklaudat/google-calendar-mcp/internal/tools"
)

type Input struct {
	Name string `json:"name" jsonschema:"the name of the person to greet"`
}

type Output struct {
	Greeting string `json:"greeting" jsonschema:"the greeting to tell to the user"`
}

func SayHi(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	return nil, Output{Greeting: "Hi " + input.Name}, nil
}

type CalendarListOutput struct {
	Calendars interface{} `json:"calendars"`
}

func registerCalendarTools(server *mcp.Server) {

	apiKey := os.Getenv("GOOGLE_CALENDAR_API_KEY")

	if apiKey == "" {
		log.Fatal("API Key for google calendar not available.")
	}

	calendarTool := tools.NewCalendarTool(context.Background(), apiKey)

	mcp.AddTool(server, &mcp.Tool{Name: "list_google_calendars", Description: "List google calendars available"}, calendarTool.ListCalendarsTool)

	mcp.AddTool(server, &mcp.Tool{Name: "create_google_calendar", Description: "Create new google calendar"}, calendarTool.CreateCalendarTool)

	mcp.AddTool(server, &mcp.Tool{Name: "delete_google_calendar", Description: "Delete google calendar"}, calendarTool.DeleteCalendarTool)

}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "GoogleCalendarMcpGo",
		Version: "1.0.0",
	}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, SayHi)

	registerCalendarTools(server)

	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{},
	)

	http.HandleFunc("/mcp", handler.ServeHTTP)

	log.Println("Starting MCP calculator server on :8080")

	port := os.Getenv("FUNCTIONS_CUSTOMHANDLER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
