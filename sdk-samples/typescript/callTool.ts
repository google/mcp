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

// Calls a tool on a Google MCP server (tools/call).

// [START mcp_tools_call]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { CallToolResult } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Calls a tool on a Google MCP server and prints the tool's result.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://cloudquotas.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @param toolName The tool to call, for example "list_quota_infos".
 * @param args The tool's input arguments, as defined by its inputSchema.
 */
export async function callTool(
  serverUrl: string,
  projectId: string,
  toolName: string,
  args: Record<string, unknown>,
): Promise<void> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let result: CallToolResult;
  try {
    result = await client.callTool({ name: toolName, arguments: args });
  } catch (error) {
    // JSON-RPC errors throw ProtocolError. Transport and authentication
    // errors throw SdkError.
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.error(`error: tools/call failed with error ${error.code}: ${error.message}`);
    } else {
      console.error(`error: tools/call failed: ${error}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  // A tool that fails returns isError: true instead of throwing an error.
  // Print the tool's error content to stderr.
  const print = result.isError ? console.error : console.log;
  if (result.isError) {
    console.error(`error: The ${toolName} tool returned an error:`);
  }

  // Unstructured content, such as text, for the model.
  for (const block of result.content) {
    if (block.type === 'text') {
      print(block.text);
    }
  }

  // Structured content that matches the tool's outputSchema, if any.
  if (result.structuredContent !== undefined) {
    print(JSON.stringify(result.structuredContent, null, 2));
  }
}
// [END mcp_tools_call]
