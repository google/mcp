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

// Lists the resource templates on a Google MCP server (resources/templates/list).

import { parseArgs } from 'node:util';

// [START mcp_resource_templates_list]
import { Client, ProtocolError, SdkError } from '@modelcontextprotocol/client';
import type { ResourceTemplateType } from '@modelcontextprotocol/client';

import { createAuthorizedTransport } from './mcpAuth.ts';

/**
 * Lists all resource templates on a Google MCP server.
 *
 * @param serverUrl The MCP server endpoint, for example
 *     "https://geminicloudassist.googleapis.com/mcp".
 * @param projectId The Google Cloud project to use for quota and billing.
 * @returns The resource templates that the server provides. A server that
 *     doesn't provide any templates returns an empty array.
 */
export async function listResourceTemplates(
  serverUrl: string,
  projectId: string,
): Promise<ResourceTemplateType[]> {
  // The client negotiates the MCP protocol version with the server.
  const client = new Client(
    { name: 'google-mcp-sdk-samples', version: '1.0.0' },
    { versionNegotiation: { mode: 'auto' } },
  );
  await client.connect(await createAuthorizedTransport(serverUrl, projectId));

  let templates: ResourceTemplateType[];
  try {
    // Without a cursor, the SDK follows nextCursor and returns every page.
    ({ resourceTemplates: templates } = await client.listResourceTemplates());
  } catch (error) {
    if (error instanceof ProtocolError || error instanceof SdkError) {
      console.log(`resources/templates/list failed with error ${error.code}: ${error.message}`);
    }
    throw error;
  } finally {
    await client.close();
  }

  for (const template of templates) {
    console.log(`${template.uriTemplate} (${template.mimeType}): ${template.name}`);
  }
  return templates;
}
// [END mcp_resource_templates_list]

if (import.meta.main) {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: { help: { type: 'boolean', short: 'h' } },
  });
  if (values.help || positionals.length !== 2) {
    const usage = [
      'Usage: npx tsx listResourceTemplates.ts SERVER_URL PROJECT_ID',
      '',
      'Lists the resource templates on a Google MCP server (resources/templates/list).',
      '',
      '  SERVER_URL  The MCP server endpoint URL.',
      '  PROJECT_ID  Your Google Cloud project ID.',
    ].join('\n');
    (values.help ? console.log : console.error)(usage);
    process.exit(values.help ? 0 : 2);
  }
  const [serverUrl, projectId] = positionals as [string, string];
  await listResourceTemplates(serverUrl, projectId);
}
