#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$(go env GOPATH)/bin:$PATH"
OUT="$ROOT/internal/pb"
mkdir -p "$OUT/aquariumv1" "$OUT/schedulev1"
protoc -I "$ROOT/api/proto" \
  --go_out="$OUT" --go_opt=paths=source_relative \
  --go-grpc_out="$OUT" --go-grpc_opt=paths=source_relative \
  "$ROOT/api/proto/aquarium/v1/aquarium.proto" \
  "$ROOT/api/proto/schedule/v1/schedule.proto"

# protoc with source_relative emits aquarium/v1/*.go — move into internal/pb packages
mkdir -p "$OUT/aquariumv1" "$OUT/schedulev1"
if [ -d "$OUT/aquarium/v1" ]; then
  mv "$OUT/aquarium/v1/"*.go "$OUT/aquariumv1/"
  rm -rf "$OUT/aquarium"
fi
if [ -d "$OUT/schedule/v1" ]; then
  mv "$OUT/schedule/v1/"*.go "$OUT/schedulev1/"
  rm -rf "$OUT/schedule"
fi
echo "generated proto into $OUT"
