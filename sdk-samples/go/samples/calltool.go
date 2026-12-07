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
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CallTool calls a tool on a Google MCP server (tools/call).
//
// serverURL is the MCP server endpoint, for example
// "https://cloudquotas.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing. toolName is the tool to call, for
// example "list_quota_infos". arguments are the tool's input arguments, as
// defined by its InputSchema.
func CallTool(ctx context.Context, w io.Writer, serverURL, projectID, toolName string, arguments map[string]any) (*mcp.CallToolResult, error) {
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

	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: toolName, Arguments: arguments})
	if err != nil {
		// Transport, authentication, and protocol errors return an error.
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			fmt.Fprintf(w, "tools/call failed with error %d: %v\n", rpcErr.Code, err)
		} else {
			fmt.Fprintf(w, "tools/call failed: %v\n", err)
		}
		return nil, fmt.Errorf("tools/call: %w", err)
	}

	// A tool that fails returns IsError=true instead of an error.
	if result.IsError {
		fmt.Fprintf(w, "The %s tool returned an error:\n", toolName)
	}

	// Unstructured content, such as text, for the model.
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			fmt.Fprintln(w, text.Text)
		}
	}

	// Structured content that matches the tool's OutputSchema, if any.
	if result.StructuredContent != nil {
		structured, err := json.Marshal(result.StructuredContent)
		if err != nil {
			return nil, fmt.Errorf("encode structured content: %w", err)
		}
		fmt.Fprintln(w, string(structured))
	}

	return result, nil
}

// [END mcp_tools_call]
