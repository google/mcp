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

// Tests the samples against live Google MCP servers.
//
// The tests use Application Default Credentials and the project in the
// GOOGLE_CLOUD_PROJECT environment variable. They only read data: the prompts
// test checks the messages that prompts/get returns and never sends them to a
// model or calls a tool.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { TestContext } from 'node:test';

import { callTool } from './callTool.ts';
import { getPrompt } from './getPrompt.ts';
import { listPrompts } from './listPrompts.ts';
import { listResourceTemplates } from './listResourceTemplates.ts';
import { listResources } from './listResources.ts';
import { listTools } from './listTools.ts';
import { readResource } from './readResource.ts';

const PROJECT_ID = process.env.GOOGLE_CLOUD_PROJECT;
if (!PROJECT_ID) {
  throw new Error('Set the GOOGLE_CLOUD_PROJECT environment variable.');
}
const REGION = 'us-central1';

// Tools: Cloud Quotas. The list_quota_infos tool is read-only.
const CLOUD_QUOTAS_MCP_URL = 'https://cloudquotas.googleapis.com/mcp';
const TOOL_NAME = 'list_quota_infos';

// Resources: Gemini Cloud Assist. The canvas resource is an MCP App UI
// resource.
const GEMINI_CLOUD_ASSIST_MCP_URL = 'https://geminicloudassist.googleapis.com/mcp';
const RESOURCE_URI = 'ui://geminicloudassist/canvas.html';

// Prompts: Cloud Run. The deploy prompt suggests a tool that deploys a
// service, but prompts/get only returns a templated message.
const CLOUD_RUN_MCP_URL = 'https://run.googleapis.com/mcp';
const PROMPT_NAME = 'deploy';

// Records what a sample prints with console.log, and still prints it.
function captureOutput(t: TestContext): () => string {
  const log = t.mock.method(console, 'log');
  return () => log.mock.calls.map((call) => call.arguments.join(' ')).join('\n');
}

test('listTools', async (t) => {
  const output = captureOutput(t);
  const tools = await listTools(CLOUD_QUOTAS_MCP_URL, PROJECT_ID);

  assert.ok(tools.map((tool) => tool.name).includes(TOOL_NAME));
  assert.ok(output().includes(TOOL_NAME));
});

test('callTool', async () => {
  const result = await callTool(CLOUD_QUOTAS_MCP_URL, PROJECT_ID, TOOL_NAME, {
    parent: `projects/${PROJECT_ID}/locations/global/services/compute.googleapis.com`,
  });

  assert.ok(!result.isError);
  assert.ok(result.content.length > 0 || result.structuredContent !== undefined);
});

test('listPrompts', async () => {
  const prompts = await listPrompts(CLOUD_RUN_MCP_URL, PROJECT_ID);

  assert.ok(prompts.map((prompt) => prompt.name).includes(PROMPT_NAME));
});

test('getPrompt', async (t) => {
  const output = captureOutput(t);
  const result = await getPrompt(CLOUD_RUN_MCP_URL, PROJECT_ID, PROMPT_NAME, {
    project: PROJECT_ID,
    region: REGION,
  });

  // An empty response means the server didn't render the prompt.
  assert.ok(result.messages.length > 0);
  const message = result.messages[0]!;
  assert.equal(message.role, 'user');
  assert.equal(message.content.type, 'text');
  const expectedText =
    'Use the deploy_service_from_file_contents tool to deploy the current ' +
    `folder in project ${PROJECT_ID} in region ${REGION}`;
  assert.ok(message.content.type === 'text' && message.content.text.includes(expectedText));
  assert.ok(output().includes(expectedText));
});

test('listResources', async () => {
  const resources = await listResources(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID);

  assert.ok(resources.map((resource) => resource.uri).includes(RESOURCE_URI));
});

test('listResourceTemplates', async () => {
  // The server doesn't provide templates, so only check the call succeeds.
  const templates = await listResourceTemplates(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID);

  assert.ok(Array.isArray(templates));
});

test('readResource', async () => {
  const result = await readResource(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID, RESOURCE_URI);

  assert.ok(result.contents.length > 0);
  const contents = result.contents[0]!;
  assert.equal(contents.uri, RESOURCE_URI);
  assert.equal(contents.mimeType, 'text/html;profile=mcp-app');
  assert.ok('text' in contents && contents.text.length > 0);
});
