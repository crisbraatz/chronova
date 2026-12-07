#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 4 ]]; then
  echo "Usage: bash scripts/package.sh <version> <os> <arch> <output-directory>" >&2
  exit 2
fi

version=$1
target_os=$2
target_arch=$3
if [[ ! $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "Expected a stable version tag such as v1.0.0." >&2
  exit 2
fi

case "$target_os/$target_arch" in
  linux/amd64|windows/amd64|darwin/arm64|darwin/amd64) ;;
  *) echo "Unsupported release target: $target_os/$target_arch" >&2; exit 2 ;;
esac

mkdir -p "$4"
output_dir=$(cd "$4" && pwd)
cd "$(dirname "${BASH_SOURCE[0]}")/.."

work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT
name="chronova-${version}-${target_os}-${target_arch}"
package_dir="$work_dir/$name"
notices="$package_dir/third-party-notices"
mkdir -p "$notices/go"

executable=chronova
if [[ $target_os == windows ]]; then
  executable=chronova.exe
fi

export GOOS="$target_os" GOARCH="$target_arch" CGO_ENABLED=0 GOTOOLCHAIN=local
go build -mod=readonly -trimpath -ldflags "-X main.version=$version" -o "$package_dir/$executable" ./cmd/chronova
cp LICENSE "$package_dir/"
go_root=$(go env GOROOT)
cp "$go_root/LICENSE" "$go_root/PATENTS" "$notices/go/"

go list -mod=readonly -deps -f '{{with .Module}}{{if not .Main}}{{printf "%s\t%s" .Path .Dir}}{{end}}{{end}}' ./cmd/chronova > "$work_dir/modules"
LC_ALL=C sort -u "$work_dir/modules" > "$work_dir/unique-modules"
while IFS=$'\t' read -r module module_dir; do
  [[ -n $module ]] || continue
  destination="$notices/$module"
  mkdir -p "$destination"
  copied=false
  for notice in "$module_dir"/LICENSE* "$module_dir"/LICENCE* "$module_dir"/COPYING* "$module_dir"/NOTICE* "$module_dir"/PATENTS*; do
    [[ -f $notice ]] || continue
    cp "$notice" "$destination/"
    copied=true
  done
  if [[ $copied == false ]]; then
    echo "No distribution notice found for $module." >&2
    exit 1
  fi
done < "$work_dir/unique-modules"

if [[ $target_os == windows ]]; then
  (cd "$work_dir" && zip -qr "$name.zip" "$name")
  mv "$work_dir/$name.zip" "$output_dir/"
else
  tar -czf "$work_dir/$name.tar.gz" -C "$work_dir" "$name"
  mv "$work_dir/$name.tar.gz" "$output_dir/"
fi
