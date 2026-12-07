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

// [START mcp_prompts_list]
import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListPrompts lists all prompts on a Google MCP server (prompts/list).
//
// serverURL is the MCP server endpoint, for example
// "https://run.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing.
func ListPrompts(ctx context.Context, w io.Writer, serverURL, projectID string) ([]*mcp.Prompt, error) {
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
	var prompts []*mcp.Prompt
	params := &mcp.ListPromptsParams{}
	for {
		result, err := session.ListPrompts(ctx, params)
		if err != nil {
			var rpcErr *jsonrpc.Error
			if errors.As(err, &rpcErr) {
				fmt.Fprintf(w, "prompts/list failed with error %d: %v\n", rpcErr.Code, err)
			} else {
				fmt.Fprintf(w, "prompts/list failed: %v\n", err)
			}
			return nil, fmt.Errorf("prompts/list: %w", err)
		}
		prompts = append(prompts, result.Prompts...)
		if result.NextCursor == "" {
			break
		}
		params.Cursor = result.NextCursor
	}

	for _, prompt := range prompts {
		var argumentNames []string
		for _, argument := range prompt.Arguments {
			argumentNames = append(argumentNames, argument.Name)
		}
		fmt.Fprintf(w, "%s(%s): %s\n", prompt.Name, strings.Join(argumentNames, ", "), prompt.Description)
	}
	return prompts, nil
}

// [END mcp_prompts_list]
