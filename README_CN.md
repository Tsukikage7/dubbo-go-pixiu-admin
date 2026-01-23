# Pixiu-Admin

[English](README.md) | **中文**

**Pixiu-Admin** 是 [Apache Dubbo Pixiu](https://github.com/apache/dubbo-go-pixiu) 网关的管理平台，通过现代化的 Web 界面和 RESTful API 提供集中化的配置、监控和管理功能。

API 文档请参考 [API_CN.md](API_CN.md)。

## 架构

### 技术栈

| 组件 | 技术 |
|------|------|
| 前端 | React 18 + TypeScript + Vite + Ant Design 5 |
| 后端 | Go 1.25+ + Gin + GORM + Google Wire |
| 配置存储 | etcd 3.5+ |
| 用户存储 | MySQL 8.0+ |
| 认证 | JWT |

### 项目结构

```
dubbo-go-pixiu-admin/
├── cmd/admin/                  # 应用入口
│   ├── main.go                 # 主入口
│   ├── wire.go                 # Wire 依赖注入定义
│   └── wire_gen.go             # Wire 生成的代码
├── configs/                    # 配置文件
├── internal/                   # 内部包
│   ├── app/                    # 应用启动、配置、服务器 & Provider
│   ├── handler/                # HTTP 处理器 & 中间件
│   ├── model/                  # 领域模型
│   ├── pkg/                    # 共享工具 (i18n、错误处理、响应)
│   ├── repository/             # 数据访问层 (etcd + MySQL)
│   └── xds/                    # xDS 协议模型
├── scripts/                    # 脚本
└── web/                        # 前端应用
    ├── src/
    │   ├── api/                # API 客户端 (axios)
    │   ├── components/         # 可复用组件
    │   ├── pages/              # 页面组件
    │   ├── layouts/            # 布局组件
    │   ├── stores/             # 状态管理 (Zustand)
    │   ├── locales/            # 国际化翻译
    │   └── hooks/              # 自定义 React Hooks
    └── vite.config.ts          # Vite 配置
```

## 功能特性

- **网关配置管理**
  - 集群管理（负载均衡、健康检查）
  - 监听器管理（支持 HTTP/HTTPS/Triple/Dubbo/gRPC 多协议）
  - API 资源映射
  - 插件组管理

- **用户管理 (RBAC)**
  - JWT 认证
  - 基于角色的访问控制
  - 细粒度权限管理

- **现代化 UI**
  - Ant Design 响应式设计
  - 深色/浅色主题切换
  - 国际化支持（中文/英文）
  - 向导式配置（表单验证）
  - 双模式编辑（表单 + YAML）

## 快速开始

### 前置要求

- Go 1.25+
- Node.js 20+ 及 pnpm
- Docker & Docker Compose（用于依赖服务）

### 1. 克隆仓库

```bash
git clone https://github.com/apache/dubbo-go-pixiu-admin.git
cd dubbo-go-pixiu-admin
```

### 2. 启动依赖服务

```bash
# 启动 etcd 和 MySQL
make docker-up

# 等待服务就绪
make docker-ps

# 初始化 etcd 示例数据（可选）
make etcd-init
```

### 3. 构建和运行

```bash
# 安装 Go 依赖
go mod download

# 构建并运行（包含 wire 代码生成）
make run

# 或者同时构建前后端
make all
make run
```

### 4. 访问管理界面

浏览器打开：http://localhost:18080

默认账号：
- 用户名：`admin`
- 密码：`admin`

## 开发

### 后端开发（热重载）

```bash
make admin-dev
```

### 前端开发

```bash
make web-dev
```

前端开发服务器运行在 http://localhost:3000，API 请求会代理到后端。

### 运行测试

```bash
make test
```

## 配置

编辑 `configs/admin_config.yaml`：

```yaml
server:
  port: 18080
  xds-port: 18000

mysql:
  host: localhost
  port: 3306
  username: root
  password: 123456
  database: pixiu_admin

etcd:
  endpoints:
    - localhost:2379
  timeout: 5s
  prefix: /pixiu/config

jwt:
  sign-key: your-secret-key-change-in-production
  expire-hours: 24
```

## Makefile 命令

```bash
make help          # 显示所有可用命令
make wire          # 生成 wire 依赖注入代码
make build         # 构建后端二进制文件
make run           # 构建并运行服务
make admin-dev     # 后端热重载开发
make web-dev       # 前端开发服务器
make web-build     # 构建前端生产版本
make test          # 运行测试
make docker-up     # 启动 etcd 和 MySQL
make docker-down   # 停止 Docker 服务
make clean         # 清理构建产物
```

## 与 Pixiu 网关集成

配置 Pixiu 使用 etcd 动态配置：

```yaml
api_meta_config:
  address: "127.0.0.1:2379"
  api_config_path: "/pixiu/config/api"
```

## 开源协议

Apache License 2.0
