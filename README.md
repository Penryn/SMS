# SMS

学生管理系统单体仓库，包含前端 Vue 应用和后端 Go 服务。

## 目录结构

```text
.
├── frontend/  # 原 Penryn/SMS，Vue 3 + TypeScript + Vite
└── backend/   # 原 Penryn/SMS-Go，Go + go-zero 后端服务
```

## 前端

```bash
cd frontend
npm install
npm run dev
```

## 后端

```bash
cd backend
go mod download
go run studentmanagement.go -f etc/studentmanagement.yaml
```

后端默认监听 `0.0.0.0:8888`。数据库连接配置在 `backend/etc/studentmanagement.yaml`。
