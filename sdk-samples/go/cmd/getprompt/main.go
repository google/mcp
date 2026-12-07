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

// Command getprompt gets a prompt from a Google MCP server (prompts/get).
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
	argumentsJSON := flag.String("arguments", "{}", "The prompt arguments as a JSON object of strings, for example '{\"region\": \"us-central1\"}'.")
	flag.Usage = func() {
		o := flag.CommandLine.Output()
		fmt.Fprint(o, "Gets a prompt from a Google MCP server (prompts/get).\n\nUsage: getprompt [flags] SERVER_URL PROJECT_ID PROMPT_NAME\n\n")
		fmt.Fprintln(o, "  SERVER_URL   The MCP server endpoint URL.")
		fmt.Fprintln(o, "  PROJECT_ID   Your Google Cloud project ID.")
		fmt.Fprintln(o, "  PROMPT_NAME  The name of the prompt to get.")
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
	promptName := flag.Arg(2)

	var arguments map[string]string
	if err := json.Unmarshal([]byte(*argumentsJSON), &arguments); err != nil {
		fmt.Fprintf(os.Stderr, "invalid -arguments: %v\n", err)
		os.Exit(2)
	}

	if _, err := samples.GetPrompt(context.Background(), os.Stdout, serverURL, projectID, promptName, arguments); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
