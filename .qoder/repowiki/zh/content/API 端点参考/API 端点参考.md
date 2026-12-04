# API 端点参考

<cite>
**本文引用的文件**   
- [main.go](file://main.go)
- [auth.go](file://auth.go)
- [rooms.go](file://rooms.go)
- [admin.go](file://admin.go)
- [rooms_test.go](file://rooms_test.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [端点详解](#端点详解)
6. [依赖关系分析](#依赖关系分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)

## 简介
本参考文档给出江关对弈后端 REST API 的完整端点说明，涵盖认证、房间管理、用户管理以及跨域与缓存策略。所有请求/响应均以 JSON 形式传输（`application/json; charset=utf-8`），错误统一通过 `requestError` 包装器以 HTTP 状态码加 `{ "error": "..." }` 的结构返回。

## 项目结构
路由在 HTTP 服务器中集中注册，公共前缀 `/api/` 会附加 `no-store` 缓存控制，并对 POST 强制要求 `Content-Type: application/json`；`GET /` 返回内嵌的 `web/index.html` 且带 `no-cache`；`/assets/*` 由嵌入的文件系统提供静态资源；安全头部在根处理器上统一设置；跨域保护使用 `http.CrossOriginProtection`。

```mermaid
graph TB
    Client["客户端"] --> Server["HTTP 服务器<br/>监听 :28647"]
    Server --> Root["根处理器<br/>安全头 + no-store"]
    Root --> Routes["路由 mux"]
    Routes --> GetIndex["GET /<br/>内嵌 index.html"]
    Routes --> Assets["GET /assets/*<br/>FileServerFS"]
    Routes --> Healthz["GET /healthz"]
    subgraph "受鉴权保护"
      Session["GET /api/session"]
      Register["POST /api/register"]
      Login["POST /api/login"]
      Logout["POST /api/logout"]
      Settings["POST /api/settings"]
      RoomRead["GET /api/room"]
      RoomCreate["POST /api/room"]
      RoomJoin["POST /api/room/join"]
      RoomAction["POST /api/room/action"]
    end
    Root --> Routes
    Routes --> AdminGet["GET /api/admin/users"]
    Routes --> AdminDelete["DELETE /api/admin/users/{id}"]
    Routes --> AdminPwd["POST /api/admin/users/{id}/password"]
    Server --> DB[("SQLite")]
```

**图表来源**
- [main.go:209-273](file://main.go#L209-L273)

## 核心组件
- **server**：持有数据库连接、Cookie 加密标志、并发认证槽位、`*http.CrossOriginProtection` 对象与管理员名单 `adminNames`。
- **requestError**：通用错误封装，携带 HTTP status 与 message，被统一中间件转换为 `{ "error": ... }`。
- **user / sessionCookie**：会话 Cookie 名称为 `jiangguan_session`，默认有效期 7 天，HttpOnly，SameSite=Lax，可按配置启用 Secure。
- **requireUser / requireAdmin**：鉴权中间件；`requireUser` 基于 `signedInUser` 检查会话，未登录时返回 401；`requireAdmin` 额外调用 `isAdmin`，非管理员返回 403。
- **isAdmin / adminTargetID / adminDeleteUser / adminResetPassword**：后台管理鉴权与目标用户解析；删除密码重置分别实现用户数据与会话清理。
- **readJSON / writeJSON**：强制未知字段拒绝（防止注入）与统一的 JSON 编码。

**章节来源**
- [main.go:34-41](file://main.go#L34-L41)
- [main.go:209-273](file://main.go#L209-L273)
- [auth.go:28-37](file://auth.go#L28-L37)
- [auth.go:200-207](file://auth.go#L200-L207)
- [auth.go:189-206](file://auth.go#L189-L206)
- [admin.go:38-60](file://admin.go#L38-L60)
- [admin.go:62-92](file://admin.go#L62-L92)
- [admin.go:94-136](file://admin.go#L94-L136)
- [admin.go:138-176](file://admin.go#L138-L176)

## 架构总览

```mermaid
sequenceDiagram
    participant C as "客户端"
    participant R as "根处理器"
    participant M as "路由 mux"
    participant H as "具体 Handler"
    participant D as "SQLite"

    C->>R: "请求"
    R->>R: "设置安全头 / no-store"
    R->>M: "分发至路径"
    M->>H: "调用处理函数"
    H->>D: "读取/写入数据"
    D-->>H: "结果"
    H-->>C: "JSON 响应 或 requestError"
```

**图表来源**
- [main.go:209-273](file://main.go#L209-L273)

## 端点详解

### 通用约定
- Content-Type：`application/json; charset=utf-8`
- 失败响应体：`{ "error": "消息" }`，HTTP 状态码依语义而定。
- 全局错误映射：非公开 `requestError` 异常被转为 500 + `服务器暂不可用，请重试`；上下文取消不记录日志；其余异常打印到日志。
- 跨域保护：请求到达路由前先经过 `http.CrossOriginProtection`，来源不在 `TRUSTED_ORIGIN` 白名单时由保护层直接拒绝。

**章节来源**
- [main.go:246-273](file://main.go#L246-L273)
- [main.go:209-273](file://main.go#L209-L273)

---

### GET /
- **方法**：GET
- **URL 模式**：`/`
- **认证要求**：无需
- **行为**：返回内嵌 `web/index.html`，并设置 `Cache-Control: no-cache`。
- **成功响应**：HTML 文本，状态 200。

**章节来源**
- [main.go:210-213](file://main.go#L210-L213)

---

### GET /assets/*
- **方法**：GET
- **URL 模式**：`/assets/<文件>`
- **认证要求**：无需
- **行为**：通过嵌入文件系统提供的 `FileServerFS` 服务，用于加载前端静态资源（JS/CSS/图片等）。
- **成功响应**：对应文件的二进制内容。

**章节来源**
- [main.go:214-218](file://main.go#L214-L218)

---

### GET /healthz
- **方法**：GET
- **URL 模式**：`/healthz`
- **认证要求**：无需
- **请求体**：无
- **成功响应**：`{ "ok": true }`，状态 200。
- **错误码**：当数据库 Ping 失败时返回 503 + `{"error":"数据库暂不可用"}`。

**章节来源**
- [main.go:218-226](file://main.go#L218-L226)

---

### GET /api/session
- **方法**：GET
- **URL 模式**：`/api/session`
- **认证要求**：需已登录（通过 Cookie `jiangguan_session`），否则 401。
- **请求体**：无
- **成功响应**：
  - 已登录：`{ "user": { "name": "...", "aiDelayMs": ..., "isAdmin": bool }, "roles": [...], "cards": [...] }`
  - 未登录：`{ "user": null, "roles": [...], "cards": [...] }`
- **错误码**：内部异常 → 500 + `服务器暂不可用，请重试`。

**章节来源**
- [main.go:227](file://main.go#L227)
- [auth.go:189-206](file://auth.go#L189-L206)

---

### POST /api/register
- **方法**：POST
- **URL 模式**：`/api/register`
- **认证要求**：无需
- **请求体 Schema**：
  ```json
  {
    "name": "<字符串，长度 2–20，只包含汉字、字母、数字、下划线或短横线>",
    "password": "<字符串，长度 8–64>"
  }
  ```
- **成功响应**：`{ "user": { "name": "...", "aiDelayMs": <int>, "isAdmin": bool } }`，状态 201；Cookie `jiangguan_session` 已设置（HttpOnly、SameSite=Lax，按 TLS 配置决定是否 Secure）。
- **错误码**：
  - 400：用户名格式或密码长度不合法，或请求 JSON 解析失败。
  - 409：用户名已被使用。
  - 429：认证通道占用满，请求较多，请稍后重试。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:228](file://main.go#L228)
- [auth.go:38-152](file://auth.go#L38-L152)

---

### POST /api/login
- **方法**：POST
- **URL 模式**：`/api/login`
- **认证要求**：无需
- **请求体 Schema**：同 `/api/register`。
- **成功响应**：`{ "user": {...} }`，状态 200；刷新会话 Cookie，并清除过期会话与旧 token。
- **错误码**：
  - 400：参数非法。
  - 401：用户名或密码有误。
  - 409：用户名重复（注册分支走同一接口逻辑）。
  - 429：请求过多。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:229](file://main.go#L229)
- [auth.go:38-152](file://auth.go#L38-L152)

---

### POST /api/logout
- **方法**：POST
- **URL 模式**：`/api/logout`
- **认证要求**：无需（服务端依据 Cookie 清理）。
- **请求体**：无
- **成功响应**：空响应体，状态 204；Cookie `jiangguan_session` 被置为失效。
- **错误码**：内部数据库错误 → 500。

**章节来源**
- [main.go:230](file://main.go#L230)
- [auth.go:154-174](file://auth.go#L154-L174)

---

### POST /api/settings
- **方法**：POST
- **URL 模式**：`/api/settings`
- **认证要求**：需已登录（`requireUser`）。
- **请求体 Schema**：
  ```json
  {
    "aiDelayMs": <整数，取值 1200–4000，步长必须为 200>
  }
  ```
- **成功响应**：`{ "user": { "name": "...", "aiDelayMs": <新值>, "isAdmin": bool } }`，状态 200。
- **错误码**：
  - 401：请先登录。
  - 400：电脑行动间隔须为 1.2 至 4.0 秒，每档 0.2 秒。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:231](file://main.go#L231)
- [auth.go:176-187](file://auth.go#L176-L187)

---

### GET /api/room
- **方法**：GET
- **URL 模式**：`/api/room`
- **认证要求**：需已登录（`requireUser`）。
- **请求体**：无
- **成功响应**：
  - 未在房间：`{ "room": null }`，状态 200。
  - 已在房间：`{ "room": <roomView> }`，状态 200。
- **ETag 与 If-None-Match 缓存短路**：
  - 响应头包含 ETag，形如 `"代码-版本号-座位号"`。
  - 若请求头 `If-None-Match` 与当前 ETag 完全相同，服务端直接返回 304 Not Modified 且无响应体。
  - 这允许浏览器或代理在未变化的场景下短路重传，减少网络与数据库开销。
- **错误码**：
  - 401：请先登录。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:232](file://main.go#L232)
- [rooms.go:84-107](file://rooms.go#L84-L107)

---

### POST /api/room
- **方法**：POST
- **URL 模式**：`/api/room`
- **认证要求**：需已登录（`requireUser`）。
- **请求体 Schema**：
  ```json
  {
    "mode": "<可选，'friend'|'solo'|'team'>，留空等价于普通朋友局>"
  }
  ```
- **成功响应**：
  - 新建成功：`{ "room": <roomView> }`，状态 201，生成 6 位随机房间号（仅使用 2–9/A–H/J–Z）。
  - 已经在同房间：直接返回当前房间视图，状态 200。
  - solo：房间直接进入“选将”阶段，对手席位自动设为电脑。
  - team：记录 2v2 初始化日志，等待好友加入或添加电脑。
- **错误码**：
  - 400：未知的对战模式。
  - 401：请先登录。
  - 409：生成唯一房间号冲突。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:233](file://main.go#L233)
- [rooms.go:109-175](file://rooms.go#L109-L175)

---

### POST /api/room/join
- **方法**：POST
- **URL 模式**：`/api/room/join`
- **认证要求**：需已登录（`requireUser`）。
- **请求体 Schema**：
  ```json
  {
    "code": "<字符串，严格 6 位，范围 '23456789ABCDEFGHJKLMNPQRSTUVWXYZ'>"
  }
  ```
- **成功响应**：`{ "room": <roomView> }`，状态 200。
- **错误码**：
  - 400：请输入 6 位房间号。
  - 401：请先登录。
  - 404：这个房间不存在，请核对房间号。
  - 409：该房间已满或已结束；或在不同房间时尝试 join 另一个房间。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:234](file://main.go#L234)
- [rooms.go:177-217](file://rooms.go#L177-L217)

---

### POST /api/room/action
- **方法**：POST
- **URL 模式**：`/api/room/action`
- **认证要求**：需已登录（`requireUser`）。
- **请求体 Schema**（move 结构，常用字段）：
  ```json
  {
    "Code": "<string>",
    "Revision": <int>,
    "Action": "<string>",   // play | use | skill | advance-ai | leave | choose | surrender | end-game | add-ai | remove-ai
    "InputType": "<string>" // 可选，配合 skill/play/use 选择输入类型
  }
  ```
- **行为摘要**：
  - `advance-ai`：推进 AI 行动。AI 尚未轮到时返回最新牌局；首次触发的玩家执行 `stepAI(botSeat)`，其他并发请求同步状态。
  - `leave`：离开房间。进行中的对战不允许立即退出；若是房主且非决赛阶段或单人局，则删除房间；否则释放座位，“选将”阶段回退为等待状态，其他阶段标记 Closed。
  - `end-game`：彻底删除房间，清空房间表项。
  - 其他动作（play/use/skill/choose/surrender 等）经 `game.apply(seat, action)` 应用后，必要时触发 `chooseAI()` 与 `save`。
- **成功响应**：`{ "room": <roomView> }` 或 `{} `（end-game 时）。
- **错误码**：
  - 400：请求 JSON 解析失败。
  - 401：请先登录。
  - 404：你已不在这个房间。
  - 409：牌局已更新，请在同步后重试；进行中的对战不能直接退出；单人或 Closed 房间退出条件不满足等。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:235](file://main.go#L235)
- [rooms.go:219-319](file://rooms.go#L219-L319)

---

### GET /api/admin/users
- **方法**：GET
- **URL 模式**：`/api/admin/users`
- **认证要求**：需已登录且具有后台管理权限（管理员可由 `ADMIN_NAMES` 环境变量与 `admins` 表共同决定，由 `isAdmin` 判定）。
- **请求体**：无
- **成功响应**：`{ "users": [{ "id": <int64>, "name": "...", "roomCode": "<6 位|空>", "sessions": <int>, "isSelf": <bool> }] }`，状态 200。其中 `sessions` 为当前有效会话数，`isSelf` 指示该条目是否为当前登录账号。
- **错误码**：
  - 401：请先登录。
  - 403：没有后台管理权限。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:236](file://main.go#L236)
- [admin.go:62-92](file://admin.go#L62-L92)
- [admin.go:38-60](file://admin.go#L38-L60)

---

### DELETE /api/admin/users/{id}
- **方法**：DELETE
- **URL 模式**：`/api/admin/users/{id}`
- **认证要求**：需已登录且具有后台管理权限。
- **路径参数**：`id` — 正整数，通过 `PathValue("id")` 解析；非正整数或不合法时返回 400 `用户编号无效`。
- **成功响应**：空响应体，状态 204；在同一事务中先删除该用户所在房间（连带其他玩家的席位），再删除用户本身。
- **错误码**：
  - 400：用户编号无效。
  - 401：请先登录。
  - 403：没有后台管理权限。
  - 409：当前登录账号不可自删。
  - 404：用户不存在。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:237](file://main.go#L237)
- [admin.go:94-136](file://admin.go#L94-L136)

---

### POST /api/admin/users/{id}/password
- **方法**：POST
- **URL 模式**：`/api/admin/users/{id}/password`
- **认证要求**：需已登录且具有后台管理权限。
- **路径参数**：`id` — 正整数。
- **请求体 Schema**：
  ```json
  {
    "password": "<字符串，长度 8–64 个 UTF-8 字符>"
  }
  ```
- **成功响应**：`{ "ok": true }`，状态 200。密码以 pbkdf2(keyLen=32, sha256.New, salt=16 字节, iter=600_000) 计算后覆盖 `salt`/`password_hash`；随后在事务中清除该用户的全部会话，迫使其重新登录。
- **错误码**：
  - 400：密码需为 8–64 个字符；用户编号无效；请求 JSON 解析失败。
  - 401：请先登录。
  - 403：没有后台管理权限。
  - 404：用户不存在。
  - 500：服务器暂不可用，请重试。

**章节来源**
- [main.go:238](file://main.go#L238)
- [admin.go:138-176](file://admin.go#L138-L176)

## 依赖关系分析

```mermaid
graph LR
    Auth["auth.go<br/>signIn/signOut/saveSettings/session"] --> Server["main.go<br/>server.routes()"]
    Rooms["rooms.go<br/>currentRoom/createRoom/joinRoom/roomAction"] --> Server
    Admin["admin.go<br/>adminUsers/adminDeleteUser/adminResetPassword"] --> Server
    Server --> DB[("SQLite<br/>users/user_settings/sessions/rooms/room_seats/admins")]
    Protect["CrossOriginProtection"] --> Server
```

**图表来源**
- [main.go:209-273](file://main.go#L209-L273)

## 性能考量
- 读写 SQLite 进程内最大连接数为 1，避免多协程竞争写锁导致死锁。
- 认证通道内置容量为 4 的缓冲通道，超限时返回 429 缓解压力。
- `GET /api/room` 使用 ETag/If-None-Match 实现缓存短路，降低高频轮询带来的数据库访问。
- 流式 JSON 读取使用 `MaxBytesReader(8192)` 限制单请求体大小，并通过 `DisallowUnknownFields` 防御多余字段。
- HTTP 服务器设置了读/写/空闲超时，避免慢客户端占用连接。

**章节来源**
- [main.go:151-165](file://main.go#L151-L165)
- [main.go:118](file://main.go#L118)
- [main.go:246-273](file://main.go#L246-L273)
- [rooms.go:84-107](file://rooms.go#L84-L107)

## 故障排查指南
- 无法读取任何 API：检查是否未登录或 Cookie 缺失（`jiangguan_session`）；注意所有 `/api/` 响应均为 `Cache-Control: no-store`，调试时可临时关闭缓存。
- 429 TooManyRequests：登录/注册频率过高，请稍后重试。
- 409 Conflict：用户名已被使用、房间已满/已结束、修订版本冲突，或尝试删除当前登录账号。
- 404 Not Found：房间不存在、用户不存在、或角色不在该房间。
- 400 Bad Request：参数校验失败（房间号必须是 6 位、AI 延迟必须在 1.2–4.0s 且步长为 0.2s、密码长度 8–64、用户编号无效等）。
- 401/403：请先登录或缺少后台管理权限，可通过 `isAdmin` 与管理员白名单排查。
- 500 Internal Server Error：统一由 `serve` 中间件转换，查看服务器日志中的原始错误以便定位。

**章节来源**
- [main.go:246-273](file://main.go#L246-L273)
- [auth.go:57-65](file://auth.go#L57-L65)
- [auth.go:176-187](file://auth.go#L176-L187)
- [rooms.go:109-175](file://rooms.go#L109-L175)
- [admin.go:94-176](file://admin.go#L94-L176)

## 结论
本 API 围绕会话认证、房间生命周期、游戏动作与后台用户管理四条主线展开。错误处理采用统一的 `requestError` 机制，保证客户端能以稳定格式消费异常；缓存与安全方面，通过 ETag 短路、`no-store`、安全的 Cookie 属性、`no-sniff`、Referrer-Policy 与 CSP 等多层防护提升健壮性与安全性；后台用户管理新增 `isSelf` 标识、明确的事务化删除（含房间及同房间席位）以及基于 PBKDF2-SHA256 的重置密码流程；跨域由 `TRUSTED_ORIGIN` + `http.CrossOriginProtection` 驱动，未列入白名单的来源会被直接拒绝。