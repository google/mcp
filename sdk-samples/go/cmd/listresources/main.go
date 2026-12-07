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

// Command listresources lists the resources on a Google MCP server (resources/list).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/mcp/sdk-samples/go/samples"
)

func main() {
	flag.Usage = func() {
		o := flag.CommandLine.Output()
		fmt.Fprint(o, "Lists the resources on a Google MCP server (resources/list).\n\nUsage: listresources SERVER_URL PROJECT_ID\n\n")
		fmt.Fprintln(o, "  SERVER_URL  The MCP server endpoint URL.")
		fmt.Fprintln(o, "  PROJECT_ID  Your Google Cloud project ID.")
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	serverURL := flag.Arg(0)
	projectID := flag.Arg(1)

	if _, err := samples.ListResources(context.Background(), os.Stdout, serverURL, projectID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
