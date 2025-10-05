# VS Code Go 開發環境設定

## 🎯 必要擴充套件

### 1. Go (by Google)

- **功能**: Go 語言支援、語法高亮、自動完成
- **安裝**: 在擴充套件市場搜尋 "Go"

### 2. 其他推薦擴充套件

- **Go Test Explorer**: 測試執行器
- **Go Outliner**: 程式碼大綱
- **Error Lens**: 即時錯誤顯示

## ⚙️ VS Code 設定

### 工作區設定 (`.vscode/settings.json`)

```json
{
  "[go]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "golang.go",
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    },
    "editor.insertSpaces": false,
    "editor.tabSize": 4
  },
  "go.formatTool": "goimports",
  "go.lintTool": "golangci-lint",
  "go.useLanguageServer": true,
  "go.toolsManagement.autoUpdate": true
}
```

### 設定說明

- **formatOnSave**: 儲存時自動格式化
- **defaultFormatter**: 使用 Go 官方格式化工具
- **organizeImports**: 自動整理 import 語句
- **insertSpaces**: Go 使用 Tab 而非空格
- **tabSize**: Tab 大小設為 4

## 🛠️ Go 工具安裝

### 自動安裝

```bash
# 使用專案提供的腳本
make install-tools
```

### 手動安裝

```bash
# 格式化工具
go install golang.org/x/tools/cmd/gofmt@latest
go install golang.org/x/tools/cmd/goimports@latest

# 語言伺服器
go install golang.org/x/tools/gopls@latest

# 程式碼檢查
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 熱重載
go install github.com/cosmtrek/air@latest
```

## 🔧 常用快捷鍵

| 功能         | 快捷鍵                            | 說明                |
| ------------ | --------------------------------- | ------------------- |
| 格式化文件   | `Shift+Alt+F`                     | 手動格式化當前檔案  |
| 整理 imports | `Ctrl+Shift+P` → "Go: Add Import" | 新增或移除 import   |
| 執行測試     | `Ctrl+F5`                         | 執行當前測試        |
| 建構專案     | `Ctrl+Shift+B`                    | 建構 Go 專案        |
| 跳轉定義     | `F12`                             | 跳轉到函數/變數定義 |
| 查看引用     | `Shift+F12`                       | 查看所有引用位置    |

## 🐛 常見問題

### 1. 自動格式化不工作

**解決方法**:

1. 確認 Go 擴充套件已安裝
2. 執行 `make install-tools` 安裝工具
3. 重新啟動 VS Code
4. 檢查輸出面板的 Go 頻道

### 2. import 語句混亂

**解決方法**:

- 設定 `"go.formatTool": "goimports"`
- 啟用 `"source.organizeImports": true`

### 3. 語法高亮不正確

**解決方法**:

1. 確認檔案副檔名為 `.go`
2. 重新載入視窗: `Ctrl+Shift+P` → "Developer: Reload Window"

### 4. 自動完成不工作

**解決方法**:

1. 確認 `gopls` 已安裝: `go install golang.org/x/tools/gopls@latest`
2. 重新啟動語言伺服器: `Ctrl+Shift+P` → "Go: Restart Language Server"

## 📋 檢查清單

設定完成後，確認以下功能正常:

- [ ] 儲存時自動格式化
- [ ] import 語句自動整理
- [ ] 語法高亮正確
- [ ] 自動完成功能
- [ ] 錯誤提示顯示
- [ ] 跳轉到定義
- [ ] 測試執行

## 🎯 最佳實踐

1. **定期更新工具**: 使用 `go install` 更新到最新版本
2. **使用 goimports**: 比 gofmt 更智能的格式化
3. **啟用 golangci-lint**: 更全面的程式碼檢查
4. **配置 gopls**: 提供更好的語言服務

---

_最後更新: 2025-08-20_
