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

// [START mcp_resources_read]
import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ReadResource reads a resource by URI from a Google MCP server
// (resources/read).
//
// serverURL is the MCP server endpoint, for example
// "https://geminicloudassist.googleapis.com/mcp". projectID is the Google
// Cloud project to use for quota and billing. uri is the URI of a resource
// from resources/list, or a URI that matches a template from
// resources/templates/list, for example "ui://geminicloudassist/canvas.html".
func ReadResource(ctx context.Context, w io.Writer, serverURL, projectID, uri string) (*mcp.ReadResourceResult, error) {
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

	result, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		var rpcErr *jsonrpc.Error
		if errors.As(err, &rpcErr) {
			fmt.Fprintf(w, "resources/read failed with error %d: %v\n", rpcErr.Code, err)
		} else {
			fmt.Fprintf(w, "resources/read failed: %v\n", err)
		}
		return nil, fmt.Errorf("resources/read: %w", err)
	}

	for _, contents := range result.Contents {
		if contents.Blob != nil {
			// The SDK decodes base64-encoded binary content into bytes.
			fmt.Fprintf(w, "%s (%s): %d bytes\n", contents.URI, contents.MIMEType, len(contents.Blob))
		} else {
			// MCP App UI resources use the text/html;profile=mcp-app MIME type.
			fmt.Fprintf(w, "%s (%s): %d characters\n", contents.URI, contents.MIMEType, len(contents.Text))
		}
	}

	return result, nil
}

// [END mcp_resources_read]
