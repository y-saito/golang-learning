#!/usr/bin/env sh
set -eu

# Generate distributable gRPC interface docs from .proto.
# Node.js comparison: openapi-generator/swagger-cli build step
# PHP comparison: swagger-php / OpenAPI export step

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
cd "$ROOT_DIR"

mkdir -p docs

docker run --rm \
  -v "$ROOT_DIR:/out" \
  pseudomuto/protoc-gen-doc \
  --proto_path=/out/api/proto \
  --doc_opt=markdown,grpc_interface.md \
  /out/api/proto/learning/v1/learning.proto

mv "$ROOT_DIR/grpc_interface.md" "$ROOT_DIR/docs/grpc_interface.md"

echo "generated: docs/grpc_interface.md"
