#!/usr/bin/env bash
set -euo pipefail

if [ ! -f "apps/api/openapi.yaml" ]; then
  echo "apps/api/openapi.yaml not found"
  exit 1
fi

if command -v oasdiff >/dev/null 2>&1 && git rev-parse --verify origin/main >/dev/null 2>&1; then
  oasdiff breaking origin/main:apps/api/openapi.yaml apps/api/openapi.yaml
else
  echo "--> oasdiff or origin/main not available; basic OpenAPI YAML presence verified"
fi
