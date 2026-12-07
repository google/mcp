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

// [START mcp_resource_templates_list]
import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListResourceTemplates lists all resource templates on a Google MCP server
// (resources/templates/list). A server that doesn't provide any templates
// returns an empty list.
//
// serverURL is the MCP server endpoint, for example
// "https://geminicloudassist.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing.
func ListResourceTemplates(ctx context.Context, w io.Writer, serverURL, projectID string) ([]*mcp.ResourceTemplate, error) {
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
	var templates []*mcp.ResourceTemplate
	params := &mcp.ListResourceTemplatesParams{}
	for {
		result, err := session.ListResourceTemplates(ctx, params)
		if err != nil {
			var rpcErr *jsonrpc.Error
			if errors.As(err, &rpcErr) {
				fmt.Fprintf(w, "resources/templates/list failed with error %d: %v\n", rpcErr.Code, err)
			} else {
				fmt.Fprintf(w, "resources/templates/list failed: %v\n", err)
			}
			return nil, fmt.Errorf("resources/templates/list: %w", err)
		}
		templates = append(templates, result.ResourceTemplates...)
		if result.NextCursor == "" {
			break
		}
		params.Cursor = result.NextCursor
	}

	for _, template := range templates {
		fmt.Fprintf(w, "%s (%s): %s\n", template.URITemplate, template.MIMEType, template.Name)
	}
	return templates, nil
}

// [END mcp_resource_templates_list]
