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

import { parseArgs } from 'node:util';

// [START mcp_prompts_get]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { GetPromptResult } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Gets a rendered prompt from a Google MCP server.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://run.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @param promptName The prompt to get, for example "deploy".
 * @param args The prompt arguments. Prompt argument values are always strings.
 * @returns The prompt description and messages.
 */
export async function getPrompt(
  serverUrl: string,
  projectId: string,
  promptName: string,
  args: Record<string, string>,
): Promise<GetPromptResult> {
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
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.log(`prompts/get failed with error ${error.code}: ${error.message}`);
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

  return result;
}
// [END mcp_prompts_get]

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
      'Usage: npx tsx getPrompt.ts SERVER_URL PROJECT_ID PROMPT_NAME [--arguments JSON]',
      '',
      'Gets a prompt from a Google MCP server (prompts/get).',
      '',
      '  SERVER_URL        The MCP server endpoint URL.',
      '  PROJECT_ID        Your Google Cloud project ID.',
      '  PROMPT_NAME       The name of the prompt to get.',
      `  --arguments JSON  The prompt arguments as a JSON object of strings, for example '{"region": "us-central1"}'.`,
    ].join('\n');
    (values.help ? console.log : console.error)(usage);
    process.exit(values.help ? 0 : 2);
  }
  const [serverUrl, projectId, promptName] = positionals as [string, string, string];
  await getPrompt(serverUrl, projectId, promptName, JSON.parse(values.arguments));
}
