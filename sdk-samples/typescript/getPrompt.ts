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

// Gets a prompt from a Google MCP server (prompts/get).
//
// This sample only prints the prompt messages that the server returns. It
// doesn't send them to a model, so it doesn't run any tools that the prompt
// mentions.

// [START mcp_prompts_get]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { GetPromptResult } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Gets a rendered prompt from a Google MCP server and prints the prompt's
 * description and messages.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://run.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @param promptName The prompt to get, for example "deploy".
 * @param args The prompt arguments. Prompt argument values are always strings.
 */
export async function getPrompt(
  serverUrl: string,
  projectId: string,
  promptName: string,
  args: Record<string, string>,
): Promise<void> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let result: GetPromptResult;
  try {
    result = await client.getPrompt({ name: promptName, arguments: args });
  } catch (error) {
    // JSON-RPC errors throw ProtocolError. Transport and authentication
    // errors throw SdkError.
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.error(`error: prompts/get failed with error ${error.code}: ${error.message}`);
    } else {
      console.error(`error: prompts/get failed: ${error}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  if (result.description) {
    console.log(result.description);
  }

  // The rendered messages that an MCP client application passes to a model.
  for (const message of result.messages) {
    if (message.content.type === 'text') {
      console.log(`${message.role}: ${message.content.text}`);
    }
  }
}
// [END mcp_prompts_get]
