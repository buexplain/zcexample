# zcexample

[github.com/buexplain/zckg](https://github.com/buexplain/zckg) 框架的示例项目：一个「实时仪表盘」迷你应用，用一个页面演示 zckg 的全部能力——重点是 http 模块的四种服务形态：**API 接口、Server-Sent Events、WebSocket、HTTP/2 服务端推送**。

## 能力总览

| 演示内容 | 入口 | 用到的框架能力 |
|---|---|---|
| 配置管理 | `config/`、`.env` | zcconfig：`.env` 通道 + 配置树 + 泛型读取 |
| 数据库访问 | `app/dao/`、`app/controllers/user.go` | zcdb：连接池、Builder 查询构造器、方言 DDL、分页 |
| 模型生成 | `go run . gen:model` | zcmodel：从表结构生成 Entity/DO 代码 |
| API 接口 | `/users` CRUD、`/doc` | zchttp：路由、参数绑定与校验、中间件、统一响应、OpenAPI 生成 |
| 路由形态 | `/assets/{file}`、`/greet/{name?}`、`/proxy/{path...}` | zchttp：静态段 > `{name}` 必选参数 > `{name...}` 通配尾段的三级匹配；`{name?}` 可选参数省略分支 |
| Server-Sent Events | `/sse` | zchttp：`ResponseWriterFromContext` + `http.Flusher` 流式响应 |
| WebSocket | `/ws` | zchttp：`ResponseWriterFromContext` + `http.Hijacker` 协议升级 |
| HTTP/2 服务端推送 | `/`（仅 TLS 监听） | zchttp：`ResponseWriterFromContext` + `http.Pusher` |
| 优雅退出 | Ctrl+C | zcquit：全局可取消上下文 + 分级清理 handler |

## 快速开始

```bash
go run . http
```

启动后：

- `http://127.0.0.1:8080/` —— 明文监听（HTTP/1.1），演示仪表盘入口；API / SSE / WebSocket（`ws://`）均可直接使用；
- `https://127.0.0.1:8443/` —— TLS 监听（HTTP/2），请求首页时服务器会主动推送页面依赖的 `/assets/app.css` 与 `/assets/app.js`；
- 首次启动自动生成自签证书（`certs/`）与 sqlite 数据文件（`runtime/`），无需任何外部依赖；
- 浏览器访问 8443 需信任自签证书（首次访问点「高级 → 继续前往」即可；也可用 `mkcert` 生成受信任证书后通过 `APP_TLS_CERT`/`APP_TLS_KEY` 指定）。

## 四个演示场景与验收命令

### 1. API 接口

users CRUD + 参数绑定与校验 + 路由形态 + 自动生成的 OpenAPI 文档：

```bash
curl http://127.0.0.1:8080/doc                                  # OpenAPI 文档
curl "http://127.0.0.1:8080/users?page=1&size=2"                # 列表（query 绑定 + 默认值 + 分页）
curl http://127.0.0.1:8080/users/1                              # 详情（路径参数）
curl http://127.0.0.1:8080/users/99999                          # 404
curl -X POST http://127.0.0.1:8080/users \
     -H "Content-Type: application/json" \
     -d '{"name":"张三","email":"zs@example.com","age":25}'     # 创建
curl -X POST http://127.0.0.1:8080/users \
     -H "Content-Type: application/json" -d '{"name":""}'       # 400：nonzero 校验
curl -X POST http://127.0.0.1:8080/users \
     -H "Content-Type: application/json" \
     -d '{"name":"张三","email":"zs@example.com","age":-1}'     # 400：自定义业务校验
curl -X PUT http://127.0.0.1:8080/users/1 \
     -H "Content-Type: application/json" -d '{"age":26}'        # 部分更新（指针字段）
curl -X DELETE http://127.0.0.1:8080/users/1                    # 删除

# 文件上传（multipart 绑定 + 业务校验）
echo "zckg 文件上传演示" > runtime/demo.txt
cp runtime/demo.txt runtime/demo.exe
curl -F "file=@runtime/demo.txt" -F "description=测试文件" \
     http://127.0.0.1:8080/upload                               # 成功：返回文件名/大小/SHA-256
curl -F "file=@runtime/demo.exe" http://127.0.0.1:8080/upload   # 400：扩展名白名单校验
curl -F "description=没有文件" http://127.0.0.1:8080/upload     # 400：文件必传校验
```

文件上传演示 `*multipart.FileHeader` 结构体字段绑定（`api/upload.go`）：文件必传、10MB 大小上限、扩展名白名单均为结构体 `Validate()` 业务校验；上传内容落盘到 `runtime/uploads/` 并返回 SHA-256。注：请求体上限由引擎 `MaxBodyBytes` 控制（默认 32MB）。

路由形态演示静态段与三类参数段的匹配（`routes/api.go`、`api/routing.go`；仪表盘「API 接口」面板提供对应输入框与按钮）：

```bash
curl http://127.0.0.1:8080/assets/app.css     # 必选参数 {file}：仅匹配单段
curl http://127.0.0.1:8080/greet              # 可选参数 {name?} 省略：回退 default → Hello, guest
curl http://127.0.0.1:8080/greet/张三         # 可选参数 {name?} 命中：Hello, 张三
curl http://127.0.0.1:8080/proxy/a/b/c.txt    # 通配尾段 {path...}：捕获 a/b/c.txt，segments=[a,b,c.txt]
curl http://127.0.0.1:8080/proxy              # 通配尾段零段命中：path 为空
```

`{name}` 必选参数只匹配单段（不跨 `/`）；`{name?}` 省略时保留结构体 `default` 值；`{name...}` 捕获剩余全部路径、允许含 `/` 且可零段命中（零段时保留零值）。`{name?}` 与 `{name...}` 必须位于路径末尾，参数名需与 `Req` 字段绑定名一致，否则注册时 panic。生成的 OpenAPI 中 `{name?}`/`{name...}` 统一输出为 `in: path, required: false`。

### 2. Server-Sent Events

```bash
curl -N http://127.0.0.1:8080/sse
```

每 1 秒收到一条 `clock` 事件（服务器时钟），每 5 秒一条 `notice` 事件（框架知识小贴士）。客户端断开连接后服务端自动结束事件流；浏览器里的 `EventSource` 断开后会自动重连。

### 3. WebSocket

```bash
wscat -c ws://127.0.0.1:8080/ws     # 或打开仪表盘页面的聊天室区块
```

发送任意消息会收到服务端回显（带消息编号与服务器时间）；多个客户端（多开浏览器标签）互相可见加入/离开广播；服务器每 10 秒主动向所有在线客户端广播服务器时间与在线人数。

### 4. HTTP/2 服务端推送

```bash
# 服务端日志：请求 https://127.0.0.1:8443/ 时打印 http2 pushed 记录
nghttp -nv https://127.0.0.1:8443/              # 观察 PUSH_PROMISE 帧
go run . push:client                            # 帧级客户端：打印服务器推送的资源列表
```

```text
已连接 127.0.0.1:8443，协商协议 h2
收到 PUSH_PROMISE：关联流 1，承诺流 2，:path = /assets/app.css
收到 PUSH_PROMISE：关联流 4，承诺流 4，:path = /assets/app.js
```

明文 8080 监听上没有 HTTP/2，同一 handler 自动降级为普通响应（资源由浏览器正常拉取）——降级本身也是演示点。

> **重要说明**：Chrome 106+ 等现代浏览器已移除对 HTTP/2 服务端推送的支持，浏览器 DevTools 中看不到推送效果。因此推送的验收以 `nghttp`、`push:client` 子命令与服务端日志为准；`push:client` 用 `http2.Framer` 在帧层面手写最小 HTTP/2 客户端，因为现代 `golang.org/x/net` 的 `http2.Transport` 客户端会主动发送 `SETTINGS_ENABLE_PUSH=0`（不再接收推送）。

## 项目结构

```
├── main.go                    # CLI 入口
├── config/                    # zcconfig 配置注册（app / database / loadEnv）
├── routes/api.go              # 路由注册（页面、API、路由形态、SSE、WS、文档）
├── api/                       # 请求/响应结构体（绑定与校验标签、OpenAPI 元信息）
├── app/
│   ├── commands/
│   │   ├── cHttp/             # http 子命令：双监听器 + 自签证书 + 优雅退出
│   │   ├── cGenModel/         # gen:model 子命令：模型生成
│   │   └── cPushClient/       # push:client 子命令：帧级 HTTP/2 推送验证客户端
│   ├── controllers/           # 各路由的 handler
│   ├── dao/                   # 数据库初始化与演示数据
│   ├── middleware/            # 中间件（请求日志）
│   ├── models/                # zcmodel 生成的实体代码
│   └── ws/                    # WebSocket 连接中心（注册/广播/关闭）
├── web/                       # go:embed 嵌入的仪表盘前端
├── .env.example               # 环境变量示例
```

## 模型生成

修改数据库表结构后重新生成模型（`--table` 指定表名，省略则生成全部表）：

```bash
go run . gen:model --table users
```

生成的 `app/models/users.go` 包含：

- `UsersEntity`：值字段结构体，用于查询读取；
- `UsersDO`：`any` 字段结构体，用于写入——nil 字段在 INSERT/UPDATE 时自动跳过，天然支持部分更新。

## 其他说明

- **数据库**：默认 sqlite（纯 Go 驱动，开箱即用）；切换 MySQL/PostgreSQL 只需改 `.env` 中 `DB_DRIVER`/`DB_DIALECT` 及连接参数（`.env.example` 中有示例）。
- **优雅退出**：Ctrl+C（Windows）/ SIGTERM（Linux）后按顺序停止两个 HTTP 监听、关闭全部 WebSocket 连接与数据库连接池。Windows 下请通过 Ctrl+C 触发（`taskkill` 不带 `/F` 无法终止控制台进程）。
- **响应约定**：统一 JSON 结构 `{"code":0,"data":...,"message":"success"}`；错误时 `code` 为 HTTP 状态码；handler 内直接写入的响应（SSE/WS/文件/页面）自动跳过 JSON 编码。
