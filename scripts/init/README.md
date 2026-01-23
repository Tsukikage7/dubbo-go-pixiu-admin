# 初始化脚本说明

本目录包含 Pixiu Admin 的初始化脚本。

## MySQL 初始化

### 文件
- `mysql-init.sql` - MySQL 数据库初始化脚本

### 功能
自动在 MySQL 中创建：
- 数据库表结构（用户、角色、权限等）
- 默认管理员账号：
  - 用户名：`admin`
  - 密码：`admin`
- 默认角色：
  - Admin（管理员）- 拥有全部权限
  - Developer（开发者）- 拥有除用户管理外的所有权限
  - Viewer（查看者）- 仅有只读权限
- 默认权限集合（clusters、listeners、resources、methods、plugins、users 的 CRUD 权限）

### 使用方式

#### 通过 Docker Compose（推荐）
脚本会在 MySQL 容器首次启动时自动执行：
```bash
make docker-up
```

#### 手动执行
```bash
mysql -h localhost -u root -p123456 < scripts/init/mysql-init.sql
```

## etcd 初始化

### 文件
- `etcd-init.sh` - etcd 测试数据初始化脚本

### 功能
向 etcd 中导入测试数据：
- 5 个 Cluster 配置（user-service、order-service、product-service、dns-service、eds-service）
- 2 个 Listener 配置（http-listener、grpc-listener）
- 3 个 Resource 配置（用户、订单、产品 API）
- 5 个 Method 配置（GET/POST 用户、GET/POST 订单、GET 产品）
- 4 个 Route 配置（用户路由、订单路由、产品路由、默认路由）
- 3 个 Plugin Group 配置（auth-plugins、monitoring-plugins、security-plugins）
- ID 计数器初始化

### 使用方式

#### 使用 Makefile（推荐）
```bash
# 先启动 etcd
make docker-up

# 初始化测试数据
make etcd-init
```

#### 手动执行
```bash
# 默认连接 localhost:2379
./scripts/init/etcd-init.sh

# 自定义 etcd 地址
ETCD_ENDPOINTS=192.168.1.100:2379 ./scripts/init/etcd-init.sh
```

#### 验证数据
```bash
# 查看所有配置
etcdctl --endpoints=localhost:2379 get "/pixiu/config/" --prefix

# 查看特定类型
etcdctl --endpoints=localhost:2379 get "/pixiu/config/clusters/" --prefix
```

## 完整部署流程

```bash
# 1. 启动依赖服务（会自动初始化 MySQL）
make docker-up

# 2. 等待服务就绪（约 10-20 秒）
make docker-ps

# 3. 初始化 etcd 测试数据
make etcd-init

# 4. 构建并运行 admin 服务
make run

# 5. 访问管理界面
# 打开浏览器访问 http://localhost:18080
# 使用默认账号登录：admin / admin
```

## 注意事项

1. **MySQL 初始化**：
   - 脚本使用 `ON DUPLICATE KEY UPDATE` 确保可以安全地重复执行
   - 默认密码已经过 SHA256 加密
   - 生产环境请务必修改默认密码和 JWT secret

2. **etcd 初始化**：
   - 脚本会覆盖已存在的配置
   - 如需保留现有数据，请先备份
   - 测试数据仅用于开发和测试环境

3. **数据清理**：
   ```bash
   # 停止并删除所有数据（包括数据库）
   make docker-down
   docker-compose down -v
   ```
