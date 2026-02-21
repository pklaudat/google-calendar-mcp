# Google Calendar MCP Server

This project is a **Golang MCP (Model Context Protocol) server** designed to interact with the **Google Calendar API**. It provides tools to manage Google Calendar resources, such as listing, creating, and deleting calendars, through the MCP framework.

## Features

- **List Calendars**: Retrieve a list of all calendars associated with a Google account.
- **Create Calendar**: Create a new calendar with specified details.
- **Delete Calendar**: Delete an existing calendar by its ID.
- **MCP Integration**: Tools are registered and exposed via the MCP framework for seamless integration.

## Prerequisites

Before running the project, ensure you have the following:

1. **Golang**: Installed on your system. [Download Go](https://golang.org/dl/).
2. **Google Cloud Project**:
   - A Google Cloud project with the **Google Calendar API** enabled.
   - A service account with the necessary permissions.
   - A `credentials.json` file for the service account.
3. **MCP SDK**: The [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) installed in your project.

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/pklaudat/google-calendar-mcp.git
   cd google-calendar-mcp