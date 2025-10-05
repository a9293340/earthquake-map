# Kiro IDE Go 開發環境設定

## 🎯 Kiro IDE 中的 Go 支援

Kiro IDE 是一個現代化的開發環境，支援 Go 語言開發。以下是設定步驟：

## 🛠️ 安裝 Go (Windows)

### 自動安裝

```powershell
# 在 PowerShell (管理員) 中執行
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
.\scripts\install-go-windows.ps1
```

### 手動安裝

1. 訪問 https://golang.org/dl/
2. 下載 `go1.21.x.windows-amd64.msi`
3. 執行安裝程式
4. 重新啟動 Kiro IDE

### 驗證安裝

```powershell
# 檢查 Go 版本
go version

# 檢查 Go 環境
go env
```

## ⚙️ Kiro IDE 設定

### Go 語言設定

在 `.kiro/settings/go.json` 中配置：

```json
{
  "go.goroot": "C:\\Program Files\\Go",
  "go.gopath": "C:\\Users\\User\\go",
  "go.formatTool": "goimports",
  "go.lintTool": "golangci-lint",
  "go.useLanguageServer": true,
  "go.formatOnSave": true,
  "go.organizeImportsOnSave": true
}
```

### 編輯器設定

在 Kiro IDE 設定中：

```json
{
  "[go]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "golang.go",
    "editor.insertSpaces": false,
    "editor.tabSize": 4
  }
}
```

## 🔧 開發工具安裝

### 安裝 Go 工具

```powershell
# 使用 Makefile (Windows 版本)
make -f Makefile.windows install-tools

# 或手動安裝
go install golang.org/x/tools/cmd/gofmt@latest
go install golang.org/x/tools/cmd/goimports@latest
go install golang.org/x/tools/gopls@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## 🚀 開發工作流程

### 使用 Windows Makefile

```powershell
# 安裝依賴
make -f Makefile.windows deps

# 啟動開發伺服器
make -f Makefile.windows dev

# 建構應用程式
make -f Makefile.windows build

# 執行測試
make -f Makefile.windows test
```

### 直接使用 Go 指令

```powershell
# 安裝依賴
go mod download
go mod tidy

# 啟動開發伺服器
go run cmd/api/main.go

# 建構應用程式
go build -o bin/api.exe cmd/api/main.go

# 執行測試
go test -v ./...
```

## 🐛 常見問題

### 1. "go" 指令找不到

**症狀**: The "go" command is not available
**解決**:

1. 確認 Go 已安裝在 Windows 中
2. 檢查環境變數 PATH 包含 Go 路徑
3. 重新啟動 Kiro IDE

### 2. 自動格式化不工作

**症狀**: 儲存時不會自動格式化
**解決**:

1. 確認 Go 工具已安裝 (`go install golang.org/x/tools/cmd/goimports@latest`)
2. 檢查 Kiro IDE 的 Go 設定
3. 重新啟動 IDE

### 3. 語法高亮不正確

**症狀**: Go 程式碼沒有語法高亮
**解決**:

1. 確認檔案副檔名為 `.go`
2. 檢查 Kiro IDE 是否支援 Go 語言
3. 重新載入專案

### 4. Docker 整合問題

**症狀**: Docker 指令在 Kiro IDE 中失敗
**解決**:

1. 確認 Docker Desktop 已安裝並運行
2. 在 PowerShell 中測試 `docker version`
3. 使用 Windows 版本的 Makefile

## 📋 檢查清單

設定完成後確認：

- [ ] Go 在 Windows 中已安裝 (`go version`)
- [ ] Go 工具已安裝 (`goimports`, `gopls`)
- [ ] Kiro IDE 可以識別 Go 檔案
- [ ] 自動格式化正常工作
- [ ] 語法高亮正確顯示
- [ ] 自動完成功能正常
- [ ] Docker 服務可以啟動

## 💡 Kiro IDE 特色功能

### 1. 智能程式碼補全

- 自動完成函數名稱
- 參數提示
- 錯誤檢查

### 2. 整合終端

- 內建 PowerShell 終端
- 支援 Go 指令執行
- Docker 整合

### 3. 專案管理

- 檔案樹狀結構
- 快速檔案搜尋
- Git 整合

### 4. 除錯支援

- 斷點設定
- 變數檢視
- 呼叫堆疊

## 🎯 最佳實踐

1. **使用 Windows 原生 Go** - 避免跨系統問題
2. **定期更新工具** - 保持 Go 和工具最新版本
3. **使用 Makefile.windows** - 針對 Windows 優化的指令
4. **善用 Kiro IDE 功能** - 充分利用 IDE 的智能功能

---

_最後更新: 2025-08-20_
