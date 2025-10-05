# WSL2 Go 開發環境設定

## 🎯 為什麼使用 WSL2？

在 Windows 上開發 Go 應用程式時，使用 WSL2 有以下優勢：

1. **一致的環境** - 與 Linux 生產環境相同
2. **更好的效能** - 檔案系統操作更快
3. **原生工具支援** - make, docker, git 等工具原生支援
4. **避免路徑問題** - 不用處理 Windows/Linux 路徑差異

## 🛠️ 設定步驟

### 1. 安裝 WSL2

```powershell
# 在 PowerShell (管理員) 中執行
wsl --install
```

### 2. 安裝 Ubuntu

```powershell
# 安裝 Ubuntu 22.04
wsl --install -d Ubuntu-22.04
```

### 3. 在 WSL2 中安裝 Go

```bash
# 更新套件列表
sudo apt update

# 安裝 Go (可能不是最新版)
sudo apt install golang-go

# 或安裝最新版本
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 驗證安裝
go version
```

### 4. 設定 Go 環境變數

```bash
# 編輯 .bashrc
nano ~/.bashrc

# 加入以下內容
export GOROOT=/usr/local/go
export GOPATH=$HOME/go
export PATH=$PATH:$GOROOT/bin:$GOPATH/bin

# 重新載入
source ~/.bashrc
```

### 5. 安裝 VS Code WSL 擴充套件

1. 在 VS Code 中安裝 "WSL" 擴充套件
2. 重新啟動 VS Code

### 6. 在 WSL2 中開啟專案

```bash
# 方法 1: 從 WSL2 終端開啟
cd /home/username/your-project
code .

# 方法 2: 從 VS Code 開啟
# Ctrl+Shift+P → "WSL: Open Folder in WSL"
```

## 🔧 VS Code WSL 設定

### 確認 WSL 模式

當你在 WSL2 中開啟專案時，VS Code 左下角應該顯示 "WSL: Ubuntu-22.04"

### 安裝 WSL 中的擴充套件

在 WSL 模式下，需要重新安裝擴充套件：

1. Go (by Google)
2. 其他需要的擴充套件

### WSL 專用設定

```json
{
  // WSL 中的 Go 設定
  "[go]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "golang.go",
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  },
  "go.goroot": "/usr/local/go",
  "go.gopath": "/home/username/go"
}
```

## 🚀 開發工作流程

### 1. 啟動開發環境

```bash
# 進入 WSL2
wsl

# 導航到專案目錄
cd /home/username/earthquake-map

# 開啟 VS Code
code .
```

### 2. 日常開發

```bash
# 安裝依賴
make deps

# 啟動 Docker 服務
make docker-up

# 啟動開發伺服器
make dev
```

### 3. 測試和建構

```bash
# 執行測試
make test

# 建構應用程式
make build

# 格式化程式碼
make fmt
```

## 🐛 常見問題

### 1. VS Code 找不到 Go

**症狀**: "The 'go' command is not available"
**解決**: 確認在 WSL 模式下開啟專案，左下角應顯示 "WSL: Ubuntu-22.04"

### 2. 檔案權限問題

**症狀**: 無法寫入檔案或執行腳本
**解決**:

```bash
# 修正檔案權限
chmod +x scripts/*.sh
```

### 3. Docker 無法連接

**症狀**: Docker 指令失敗
**解決**: 確認 Docker Desktop 已啟用 WSL2 整合

### 4. 路徑問題

**症狀**: 找不到檔案或目錄
**解決**: 使用 Linux 路徑格式，避免 Windows 路徑

## 📋 檢查清單

設定完成後確認：

- [ ] WSL2 已安裝並運行
- [ ] Go 在 WSL2 中正常工作 (`go version`)
- [ ] VS Code WSL 擴充套件已安裝
- [ ] 專案在 WSL 模式下開啟
- [ ] Go 擴充套件在 WSL 中已安裝
- [ ] 自動格式化正常工作
- [ ] Docker 服務可以啟動
- [ ] Make 指令正常執行

## 💡 最佳實踐

1. **統一使用 WSL2** - 所有開發工作都在 WSL2 中進行
2. **檔案存放位置** - 專案檔案放在 WSL2 檔案系統中 (`/home/username/`)
3. **避免跨系統操作** - 不要在 Windows 和 WSL2 之間頻繁切換
4. **使用 WSL2 終端** - 在 VS Code 中使用 WSL2 終端

---

_最後更新: 2025-08-20_
