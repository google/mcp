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
    for the MCP server that you want to use. To run the tests, also enable the
    Compute Engine API (`compute.googleapis.com`), because the Cloud Quotas
    test lists Compute Engine quotas.
1.  Make sure you have the MCP Tool User (`roles/mcp.toolUser`) role and the
    product roles that the tool, prompt, or resource requires.
1.  Install the dependencies:

    ```sh
    npm install
    ```

## Run the samples

Each sample is an exported async function that prints its result to stdout.
If a request fails, the sample prints an error message that starts with
`error:` to stderr and rethrows the error. The samples don't have a
command-line interface, so call a sample function from your own code. For
example, to list the tools on the Cloud Quotas MCP server, replace
`PROJECT_ID` with your Google Cloud project ID:

```ts
import { listTools } from './listTools.ts';

await listTools('https://cloudquotas.googleapis.com/mcp', 'PROJECT_ID');
```

The quickest way to run a sample is to run its test. The tests run TypeScript
directly with [`tsx`](https://tsx.is), which `npm install` installs. For
example, to run only the `listTools` sample, run the following command:

```sh
GOOGLE_CLOUD_PROJECT=PROJECT_ID npx tsx --test --test-name-pattern="listTools" samples.test.ts
```

To run a different sample, replace `listTools` with the name of the sample
function, such as `callTool` or `readResource`. For the MCP server and the
arguments that each test uses, see [`samples.test.ts`](samples.test.ts).

> **Note:** The Cloud Run `deploy` prompt returns instructions for a model to
> deploy a Cloud Run service by using the `deploy_service_from_file_contents`
> tool. `getPrompt.ts` only prints the prompt messages and doesn't run any
> tools. If you pass the messages to an agent that can call tools, the agent
> can create a Cloud Run service in your project.

## Test the samples

The tests call live Google MCP servers with ADC and only read data. The test
project needs the Cloud Quotas, Gemini Cloud Assist, and Cloud Run APIs and MCP
servers enabled, and the test identity needs read access to them. The test
project also needs the Compute Engine API (`compute.googleapis.com`) enabled,
because the Cloud Quotas test lists Compute Engine quotas. The tests check what
each sample prints to stdout and stderr. This
repository doesn't run the tests in CI, so run them manually before you open a
pull request.

```sh
npm run typecheck
GOOGLE_CLOUD_PROJECT=PROJECT_ID npm test
```

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md). Changes to these samples need an
approval from a code owner in [`.github/CODEOWNERS`](../../.github/CODEOWNERS).
