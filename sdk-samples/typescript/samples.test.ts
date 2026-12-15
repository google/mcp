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
//
// The samples print their results instead of returning them, so the tests
// check what the samples print.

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

// Tools: Cloud Quotas. The list_quota_infos tool is read-only. The test lists
// Compute Engine quotas, so the project needs the Compute Engine API enabled.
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

// Records what a sample prints with console.log (stdout) or console.error
// (stderr), and still prints it.
function captureOutput(t: TestContext, method: 'log' | 'error' = 'log'): () => string[] {
  const mock = t.mock.method(console, method);
  return () => mock.mock.calls.map((call) => call.arguments.join(' '));
}

test('listTools', async (t) => {
  const output = captureOutput(t);
  await listTools(CLOUD_QUOTAS_MCP_URL, PROJECT_ID);

  // The sample prints each tool as "name: description".
  assert.ok(output().some((line) => line.startsWith(`${TOOL_NAME}: `)));
});

test('callTool', async (t) => {
  const output = captureOutput(t);
  const errorOutput = captureOutput(t, 'error');
  await callTool(CLOUD_QUOTAS_MCP_URL, PROJECT_ID, TOOL_NAME, {
    parent: `projects/${PROJECT_ID}/locations/global/services/compute.googleapis.com`,
  });

  // The sample prints a tool error to stderr, and the tool result to stdout.
  assert.deepEqual(errorOutput(), []);
  assert.ok(output().length > 0);
});

test('listPrompts', async (t) => {
  const output = captureOutput(t);
  await listPrompts(CLOUD_RUN_MCP_URL, PROJECT_ID);

  // The sample prints each prompt as "name(arguments): description".
  assert.ok(output().some((line) => line.startsWith(`${PROMPT_NAME}(`)));
});

test('getPrompt', async (t) => {
  const output = captureOutput(t);
  await getPrompt(CLOUD_RUN_MCP_URL, PROJECT_ID, PROMPT_NAME, {
    project: PROJECT_ID,
    region: REGION,
  });

  // The sample prints each text message as "role: text". No output means the
  // server didn't render the prompt.
  const expectedText =
    'Use the deploy_service_from_file_contents tool to deploy the current ' +
    `folder in project ${PROJECT_ID} in region ${REGION}`;
  assert.ok(output().some((line) => line.startsWith('user: ') && line.includes(expectedText)));
});

test('listResources', async (t) => {
  const output = captureOutput(t);
  await listResources(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID);

  // The sample prints each resource as "uri (MIME type): name".
  assert.ok(output().some((line) => line.startsWith(`${RESOURCE_URI} (`)));
});

test('listResourceTemplates', async (t) => {
  const output = captureOutput(t);
  await listResourceTemplates(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID);

  // The server doesn't provide templates, so only check that the sample
  // prints the templates or a message that there aren't any.
  assert.ok(output().length > 0);
});

test('readResource', async (t) => {
  const output = captureOutput(t);
  await readResource(GEMINI_CLOUD_ASSIST_MCP_URL, PROJECT_ID, RESOURCE_URI);

  // The sample prints each text item as "uri (MIME type): N characters".
  const expectedPrefix = `${RESOURCE_URI} (text/html;profile=mcp-app): `;
  const line = output().find((outputLine) => outputLine.startsWith(expectedPrefix));
  assert.ok(line, `Expected a line that starts with "${expectedPrefix}".`);
  assert.match(line, /: [1-9]\d* characters$/);
});
