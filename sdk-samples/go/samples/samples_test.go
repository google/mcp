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
	"os"
	"strings"
	"testing"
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
	resourceMIMEType        = "text/html;profile=mcp-app"

	// Prompts: Cloud Run. The deploy prompt suggests a tool that deploys a
	// service, but prompts/get only returns a templated message.
	cloudRunMCPURL = "https://run.googleapis.com/mcp"
	promptName     = "deploy"
)

// testProject returns the test project, or skips the test if
// GOOGLE_CLOUD_PROJECT isn't set.
func testProject(t *testing.T) string {
	t.Helper()
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		t.Skip("GOOGLE_CLOUD_PROJECT is not set; skipping live test")
	}
	return projectID
}

// assertContains reports an error if got doesn't contain want.
func assertContains(t *testing.T, name, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("%s output does not contain %q:\n%s", name, want, got)
	}
}

func TestListTools(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer

	if err := ListTools(&buf, cloudQuotasMCPURL, projectID); err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	t.Log(buf.String())

	assertContains(t, "ListTools", buf.String(), toolName+": ")
}

func TestCallTool(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer
	arguments := map[string]any{
		"parent": "projects/" + projectID + "/locations/global/services/compute.googleapis.com",
	}

	// CallTool returns an error if the tool returns IsError=true.
	if err := CallTool(&buf, cloudQuotasMCPURL, projectID, toolName, arguments); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	t.Log(buf.String())

	if strings.TrimSpace(buf.String()) == "" {
		t.Errorf("CallTool wrote no content")
	}
}

func TestListPrompts(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer

	if err := ListPrompts(&buf, cloudRunMCPURL, projectID); err != nil {
		t.Fatalf("ListPrompts: %v", err)
	}
	t.Log(buf.String())

	assertContains(t, "ListPrompts", buf.String(), promptName+"(")
}

func TestGetPrompt(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer
	arguments := map[string]string{"project": projectID, "region": region}

	if err := GetPrompt(&buf, cloudRunMCPURL, projectID, promptName, arguments); err != nil {
		t.Fatalf("GetPrompt: %v", err)
	}
	t.Log(buf.String())

	// An empty output means the server didn't render the prompt.
	expectedText := "Use the deploy_service_from_file_contents tool to deploy the current " +
		"folder in project " + projectID + " in region " + region
	assertContains(t, "GetPrompt", buf.String(), "user: ")
	assertContains(t, "GetPrompt", buf.String(), expectedText)
}

func TestListResources(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer

	if err := ListResources(&buf, geminiCloudAssistMCPURL, projectID); err != nil {
		t.Fatalf("ListResources: %v", err)
	}
	t.Log(buf.String())

	assertContains(t, "ListResources", buf.String(), resourceURI+" (")
}

func TestListResourceTemplates(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer

	if err := ListResourceTemplates(&buf, geminiCloudAssistMCPURL, projectID); err != nil {
		t.Fatalf("ListResourceTemplates: %v", err)
	}
	t.Log(buf.String())

	// The server might not provide templates, so only check that the sample
	// wrote either a template or the empty-list message.
	if strings.TrimSpace(buf.String()) == "" {
		t.Errorf("ListResourceTemplates wrote no output")
	}
}

func TestReadResource(t *testing.T) {
	projectID := testProject(t)
	var buf bytes.Buffer

	if err := ReadResource(&buf, geminiCloudAssistMCPURL, projectID, resourceURI); err != nil {
		t.Fatalf("ReadResource: %v", err)
	}
	t.Log(buf.String())

	got := buf.String()
	assertContains(t, "ReadResource", got, "URI: "+resourceURI+"\n")
	assertContains(t, "ReadResource", got, "MIME type: "+resourceMIMEType+"\n")
	if _, text, ok := strings.Cut(got, "Text:\n"); !ok || strings.TrimSpace(text) == "" {
		t.Errorf("ReadResource output has no text content:\n%s", got)
	}
}
