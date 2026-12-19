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
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListResourceTemplates lists all resource templates on a Google MCP server
// (resources/templates/list) and writes the URI template, MIME type, and name
// of each template to w. A server that doesn't provide any templates returns
// an empty list.
//
// serverURL is the MCP server endpoint, for example
// "https://geminicloudassist.googleapis.com/mcp". projectID is the Google Cloud
// project to use for quota and billing.
func ListResourceTemplates(w io.Writer, serverURL, projectID string) error {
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

	// Follow NextCursor until the server returns every page. Transport,
	// authentication, and protocol errors return an error. JSON-RPC errors
	// are a *jsonrpc.Error with a Code.
	count := 0
	params := &mcp.ListResourceTemplatesParams{}
	for {
		result, err := session.ListResourceTemplates(ctx, params)
		if err != nil {
			return fmt.Errorf("resources/templates/list: %w", err)
		}
		for _, template := range result.ResourceTemplates {
			fmt.Fprintf(w, "%s (%s): %s\n", template.URITemplate, template.MIMEType, template.Name)
			count++
		}
		if result.NextCursor == "" {
			break
		}
		params.Cursor = result.NextCursor
	}

	if count == 0 {
		fmt.Fprintln(w, "No resource templates found.")
	}
	return nil
}

// [END mcp_resource_templates_list]
