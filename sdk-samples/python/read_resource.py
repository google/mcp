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

"""Reads a resource from a Google MCP server (resources/read)."""

# [START mcp_resources_read]
import sys

from mcp import Client, MCPError
from mcp.client.streamable_http import streamable_http_client
from mcp.types import BlobResourceContents, TextResourceContents

from mcp_auth import create_authorized_http_client


async def read_resource(server_url: str, project_id: str, uri: str) -> None:
    """Reads a resource by URI from a Google MCP server.

    Args:
        server_url: The MCP server endpoint, for example
            "https://geminicloudassist.googleapis.com/mcp".
        project_id: The Google Cloud project to use for quota and billing.
        uri: The URI of a resource from resources/list, or a URI that matches
            a template from resources/templates/list, for example
            "ui://geminicloudassist/canvas.html".
    """
    async with create_authorized_http_client(project_id) as http_client:
        transport = streamable_http_client(server_url, http_client=http_client)
        # The client negotiates the MCP protocol version with the server.
        async with Client(transport) as client:
            try:
                result = await client.read_resource(uri)
            except MCPError as e:
                print(
                    f"error: resources/read failed with error {e.code}: {e}",
                    file=sys.stderr,
                )
                raise

    for contents in result.contents:
        if isinstance(contents, TextResourceContents):
            # MCP App UI resources use the text/html;profile=mcp-app MIME type.
            print(
                f"{contents.uri} ({contents.mime_type}): "
                f"{len(contents.text)} characters"
            )
        elif isinstance(contents, BlobResourceContents):
            # Binary content is base64-encoded.
            print(
                f"{contents.uri} ({contents.mime_type}): "
                f"{len(contents.blob)} base64 characters"
            )


# [END mcp_resources_read]
