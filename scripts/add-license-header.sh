#!/bin/bash

#
# Licensed to the Apache Software Foundation (ASF) under one
# or more contributor license agreements.  See the NOTICE file
# distributed with this work for additional information
# regarding copyright ownership.  The ASF licenses this file
# to you under the Apache License, Version 2.0 (the
# "License"); you may not use this file except in compliance
# with the License.  You may obtain a copy of the License at
#
#   http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing,
# software distributed under the License is distributed on an
# "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
# KIND, either express or implied.  See the License for the
# specific language governing permissions and limitations
# under the License.
#

# Script to add Apache License header to source files

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# License headers
GO_HEADER="//
// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// \"License\"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// \"AS IS\" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.
//"

TS_HEADER="/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * \"License\"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * \"AS IS\" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */"

# Function to check if file has license header
has_license_header() {
    local file=$1
    head -n 5 "$file" | grep -q "Licensed to the Apache Software Foundation" && return 0 || return 1
}

# Function to add license header to Go file
add_go_header() {
    local file=$1
    if ! has_license_header "$file"; then
        echo -e "${YELLOW}Adding license header to: $file${NC}"
        echo "$GO_HEADER" > "$file.tmp"
        echo "" >> "$file.tmp"
        cat "$file" >> "$file.tmp"
        mv "$file.tmp" "$file"
        echo -e "${GREEN}✓ Added license header to: $file${NC}"
    fi
}

# Function to add license header to TypeScript file
add_ts_header() {
    local file=$1
    if ! has_license_header "$file"; then
        echo -e "${YELLOW}Adding license header to: $file${NC}"
        echo "$TS_HEADER" > "$file.tmp"
        echo "" >> "$file.tmp"
        cat "$file" >> "$file.tmp"
        mv "$file.tmp" "$file"
        echo -e "${GREEN}✓ Added license header to: $file${NC}"
    fi
}

# Main script
echo -e "${GREEN}Apache License Header Addition Script${NC}"
echo "========================================"
echo ""

# Process Go files
echo "Processing Go files..."
find . -name "*.go" -type f \
    -not -path "./vendor/*" \
    -not -path "./web/node_modules/*" \
    -not -path "./.git/*" \
    -not -path "./dist/*" | while read -r file; do
    add_go_header "$file"
done

echo ""
echo "Processing TypeScript/JavaScript files..."
find ./web/src -name "*.ts" -o -name "*.tsx" -o -name "*.js" -o -name "*.jsx" | while read -r file; do
    add_ts_header "$file"
done

echo ""
echo -e "${GREEN}License header addition complete!${NC}"
echo ""
echo "Summary:"
echo "- Go files: $(find . -name "*.go" -type f -not -path "./vendor/*" -not -path "./web/node_modules/*" -not -path "./.git/*" -not -path "./dist/*" | wc -l)"
echo "- TypeScript/JavaScript files: $(find ./web/src -name "*.ts" -o -name "*.tsx" -o -name "*.js" -o -name "*.jsx" | wc -l)"
echo ""
echo "Run 'make license-check' to verify all files have proper headers."
