// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package samples

// [START mcp_prompts_get]
import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// GetPrompt gets a rendered prompt from a Google MCP server (prompts/get).
//
// This sample only prints the prompt messages that the server returns. It
// doesn't send them to a model, so it doesn't run any tools that the prompt
// mentions.
//
// serverURL is the MCP server endpoint, for example
// "https://run.googleapis.com/mcp". projectID is the Google Cloud project to
// use for quota and billing. promptName is the prompt to get, for example
// "deploy". arguments are the prompt arguments. Prompt argument values are
// always strings.
func GetPrompt(ctx context.Context, w io.Writer, serverURL, projectID, promptName string, arguments map[string]string) (*mcp.GetPromptResult, error) {
	httpClient, err := NewAuthorizedHTTPClient(ctx, projectID)
	if err != nil {
		return nil, err
	}
	transport := &mcp.StreamableClientTransport{Endpoint: serverURL, HTTPClient: httpClient}
	client := mcp.NewClient(&mcp.Implementation{Name: "google-mcp-samples", Version: "1.0.0"}, nil)
	// The client negotiates the MCP protocol version with the server.
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", serverURL, err)
	}
	defer session.Close()

	result, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: promptName, Arguments: arguments})
	if err != nil {
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			fmt.Fprintf(w, "prompts/get failed with error %d: %v\n", rpcErr.Code, err)
		} else {
			fmt.Fprintf(w, "prompts/get failed: %v\n", err)
		}
		return nil, fmt.Errorf("prompts/get: %w", err)
	}

	if result.Description != "" {
		fmt.Fprintln(w, result.Description)
	}

	// The rendered messages that an MCP client application passes to a model.
	for _, message := range result.Messages {
		if text, ok := message.Content.(*mcp.TextContent); ok {
			fmt.Fprintf(w, "%s: %s\n", message.Role, text.Text)
		}
	}

	return result, nil
}

// [END mcp_prompts_get]
