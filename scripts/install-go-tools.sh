#!/bin/bash

# Go 開發工具安裝腳本

echo "🚀 安裝 Go 開發工具..."

# 格式化工具
echo "📝 安裝格式化工具..."
go install golang.org/x/tools/cmd/gofmt@latest
go install golang.org/x/tools/cmd/goimports@latest

# 語言伺服器
echo "🔧 安裝語言伺服器..."
go install golang.org/x/tools/gopls@latest

# 程式碼檢查工具
echo "🔍 安裝程式碼檢查工具..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 測試工具
echo "🧪 安裝測試工具..."
go install github.com/onsi/ginkgo/v2/ginkgo@latest
go install github.com/onsi/gomega/...@latest

# 熱重載工具
echo "🔥 安裝熱重載工具..."
go install github.com/cosmtrek/air@latest

# 依賴管理工具
echo "📦 安裝依賴管理工具..."
go install github.com/golang/mock/mockgen@latest

echo "✅ Go 開發工具安裝完成！"
echo ""
echo "請重新啟動 VS Code 以確保所有工具正常工作。"