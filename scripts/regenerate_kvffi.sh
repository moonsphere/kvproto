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

echo ">> ensuring Rust module stubs"
while IFS= read -r -d '' conv_file; do
	dirname="$(dirname "${conv_file}")"
	pkg_name="$(basename "${dirname}")"
	mod_file="${dirname}/mod.rs"
	top_level="${REPO_ROOT}/src/ffi_runtime/${pkg_name}.rs"
	if [[ -f "${mod_file}" || -f "${top_level}" ]]; then
		continue
	fi
	base="$(basename "${conv_file}")"
	stem="${base%.rs}"
	cat <<EOF > "${mod_file}"
#[cfg(feature = "kvffi_gen")]
#[path = "${base}"]
mod ${stem};
#[cfg(feature = "kvffi_gen")]
pub use ${stem}::*;
EOF
done < <(find "${REPO_ROOT}/src/ffi_runtime" -name '*_conv_gen.rs' -print0)

cat <<'EOF'

Generation complete.

It is recommended to validate the build afterwards:

    go build -tags kvffi_gen ./...
    go test  -tags kvffi_gen ./...
    cargo test --features kvffi_gen

EOF
