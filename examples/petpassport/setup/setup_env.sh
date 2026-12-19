#!/bin/bash
# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.


# Get Google Cloud Project ID
PROJECT_ID=$(gcloud config get-value project 2>/dev/null)

if [ -z "$PROJECT_ID" ]; then
    echo "Error: Could not determine Google Cloud Project ID."
    echo "Please run 'gcloud config set project <PROJECT_ID>' first."
    exit 1
fi

echo "Found Project ID: $PROJECT_ID"

# Enable necessary APIs
echo "Enabling APIs..."
gcloud services enable bigquery.googleapis.com --project=$PROJECT_ID
gcloud services enable mapstools.googleapis.com --project=$PROJECT_ID
gcloud services enable apikeys.googleapis.com --project=$PROJECT_ID

# Enable MCP services
echo "Enabling MCP services..."
gcloud --quiet beta services mcp enable bigquery.googleapis.com --project=$PROJECT_ID
gcloud --quiet beta services mcp enable mapstools.googleapis.com --project=$PROJECT_ID

# Prompt for API Key
echo "----------------------------------------------------------------"
echo "Please create a Google Maps Platform API Key in the Cloud Console:"
echo "https://console.cloud.google.com/apis/credentials"
echo "----------------------------------------------------------------"
read -p "Enter your Google Maps Platform API Key: " MAPS_API_KEY

if [ -z "$MAPS_API_KEY" ]; then
    echo "Error: API Key cannot be empty."
    exit 1
fi

# Create .env file in project root
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
ENV_FILE="$SCRIPT_DIR/../.env"

cat <<EOF > "$ENV_FILE"
GOOGLE_CLOUD_PROJECT=$PROJECT_ID
MAPS_API_KEY=$MAPS_API_KEY
EOF

echo "Successfully created $ENV_FILE"
