# shorterner

一个基于 Go + go-zero 实现的短链接跳转项目，包含后端服务与一套 Vue 3 前端页面。项目支持短链生成、短链解析跳转、用户注册登录、个人信息管理、用户短链列表查看，以及基于 Redis 的限流、黑名单和 Bloom Filter 优化能力。

## 项目特性

- 基于 MySQL 自增主键实现短链发号，并通过 Base62 编码生成短码
- 对长链接做 `md5` 去重，避免重复生成短链
- 使用 Redis Bloom Filter 过滤大量无效短码请求，减少数据库穿透
- 使用 Redis + go-zero `PeriodLimit` 做登录、短链访问等接口限流
- 基于 JWT 做用户鉴权，并通过 Redis 黑名单实现 Token 可撤销
- 提供用户信息查询、更新和历史短链列表能力
- 暴露 Prometheus 指标接口，便于接入监控系统
- 内置 Vue 3 前端页面，方便本地联调和演示

## 技术栈

### 后端

- Go
- go-zero
- MySQL
- Redis
- JWT
- bcrypt
- validator
- Prometheus

### 前端

- Vue 3
- Vite
- TypeScript
- Vue Router
- Axios

## 核心亮点

短链生成链路基于 MySQL 自增主键实现稳定发号，并结合 Base62 编码生成可读性更好的短码，既保证短码唯一性，也降低了直接暴露连续 ID 带来的可枚举风险。

短链解析链路在数据库查询之前引入 Bloom Filter 做存在性预判，再结合 Redis 保护高频访问路径，能够有效减少无效短链请求对 MySQL 的冲击，提升系统在高并发访问下的稳定性。

用户登录态采用 JWT 维护，登录成功后签发带有 `userId`、`username`、`jti`、`exp` 等声明的 Token，并通过 Redis 黑名单记录已登出 Token 的 `jti`，实现服务端可撤销的会话控制能力。

在注册、登录和短链跳转等高风险入口加入 IP 维度限流，针对恶意扫描、撞库和异常频率请求做防护，提升系统安全性和抗压能力。

目标长链接在生成短链前会进行基础安全校验，包括协议、端口、主机名和内网地址过滤，同时通过 `HEAD` 请求检查目标地址可用性，降低短链服务被用于 SSRF 的风险。

## 目录结构

```text
shorterner/
├─ etc/                         # 后端配置
├─ internal/
│  ├─ config/                  # 配置结构体
│  ├─ handler/                 # HTTP 路由与处理器
│  ├─ logic/                   # 业务逻辑层
│  ├─ middleware/              # 中间件
│  ├─ model/                   # 数据模型
│  ├─ sql/                     # 建表 SQL
│  ├─ svc/                     # 服务上下文
│  ├─ types/                   # API 请求/响应结构
│  └─ utils/                   # JWT、Base62、客户端 IP、安全检测等工具
├─ web/                        # Vue 3 前端工程
├─ shorterner.api              # goctl API 定义
├─ shorterner.go               # 后端启动入口
├─ go.mod
└─ README.md
```

## 功能说明

### 公开接口

- 用户注册
- 用户登录
- 短链解析查询
- 短链跳转

### 鉴权接口

- 生成短链
- 获取当前用户信息
- 获取当前用户短链列表
- 更新当前用户信息
- 用户登出

## 接口清单

| 方法 | 路径 | 说明 | 是否需要登录 |
| --- | --- | --- | --- |
| `POST` | `/register` | 用户注册 | 否 |
| `POST` | `/login` | 用户登录 | 否 |
| `GET` | `/showurl/:shorturl` | 查询短链对应长链 | 否 |
| `GET` | `/:shorturl` | 访问短链并跳转 | 否 |
| `POST` | `/convert` | 生成短链 | 是 |
| `GET` | `/user/info` | 获取用户信息 | 是 |
| `GET` | `/user/url` | 获取用户短链列表 | 是 |
| `POST` | `/user/update` | 更新用户信息 | 是 |
| `GET` | `/logout` | 用户登出 | 是 |

## 运行环境

- Go 1.25+
- MySQL 8+
- Redis 6+
- Node.js 20+
- npm 10+

## 后端启动

### 1. 初始化数据库

项目内提供了建表 SQL，位于：

