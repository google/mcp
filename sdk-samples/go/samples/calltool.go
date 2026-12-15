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

// [START mcp_tools_call]
import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CallTool calls a tool on a Google MCP server (tools/call) and writes the
// tool's text content and structured content to w.
//
// serverURL is the MCP server endpoint, for example
// "https://cloudquotas.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing. toolName is the tool to call, for
// example "list_quota_infos". arguments are the tool's input arguments, as
// defined by its InputSchema.
func CallTool(w io.Writer, serverURL, projectID, toolName string, arguments map[string]any) error {
	ctx := context.Background()

	httpClient, err := NewAuthorizedHTTPClient(ctx, projectID)
	if err != nil {
		return fmt.Errorf("create authorized client: %w", err)
	}
	transport := &mcp.StreamableClientTransport{Endpoint: serverURL, HTTPClient: httpClient}
	client := mcp.NewClient(&mcp.Implementation{Name: "google-mcp-samples", Version: "1.0.0"}, nil)
	// The client negotiates the MCP protocol version with the server.
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", serverURL, err)
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: toolName, Arguments: arguments})
	if err != nil {
		// Transport, authentication, and protocol errors return an error.
		// JSON-RPC errors are a *jsonrpc.Error with a Code.
		return fmt.Errorf("tools/call: %w", err)
	}

	// Unstructured content, such as text, for the model.
	var texts []string
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			texts = append(texts, text.Text)
		}
	}

	// A tool that fails returns IsError=true instead of an error, and
	// describes the failure in its content.
	if result.IsError {
		return fmt.Errorf("the %s tool returned an error: %s", toolName, strings.Join(texts, "\n"))
	}

	for _, text := range texts {
		fmt.Fprintln(w, text)
	}

	// Structured content that matches the tool's OutputSchema, if any.
	if result.StructuredContent != nil {
		structured, err := json.Marshal(result.StructuredContent)
		if err != nil {
			return fmt.Errorf("encode structured content: %w", err)
		}
		fmt.Fprintln(w, string(structured))
	}
	return nil
}

// [END mcp_tools_call]
