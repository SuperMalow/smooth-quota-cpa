#!/usr/bin/env bash
set -euo pipefail

# Packages smooth-quota-cpa into CPA Plugin Store format:
#   dist/smooth-quota-cpa_<version>_<goos>_<goarch>.zip (containing smooth-quota-cpa.so)
#   dist/checksums.txt

PLUGIN_ID="smooth-quota-cpa"
VERSION="${1:-0.1.0}"
VERSION="${VERSION#v}"
TARGET_GOOS="${GOOS:-linux}"
TARGET_GOARCH="${GOARCH:-$(go env GOARCH)}"
OUT_DIR="${OUT_DIR:-dist}"

case "${TARGET_GOOS}" in
  linux)  EXT=".so" ;;
  darwin) EXT=".dylib" ;;
  windows) EXT=".dll" ;;
  *)
    echo "Unsupported GOOS: ${TARGET_GOOS}" >&2
    exit 1
    ;;
esac

if [[ "${TARGET_GOARCH}" == "amd64" ]]; then
  export GOAMD64="${GOAMD64:-v1}"
  export CGO_CFLAGS="${CGO_CFLAGS:--march=x86-64}"
elif [[ "${TARGET_GOARCH}" == "arm64" ]]; then
  export GOARM64="${GOARM64:-v8.0}"
  export CGO_CFLAGS="${CGO_CFLAGS:--march=armv8-a}"
fi

mkdir -p "${OUT_DIR}"
ABS_OUT_DIR="$(cd "${OUT_DIR}" && pwd)"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT

LIB_NAME="${PLUGIN_ID}${EXT}"
ARCHIVE_NAME="${PLUGIN_ID}_${VERSION}_${TARGET_GOOS}_${TARGET_GOARCH}.zip"

echo "Building ${LIB_NAME} (v${VERSION}) for ${TARGET_GOOS}/${TARGET_GOARCH}..."
CGO_ENABLED=1 GOOS="${TARGET_GOOS}" GOARCH="${TARGET_GOARCH}" \
  go build -buildmode=c-shared -trimpath \
  -ldflags "-s -w -X main.Version=${VERSION}" \
  -o "${STAGE_DIR}/${LIB_NAME}" .

rm -f "${STAGE_DIR}/${PLUGIN_ID}.h"

(
  cd "${STAGE_DIR}"
  zip -q -9 "${ABS_OUT_DIR}/${ARCHIVE_NAME}" "${LIB_NAME}"
)

(
  cd "${ABS_OUT_DIR}"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${PLUGIN_ID}_${VERSION}"_*.zip > checksums.txt
  else
    shasum -a 256 "${PLUGIN_ID}_${VERSION}"_*.zip > checksums.txt
  fi
)

echo "Packaged: ${ABS_OUT_DIR}/${ARCHIVE_NAME}"
cat "${ABS_OUT_DIR}/checksums.txt"
