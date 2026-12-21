#!/usr/bin/env bash
# Jingzhe cross-platform release builder.
#
# The default mode builds one target and embeds the already-exported frontend.
# `./build.sh --release` builds and packages all supported desktop/server targets.
#
# Environment variables:
#   JINGZHE_TARGET_OS=linux             One target OS in single-target mode.
#   JINGZHE_TARGET_ARCH=amd64           One target arch in single-target mode.
#   JINGZHE_TARGETS=linux/amd64,...     Comma-separated targets for multi-target mode.
#   JINGZHE_BUILD_VERSION=v0.3.3        Version embedded in the binary and archive name.
#   JINGZHE_OUTPUT=/path/to/jingzhe       Explicit binary path in single-target mode.
#   JINGZHE_OUTPUT_DIR=dist             Directory for default binary paths.
#   JINGZHE_PACKAGE=1                   Create a zip archive for each target.
#   JINGZHE_PACKAGE_DIR=dist            Directory for release archives.
#   JINGZHE_COMPRESS=off                UPX mode: off, auto, or required.
#   JINGZHE_UPX_ARGS="--best --lzma"    Arguments passed to UPX.
#   JINGZHE_SKIP_FRONTEND=1             Reuse server/webui/dist (for CI artifact builds).
#   JINGZHE_SKIP_NPM_CI=1               Skip npm ci while rebuilding the frontend.
#   JINGZHE_GOSUMDB=sum.golang.org      Go checksum database.
set -euo pipefail

cd "$(cd "$(dirname "$0")" && pwd)"

# shellcheck source=scripts/deploy-lib.sh
. ./scripts/deploy-lib.sh

usage() {
  if [ "$JINGZHE_SCRIPT_LANG" = "zh" ]; then
    cat <<'EOF'
用法：
  ./build.sh                         编译当前系统当前架构
  ./build.sh --target linux/amd64   编译一个指定目标
  ./build.sh --release               编译并打包全部支持的目标

选项：
  --release              构建 Linux、macOS、Windows 的 amd64/arm64 目标并生成 zip
  --target OS/ARCH       设置单个目标，例如 windows/amd64
  --upx                  强制使用 UPX 压缩二进制（可能影响部分 Linux 环境兼容性）
  --no-compress          不使用 UPX，仅使用 Go linker 裁剪并压缩 zip
  --help                 显示帮助

多目标列表可通过 JINGZHE_TARGETS 覆盖，例如：
  JINGZHE_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
EOF
  else
    cat <<'EOF'
Usage:
  ./build.sh                         Build for current OS/ARCH
  ./build.sh --target linux/amd64    Build for a specific target
  ./build.sh --release               Build and package all supported targets

Options:
  --release              Build amd64/arm64 targets for Linux, macOS, Windows and create zips
  --target OS/ARCH       Set a single target, e.g. windows/amd64
  --upx                  Require UPX binary compression (may affect some Linux environments)
  --no-compress          Skip UPX; use Go linker stripping and zip compression only
  --help                 Show this help

Override target list via JINGZHE_TARGETS, e.g.:
  JINGZHE_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
EOF
  fi
}

RELEASE_TARGETS_DEFAULT="linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64"
JINGZHE_RELEASE="${JINGZHE_RELEASE:-0}"
JINGZHE_COMPRESS="${JINGZHE_COMPRESS:-off}"
JINGZHE_PACKAGE="${JINGZHE_PACKAGE:-0}"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --release)
      JINGZHE_RELEASE=1
      JINGZHE_PACKAGE=1
      shift
      ;;
    --target)
      [ "$#" -ge 2 ] || die_l "--target 需要 OS/ARCH 参数" "--target requires an OS/ARCH value"
      target_arg="$2"
      case "$target_arg" in
        */*)
          JINGZHE_TARGET_OS="${target_arg%%/*}"
          JINGZHE_TARGET_ARCH="${target_arg##*/}"
          JINGZHE_TARGETS="$target_arg"
          ;;
        *) die_l "目标必须是 OS/ARCH，例如 linux/amd64" "Target must be OS/ARCH, e.g. linux/amd64" ;;
      esac
      shift 2
      ;;
    --no-compress)
      JINGZHE_COMPRESS=0
      shift
      ;;
    --upx)
      JINGZHE_COMPRESS=required
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *) die_l "未知参数：$1（使用 --help 查看用法）" "Unknown option: $1 (use --help for usage)" ;;
  esac
done

