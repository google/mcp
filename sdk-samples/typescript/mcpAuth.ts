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

// Shared authentication helper for the Google MCP server SDK samples.

// [START mcp_client_auth]
import { StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { GoogleAuth } from 'google-auth-library';

const CLOUD_PLATFORM_SCOPE = 'https://www.googleapis.com/auth/cloud-platform';

/**
 * Creates a Streamable HTTP transport that authenticates to Google MCP servers.
 *
 * The transport uses Application Default Credentials (ADC). Set up ADC with
 * `gcloud auth application-default login` or by attaching a service account.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://cloudquotas.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @returns A transport to pass to `Client.connect()`.
 */
export async function createAuthorizedTransport(
  serverUrl: string,
  projectId: string,
): Promise<StreamableHTTPClientTransport> {
  const auth = new GoogleAuth({ scopes: [CLOUD_PLATFORM_SCOPE] });

  // Google MCP servers require an OAuth 2.0 access token and a quota project
  // on every request. The transport calls token() before each request, and
  // getAccessToken() refreshes the token when it expires (after about an
  // hour), so long-running sessions keep working.
  return new StreamableHTTPClientTransport(new URL(serverUrl), {
    authProvider: {
      token: async () => (await auth.getAccessToken()) ?? undefined,
    },
    requestInit: {
      headers: { 'x-goog-user-project': projectId },
    },
  });
}
// [END mcp_client_auth]
