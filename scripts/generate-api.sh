#!/bin/sh
set -eu
: "${ONEPANEL_OPENAPI_URL:=https://raw.githubusercontent.com/1Panel-dev/1Panel/dev-v2/core/cmd/server/docs/swagger.json}"
tmp_file=$(mktemp)
generated_file=$(mktemp)
trap 'rm -f "$tmp_file" "$generated_file"' EXIT
curl -fsSL "$ONEPANEL_OPENAPI_URL" -o "$tmp_file"
mkdir -p internal/api/generated
if ! go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -generate types -package generated "$tmp_file" > "$generated_file"; then
    echo "warning: upstream Swagger is not currently generator-compatible; retaining handwritten adapters" >&2
    exit 0
fi
mv "$generated_file" internal/api/generated/types.gen.go
