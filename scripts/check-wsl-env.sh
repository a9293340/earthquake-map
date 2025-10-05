#!/bin/bash

# WSL2 Go 開發環境檢查腳本

echo "🔍 檢查 WSL2 Go 開發環境..."

# 檢查當前路徑
echo "📍 當前路徑: $(pwd)"

# 檢查 Go 安裝
if command -v go &> /dev/null; then
    echo "✅ Go 已安裝: $(go version)"
    echo "📁 GOROOT: $(go env GOROOT)"
    echo "📁 GOPATH: $(go env GOPATH)"
else
    echo "❌ Go 未安裝在 WSL2 中"
    echo "💡 安裝 Go:"
    echo "   sudo apt update"
    echo "   sudo apt install golang-go"
fi

# 檢查 Go 工具
echo ""
echo "🔧 檢查 Go 工具:"

tools=("gofmt" "goimports" "gopls" "golangci-lint")
for tool in "${tools[@]}"; do
    if command -v $tool &> /dev/null; then
        echo "✅ $tool: $(which $tool)"
    else
        echo "❌ $tool 未安裝"
        case $tool in
            "goimports")
                echo "   安裝: go install golang.org/x/tools/cmd/goimports@latest"
                ;;
            "gopls")
                echo "   安裝: go install golang.org/x/tools/gopls@latest"
                ;;
            "golangci-lint")
                echo "   安裝: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
                ;;
        esac
    fi
done

# 檢查專案檔案
echo ""
echo "📋 檢查專案檔案:"
if [ -f "go.mod" ]; then
    echo "✅ go.mod 存在"
    echo "   模組: $(head -1 go.mod)"
else
    echo "❌ go.mod 不存在"
fi

if [ -f "go.sum" ]; then
    echo "✅ go.sum 存在"
else
    echo "⚠️  go.sum 不存在 (執行 go mod download 生成)"
fi

# 檢查專案結構
echo ""
echo "📁 專案結構:"
for dir in "cmd" "internal" "pkg" "docs"; do
    if [ -d "$dir" ]; then
        echo "✅ $dir/ 目錄存在"
    else
        echo "❌ $dir/ 目錄不存在"
    fi
done

# 檢查 Docker
echo ""
echo "🐳 檢查 Docker:"
if command -v docker &> /dev/null; then
    echo "✅ Docker 已安裝: $(docker --version)"
    if docker ps &> /dev/null; then
        echo "✅ Docker 服務正常運行"
    else
        echo "⚠️  Docker 服務未運行或權限不足"
    fi
else
    echo "❌ Docker 未安裝"
fi

# 檢查 Make
echo ""
echo "🔨 檢查 Make:"
if command -v make &> /dev/null; then
    echo "✅ Make 已安裝: $(make --version | head -1)"
else
    echo "❌ Make 未安裝"
    echo "   安裝: sudo apt install make"
fi

echo ""
echo "🎯 環境檢查完成!"