- `internal/sql/user.sql`
- `internal/sql/urlmap.sql`
- `internal/sql/sequence.sql`

你可以根据自己的数据库环境执行这些 SQL 脚本完成初始化。

### 2. 配置后端

编辑配置文件：

```text
etc/shorterner-api.yaml
```

当前主要配置项包括：

- 服务监听地址与端口
- Prometheus 指标端口
- MySQL DSN
- Redis 地址与密码
- JWT 密钥与过期时间

示例配置如下：

```yaml
Name: shorterner-api
Host: 127.0.0.1
Port: 8888

Prometheus:
  Host: 0.0.0.0
  Port: 9091
  Path: /metrics

DSN: "test:123456@tcp(127.0.0.1:3306)/dbtest?charset=utf8mb4&parseTime=True&loc=Local"
CacheRedis:
  - Host: 127.0.0.1:6379
    Type: node
    Pass: "123456"

Auth:
  AccessSecret: "change-me-to-a-long-random-secret"
  AccessExpire: 1800
```

### 3. 启动后端服务

```bash
go run shorterner.go -f etc/shorterner-api.yaml
```

默认启动后访问：

- API 服务 `http://127.0.0.1:8888`
- 指标地址 `http://127.0.0.1:9091/metrics`

## 前端启动

前端工程位于 `web/` 目录，基于 Vue 3 + Vite 实现，已经对接当前后端接口。

### 1. 安装依赖

```bash
cd web
npm install
```

### 2. 启动开发环境

```bash
npm run dev
```

默认开发端口为 `5173`。前端通过 Vite 代理将 `/api/*` 请求转发到后端 `http://127.0.0.1:8888`，避免本地开发时的跨域问题。

### 3. 打包前端

```bash
npm run build
```

打包结果输出在：

```text
web/dist/
```

## 前端页面说明

- 登录页
- 注册页
- 短链生成控制台
- 短链解析查询页
- 用户信息页
- 用户短链列表展示

## 鉴权说明

登录成功后，后端返回 JWT Token。受保护接口需要在请求头中携带：

```http
Authorization: Bearer <token>
```

登出时，后端会将当前 Token 的 `jti` 写入 Redis 黑名单，在 Token 未过期之前继续拦截该 Token 的访问请求。

## 短链生成原理

1. 对输入长链接做基础校验与可用性检测
2. 计算长链接 `md5`
3. 若数据库中已存在对应 `md5`，直接返回已有短链
4. 若不存在，则向 `sequence` 表申请新的自增 ID
5. 将 ID 通过 Base62 编码生成短码
6. 将 `shorturl -> longurl` 映射写入数据库
7. 将短码写入 Bloom Filter

## 风控与性能优化

- 登录接口按 `IP + 用户名` 维度限流
- 登录失败单独统计频率，防止撞库
- 短链访问按 IP 维度限流
- 对频繁访问不存在短链的 IP 做临时封禁
- 使用 Bloom Filter 预判短链存在性，降低数据库无效查询
- 使用 Redis 保存黑名单 Token 和部分风控状态

## 监控与可观测性

项目已启用 Prometheus 指标暴露能力，可以直接被 Prometheus 抓取，再通过 Grafana 做可视化展示。适合监控接口请求量、错误率、延迟和服务运行状态。

## 示例请求

### 注册

```bash
curl -X POST http://127.0.0.1:8888/register \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"alice\",\"password\":\"123456\",\"email\":\"alice@example.com\"}"
```

### 登录

```bash
curl -X POST http://127.0.0.1:8888/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"alice\",\"password\":\"123456\"}"
```

### 生成短链

```bash
curl -X POST http://127.0.0.1:8888/convert \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d "{\"longurl\":\"https://example.com\"}"
```

### 查询短链对应长链

```bash
curl http://127.0.0.1:8888/showurl/abc123
```

## 后续可优化方向

- 增加短链有效期和过期回收能力
- 增加自定义短码能力
- 增加访问统计、地域分析和 UV/PV 统计
- 增加后台管理系统与运营端报表
- 增加 Docker / docker-compose 部署方案
- 完善单元测试与集成测试

## 说明

本项目适合作为 Go 后端、短链系统设计、Redis 缓存优化、JWT 鉴权和 go-zero 工程实践的学习与展示项目。

