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

// Lists the resources on a Google MCP server (resources/list).

// [START mcp_resources_list]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { Resource } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Lists all resources on a Google MCP server and prints each resource's URI,
 * MIME type, and name.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://geminicloudassist.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 */
export async function listResources(serverUrl: string, projectId: string): Promise<void> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let resources: Resource[];
  try {
    // Without a cursor, the SDK follows nextCursor and returns every page.
    ({ resources } = await client.listResources());
  } catch (error) {
    // JSON-RPC errors throw ProtocolError. Transport and authentication
    // errors throw SdkError.
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.error(`error: resources/list failed with error ${error.code}: ${error.message}`);
    } else {
      console.error(`error: resources/list failed: ${error}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  for (const resource of resources) {
    console.log(`${resource.uri} (${resource.mimeType}): ${resource.name}`);
  }
}
// [END mcp_resources_list]
