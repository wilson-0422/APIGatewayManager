# API网关管理平台 (APIGatewayManager)

## 项目简介

API网关管理平台是一个功能完整的企业级 API 网关管理后台系统，基于 Go 语言开发，提供路由配置、上游服务管理、流量控制、认证插件、请求日志和 API 密钥管理等核心功能。

## 技术栈

| 层级 | 技术选择 |
|------|---------|
| 后端语言 | Go 1.22 |
| Web 框架 | Gin |
| 数据库 | SQLite (modernc.org/sqlite，纯 Go 实现) |
| 前端框架 | Bootstrap 5.3 (CDN) |
| 模板引擎 | Go html/template |
| 图标库 | Bootstrap Icons |
| 密码加密 | bcrypt |
| 会话管理 | gin-contrib/sessions |

## 功能特性

### 1. 仪表盘
- 系统概览统计：服务数量、路由数量、API密钥数量、插件数量
- 请求统计：总请求数、今日请求数、错误请求数、平均延迟
- 快捷操作入口

### 2. 上游服务管理
- 支持 HTTP/HTTPS/gRPC 协议
- 服务健康检查配置（检查路径、间隔、超时、重试次数）
- 服务启用/禁用切换
- 完整的 CRUD 操作

### 3. 路由配置
- 路由路径与方法绑定
- 上游服务关联
- 路径剥离与 Host 保留配置
- 路由优先级排序
- 支持 GET/POST/PUT/DELETE/PATCH/OPTIONS 等 HTTP 方法

### 4. API 密钥管理
- 自动生成 UUID 格式密钥
- 关联限流规则
- 密钥过期时间配置
- 一键复制密钥功能
- 启用/禁用切换

### 5. 限流规则
- 每秒请求数限制
- 每分钟请求数限制
- 突发容量配置
- 灵活启用/禁用

### 6. 认证插件
- 支持 JWT、API Key、Basic Auth、OAuth2、HMAC、LDAP 等多种认证方式
- JSON 格式配置
- 插件启用/禁用管理

### 7. 请求日志
- 完整的请求/响应日志记录
- 状态码、延迟、客户端 IP 追踪
- 分页浏览
- 日志详情查看（含请求体/响应体）

## 项目结构

```
APIGatewayManager/
├── Dockerfile
└── repo/
    ├── main.go                 # 应用入口
    ├── go.mod                  # Go 模块定义
    ├── config/
    │   └── config.go           # 配置管理
    ├── database/
    │   └── database.go         # 数据库初始化与迁移
    ├── models/
    │   ├── user.go             # 用户模型
    │   ├── service.go          # 上游服务模型
    │   ├── route.go            # 路由模型
    │   ├── api_key.go          # API密钥模型
    │   ├── rate_limit.go       # 限流规则模型
    │   ├── auth_plugin.go      # 认证插件模型
    │   └── request_log.go      # 请求日志模型
    ├── services/
    │   ├── auth_service.go     # 认证服务
    │   ├── service_service.go  # 服务管理
    │   ├── route_service.go    # 路由管理
    │   ├── api_key_service.go  # API密钥管理
    │   ├── rate_limit_service.go # 限流规则管理
    │   ├── plugin_service.go   # 插件管理
    │   └── log_service.go      # 日志管理
    ├── handlers/
    │   ├── auth_handler.go     # 认证处理器
    │   ├── service_handler.go  # 服务处理器
    │   ├── route_handler.go    # 路由处理器
    │   ├── api_key_handler.go  # API密钥处理器
    │   ├── rate_limit_handler.go # 限流处理器
    │   ├── plugin_handler.go   # 插件处理器
    │   ├── log_handler.go      # 日志处理器
    │   └── dashboard_handler.go # 仪表盘处理器
    ├── middleware/
    │   ├── auth.go             # 认证中间件
    │   ├── logger.go           # 日志中间件
    │   └── cors.go             # CORS中间件
    ├── seed/
    │   └── seed.go             # 种子数据
    ├── templates/
    │   ├── login.html          # 登录页面
    │   ├── dashboard.html      # 仪表盘
    │   ├── partials/
    │   │   └── base.html       # 公共模板组件
    │   ├── services/           # 服务管理页面
    │   ├── routes/             # 路由管理页面
    │   ├── api_keys/           # API密钥页面
    │   ├── rate_limits/        # 限流规则页面
    │   ├── plugins/            # 认证插件页面
    │   └── logs/               # 日志页面
    └── static/
        ├── css/
        │   └── style.css       # 自定义样式
        └── js/
            └── main.js         # 前端交互逻辑
```

## 快速开始

### 环境要求

- Go 1.22+
- 无需额外数据库（使用 SQLite 嵌入式数据库）

### 本地运行

```bash
# 进入项目目录
cd repo

# 安装依赖
go mod tidy

# 运行应用
go run main.go
```

应用启动后访问：http://localhost:8080

### 默认账户

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | 管理员 |
| user | user123 | 普通用户 |

### Docker 部署

```bash
# 在 APIGatewayManager 目录下构建镜像
docker build -t apigateway-manager .

# 运行容器
docker run -p 8080:8080 apigateway-manager
```

### 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| SERVER_PORT | 8080 | 服务监听端口 |
| DATABASE_DSN | file:data.db?cache=shared&_journal_mode=WAL | SQLite 数据库连接字符串 |
| SESSION_KEY | apigateway-manager-secret-key-2024 | 会话加密密钥 |
| APP_NAME | API网关管理平台 | 应用名称 |

## 种子数据

系统首次启动时会自动初始化以下种子数据：

- **用户**: admin/admin123, user/user123
- **上游服务**: 用户服务(8081)、订单服务(8082)、商品服务(8083)
- **路由**: 5条示例路由配置
- **限流规则**: 默认限流(100 req/s)、严格限流(10 req/s)
- **认证插件**: JWT认证、API Key认证、Basic认证
- **API密钥**: 开发和测试用密钥
- **请求日志**: 5条示例日志记录

## 许可证

MIT License