#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
BIN_DIR="${REPO_ROOT}/_tools/bin"

mkdir -p "${BIN_DIR}"

echo ">> building protoc-gen-kvffi"
(
	cd "${REPO_ROOT}"
	go build -o "${BIN_DIR}/protoc-gen-kvffi" ./tools/protoc-gen-kvffi
)

echo ">> collecting proto files"
readarray -d '' proto_files < <(
	cd "${REPO_ROOT}"
	find proto -name '*.proto' -print0 | sort -z
)

if [[ ${#proto_files[@]} -eq 0 ]]; then
	echo "no proto files found under ${REPO_ROOT}/proto" >&2
	exit 1
fi

echo ">> running protoc"
(
	cd "${REPO_ROOT}"
	PATH="${BIN_DIR}:${PATH}" \
		protoc -Iproto -Iinclude --kvffi_out=. \
		include/eraftpb.proto \
		"${proto_files[@]}"
)

cat <<'EOF'

Generation complete.

It is recommended to validate the build afterwards:

    go build -tags kvffi_gen ./...
    go test  -tags kvffi_gen ./...

EOF
