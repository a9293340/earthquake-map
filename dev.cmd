@echo off
REM 地震視覺化專案開發指令 (批次檔版本)

if "%1"=="help" goto help
if "%1"=="deps" goto deps
if "%1"=="docker" goto docker
if "%1"=="start" goto start
if "%1"=="test" goto test
if "%1"=="build" goto build
if "%1"=="fmt" goto fmt
if "%1"=="tools" goto tools
if "%1"=="" goto help

:help
echo 🚀 地震視覺化專案開發指令
echo.
echo 可用指令:
echo   dev tools     - 安裝 Go 開發工具
echo   dev deps      - 安裝依賴
echo   dev docker    - 啟動 Docker 服務
echo   dev start     - 啟動開發伺服器
echo   dev test      - 執行測試
echo   dev build     - 建構應用程式
echo   dev fmt       - 格式化程式碼
goto end

:tools
echo 🔧 安裝 Go 開發工具...
go install golang.org/x/tools/cmd/gofmt@latest
go install golang.org/x/tools/cmd/goimports@latest
go install golang.org/x/tools/gopls@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
echo ✅ Go 工具安裝完成!
goto end

:deps
echo 📦 安裝依賴...
go mod download
go mod tidy
echo ✅ 依賴安裝完成!
goto end

:docker
echo 🐳 啟動 Docker 服務...
wsl make docker-up
goto end

:start
echo 🚀 啟動開發伺服器...
go run cmd/api/main.go
goto end

:test
echo 🧪 執行測試...
go test -v ./...
goto end

:build
echo 🔨 建構應用程式...
go build -o bin/api.exe cmd/api/main.go
echo ✅ 建構完成! 執行檔: bin/api.exe
goto end

:fmt
echo 📝 格式化程式碼...
go fmt ./...
goimports -w .
echo ✅ 程式碼格式化完成!
goto end

:end