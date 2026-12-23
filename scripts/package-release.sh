#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?usage: package-release.sh VERSION OUTPUT_DIRECTORY}
out=${2:?usage: package-release.sh VERSION OUTPUT_DIRECTORY}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
mkdir -p "$out"
out=$(cd "$out" && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
name=terraform-provider-cloudlabworks
base=${name}_${version}
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
 os=${target%/*}; arch=${target#*/}
 exe=${name}_v${version}
 if [[ "$os" == windows ]]; then exe+=.exe; fi
 dir="$stage/$os-$arch"
 mkdir "$dir"
 CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/$exe" .
 cp LICENSE "$dir/"
 (cd "$dir"; zip -q -X "$out/${base}_${os}_${arch}.zip" "$exe" LICENSE)
done
printf '{"version":1,"metadata":{"protocol_versions":["6.0"]}}\n' > "$out/${base}_manifest.json"
(cd "$out"; shasum -a 256 "${base}_manifest.json" "${base}_darwin_amd64.zip" "${base}_darwin_arm64.zip" "${base}_linux_amd64.zip" "${base}_linux_arm64.zip" "${base}_windows_amd64.zip" "${base}_windows_arm64.zip" > "${base}_SHA256SUMS"; shasum -a 256 -c "${base}_SHA256SUMS")
