# Go 快速安裝指南 (Windows)

## 🚀 最簡單的安裝方式

### 1. 手動安裝 (推薦)

1. 訪問 https://golang.org/dl/
2. 下載 `go1.21.x.windows-amd64.msi`
3. 雙擊安裝檔案
4. 按照安裝精靈完成安裝
5. 重新啟動 Kiro IDE

### 2. 驗證安裝

```powershell
# 檢查 Go 版本
go version

# 應該看到類似輸出:
# go version go1.21.x windows/amd64
```

### 3. 安裝開發工具

```powershell
# 複製貼上以下指令，一次執行
go install golang.org/x/tools/cmd/gofmt@latest && go install golang.org/x/tools/cmd/goimports@latest && go install golang.org/x/tools/gopls@latest && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### 4. 測試專案

```powershell
# 安裝專案依賴
go mod download
go mod tidy

# 啟動開發伺服器
go run cmd/api/main.go
```

## ✅ 完成檢查

安裝完成後，確認以下項目：

- [ ] `go version` 顯示版本資訊
- [ ] `go env` 顯示環境設定
- [ ] Kiro IDE 不再顯示 "go command not available" 錯誤
- [ ] 可以執行 `go run cmd/api/main.go`

## 🐛 如果還有問題

1. **重新啟動電腦** - 確保環境變數生效
2. **檢查 PATH** - 確認 `C:\Program Files\Go\bin` 在系統 PATH 中
3. **重新安裝** - 解除安裝後重新安裝 Go

---

_這是最簡單可靠的安裝方式！_
