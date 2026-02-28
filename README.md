# Lucky Redirect

一个轻量级的动态 URL 重定向服务，基于 Go 编写，零依赖。通过简单的 HTTP 接口动态注册转发规则，并以 302 跳转的方式将请求重定向到目标地址。

## 特性

- **动态规则管理** — 通过 HTTP 接口实时注册/更新转发规则，无需重启服务
- **前缀匹配** — 基于 URL path 前缀进行路由匹配，支持 default 兜底规则
- **路径透传** — 自动将请求路径拼接到目标 URL 后面
- **API Key 鉴权** — 支持通过环境变量配置 API Key，保护所有接口
- **请求日志** — 内置请求/响应日志中间件，方便排查问题
- **零依赖** — 仅使用 Go 标准库，无第三方依赖
- **Docker 支持** — 提供多阶段构建 Dockerfile，镜像体积极小

## 快速开始

### 直接运行

```bash
# 克隆项目
git clone https://github.com/yourname/lucky_redirect.git
cd lucky_redirect

# 编译
go build -o lucky_redirect .

# 运行（可选设置 API Key）
LUCKY_API_KEY=your_secret_key ./lucky_redirect
```

### Docker 运行

```bash
# 构建镜像
docker build -t lucky_redirect .

# 运行容器
docker run -d -p 8080:8080 -e LUCKY_API_KEY=your_secret_key lucky_redirect
```

服务默认监听 `:8080` 端口。

## 环境变量

| 变量名 | 必填 | 说明 |
|---|---|---|
| `LUCKY_API_KEY` | 否 | API 鉴权密钥。未设置时所有接口无需鉴权 |

## API 文档

> 当设置了 `LUCKY_API_KEY` 时，所有接口的请求 URL 中需带上 `?api_key=<your_key>` 参数。

### 1. 注册转发规则

**POST** `/stun-webhook?api_key=<key>`

注册或更新一条转发规则。

**请求体 (JSON)：**

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `prefix` | string | 否 | URL 前缀，为空时使用 `default` 作为 key |
| `redirect_url` | string | 是 | 目标重定向地址 |

**请求示例：**

```bash
curl -X POST "http://localhost:8080/stun-webhook?api_key=your_secret_key" \
  -H "Content-Type: application/json" \
  -d '{"prefix": "myapp", "redirect_url": "https://example.com/api"}'
```

**响应：**

```
success
```

### 2. 请求重定向

**GET** `/{prefix}/path/to/resource?api_key=<key>`

根据 URL 中的前缀匹配转发规则，返回 302 跳转。

**匹配逻辑：**

1. 取 URL path 的第一段作为 `prefix` 查找规则
2. 若 `prefix` 对应的规则存在，去掉 prefix 部分，将剩余路径拼接到 `redirect_url` 后面
3. 若 `prefix` 对应的规则不存在，使用 `default` 规则，并保留完整路径拼接
4. 若 `default` 规则也不存在，返回 `404`

**示例：**

假设已注册规则：`myapp → https://example.com/api`

```bash
curl -v "http://localhost:8080/myapp/v1/users?api_key=your_secret_key"
# => 302 跳转到 https://example.com/api/v1/users
```

### 3. 查看所有规则

**GET** `/rules?api_key=<key>`

返回当前内存中所有已注册的转发规则。

**请求示例：**

```bash
curl "http://localhost:8080/rules?api_key=your_secret_key"
```

**响应示例：**

```json
[
  {
    "key": "myapp",
    "redirect_url": "https://example.com/api",
    "updated_at": "2026-02-28T14:30:00+08:00"
  },
  {
    "key": "default",
    "redirect_url": "https://fallback.example.com",
    "updated_at": "2026-02-28T14:25:00+08:00"
  }
]
```

## 使用场景

**动态开发环境路由** — 将固定域名的请求动态转发到不同的开发/测试环境地址，配合 STUN webhook 自动更新规则，无需手动修改 DNS 或 Nginx 配置。

## 项目结构

```
lucky_redirect/
├── main.go        # 服务主逻辑
├── go.mod         # Go 模块定义
├── Dockerfile     # Docker 多阶段构建
└── README.md      # 项目文档
```

## License

MIT License
