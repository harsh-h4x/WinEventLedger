#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="$(go run -buildvcs=false ./cmd/wineventledger -version)"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'invalid version\n' >&2
  exit 1
fi
target="dist/v$version"
if [[ -e "$target" ]]; then
  printf 'release output already exists: %s\n' "$target" >&2
  exit 1
fi
stage="$(mktemp -d)"
trap 'rm -rf -- "$stage"' EXIT
mkdir -p "$stage/linux" "$stage/windows" "$stage/release"
for platform in linux windows; do
  cp LICENSE README.md CONTRIBUTING.md SECURITY.md "$stage/$platform/"
  cp -R docs examples assets "$stage/$platform/"
done
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$stage/linux/wineventledger" ./cmd/wineventledger
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$stage/windows/wineventledger.exe" ./cmd/wineventledger
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - -C "$stage/linux" . |
  gzip -n > "$stage/release/WinEventLedger-v$version-linux-amd64.tar.gz"
python3 - "$stage/windows" "$stage/release/WinEventLedger-v$version-windows-amd64.zip" <<'PY'
from pathlib import Path
from zipfile import ZipFile,ZipInfo,ZIP_DEFLATED
import sys
root=Path(sys.argv[1])
with ZipFile(sys.argv[2],"w",ZIP_DEFLATED) as archive:
    for file in sorted(root.rglob("*")):
        if file.is_file():
            member=ZipInfo(file.relative_to(root).as_posix(),(1980,1,1,0,0,0))
            member.compress_type=ZIP_DEFLATED
            member.external_attr=0o100644 << 16
            archive.writestr(member,file.read_bytes())
PY
(cd "$stage/release" && sha256sum WinEventLedger-* > SHA256SUMS.txt && sha256sum -c SHA256SUMS.txt)
mkdir -p dist
mkdir "$target"
mv "$stage/release/"* "$target/"
printf 'Release artifacts: %s\n' "$target"
