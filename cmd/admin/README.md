# Admin 模块权限管理系统

## 系统架构

### 权限模型
本系统采用基于角色的访问控制（Role-Based Access Control, RBAC）架构，包含以下核心组件：

1. **角色（Role）**
   - 每个角色具有唯一的编码和名称
   - 支持系统预定义角色和自定义角色
   - 系统预置角色：
     - `ROLE_ADMIN`：系统管理员，拥有全部权限
     - `ROLE_USER`：普通用户，具有基础权限

2. **权限（Permission）**
   - 权限以字符串形式表示，如 `user:create`、`user:delete`
   - 可精细化控制不同操作的访问权限
   - 权限可动态绑定到不同角色

3. **用户角色关联（RoleUser）**
   - 管理用户与角色的多对多关系
   - 支持用户拥有多个角色
   - 继承角色对应的所有权限

### 权限检查机制

#### 中间件 `PermissionMiddleware`
- 拦截所有需要权限验证的路由
- 检查用户是否:
  1. 是超级管理员（绕过权限检查）
  2. 具有特定权限
- 返回状态码：
  - 401：未认证
  - 403：无权限

## 使用示例

### 创建角色
```go
role := models.Role{
    Name:        "系统管理员",
    Code:        "ROLE_ADMIN",
    Description: "拥有系统全部权限",
    IsSystem:    true,
}
```

### 添加权限
```go
permission := models.Permission{
    Code:        "user:create",
    Name:        "创建用户",
    Description: "允许创建新用户",
}
```

### 权限检查
```go
middleware.PermissionMiddleware("user:create")
```

## 安全特性
- 权限继承机制
- 细粒度访问控制
- 动态权限管理
- 安全的中间件拦截

## 扩展性
系统设计支持:
- 动态添加新角色
- 灵活配置权限
- 平滑扩展访问控制逻辑

## 测试
- 单元测试覆盖权限中间件
- 角色和权限创建逻辑测试
- 模拟不同权限场景

## 注意事项
1. 谨慎分配高权限角色
2. 定期审计用户权限
3. 遵循最小权限原则
