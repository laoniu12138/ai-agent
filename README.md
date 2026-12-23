# ai-agent

个人 AI Agent 项目：Go 后端 + TypeScript（Vue 3）前端。

## 目录结构

- `backend/` — Go 后端服务
  - `main.go` — 入口，组装并启动服务
  - `config/` — 配置文件目录（`config.example.yaml` 模板，本地 `config.yaml` 不入库）
  - `internal/config/` — 配置加载（viper 读取 `config/config.yaml`）
  - `internal/llm/` — DeepSeek 客户端
  - `internal/session/` — 会话历史存储
  - `internal/server/` — HTTP 路由、对话处理与 NPC 人设
- `frontend/` — Vite + Vue 3 + TypeScript 前端

## 运行

后端（需要 DeepSeek API Key）：

```bash
cd backend
cp config/config.example.yaml config/config.yaml   # 填入 deepseek.api_key（https://platform.deepseek.com/api_keys）
go run .
```

前端：

```bash
cd frontend
npm install
npm run dev
```

## 环境

- Go 1.27+
- Node.js 20+ / npm
