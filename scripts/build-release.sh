#!/usr/bin/env bash
# Build a release archive without starting the application or creating user data.
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(tr -d '\r\n' < VERSION)"
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo 'VERSION must contain a three-part version.' >&2; exit 1
fi
if [[ -n "${RELEASE_TAG:-}" && "$RELEASE_TAG" != "$VERSION" ]]; then
  echo "Tag $RELEASE_TAG does not match VERSION $VERSION" >&2; exit 1
fi
export GOOS="${GOOS:-$(go env GOHOSTOS)}"
export GOARCH="${GOARCH:-$(go env GOHOSTARCH)}"
export CGO_ENABLED=1
case "$GOOS/$GOARCH" in
  linux/amd64|linux/arm64|windows/amd64|darwin/amd64|darwin/arm64) ;;
  *) echo "Unsupported target: $GOOS/$GOARCH" >&2; exit 1 ;;
esac
NAME="gocron-$VERSION-$GOOS-$GOARCH"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$STAGE/$NAME" dist
SUFFIX=''
if [[ "$GOOS" == windows ]]; then SUFFIX='.exe'; fi
COMMIT="$(git rev-parse HEAD)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
LDFLAGS="-s -w -X main.AppVersion=$VERSION -X main.GitCommit=$COMMIT -X main.BuildDate=$BUILD_DATE"
# Bundle the C runtime on Linux/Windows; SQLite itself is compiled into the executable.
if [[ "$GOOS" == linux || "$GOOS" == windows ]]; then
  LDFLAGS="$LDFLAGS -linkmode external -extldflags -static"
fi
go build -tags netgo,osusergo -trimpath -ldflags "$LDFLAGS" -o "$STAGE/$NAME/gocron$SUFFIX" ./cmd/gocron
go build -tags netgo,osusergo -trimpath -ldflags "$LDFLAGS" -o "$STAGE/$NAME/gocron-node$SUFFIX" ./cmd/node
cp README.md LICENSE VERSION "$STAGE/$NAME/"
# 保留相对路径，解压后离线阅读 README 也能看到界面截图。
mkdir -p "$STAGE/$NAME/assets/screenshot" "$STAGE/$NAME/docs/releases"
cp docs/architecture.md docs/features.md "$STAGE/$NAME/docs/"
if [[ -f "docs/releases/$VERSION.md" ]]; then
  cp "docs/releases/$VERSION.md" "$STAGE/$NAME/docs/releases/"
fi
cp assets/screenshot/*.png "$STAGE/$NAME/assets/screenshot/"
python3 - "$STAGE" "$NAME" "$GOOS" <<'PY'
import pathlib, re, sys, tarfile, zipfile
stage, name, target = sys.argv[1:]
root = pathlib.Path(stage) / name
# 二进制包不含源码，将架构文档的源码链接定位到对应标签。
version = (root / 'VERSION').read_text().strip()
arch = root / 'docs/architecture.md'
def source_link(match):
    target_path = match.group(1)
    kind = 'tree' if target_path.endswith('/') else 'blob'
    return f'](https://github.com/cocoajin/gocron/{kind}/{version}/{target_path})'
arch.write_text(re.sub(r'\]\(\.\./((?:cmd|internal|web)/[^)]+)\)', source_link, arch.read_text()))
if target == 'windows':
    output = pathlib.Path('dist') / (name + '.zip')
    with zipfile.ZipFile(output, 'w', zipfile.ZIP_DEFLATED) as archive:
        for item in sorted(root.rglob('*')):
            if item.is_file():
                archive.write(item, arcname=item.relative_to(stage).as_posix())
else:
    output = pathlib.Path('dist') / (name + '.tar.gz')
    with tarfile.open(output, 'w:gz') as archive:
        archive.add(root, arcname=name)
print(output)
PY
