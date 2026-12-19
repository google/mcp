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

# Stage 1: Build Frontend
FROM node:22-alpine as frontend-build
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ .
RUN npm run build

# Stage 2: Build Server
FROM node:22-alpine as server-build
WORKDIR /app/server
COPY server/package*.json ./
RUN npm install
COPY server/ .
RUN npm run build

# Stage 3: Production Runtime
FROM node:22-alpine
WORKDIR /app

# Copy built frontend
COPY --from=frontend-build /app/frontend/build /app/frontend/build

# Copy built server
COPY --from=server-build /app/server/dist /app/server/dist
COPY --from=server-build /app/server/package*.json /app/server/

# Install production dependencies for server
WORKDIR /app/server
RUN npm install --production

# Environment
ENV PORT=8080
ENV NODE_ENV=production

CMD ["node", "dist/index.js"]