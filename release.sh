#!/bin/bash

# 发布脚本 - 在 Linux 上执行
# 用法: ./release.sh v1.0.0 "发布说明"

set -e

VERSION=$1
NOTES=$2
REPO="your-username/go-file-search-tool"  # 修改为你的仓库

if [ -z "$VERSION" ]; then
    echo "用法: ./release.sh <版本号> <发布说明>"
    echo "示例: ./release.sh v1.0.0 '首个正式版本'"
    exit 1
fi

# 检查 gh CLI 是否登录
if ! gh auth status &>/dev/null; then
    echo "请先登录 GitHub: gh auth login"
    exit 1
fi

# 清理旧构建
rm -f file-search-*

echo "编译 Linux 版本..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o file-search-linux-amd64 main.go

echo "编译 Windows 版本..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o file-search-windows-amd64.exe main.go

echo "编译 macOS 版本..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o file-search-darwin-amd64 main.go
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o file-search-darwin-arm64 main.go

echo "创建 Release..."
gh release create $VERSION \
    --title "File Search Tool $VERSION" \
    --notes "${NOTES:-新版本发布}" \
    ./file-search-linux-amd64 \
    ./file-search-windows-amd64.exe \
    ./file-search-darwin-amd64 \
    ./file-search-darwin-arm64

# 清理构建文件
rm -f file-search-*

echo "完成！"