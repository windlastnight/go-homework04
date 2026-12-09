# Go 博客 API

使用 Go、Gin 和 GORM 实现的简单博客 REST API，包含用户认证、文章和评论管理。API 使用 JWT 保护需要登录的操作，默认使用 SQLite 保存数据。

## 功能

- 用户注册、登录和个人资料更新
- JWT 身份认证
- 文章创建、列表、详情、修改和删除
- 创建和查询文章评论
- 统一 JSON 响应、CORS 和健康检查
- SQLite 自动建表
- 集成测试覆盖所有已注册接口

## 项目结构

```text
.
├── app/
│   └── router.go             # HTTP 路由及依赖组装
├── config/
│   └── config.go             # YAML 配置加载
├── handlers/                 # HTTP 请求处理
├── middleware/               # JWT、CORS 等中间件
├── models/                   # GORM 模型和请求/响应结构
├── services/                 # 业务逻辑
├── test/
│   └── integration/
│       └── api_test.go       # API 集成测试
├── utils/                    # JWT、统一响应和错误处理
├── config.example.yaml       # 配置模板
├── main.go
└── go.mod
```

## 环境要求

- Go 1.23 或更高版本
- SQLite 所需的 CGO/C 编译环境（项目使用 `gorm.io/driver/sqlite`）

## 配置与启动

1. 在项目根目录复制配置模板为 `config.yaml`：

   ```powershell
   Copy-Item config.example.yaml config.yaml
   ```

   macOS/Linux 可使用 `cp config.example.yaml config.yaml`。

2. 编辑 `config.yaml`，设置服务地址和 JWT 密钥。必须将示例密钥替换为自己的非空密钥，程序不会接受模板中的默认密钥：

   ```yaml
   server:
     port: "8080"
     host: "0.0.0.0"
     mode: "debug"

   jwt:
     secret: "replace-with-a-long-random-secret"
   ```

3. 下载依赖并启动：

   ```bash
   go mod download
   go run .
   ```

服务启动后可通过 `http://localhost:8080` 访问。首次启动时，GORM 会在项目根目录创建 `blog_sqlite.db` 并自动迁移用户、文章和评论表。

> 当前程序连接的是根目录下的 SQLite 文件；配置模板中的 `database` 部分尚未被程序用于数据库连接。

## 运行测试

运行所有测试（包括 API 集成测试）：

```bash
go test ./...
```

只运行集成测试：

```bash
go test -v ./test/integration
```

集成测试使用临时 SQLite 数据库和 `app.NewRouter` 创建的生产路由，不需要启动服务，也不会修改开发用的 `blog_sqlite.db`。

## API

除健康检查外，API 路径以 `/api/v1` 开头；所有接口均返回统一 JSON 格式。标记为“需要认证”的接口使用：

```http
Authorization: Bearer <JWT>
```

| 方法 | 路径 | 说明 | 认证 |
| --- | --- | --- | --- |
| GET | `/health` | 健康检查 | 否 |
| POST | `/api/v1/users/register` | 注册用户 | 否 |
| POST | `/api/v1/users/login` | 登录并获取 JWT | 否 |
| GET | `/api/v1/users/me` | 获取当前用户资料 | 是 |
| PUT | `/api/v1/users/me` | 更新当前用户邮箱 | 是 |
| POST | `/api/v1/posts/create` | 创建文章 | 是 |
| GET | `/api/v1/posts/list?page=1&size=20` | 分页获取文章列表 | 否 |
| GET | `/api/v1/posts/:post_id` | 获取文章详情 | 否 |
| PUT | `/api/v1/posts` | 修改文章 | 是 |
| DELETE | `/api/v1/posts/:post_id` | 删除文章及其评论（仅作者） | 是 |
| POST | `/api/v1/comments/create` | 创建文章评论 | 是 |
| GET | `/api/v1/comments/:post_id` | 获取文章评论列表 | 否 |

### 请求字段

- 注册：`username`（3–20 个字符）、`email`、`password`（至少 6 个字符）。
- 登录：`username`、`password`。
- 更新资料：`email`。
- 创建文章：`title`（1–50 个字符）、`content`。
- 修改文章：`post_id`、`title`、`content`。
- 创建评论：`post_id`、`content`。
- 文章列表：`page` 和 `size` 都必须是数字；页码小于 1 时按第 1 页处理，大小不在 1–100 时使用默认值 20。

### 示例请求

以下示例使用 Bash/Git Bash 的换行语法。先注册并登录，然后将登录响应中的 `data.token` 用作后续请求的 Token。

注册：

```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'
```

登录：

```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

使用 Token 操作用户资料并创建文章：

```bash
TOKEN="<登录返回的 JWT>"

curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"

curl -X PUT http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"new@example.com"}'

curl -X POST http://localhost:8080/api/v1/posts/create \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Go 学习笔记","content":"文章内容"}'
```

查询列表和详情、更新文章、创建和查询评论、删除文章：

```bash
curl "http://localhost:8080/api/v1/posts/list?page=1&size=20"

curl http://localhost:8080/api/v1/posts/1

curl -X PUT http://localhost:8080/api/v1/posts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"post_id":1,"title":"更新后的标题","content":"更新后的内容"}'

curl -X POST http://localhost:8080/api/v1/comments/create \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"post_id":1,"content":"写得很好！"}'

curl http://localhost:8080/api/v1/comments/1

curl -X DELETE http://localhost:8080/api/v1/posts/1 \
  -H "Authorization: Bearer $TOKEN"
```

Windows PowerShell 用户可将 `curl` 替换为 `curl.exe`，并按 PowerShell 语法调整多行命令。

## 响应格式

成功响应示例：

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "status": "ok"
  }
}
```

错误响应包含 `code`、`message` 和 `error` 字段。常见 HTTP 状态码包括：

- `400`：请求参数格式错误
- `401`：未认证、Token 无效或登录凭证错误
- `403`：无权删除他人的文章
- `410`：尝试修改他人的文章
- `404`：文章或用户不存在
- `409`：用户名或邮箱重复
- `422`：请求字段校验失败

## 技术栈

- Go 1.23
- Gin 1.10
- GORM 1.30、SQLite
- JWT v5
- bcrypt 密码哈希
