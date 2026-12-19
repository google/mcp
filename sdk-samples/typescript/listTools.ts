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

// Lists the tools on a Google MCP server (tools/list).

// [START mcp_tools_list]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { Tool } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Lists all tools on a Google MCP server and prints each tool's name and
 * description.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://cloudquotas.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 */
export async function listTools(serverUrl: string, projectId: string): Promise<void> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let tools: Tool[];
  try {
    // Without a cursor, the SDK follows nextCursor and returns every page.
    ({ tools } = await client.listTools());
  } catch (error) {
    // JSON-RPC errors throw ProtocolError. Transport and authentication
    // errors throw SdkError.
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.error(`error: tools/list failed with error ${error.code}: ${error.message}`);
    } else {
      console.error(`error: tools/list failed: ${error}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  for (const tool of tools) {
    console.log(`${tool.name}: ${tool.description}`);
  }
}
// [END mcp_tools_list]
