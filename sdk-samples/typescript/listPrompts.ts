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

// Lists the prompts on a Google MCP server (prompts/list).

// [START mcp_prompts_list]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { Prompt } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Lists all prompts on a Google MCP server and prints each prompt's name,
 * arguments, and description.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://run.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 */
export async function listPrompts(serverUrl: string, projectId: string): Promise<void> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let prompts: Prompt[];
  try {
    // Without a cursor, the SDK follows nextCursor and returns every page.
    ({ prompts } = await client.listPrompts());
  } catch (error) {
    // JSON-RPC errors throw ProtocolError. Transport and authentication
    // errors throw SdkError.
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.error(`error: prompts/list failed with error ${error.code}: ${error.message}`);
    } else {
      console.error(`error: prompts/list failed: ${error}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  for (const prompt of prompts) {
    // Each prompt lists the arguments that prompts/get accepts.
    const args = (prompt.arguments ?? []).map((argument) => argument.name);
    console.log(`${prompt.name}(${args.join(', ')}): ${prompt.description}`);
  }
}
// [END mcp_prompts_list]