command -v go >/dev/null 2>&1 || die_l "未检测到 Go（项目需要 Go 1.26 或更高版本）" "Go not found (Go 1.26 or newer is required)"
JINGZHE_GOSUMDB="${JINGZHE_GOSUMDB:-sum.golang.org}"
if [ -z "${JINGZHE_BUILD_VERSION:-}" ]; then
  if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    JINGZHE_BUILD_VERSION="$(git describe --tags --always --dirty)"
  else
    JINGZHE_BUILD_VERSION="dev"
  fi
fi
# Release tags are commonly passed as v0.3.3; keep the binary version consistent.
JINGZHE_BUILD_VERSION="${JINGZHE_BUILD_VERSION#v}"
JINGZHE_OUTPUT_DIR="${JINGZHE_OUTPUT_DIR:-dist}"
JINGZHE_PACKAGE_DIR="${JINGZHE_PACKAGE_DIR:-$JINGZHE_OUTPUT_DIR}"
JINGZHE_UPX_ARGS="${JINGZHE_UPX_ARGS:---best --lzma}"

if [ "${JINGZHE_RELEASE}" = "1" ]; then
  JINGZHE_TARGETS="${JINGZHE_TARGETS:-$RELEASE_TARGETS_DEFAULT}"
else
  JINGZHE_TARGET_OS="${JINGZHE_TARGET_OS:-$(GOSUMDB="$JINGZHE_GOSUMDB" go env GOOS)}"
  JINGZHE_TARGET_ARCH="${JINGZHE_TARGET_ARCH:-$(GOSUMDB="$JINGZHE_GOSUMDB" go env GOARCH)}"
  JINGZHE_TARGETS="${JINGZHE_TARGETS:-${JINGZHE_TARGET_OS}/${JINGZHE_TARGET_ARCH}}"
fi

if [ "${JINGZHE_SKIP_FRONTEND:-0}" = "1" ]; then
  [ -d server/webui/dist ] || die_l "JINGZHE_SKIP_FRONTEND=1 但 server/webui/dist 不存在" "JINGZHE_SKIP_FRONTEND=1 but server/webui/dist does not exist"
else
  command -v npm >/dev/null 2>&1 || die_l "未检测到 npm（前端静态构建需要 Node.js/npm）" "npm not found (Node.js/npm is required for static frontend build)"
  command -v rsync >/dev/null 2>&1 || die_l "未检测到 rsync" "rsync not found"
  info_l "构建前端静态资源" "Building static frontend assets"
  if [ "${JINGZHE_SKIP_NPM_CI:-0}" != "1" ]; then
    (cd web && npm ci)
  fi
  (cd web && npm run build:static)
  info_l "同步前端资源到 server/webui/dist" "Syncing frontend assets to server/webui/dist"
  mkdir -p server/webui/dist
  rsync -a --delete web/out/ server/webui/dist/
fi

compress_binary() {
  binary="$1"
  goos="$2"
  case "$JINGZHE_COMPRESS" in
    0|off|false|none)
      info_l "跳过 UPX：$binary" "Skipping UPX: $binary"
      return 0
      ;;
    auto|required|true|1) ;;
    *) die_l "JINGZHE_COMPRESS 必须是 off、auto 或 required" "JINGZHE_COMPRESS must be off, auto, or required" ;;
  esac

  if ! command -v upx >/dev/null 2>&1; then
    if [ "$JINGZHE_COMPRESS" = "required" ]; then
      die_l "JINGZHE_COMPRESS=required 但未检测到 upx" "JINGZHE_COMPRESS=required but upx was not found"
    fi
    warn_l "未检测到 upx，保留 linker 压缩结果：$binary" "upx not found; keeping linker-stripped binary: $binary"
    return 0
  fi

  before=$(wc -c < "$binary" | tr -d ' ')
  upx_args="$JINGZHE_UPX_ARGS"
  [ "$goos" = "darwin" ] && upx_args="$upx_args --force-macos"
  # shellcheck disable=SC2086
  if ! upx $upx_args -- "$binary"; then
    if [ "$JINGZHE_COMPRESS" = "required" ]; then
      die_l "UPX 压缩失败：$binary" "UPX compression failed: $binary"
    fi
    warn_l "UPX 不支持该目标格式，保留未压缩二进制：$binary" "UPX does not support this target; keeping uncompressed binary: $binary"
    return 0
  fi
  after=$(wc -c < "$binary" | tr -d ' ')
  ok_l "UPX 压缩完成：$binary (${before} -> ${after} bytes)" "UPX compression complete: $binary (${before} -> ${after} bytes)"
}

