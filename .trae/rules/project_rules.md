# 项目规则（与根目录 AGENTS.md 保持同步）

在本仓库进行任何改动前，请先阅读并遵循以下规范。

## 项目概览

- 前后端分离 monorepo：`backend/`（Go）+ `frontend/`（Vue 3 + TypeScript）+ `log/`（改动日志）
- 后端是 AI 聊天 NPC 服务：Go 调用 DeepSeek，提供 `POST /api/chat` 接口

## 后端（Go）规范

- `backend/main.go` 只负责依赖组装和启动，不放业务函数；新逻辑放到 `backend/internal/<模块>/` 的对应 package
- 模块职责固定：
  - `internal/config` — 配置加载（viper 读取 `config/config.yaml`）
  - `internal/llm` — DeepSeek 客户端与 `Message` 类型
  - `internal/session` — 会话历史存储
  - `internal/server` — HTTP 路由、对话处理；NPC 人设写在 `persona.go`
- 依赖方向保持单向：`main → server → llm / session → config`，禁止循环依赖
- 新增模块就新建 `internal/<模块>/` 目录，一个目录一个 package
- 配置只从 `backend/config/config.yaml` 读取（viper），`config.example.yaml` 入库、`config.yaml` 被 gitignore
- 新增配置项时同步更新：`config.example.yaml`、`config.go` 里的默认值和 `README.md`
- 敏感信息（API Key 等）不写入代码、日志和提交
- 注释用中文；新增第三方依赖写入 `go.mod` 并执行 `go mod tidy`
- 改动后执行检查：`cd backend && go vet ./... && go build ./...`

## 前端（Vue 3 + TS）规范

- 组件使用 `<script setup lang="ts">`，类型写清楚
- 所有后端请求走相对路径 `/api/...`（开发环境由 `vite.config.ts` 代理到 `http://localhost:8080`）
- 不硬编码后端地址与端口
- 样式使用 `src/style.css` 的 CSS 变量，保证浅色/深色模式下可读
- 改动后执行检查：`cd frontend && npm run build`

## 接口约定

- `POST /api/chat`
  - 请求：`{ "sessionId": string, "message": string }`
  - 响应：`{ "reply": string }`
  - 参数错误返回 400，上游 LLM 失败返回 502

## 提交与日志

- Commit 格式：`feat: ...` / `fix: ...` / `docs: ...` / `chore: ...`（英文短句）
- 每次功能改动在 `log/YYYY-MM-DD.md` 记录改动日志
- 未经用户明确要求，不要自动执行 `git commit` / `git push`

## 安全

- 不提交任何密钥、Token、`.env`、本地 `config.yaml`
- 不把用户对话内容、密钥写入日志
