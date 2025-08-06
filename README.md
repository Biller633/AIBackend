# Go 多应用 API 项目

## 项目结构

- `cmd/admin/` 后台管理服务，包含所有 admin 相关逻辑
- `cmd/user/` 用户端服务，包含所有 user 相关逻辑
- `models.go` 公共数据结构定义

## 主要功能
- JWT 鉴权
- 自动数据迁移（GORM）
- 用户注册/登录接口
- 用户信息与后台用户列表接口

## 启动方式

### 启动后台管理服务
```
go run ./cmd/admin
```

### 启动用户端服务
```
go run ./cmd/user
```

## 依赖
- Gin
- GORM
- SQLite
- JWT

## 目录简要
```
cmd/
  admin/
    main.go
  user/
    main.go
models.go
```

## 说明
- 所有数据结构定义在 models.go
- 各自业务逻辑已全部合并到对应应用入口
- 支持 JWT 鉴权和自动迁移
