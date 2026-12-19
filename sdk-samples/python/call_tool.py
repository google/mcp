# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""Calls a tool on a Google MCP server (tools/call)."""

# [START mcp_tools_call]
import sys
from typing import Any

from mcp import Client, MCPError
from mcp.client.streamable_http import streamable_http_client
from mcp.types import TextContent

from mcp_auth import create_authorized_http_client


async def call_tool(
    server_url: str,
    project_id: str,
    tool_name: str,
    arguments: dict[str, Any],
) -> None:
    """Calls a tool on a Google MCP server.

    Args:
        server_url: The MCP server endpoint, for example
            "https://cloudquotas.googleapis.com/mcp".
        project_id: The Google Cloud project to use for quota and billing.
        tool_name: The tool to call, for example "list_quota_infos".
        arguments: The tool's input arguments, as defined by its input_schema.
    """
    async with create_authorized_http_client(project_id) as http_client:
        transport = streamable_http_client(server_url, http_client=http_client)
        # The client negotiates the MCP protocol version with the server.
        async with Client(transport) as client:
            try:
                result = await client.call_tool(tool_name, arguments)
            except MCPError as e:
                # Transport, authentication, and protocol errors raise MCPError.
                print(
                    f"error: tools/call failed with error {e.code}: {e}",
                    file=sys.stderr,
                )
                raise

    # A tool that fails returns is_error=True instead of raising an exception,
    # so print its error details to stderr.
    output = sys.stderr if result.is_error else sys.stdout
    if result.is_error:
        print(f"error: The {tool_name} tool returned an error:", file=output)

    # Unstructured content, such as text, for the model.
    for block in result.content:
        if isinstance(block, TextContent):
            print(block.text, file=output)

    # Structured content that matches the tool's output_schema, if any.
    if result.structured_content is not None:
        print(result.structured_content, file=output)


# [END mcp_tools_call]
