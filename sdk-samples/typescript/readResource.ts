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

// Reads a resource from a Google MCP server (resources/read).

import { parseArgs } from 'node:util';

// [START mcp_resources_read]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { ReadResourceResult } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Reads a resource by URI from a Google MCP server.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://geminicloudassist.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @param uri The URI of a resource from resources/list, or a URI that matches
 *     a template from resources/templates/list, for example
 *     "ui://geminicloudassist/canvas.html".
 * @returns The resource contents.
 */
export async function readResource(
  serverUrl: string,
  projectId: string,
  uri: string,
): Promise<ReadResourceResult> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let result: ReadResourceResult;
  try {
    result = await client.readResource({ uri });
  } catch (error) {
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.log(`resources/read failed with error ${error.code}: ${error.message}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  for (const contents of result.contents) {
    if ('text' in contents) {
      // MCP App UI resources use the text/html;profile=mcp-app MIME type.
      console.log(`${contents.uri} (${contents.mimeType}): ${contents.text.length} characters`);
    } else if ('blob' in contents) {
      // Binary content is base64-encoded.
      console.log(`${contents.uri} (${contents.mimeType}): ${contents.blob.length} base64 characters`);
    }
  }

  return result;
}
// [END mcp_resources_read]

if (import.meta.main) {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: { help: { type: 'boolean', short: 'h' } },
  });
  if (values.help || positionals.length !== 3) {
    const usage = [
      'Usage: npx tsx readResource.ts SERVER_URL PROJECT_ID URI',
      '',
      'Reads a resource from a Google MCP server (resources/read).',
      '',
      '  SERVER_URL  The MCP server endpoint URL.',
      '  PROJECT_ID  Your Google Cloud project ID.',
      '  URI         The URI of the resource to read.',
    ].join('\n');
    (values.help ? console.log : console.error)(usage);
    process.exit(values.help ? 0 : 2);
  }
  const [serverUrl, projectId, uri] = positionals as [string, string, string];
  await readResource(serverUrl, projectId, uri);
}
