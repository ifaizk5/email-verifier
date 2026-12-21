#!/usr/bin/env bash
# Builds release files into dist/VERSION/. Usage: ./build.sh v0.3.0
set -euo pipefail

version="${1:?usage: ./build.sh vMAJOR.MINOR.PATCH}"
semver='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$'
if [[ ! $version =~ $semver ]]; then
  echo "error: $version is not a semantic version such as v0.1.0" >&2
  exit 1
fi

flags="-s -w -X main.version=$version"
output="dist/$version"
if [[ -e $output ]]; then
  echo "error: $output already exists; remove it first" >&2
  exit 1
fi

# Adds the icon and file details to the Windows programs.
for program in email-verifier email-verifier-gui; do
  (cd "cmd/$program" && go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64 \
    --product-version "$version" --file-version "$version")
done

(cd cmd/email-verifier-gui/frontend && npm ci && npm run build)
mkdir -p "$output"

for target in windows/amd64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${target%/*}" arch="${target#*/}" extension=""
  [[ $os == windows ]] && extension=".exe"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$flags" \
    -o "$output/email-verifier-cli_${version}_${os}_${arch}${extension}" ./cmd/email-verifier
done

# The desktop app needs each system's own web view, so only Windows can be built from here.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags desktop,production \
  -ldflags "$flags -H windowsgui" \
  -o "$output/email-verifier-gui_${version}_windows_amd64.exe" ./cmd/email-verifier-gui

(cd "$output" && sha256sum -- * > SHA256SUMS)