package_binary() {
  binary="$1"
  goos="$2"
  goarch="$3"
  package_name="jingzhe-${JINGZHE_BUILD_VERSION}-${goos}-${goarch}"
  package_root="${JINGZHE_PACKAGE_DIR}/${package_name}"
  archive="${JINGZHE_PACKAGE_DIR}/${package_name}.zip"

  command -v zip >/dev/null 2>&1 || die_l "打包需要 zip" "zip is required for packaging"
  rm -rf "$package_root" "$archive"
  mkdir -p "$package_root"
  cp "$binary" "$package_root/"
  # 守护启动脚本是正式入口：页面上的一键更新要靠它在进程退出后重新拉起，
  # 直接跑 jingzhe 本体的话更新完就再也起不来了。按目标系统只带对应的那一份。
  if [ "$goos" = "windows" ]; then
    cp start.bat "$package_root/"
  else
    cp start.sh "$package_root/"
    chmod +x "$package_root/start.sh"
  fi
  cp -R skills "$package_root/"
  cp config.example.json "$package_root/"
  if [ -f README.md ]; then cp README.md "$package_root/"; fi
  (cd "$JINGZHE_PACKAGE_DIR" && zip -q -r -9 "$(basename "$archive")" "$(basename "$package_root")")
  rm -rf "$package_root"
  ok_l "Release 压缩包：$archive" "Release archive: $archive"
}

build_target() {
  target="$1"
  case "$target" in
    */*) ;;
    *) die_l "无效目标：$target（必须是 OS/ARCH）" "Invalid target: $target (must be OS/ARCH)" ;;
  esac
  goos="${target%%/*}"
  goarch="${target##*/}"
  case "$goos" in
    linux|darwin|windows) ;;
    *) die_l "不支持的系统：$goos（支持 linux、darwin、windows）" "Unsupported OS: $goos (supported: linux, darwin, windows)" ;;
  esac

  binary_name="jingzhe"
  [ "$goos" = "windows" ] && binary_name="jingzhe.exe"
  if [ -n "${JINGZHE_OUTPUT:-}" ] && [ "$JINGZHE_RELEASE" != "1" ]; then
    output="$JINGZHE_OUTPUT"
  else
    output="${JINGZHE_OUTPUT_DIR}/jingzhe-${goos}-${goarch}/${binary_name}"
  fi
  mkdir -p "$(dirname "$output")"

  info_l "编译 ${goos}/${goarch}，版本 ${JINGZHE_BUILD_VERSION}" "Building ${goos}/${goarch}, version ${JINGZHE_BUILD_VERSION}"
  GOSUMDB="$JINGZHE_GOSUMDB" \
  CGO_ENABLED=0 \
  GOOS="$goos" \
  GOARCH="$goarch" \
  go build \
    -tags embedui \
    -trimpath \
    -ldflags "-s -w -buildid= -X main.version=${JINGZHE_BUILD_VERSION}" \
    -o "$output" \
    ./cmd/jingzhe

  compress_binary "$output" "$goos"
  if command -v file >/dev/null 2>&1; then file "$output"; fi
  if [ "$JINGZHE_PACKAGE" = "1" ]; then package_binary "$output" "$goos" "$goarch"; fi
  ok_l "编译完成：$output" "Build complete: $output"
}

write_checksums() {
  [ "$JINGZHE_PACKAGE" = "1" ] || return 0
  checksum_file="$JINGZHE_PACKAGE_DIR/SHA256SUMS"
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$JINGZHE_PACKAGE_DIR" && for archive in *.zip; do sha256sum "$archive"; done > "$(basename "$checksum_file")")
  elif command -v shasum >/dev/null 2>&1; then
    (cd "$JINGZHE_PACKAGE_DIR" && for archive in *.zip; do shasum -a 256 "$archive"; done > "$(basename "$checksum_file")")
  else
    warn_l "未检测到 sha256sum 或 shasum，跳过 SHA256SUMS" "Neither sha256sum nor shasum found; skipping SHA256SUMS"
    return 0
  fi
  ok_l "校验文件：$checksum_file" "Checksums written: $checksum_file"
}

mkdir -p "$JINGZHE_OUTPUT_DIR"
if [ "$JINGZHE_PACKAGE" = "1" ]; then mkdir -p "$JINGZHE_PACKAGE_DIR"; fi

old_ifs="$IFS"
IFS=','
read -r -a targets <<< "$JINGZHE_TARGETS"
IFS="$old_ifs"
[ "${#targets[@]}" -gt 0 ] || die_l "JINGZHE_TARGETS 不能为空" "JINGZHE_TARGETS cannot be empty"
for target in "${targets[@]}"; do
  target="${target//[[:space:]]/}"
  [ -n "$target" ] || continue
  build_target "$target"
done

if [ "$JINGZHE_PACKAGE" = "1" ]; then
  write_checksums
  info_l "Release 包已生成于：$JINGZHE_PACKAGE_DIR" "Release archives generated in: $JINGZHE_PACKAGE_DIR"
fi
