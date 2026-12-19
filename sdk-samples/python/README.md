# Google MCP server samples for Python

These samples show how to use the official
[MCP Python SDK](https://github.com/modelcontextprotocol/python-sdk) to call
[Google remote MCP servers](https://docs.cloud.google.com/mcp/overview). Each
sample runs one MCP operation and shows what's specific to Google MCP servers:

-   **Authentication:** an OAuth 2.0 access token from
    [Application Default Credentials (ADC)](https://docs.cloud.google.com/docs/authentication/application-default-credentials)
    and the `x-goog-user-project` quota project header, attached to the SDK's
    HTTP client in [`mcp_auth.py`](mcp_auth.py).
-   **Endpoints:** the Google MCP server URL, passed in as `server_url`, for
    example `https://cloudquotas.googleapis.com/mcp`.
-   **Error handling:** transport, authentication, and protocol errors raise
    `MCPError`, while a tool that fails returns `is_error=True`. The samples
    print errors to `stderr` with an `error:` prefix.

The samples use the SDK's automatic protocol version negotiation, so they work
with servers that support MCP version `2026-07-28` and with earlier servers.

## Samples

| Operation | Sample | Region tag |
| --- | --- | --- |
| `tools/list` | [`list_tools.py`](list_tools.py) | `mcp_tools_list` |
| `tools/call` | [`call_tool.py`](call_tool.py) | `mcp_tools_call` |
| `prompts/list` | [`list_prompts.py`](list_prompts.py) | `mcp_prompts_list` |
| `prompts/get` | [`get_prompt.py`](get_prompt.py) | `mcp_prompts_get` |
| `resources/list` | [`list_resources.py`](list_resources.py) | `mcp_resources_list` |
| `resources/read` | [`read_resource.py`](read_resource.py) | `mcp_resources_read` |
| `resources/templates/list` | [`list_resource_templates.py`](list_resource_templates.py) | `mcp_resource_templates_list` |
| Shared ADC authentication helper | [`mcp_auth.py`](mcp_auth.py) | `mcp_client_auth` |

## Before you begin

1.  Install Python 3.11 or later and the
    [Google Cloud CLI](https://docs.cloud.google.com/sdk/docs/install).
1.  Set up ADC:

    ```sh
    gcloud auth application-default login
    ```

1.  In your Google Cloud project, [enable the product API](https://docs.cloud.google.com/mcp/enable-disable-mcp-servers)
    for the MCP server that you want to use. To call the Cloud Quotas
    `list_quota_infos` tool for Compute Engine quotas, as `test_call_tool`
    does, also enable the Compute Engine API (`compute.googleapis.com`).
1.  Get the MCP Tool User (`roles/mcp.toolUser`) role and the
    product roles that the tool, prompt, or resource requires.
1.  Install the dependencies:

    ```sh
    python3 -m venv .venv
    source .venv/bin/activate
    pip install -r requirements.txt
    ```

## Run the samples

Each sample is an `async` function that prints its result to `stdout`. To use
a sample, import its function and run it from your own code. For example, to
list the tools on the Cloud Quotas MCP server, replace `PROJECT_ID` with your
Google Cloud project ID and run the following code from this directory:

```python
import anyio

from list_tools import list_tools

anyio.run(list_tools, "https://cloudquotas.googleapis.com/mcp", "PROJECT_ID")
```

To run a sample against the servers that the tests use, run its test with the
`-s` flag so that pytest shows the sample's output:

```sh
export GOOGLE_CLOUD_PROJECT=PROJECT_ID
pytest samples_test.py -s -k test_list_tools
```

| Sample | Test | MCP server |
| --- | --- | --- |
| `list_tools` | `test_list_tools` | Cloud Quotas |
| `call_tool` | `test_call_tool` | Cloud Quotas (`list_quota_infos` tool) |
| `list_prompts` | `test_list_prompts` | Cloud Run |
| `get_prompt` | `test_get_prompt` | Cloud Run (`deploy` prompt) |
| `list_resources` | `test_list_resources` | Gemini Cloud Assist |
| `list_resource_templates` | `test_list_resource_templates` | Gemini Cloud Assist |
| `read_resource` | `test_read_resource` | Gemini Cloud Assist (`ui://geminicloudassist/canvas.html`) |

> **Note:** The Cloud Run `deploy` prompt returns instructions for a model to
> deploy a Cloud Run service by using the `deploy_service_from_file_contents`
> tool. `get_prompt.py` only prints the prompt messages and doesn't run any
> tools. If you pass the messages to an agent that can call tools, the agent
> can create a Cloud Run service in your project.

## Test the samples

The tests call live Google MCP servers with ADC and only read data. This
repository doesn't run them automatically, so run them before you open or
update a pull request, and paste the results into the pull request description.

The test project needs the Cloud Quotas, Gemini Cloud Assist, and Cloud Run APIs
and MCP servers enabled. It also needs the Compute Engine API
(`compute.googleapis.com`) enabled, because the Cloud Quotas test lists Compute
Engine quotas. You need the MCP Tool User (`roles/mcp.toolUser`) role and read
access to them.

```sh
pip install -r requirements.txt -r requirements-test.txt
export GOOGLE_CLOUD_PROJECT=PROJECT_ID
pytest samples_test.py -v
```

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md). Changes to these samples need an
approval from a code owner in [`.github/CODEOWNERS`](../../.github/CODEOWNERS).
