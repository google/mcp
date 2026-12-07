# Google MCP server samples for TypeScript

These samples show how to use the official
[MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk) to
call [Google remote MCP servers](https://docs.cloud.google.com/mcp/overview).
Each sample runs one MCP operation and shows what's specific to Google MCP
servers:

-   **Authentication:** an OAuth 2.0 access token from
    [Application Default Credentials (ADC)](https://docs.cloud.google.com/docs/authentication/application-default-credentials)
    and the `x-goog-user-project` quota project header, attached to the SDK's
    Streamable HTTP transport in [`mcpAuth.ts`](mcpAuth.ts).
-   **Endpoints:** the Google MCP server URL, passed in as `serverUrl`, for
    example `https://cloudquotas.googleapis.com/mcp`.
-   **Error handling:** JSON-RPC errors throw `ProtocolError`, transport and
    authentication errors throw `SdkError`, and a tool that fails returns
    `isError: true`.

The samples use the SDK's automatic protocol version negotiation, so they work
with servers that support MCP version `2026-07-28` and with earlier servers.

## Samples

| Operation | Sample | Region tag |
| --- | --- | --- |
| `tools/list` | [`listTools.ts`](listTools.ts) | `mcp_tools_list` |
| `tools/call` | [`callTool.ts`](callTool.ts) | `mcp_tools_call` |
| `prompts/list` | [`listPrompts.ts`](listPrompts.ts) | `mcp_prompts_list` |
| `prompts/get` | [`getPrompt.ts`](getPrompt.ts) | `mcp_prompts_get` |
| `resources/list` | [`listResources.ts`](listResources.ts) | `mcp_resources_list` |
| `resources/read` | [`readResource.ts`](readResource.ts) | `mcp_resources_read` |
| `resources/templates/list` | [`listResourceTemplates.ts`](listResourceTemplates.ts) | `mcp_resource_templates_list` |
| Shared ADC authentication helper | [`mcpAuth.ts`](mcpAuth.ts) | `mcp_client_auth` |

## Before you begin

1.  Install Node.js 22.18 or later and the
    [Google Cloud CLI](https://docs.cloud.google.com/sdk/docs/install).
1.  Set up ADC:

    ```sh
    gcloud auth application-default login
    ```

1.  In your Google Cloud project, [enable the product API](https://docs.cloud.google.com/mcp/enable-disable-mcp-servers)
    for the MCP server that you want to use.
1.  Make sure you have the MCP Tool User (`roles/mcp.toolUser`) role and the
    product roles that the tool, prompt, or resource requires.
1.  Install the dependencies:

    ```sh
    npm install
    ```

## Run the samples

The samples run TypeScript directly with [`tsx`](https://tsx.is), which
`npm install` installs. Replace `PROJECT_ID` with your Google Cloud project ID.

```sh
# List and call tools on the Cloud Quotas MCP server.
npx tsx listTools.ts https://cloudquotas.googleapis.com/mcp PROJECT_ID
npx tsx callTool.ts https://cloudquotas.googleapis.com/mcp PROJECT_ID list_quota_infos \
    --arguments '{"parent": "projects/PROJECT_ID/locations/global/services/compute.googleapis.com"}'

# List and read resources on the Gemini Cloud Assist MCP server.
npx tsx listResources.ts https://geminicloudassist.googleapis.com/mcp PROJECT_ID
npx tsx listResourceTemplates.ts https://geminicloudassist.googleapis.com/mcp PROJECT_ID
npx tsx readResource.ts https://geminicloudassist.googleapis.com/mcp PROJECT_ID ui://geminicloudassist/canvas.html

# List and get prompts on the Cloud Run MCP server.
npx tsx listPrompts.ts https://run.googleapis.com/mcp PROJECT_ID
npx tsx getPrompt.ts https://run.googleapis.com/mcp PROJECT_ID deploy \
    --arguments '{"project": "PROJECT_ID", "region": "us-central1"}'
```

> **Note:** The Cloud Run `deploy` prompt returns instructions for a model to
> deploy a Cloud Run service by using the `deploy_service_from_file_contents`
> tool. `getPrompt.ts` only prints the prompt messages and doesn't run any
> tools. If you pass the messages to an agent that can call tools, the agent
> can create a Cloud Run service in your project.

## Test the samples

The tests call live Google MCP servers with ADC and only read data. The test
project needs the Cloud Quotas, Gemini Cloud Assist, and Cloud Run APIs and MCP
servers enabled, and the test identity needs read access to them. This
repository doesn't run the tests in CI, so run them manually before you open a
pull request.

```sh
npm run typecheck
GOOGLE_CLOUD_PROJECT=PROJECT_ID npm test
```

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md). Changes to these samples need an
approval from a code owner in [`.github/CODEOWNERS`](../../.github/CODEOWNERS).
