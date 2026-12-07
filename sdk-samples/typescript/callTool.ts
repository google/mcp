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

import { parseArgs } from 'node:util';

// [START mcp_tools_call]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { CallToolResult } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Calls a tool on a Google MCP server.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://cloudquotas.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @param toolName The tool to call, for example "list_quota_infos".
 * @param args The tool's input arguments, as defined by its inputSchema.
 * @returns The tool's result.
 */
export async function callTool(
  serverUrl: string,
  projectId: string,
  toolName: string,
  args: Record<string, unknown>,
): Promise<CallToolResult> {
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
      console.log(`tools/call failed with error ${error.code}: ${error.message}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  // A tool that fails returns isError: true instead of throwing an error.
  if (result.isError) {
    console.log(`The ${toolName} tool returned an error:`);
  }

  // Unstructured content, such as text, for the model.
  for (const block of result.content) {
    if (block.type === 'text') {
      console.log(block.text);
    }
  }

  // Structured content that matches the tool's outputSchema, if any.
  if (result.structuredContent !== undefined) {
    console.log(result.structuredContent);
  }

  return result;
}
// [END mcp_tools_call]

if (import.meta.main) {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: {
      arguments: { type: 'string', default: '{}' },
      help: { type: 'boolean', short: 'h' },
    },
  });
  if (values.help || positionals.length !== 3) {
    const usage = [
      'Usage: npx tsx callTool.ts SERVER_URL PROJECT_ID TOOL_NAME [--arguments JSON]',
      '',
      'Calls a tool on a Google MCP server (tools/call).',
      '',
      '  SERVER_URL        The MCP server endpoint URL.',
      '  PROJECT_ID        Your Google Cloud project ID.',
      '  TOOL_NAME         The name of the tool to call.',
      `  --arguments JSON  The tool arguments as a JSON object, for example '{"parent": "..."}'.`,
    ].join('\n');
    (values.help ? console.log : console.error)(usage);
    process.exit(values.help ? 0 : 2);
  }
  const [serverUrl, projectId, toolName] = positionals as [string, string, string];
  await callTool(serverUrl, projectId, toolName, JSON.parse(values.arguments));
}
