# Google MCP server samples for Go

These samples show how to use the official
[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) to call
[Google remote MCP servers](https://docs.cloud.google.com/mcp/overview). Each
sample runs one MCP operation and shows what's specific to Google MCP servers:

-   **Authentication:** an OAuth 2.0 access token from
    [Application Default Credentials (ADC)](https://docs.cloud.google.com/docs/authentication/application-default-credentials)
    and the `x-goog-user-project` quota project header, attached to the SDK's
    HTTP client in [`mcpauth.go`](samples/mcpauth.go).
-   **Endpoints:** the Google MCP server URL, passed in as `serverURL`, for
    example `https://cloudquotas.googleapis.com/mcp`.
-   **Error handling:** transport, authentication, and protocol errors are
    returned as a Go `error` (JSON-RPC errors as `*jsonrpc.Error` with a
    `Code`), while a tool that fails returns `IsError: true`.

The samples use the SDK's automatic protocol version negotiation, so they work
with servers that support MCP version `2026-07-28` and with earlier servers.

## Samples

Each sample is a function in the [`samples`](samples) package. The
[`cmd`](cmd) directory has a command-line program for each sample.

| Operation | Sample | Region tag |
| --- | --- | --- |
| `tools/list` | [`listtools.go`](samples/listtools.go) | `mcp_tools_list` |
| `tools/call` | [`calltool.go`](samples/calltool.go) | `mcp_tools_call` |
| `prompts/list` | [`listprompts.go`](samples/listprompts.go) | `mcp_prompts_list` |
| `prompts/get` | [`getprompt.go`](samples/getprompt.go) | `mcp_prompts_get` |
| `resources/list` | [`listresources.go`](samples/listresources.go) | `mcp_resources_list` |
| `resources/read` | [`readresource.go`](samples/readresource.go) | `mcp_resources_read` |
| `resources/templates/list` | [`listresourcetemplates.go`](samples/listresourcetemplates.go) | `mcp_resource_templates_list` |
| Shared ADC authentication helper | [`mcpauth.go`](samples/mcpauth.go) | `mcp_client_auth` |

## Before you begin

1.  Install Go 1.26 or later and the
    [Google Cloud CLI](https://docs.cloud.google.com/sdk/docs/install).
1.  Set up ADC:

    ```sh
    gcloud auth application-default login
    ```

1.  In your Google Cloud project, [enable the product API](https://docs.cloud.google.com/mcp/enable-disable-mcp-servers)
    for the MCP server that you want to use.
1.  Make sure you have the MCP Tool User (`roles/mcp.toolUser`) role and the
    product roles that the tool, prompt, or resource requires.
1.  Download the dependencies:

    ```sh
    go mod download
    ```

## Run the samples

Replace `PROJECT_ID` with your Google Cloud project ID. Pass flags, such as
`-arguments`, before the positional arguments.

```sh
# List and call tools on the Cloud Quotas MCP server.
go run ./cmd/listtools https://cloudquotas.googleapis.com/mcp PROJECT_ID
go run ./cmd/calltool \
    -arguments '{"parent": "projects/PROJECT_ID/locations/global/services/compute.googleapis.com"}' \
    https://cloudquotas.googleapis.com/mcp PROJECT_ID list_quota_infos

# List and read resources on the Gemini Cloud Assist MCP server.
go run ./cmd/listresources https://geminicloudassist.googleapis.com/mcp PROJECT_ID
go run ./cmd/listresourcetemplates https://geminicloudassist.googleapis.com/mcp PROJECT_ID
go run ./cmd/readresource https://geminicloudassist.googleapis.com/mcp PROJECT_ID ui://geminicloudassist/canvas.html

# List and get prompts on the Cloud Run MCP server.
go run ./cmd/listprompts https://run.googleapis.com/mcp PROJECT_ID
go run ./cmd/getprompt \
    -arguments '{"project": "PROJECT_ID", "region": "us-central1"}' \
    https://run.googleapis.com/mcp PROJECT_ID deploy
```

> **Note:** The Cloud Run `deploy` prompt returns instructions for a model to
> deploy a Cloud Run service by using the `deploy_service_from_file_contents`
> tool. `getprompt.go` only prints the prompt messages and doesn't run any
> tools. If you pass the messages to an agent that can call tools, the agent
> can create a Cloud Run service in your project.

## Test the samples

The tests call live Google MCP servers with ADC and only read data. The test
project needs the Cloud Quotas, Gemini Cloud Assist, and Cloud Run APIs and MCP servers
enabled, and the test identity needs read access to them. If
`GOOGLE_CLOUD_PROJECT` isn't set, the tests are skipped.

This repository doesn't run the tests automatically. Run them manually before
you open each pull request:

```sh
GOOGLE_CLOUD_PROJECT=PROJECT_ID go test ./...
```

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md). Changes to these samples need an
approval from a code owner in [`.github/CODEOWNERS`](../../.github/CODEOWNERS).
