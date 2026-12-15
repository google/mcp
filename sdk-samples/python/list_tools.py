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

"""Lists the tools on a Google MCP server (tools/list)."""

# [START mcp_tools_list]
import sys

from mcp import Client, MCPError
from mcp.client.streamable_http import streamable_http_client
from mcp.types import Tool

from mcp_auth import create_authorized_http_client


async def list_tools(server_url: str, project_id: str) -> None:
    """Lists all tools on a Google MCP server.

    Args:
        server_url: The MCP server endpoint, for example
            "https://cloudquotas.googleapis.com/mcp".
        project_id: The Google Cloud project to use for quota and billing.
    """
    tools: list[Tool] = []
    async with create_authorized_http_client(project_id) as http_client:
        transport = streamable_http_client(server_url, http_client=http_client)
        # The client negotiates the MCP protocol version with the server.
        async with Client(transport) as client:
            try:
                # Follow next_cursor until the server returns every page.
                cursor = None
                while True:
                    result = await client.list_tools(cursor=cursor)
                    tools.extend(result.tools)
                    cursor = result.next_cursor
                    if not cursor:
                        break
            except MCPError as e:
                print(
                    f"error: tools/list failed with error {e.code}: {e}",
                    file=sys.stderr,
                )
                raise

    for tool in tools:
        print(f"{tool.name}: {tool.description}")


# [END mcp_tools_list]
