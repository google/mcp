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

// Package samples shows how to use the MCP Go SDK with Google MCP servers.
package samples

// [START mcp_client_auth]
import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// NewAuthorizedHTTPClient creates an HTTP client that authenticates to Google
// MCP servers.
//
// The client uses Application Default Credentials (ADC). Set up ADC with
// `gcloud auth application-default login` or by attaching a service account.
//
// projectID is the Google Cloud project to use for quota and billing. Pass the
// returned client to the MCP Streamable HTTP transport.
func NewAuthorizedHTTPClient(ctx context.Context, projectID string) (*http.Client, error) {
	tokenSource, err := google.DefaultTokenSource(ctx, cloudPlatformScope)
	if err != nil {
		return nil, fmt.Errorf("find default credentials: %w", err)
	}

	// Google MCP servers require an OAuth 2.0 access token and a quota project.
	// The transport adds these headers to every request that the MCP SDK sends,
	// and refreshes the access token when it expires.
	return &http.Client{
		Transport: &oauth2.Transport{
			Source: tokenSource,
			Base: &quotaProjectTransport{
				projectID: projectID,
				base:      http.DefaultTransport,
			},
		},
	}, nil
}

// quotaProjectTransport adds the x-goog-user-project header to each request.
type quotaProjectTransport struct {
	projectID string
	base      http.RoundTripper
}

func (t *quotaProjectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// A RoundTripper must not modify the original request.
	req = req.Clone(req.Context())
	req.Header.Set("x-goog-user-project", t.projectID)
	return t.base.RoundTrip(req)
}

// [END mcp_client_auth]
