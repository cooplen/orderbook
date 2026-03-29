#!/bin/bash

# Get the absolute path to the project root (one level up from scripts/)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Run protoc with absolute paths
protoc --proto_path="$PROJECT_ROOT" --go_out=paths=source_relative:"$PROJECT_ROOT" --go-grpc_out=paths=source_relative:"$PROJECT_ROOT" "$PROJECT_ROOT/pkg/proto/order.proto"