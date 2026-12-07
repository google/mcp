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
// GOOGLE_CLOUD_PROJECT environment variable, and are skipped if it isn't set.
// They only read data: the prompts test checks the messages that prompts/get
// returns and never sends them to a model or calls a tool.

package samples

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	region = "us-central1"

	// Tools: Cloud Quotas. The list_quota_infos tool is read-only.
	cloudQuotasMCPURL = "https://cloudquotas.googleapis.com/mcp"
	toolName          = "list_quota_infos"

	// Resources: Gemini Cloud Assist. The canvas resource is an MCP App UI
	// resource.
	geminiCloudAssistMCPURL = "https://geminicloudassist.googleapis.com/mcp"
	resourceURI             = "ui://geminicloudassist/canvas.html"

	// Prompts: Cloud Run. The deploy prompt suggests a tool that deploys a
	// service, but prompts/get only returns a templated message.
	cloudRunMCPURL = "https://run.googleapis.com/mcp"
	promptName     = "deploy"
)

// setup returns the test project and a context, or skips the test if
// GOOGLE_CLOUD_PROJECT isn't set.
func setup(t *testing.T) (context.Context, string) {
	t.Helper()
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		t.Skip("GOOGLE_CLOUD_PROJECT is not set; skipping live test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	t.Cleanup(cancel)
	return ctx, projectID
}

func TestListTools(t *testing.T) {
	ctx, projectID := setup(t)
	var out bytes.Buffer

	tools, err := ListTools(ctx, &out, cloudQuotasMCPURL, projectID)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	if !slices.ContainsFunc(tools, func(tool *mcp.Tool) bool { return tool.Name == toolName }) {
		t.Errorf("ListTools did not return the %s tool", toolName)
	}
	if !strings.Contains(out.String(), toolName) {
		t.Errorf("ListTools output does not contain %s:\n%s", toolName, out.String())
	}
}

func TestCallTool(t *testing.T) {
	ctx, projectID := setup(t)
	arguments := map[string]any{
		"parent": "projects/" + projectID + "/locations/global/services/compute.googleapis.com",
	}

	result, err := CallTool(ctx, &bytes.Buffer{}, cloudQuotasMCPURL, projectID, toolName, arguments)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}

	if result.IsError {
		t.Errorf("CallTool returned IsError=true")
	}
	if len(result.Content) == 0 && result.StructuredContent == nil {
		t.Errorf("CallTool returned no content")
	}
}

func TestListPrompts(t *testing.T) {
	ctx, projectID := setup(t)

	prompts, err := ListPrompts(ctx, &bytes.Buffer{}, cloudRunMCPURL, projectID)
	if err != nil {
		t.Fatalf("ListPrompts: %v", err)
	}

	if !slices.ContainsFunc(prompts, func(prompt *mcp.Prompt) bool { return prompt.Name == promptName }) {
		t.Errorf("ListPrompts did not return the %s prompt", promptName)
	}
}

func TestGetPrompt(t *testing.T) {
	ctx, projectID := setup(t)
	var out bytes.Buffer
	arguments := map[string]string{"project": projectID, "region": region}

	result, err := GetPrompt(ctx, &out, cloudRunMCPURL, projectID, promptName, arguments)
	if err != nil {
		t.Fatalf("GetPrompt: %v", err)
	}

	// An empty response means the server didn't render the prompt.
	if len(result.Messages) == 0 {
		t.Fatalf("GetPrompt returned no messages")
	}
	message := result.Messages[0]
	if message.Role != "user" {
		t.Errorf("first message role = %q, want %q", message.Role, "user")
	}
	expectedText := "Use the deploy_service_from_file_contents tool to deploy the current " +
		"folder in project " + projectID + " in region " + region
	text, ok := message.Content.(*mcp.TextContent)
	if !ok {
		t.Fatalf("first message content is %T, want *mcp.TextContent", message.Content)
	}
	if !strings.Contains(text.Text, expectedText) {
		t.Errorf("first message text does not contain %q:\n%s", expectedText, text.Text)
	}
	if !strings.Contains(out.String(), expectedText) {
		t.Errorf("GetPrompt output does not contain %q:\n%s", expectedText, out.String())
	}
}

func TestListResources(t *testing.T) {
	ctx, projectID := setup(t)

	resources, err := ListResources(ctx, &bytes.Buffer{}, geminiCloudAssistMCPURL, projectID)
	if err != nil {
		t.Fatalf("ListResources: %v", err)
	}

	if !slices.ContainsFunc(resources, func(resource *mcp.Resource) bool { return resource.URI == resourceURI }) {
		t.Errorf("ListResources did not return the %s resource", resourceURI)
	}
}

func TestListResourceTemplates(t *testing.T) {
	ctx, projectID := setup(t)

	// The server doesn't provide templates, so only check the call succeeds.
	if _, err := ListResourceTemplates(ctx, &bytes.Buffer{}, geminiCloudAssistMCPURL, projectID); err != nil {
		t.Fatalf("ListResourceTemplates: %v", err)
	}
}

func TestReadResource(t *testing.T) {
	ctx, projectID := setup(t)

	result, err := ReadResource(ctx, &bytes.Buffer{}, geminiCloudAssistMCPURL, projectID, resourceURI)
	if err != nil {
		t.Fatalf("ReadResource: %v", err)
	}

	if len(result.Contents) == 0 {
		t.Fatalf("ReadResource returned no contents")
	}
	contents := result.Contents[0]
	if contents.URI != resourceURI {
		t.Errorf("contents URI = %q, want %q", contents.URI, resourceURI)
	}
	if want := "text/html;profile=mcp-app"; contents.MIMEType != want {
		t.Errorf("contents MIME type = %q, want %q", contents.MIMEType, want)
	}
	if contents.Text == "" {
		t.Errorf("contents text is empty")
	}
}
