# 台灣地震歷史數據 3D 視覺化系統

這是一個使用 Go 後端和 React 前端的地震資料視覺化系統，提供 3D 互動式地震資料展示。

## 專案結構

```
earthquake-visualization/
├── cmd/                    # 應用程式入口點
│   └── api/               # API 服務入口
├── internal/              # 內部套件（不對外公開）
│   ├── config/           # 配置管理
│   ├── handlers/         # HTTP 處理器
│   ├── middleware/       # 中介軟體
│   └── server/           # 伺服器設定
├── pkg/                  # 公開套件（可被其他專案使用）
├── scripts/              # 資料庫初始化腳本
├── web/                  # 前端靜態檔案
└── docker-compose.yml    # Docker 開發環境
```

## 快速開始

### 1. 環境設定

複製環境變數範例檔案：
```bash
cp .env.example .env
```

編輯 `.env` 檔案，設定你的資料庫和 API 金鑰。

### 2. 啟動開發環境

使用 Docker 啟動資料庫服務：
```bash
make docker-up
```

安裝 Go 依賴：
```bash
make deps
```

啟動開發伺服器：
```bash
make dev
```

### 3. 測試 API

訪問健康檢查端點：
```bash
curl http://localhost:8080/health
```

## 可用指令

- `make dev` - 啟動開發伺服器
- `make build` - 建構應用程式
- `make test` - 執行測試
- `make docker-up` - 啟動 Docker 服務
- `make docker-down` - 停止 Docker 服務

## API 端點

- `GET /health` - 健康檢查
- `GET /api/v1/earthquakes` - 取得地震列表
- `GET /api/v1/earthquakes/:id` - 取得特定地震詳細資料
- `GET /api/v1/earthquakes/stats` - 取得統計資料
- `GET /ws/realtime` - WebSocket 即時更新

## 開發環境

- Go 1.21+
- PostgreSQL 15+ with PostGIS
- Redis 7+
- Docker & Docker Compose