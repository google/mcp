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

"""Shared authentication helper for the Google MCP server SDK samples."""

# [START mcp_client_auth]
from collections.abc import Generator

import google.auth
from google.auth.transport.requests import Request
import httpx2

CLOUD_PLATFORM_SCOPE = "https://www.googleapis.com/auth/cloud-platform"


class GoogleADCAuth(httpx2.Auth):
    """Adds a current OAuth 2.0 access token from ADC to each request."""

    def __init__(self) -> None:
        self._credentials, _ = google.auth.default(scopes=[CLOUD_PLATFORM_SCOPE])
        self._request = Request()

    def auth_flow(
        self, request: httpx2.Request
    ) -> Generator[httpx2.Request, httpx2.Response, None]:
        # Access tokens expire after about an hour. Refresh the token when it's
        # missing or expired, so long-running sessions keep working.
        if not self._credentials.valid:
            self._credentials.refresh(self._request)
        request.headers["Authorization"] = f"Bearer {self._credentials.token}"
        yield request


def create_authorized_http_client(project_id: str) -> httpx2.AsyncClient:
    """Creates an HTTP client that authenticates to Google MCP servers.

    The client uses Application Default Credentials (ADC). Set up ADC with
    `gcloud auth application-default login` or by attaching a service account.

    Args:
        project_id: The Google Cloud project to use for quota and billing.

    Returns:
        An httpx2.AsyncClient to pass to the MCP Streamable HTTP transport.
    """
    # Google MCP servers require an OAuth 2.0 access token and a quota project
    # on every request that the MCP SDK sends.
    return httpx2.AsyncClient(
        auth=GoogleADCAuth(),
        headers={"x-goog-user-project": project_id},
        timeout=httpx2.Timeout(30.0, read=300.0),
    )


# [END mcp_client_auth]
