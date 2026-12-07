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

// Command calltool calls a tool on a Google MCP server (tools/call).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/google/mcp/sdk-samples/go/samples"
)

func main() {
	argumentsJSON := flag.String("arguments", "{}", "The tool arguments as a JSON object, for example '{\"parent\": \"...\"}'.")
	flag.Usage = func() {
		o := flag.CommandLine.Output()
		fmt.Fprint(o, "Calls a tool on a Google MCP server (tools/call).\n\nUsage: calltool [flags] SERVER_URL PROJECT_ID TOOL_NAME\n\n")
		fmt.Fprintln(o, "  SERVER_URL  The MCP server endpoint URL.")
		fmt.Fprintln(o, "  PROJECT_ID  Your Google Cloud project ID.")
		fmt.Fprintln(o, "  TOOL_NAME   The name of the tool to call.")
		fmt.Fprintln(o)
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 3 {
		flag.Usage()
		os.Exit(2)
	}
	serverURL := flag.Arg(0)
	projectID := flag.Arg(1)
	toolName := flag.Arg(2)

	var arguments map[string]any
	if err := json.Unmarshal([]byte(*argumentsJSON), &arguments); err != nil {
		fmt.Fprintf(os.Stderr, "invalid -arguments: %v\n", err)
		os.Exit(2)
	}

	if _, err := samples.CallTool(context.Background(), os.Stdout, serverURL, projectID, toolName, arguments); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
