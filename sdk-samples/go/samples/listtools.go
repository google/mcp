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

// [START mcp_tools_list]
import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListTools lists all tools on a Google MCP server (tools/list).
//
// serverURL is the MCP server endpoint, for example
// "https://cloudquotas.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing.
func ListTools(ctx context.Context, w io.Writer, serverURL, projectID string) ([]*mcp.Tool, error) {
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

	// Follow NextCursor until the server returns every page.
	var tools []*mcp.Tool
	params := &mcp.ListToolsParams{}
	for {
		result, err := session.ListTools(ctx, params)
		if err != nil {
			var rpcErr *jsonrpc.Error
			if errors.As(err, &rpcErr) {
				fmt.Fprintf(w, "tools/list failed with error %d: %v\n", rpcErr.Code, err)
			} else {
				fmt.Fprintf(w, "tools/list failed: %v\n", err)
			}
			return nil, fmt.Errorf("tools/list: %w", err)
		}
		tools = append(tools, result.Tools...)
		if result.NextCursor == "" {
			break
		}
		params.Cursor = result.NextCursor
	}

	for _, tool := range tools {
		fmt.Fprintf(w, "%s: %s\n", tool.Name, tool.Description)
	}
	return tools, nil
}

// [END mcp_tools_list]
