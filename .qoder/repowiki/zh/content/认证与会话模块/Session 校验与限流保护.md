# Session 校验与限流保护

<cite>
**本文档引用的文件**
- [auth.go](file://auth.go)
- [main.go](file://main.go)
</cite>

## 目录
1. [引言](#引言)
2. [项目结构相关范围](#项目结构相关范围)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与风险](#性能与风险)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：错误返回路径说明](#附录错误返回路径说明)

## 引言

本文聚焦本项目的会话校验与登录鉴权通道限流机制。重点包括：

- `signedInUser` 作为获取当前登录用户的唯一入口，如何避免重复解析 Cookie 和拼接 SQL。
- `signedInUser` 的三态返回值约定：数据库错误、无会话、已登录用户。
- 基于 `DELETE FROM sessions WHERE expires_at <= now` 的懒惰式过期清理。
- 通过 `authSlots channel` 实现进程内并发上限，并将过多请求拒绝为 `429 TooManyRequests`。
- `server.authSlots` 在 `main.go` 中的构造注入位置。
- 容量为 `4` 的设计取舍、压测建议与常见问题定位方法。

## 项目结构相关范围

鉴权与会话逻辑集中在 `auth.go`；服务结构体定义、HTTP 路由装配以及 `authSlots` 初始化集中在 `main.go`。二者共同实现从 HTTP 接口到数据库的完整鉴权链路。

```mermaid
graph TB
    Client["客户端"] --> Routes["HTTP 路由层<br/>GET /api/session<br/>POST /api/register<br/>POST /api/login<br/>POST /api/logout<br/>POST /api/settings 等"]
    Routes --> SignIn["signIn(register bool)"]
    Routes --> SignOut["signOut()"]
    Routes --> SessionHandler["session()"]
    Routes --> RequireUser["requireUser(handler)"]
    SignIn --> SignedIn["signedInUser()"]
    SignOut --> DB["SQLite 会话表"]
    SessionHandler --> SignedIn
    RequireUser --> SignedIn
    SignedIn --> DB
```

**图表来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [auth.go:167-205](file://auth.go#L167-L205)
- [main.go:125-195](file://main.go#L125-L195)

**章节来源**
- [auth.go:1-207](file://auth.go#L1-L207)
- [main.go:1-253](file://main.go#L1-L253)

## 核心组件

### signedInUser：身份获取的唯一入口

`signedInUser(r *http.Request) (*user, error)` 承担以下职责：

- 读取 `jiangguan_session` Cookie；缺失时视为未登录。
- 对 Cookie value 做 SHA-256 哈希，并查询 `sessions` 表。
- 同时校验 `token_hash` 与 `expires_at > now`。
- 根据结果返回三种语义：

| 返回情况 | 含义 | 典型调用方处理方式 |
|---|---|---|
| `err` 非 nil | 数据库查询异常 | 交给 `serve` 包装，记录日志后返回内部错误 |
| `*user == nil && err == nil` | 无有效会话 | `requireUser` 返回 401 未登录 |
| `*user != nil && err == nil` | 已登录且会话有效 | 返回可继续处理的账户对象 |

该设计让所有需要身份的接口不必自行解析 Cookie、拼哈希、写过期条件；它们只关心上述三态结果。这减少了重复代码，也避免不同接口对会话有效性判断不一致的风险。

```mermaid
flowchart TD
    Start["进入 signedInUser"] --> ReadCookie["读取 jiangguan_session Cookie"]
    ReadCookie --> CookieValid{"Cookie 是否存在"}
    CookieValid -->|不存在| NoSession["返回 nil, nil"]
    CookieValid -->|存在| Hash["计算 token_hash"]
    Hash --> Query["查询 sessions 并 JOIN users<br/>校验 expires_at"]
    Query --> DBError{"是否为 sql.ErrNoRows"}
    DBError -->|是| NoSession
    DBError -->|否| OtherErr{"是否其他数据库错误"}
    OtherErr -->|是| ReturnErr["返回 *user=nil, err"]
    OtherErr -->|否| BuildUser["组装 user 并填充管理员标记"]
    BuildUser --> ReturnUser["返回 &result, nil"]
```

**图表来源**
- [auth.go:167-191](file://auth.go#L167-L191)

**章节来源**
- [auth.go:167-191](file://auth.go#L167-L191)
- [auth.go:193-205](file://auth.go#L193-L205)
- [main.go:125-195](file://main.go#L125-L195)

### signIn：登录注册统一入口与 authSlots 限流

`signIn(register bool)` 返回一个 HTTP handler，它同时处理注册与登录：

- 解析 JSON 并校验用户名与密码长度。
- **在进入任何数据库操作之前**，通过 `select` 尝试写入 `s.authSlots`：

  - 成功则用 `defer` 在函数退出时归还信道槽位。
  - 失败则直接返回 `429 TooManyRequests`。

这意味着同一时刻只有最多 4 个认证流程可以进入数据库阶段。超过限制的请求不会等待，也不会参与 pbkdf2 或 SQLite 事务。

随后流程包括：

1. 注册时生成随机 salt；登录时读取既有用户及哈希。
2. 执行 pbkdf2 密钥派生。
3. 登录失败或未找到用户时返回 401。
4. 开启事务。
5. **删除过期的 session 行**，即 `DELETE FROM sessions WHERE expires_at <= now`。这是一种懒清理，只在有人登录时才执行。
6. 如果 Cookie 中已有旧 token，先删除对应 session。
7. 插入新 session，提交事务，设置 Cookie。
8. 根据是否为注册，返回 200 或 201。

```mermaid
flowchart TD
    Req["接收登录或注册请求"] --> Parse["解析 JSON 并校验输入"]
    Parse --> InputOK{"输入是否合法"}
    InputOK -->|否| BadReq["返回 400"]
    InputOK -->|是| AcquireSlot["select 取 authSlots 槽位"]
    AcquireSlot --> SlotOK{"是否拿到槽位"}
    SlotOK -->|否| TooMany["返回 429 TooManyRequests"]
    SlotOK -->|是| AuthInput["准备用户输入与盐值"]
    AuthInput --> KeyDerive["pbkdf2 密钥派生"]
    KeyDerive --> Verify{"登录模式且账号或密码无效"}
    Verify -->|是| Unauthorized["返回 401"]
    Verify -->|否| TxBegin["开始事务"]
    TxBegin --> ExpireDelete["删除过期会话记录"]
    ExpireDelete --> OldTokenDelete["如有旧 Cookie 则删除旧会话"]
    OldTokenDelete --> InsertSession["插入新 token_hash 会话"]
    InsertSession --> Commit["提交事务并设置 Cookie"]
    Commit --> Success["返回 200 或 201"]
```

**图表来源**
- [auth.go:35-165](file://auth.go#L35-L165)

**章节来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:156-190](file://main.go#L156-L190)

### signOut 与 session 接口

- `signOut` 使用 Cookie 中的 token 计算哈希，然后删除对应 `sessions` 行，再将 Cookie 清空。
- `session` 走 `signedInUser`，把已登录用户与全局 roles、cards 一起返回。

这两个接口都不经过 `authSlots` 限流。这是后续可扩展点之一。

**章节来源**
- [auth.go:167-186](file://auth.go#L167-L186)
- [auth.go:193-205](file://auth.go#L193-L205)

### requireUser：显式区分三态的调用方

`requireUser(handler func(http.ResponseWriter, *http.Request, user) error)` 的典型逻辑：

1. 调用 `signedInUser`。
2. 若 `err != nil`，原样返回错误。
3. 若 `account == nil`，返回 401“请先登录”。
4. 否则解引用指针并进入具体业务 handler。

这是文档目标要求的典型示例：调用方必须明确区分数据库错误、无会话与已登录用户。

**章节来源**
- [auth.go:193-205](file://auth.go#L193-L205)
- [main.go:170-186](file://main.go#L170-L186)

### server.authSlots 初始化与注入

`server` 结构体包含 `db`、`secureCookie`、`authSlots`、`origin`、`adminNames`。在 `run(addr)` 中：

- `s := &server{...}` 将 `authSlots: make(chan struct{}, 4)` 直接赋值。
- `httpServer.Handler = s.routes()`，使路由能访问 `s.authSlots`。
- 由于所有鉴权相关 route 都在 `routes()` 中注册，因此 `authSlots` 在整个 HTTP 生命周期内共享。

这就是 `authSlots` 完成初始化并被 server 持有、再被所有鉴权 handler 使用的关键链。

**章节来源**
- [main.go:20-28](file://main.go#L20-L28)
- [main.go:96-110](file://main.go#L96-L110)
- [main.go:156-195](file://main.go#L156-L195)

## 架构总览

下面用一张序列图展示正常登录流程，包括通道占位、数据库操作与响应返回。

```mermaid
sequenceDiagram
    participant Client as "客户端"
    participant Router as "HTTP 路由"
    participant Handler as "signIn(false)"
    participant Slot as "authSlots 缓冲信道"
    participant DB as "SQLite 会话表"
    participant Writer as "HTTP 响应"

    Client->>Router: POST /api/login
    Router->>Handler: 调用登录 handler
    Handler->>Slot: select 写入 struct{}
    Slot-->>Handler: 取得槽位
    Handler->>DB: 查询 users、hash、salt、ai_delay_ms
    DB-->>Handler: 返回用户信息或空
    Handler->>Handler: pbkdf2 密钥派生
    Handler->>DB: BEGIN 事务
    Handler->>DB: DELETE 过期 session
    Handler->>DB: INSERT 新 session
    Handler->>DB: COMMIT
    Handler->>Writer: Set-Cookie jiangguan_session
    Writer-->>Client: 200 与用户信息
    Note over Handler,Slot: 函数退出时 defer 归还槽位
```

**图表来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:156-195](file://main.go#L156-L195)

## 详细组件分析

### signedInUser 的三态契约为何重要

鉴权接口有三种可能状态：

- **已登录**：会话存在、token_hash 匹配、expires_at 大于当前时间。
- **未登录**：没有 Cookie、token_hash 不匹配、会话已被删除或已过期。
- **服务器异常**：网络错误、SQLite 忙锁、查询失败。

如果调用方仅判断 `account == nil`，就可能把数据库错误也当成普通“未登录”，从而掩盖真正的系统故障。因此，正确模式是先判 `err`，再判 `account == nil`，最后才消费 `account`。

**章节来源**
- [auth.go:167-191](file://auth.go#L167-L191)
- [auth.go:193-205](file://auth.go#L193-L205)

### 懒清理策略的含义与后果

每次登录都会执行 `DELETE FROM sessions WHERE expires_at <= now`。优点：

- 无需额外定时任务。
- 清理与登录流量成比例，高峰时自动清更多。

代价是：若长时间无人登录，过期的 `sessions` 行不会被自动清除。长期来看这可能造成表增长，但这属于已知权衡。若确实需要更严格的空间控制，可在更多高吞吐路径增加清理点，例如登出或定期后台任务。

**章节来源**
- [auth.go:35-165](file://auth.go#L35-L165)

### authSlots 为何是信道缓冲而非全局计数器

- **模型契合**：SQLite 在同一进程内以连接数 1 串行访问。`authSlots` 直接把并发上限与 SQLite 串行特性对齐，而不是在应用层维护独立计数。
- **实现简洁**：`select/case` 要么占用一个 slot，要么立刻返回 `429`；不阻塞、不轮询、不需要原子变量。
- **内存安全**：即使某个 handler 意外提前 return，`defer` 也会归还槽位，避免泄漏。

不建议使用全局计数器的原因之一是竞态管理成本更高，而 Go channel 在单 goroutine 调度模型下已经足够表达“最大允许进入线程”这一资源池语义。

**章节来源**
- [auth.go:35-62](file://auth.go#L35-L62)
- [main.go:20-28](file://main.go#L20-L28)
- [main.go:96-110](file://main.go#L96-L110)

### 为什么选择缓冲信道的不可抢占语义

`select` 配合 `default` 是一种非阻塞试取。超过容量时立即拒绝，而不是排队等待。这样做的好处是：

- 防止大量慢认证请求堆积成超时风暴。
- 给客户端明确信号：稍后重试。
- 降低 SQLite 写锁压力。

其代价是：容量过小会把真实用户误伤为 429。

**章节来源**
- [auth.go:50-60](file://auth.go#L50-L60)
- [main.go:104-110](file://main.go#L104-L110)

### 数据流：从 HTTP 到 PBKDF2 与数据库

下面的图描述主要鉴权路径中的错误返回分支。每条链路都可能在不同节点失败。

```mermaid
flowchart TD
    H["HTTP /api/login"] --> R["JSON 解析与字段校验"]
    R --> S["进入 authSlots 取槽位"]
    S --> K["pbkdf2 密钥派生"]
    K --> Q["数据库查询用户"]
    Q --> T["启动事务并写入会话"]
    T --> C["返回 200 或 201"]

    subgraph "常见错误返回路径"
        R --> E1["Bad Request 400"]
        S --> E2["TooManyRequests 429"]
        K --> E3["内部错误由 serve 转为 500"]
        Q --> E4["未登录或无行数"]
        Q --> E5["数据库错误 500"]
        T --> E6["事务失败 500"]
    end
```

**图表来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:210-230](file://main.go#L210-L230)

**章节来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:210-230](file://main.go#L210-L230)

## 依赖关系分析

鉴权相关依赖关系如下：

- `main.go` 定义 `server` 并持有 `authSlots chan struct{}`。
- `signIn`、`signOut`、`session`、`signedInUser`、`requireUser` 都属于 `*server` 的方法。
- `signIn` 依赖：

  - Cookie 与 JSON 解析。
  - `crypto/pbkdf2`。
  - `database/sql`。
  - `authSlots` channel。
  - `requestError` 与 `writeJSON`/`readJSON`。

- `signedInUser` 不经过 `authSlots`。这是扩展点之一：如果希望 `GET /api/session` 也被限流，可以在其中新增同样的 channel 试取逻辑。

```mermaid
classDiagram
    class Server {
        +sql.DB db
        +bool secureCookie
        +chan authSlots
        +CrossOriginProtection origin
        +map adminNames
        +signIn(register)
        +signOut(w, r)
        +signedInUser(r)
        +session(w, r)
        +requireUser(handler)
    }
    class User {
        +int64 ID
        +string Name
        +int AIDelayMS
        +bool IsAdmin
    }
    class RouteLayer {
        +routes()
        +serve(handler)
    }
    class Database {
        +sessions 表
        +users 表
        +user_settings 表
    }
    Server --> Database : "读取与会话交互"
    RouteLayer --> Server : "挂载鉴权 handler"
    Server --> User : "返回已登录用户"
```

**图表来源**
- [main.go:20-28](file://main.go#L20-L28)
- [main.go:96-110](file://main.go#L96-L110)
- [main.go:156-195](file://main.go#L156-L195)
- [auth.go:15-25](file://auth.go#L15-L25)
- [auth.go:35-205](file://auth.go#L35-L205)

**章节来源**
- [main.go:1-253](file://main.go#L1-L253)
- [auth.go:1-207](file://auth.go#L1-L207)

## 性能与风险

### 容量为 4 的含义

- **太小**：正常注册和登录也可能被误杀，返回 `429 TooManyRequests`。尤其当每个请求都要做 pbkdf2、写会话事务时，并发峰值容易超过限制。
- **太大**：失去保护意义，大量并发会同时打穿 SQLite 写锁和磁盘 I/O，整体延迟上升。

建议在本地对 `POST /api/login` 和 `POST /api/register` 执行约 4 并发压测，观察：

- HTTP 状态码分布中 `201/200`、`429`、`401`、`500` 的比例。
- 服务器日志中 `TooManyRequests` 与实际认证失败的区别。
- 数据库层是否出现忙锁或超时。
- 调整容量至能够吸收短时突发，但又不持续淹没 SQLite。

### 与外部限速的关系

当前实现是进程内上限，适合单机部署的 SQLite 场景。若将来改为多实例，应在此之上补充网关或分布式限流器。但在单进程下，channel 缓冲已经是最贴合实际运行模型的方案。

### 懒清理带来的长期影响

长时间无登录请求时，过期 `sessions` 行会残留。这不会导致鉴权出错，因为查询条件中始终包含 `expires_at > ?`。不过随着表增长，索引扫描仍会增加少量开销。若会话规模显著变大，可在更多高吞吐路径追加一次性清理语句。

**章节来源**
- [auth.go:50-60](file://auth.go#L50-L60)
- [auth.go:105-140](file://auth.go#L105-L140)
- [auth.go:167-191](file://auth.go#L167-L191)
- [main.go:96-110](file://main.go#L96-L110)

## 故障排查指南

### 登录后频繁报 429

首先确认触发的是否是登录注册接口。`authSlots` 只保护 `signIn(register bool)`。检查步骤：

1. 确认客户端是否正确缓存 Cookie，避免重复登录频繁打满。
2. 进行短压测，观察 429 是否与并发峰值对应。
3. 暂时增大 `authSlots` 容量观察变化，验证是否为容量不足导致的误杀。
4. 检查服务端日志，区分“登录请求较多”和数据库内部错误。

**章节来源**
- [auth.go:50-60](file://auth.go#L50-L60)
- [main.go:104-110](file://main.go#L104-L110)

### 高负载时注册成功率下降

注册流程比登录多做一次 INSERT 并可能冲突。此时除 429 外，还可能返回：

- `400`：用户名或密码格式不正确。
- `401`：注册路径一般不返回 401，但若错误地走了登录分支，需注意分支差异。
- `409`：用户名已存在。
- `500`：事务或数据库写入失败。

建议在压测中同时统计这四个状态码，并结合数据库日志判断是通道瓶颈还是写竞争瓶颈。

**章节来源**
- [auth.go:63-150](file://auth.go#L63-L150)

### 鉴权接口未被限流的扩展位置

目前 `authSlots` 仅位于 `signIn`。如 `GET /api/session`、`POST /api/logout` 不走该通道。需要加限时，应在以下方法开头增加相同的 channel 试取逻辑：

- `session`
- `signOut`
- 或其他尚未接入 `authSlots` 的高频鉴权接口

注意保持错误语义一致：取得槽位失败时返回 `429`，并在函数退出时归还槽位。

**章节来源**
- [auth.go:167-186](file://auth.go#L167-L186)
- [auth.go:193-205](file://auth.go#L193-L205)

### 从 HTTP 层追踪到 PBKDF2 的调用链路

建议按以下顺序排查：

1. **HTTP 层**：查看 `serve` 中非公开错误的日志输出与 `500` 返回。
2. **路由层**：确认请求命中 `/api/login` 或 `/api/register`。
3. **signIn 校验层**：用户名或密码长度错误会直接返回 `400`。
4. **authSlots**：超过 4 并发会返回 `429`。
5. **pbkdf2**：CPU 密集型哈希，错误应转成内部错误。
6. **数据库查询**：未找到用户返回逻辑不应被视为普通数据库错误。
7. **事务**：过期删除、旧令牌删除、插入新会话都应成功。
8. **Cookie 写入与响应**：响应写出失败通常不应掩盖之前的认证成功逻辑，需结合日志区分。

```mermaid
flowchart TD
    H["HTTP 响应包装"] --> L["登录 handler"]
    L --> V["参数校验"]
    V --> C["authSlots 通道"]
    C --> P["PBKDF2 摘要"]
    P --> D["用户查询"]
    D --> TX["会话事务"]
    TX --> RESP["返回成功或错误"]

    H -.-> "非 requestError 错误"
    V -.-> "Bad Request"
    C -.-> "TooManyRequests"
    P -.-> "内部错误"
    D -.-> "未登录或数据库错误"
    TX -.-> "事务失败"
```

**图表来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:210-230](file://main.go#L210-L230)

**章节来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [main.go:210-230](file://main.go#L210-L230)

## 结论

本项目以 `signedInUser` 作为身份查询的统一入口，使各接口只需区分数据库错误、未登录与已登录三态。登录注册入口通过长度为 4 的 `authSlots` channel 控制最大并发，并与 SQLite 单连接串行模型相契合。过期会话采用懒清理策略，简化了运维但会在长时间无登录时残留历史行。

对于生产行为，建议针对 `login` 与 `register` 接口做小并发压测，根据 `200/201/400/409/429/500` 的状态码分布调节 `authSlots` 容量。若后续高频鉴权接口同样成为瓶颈，可将同一 channel 语义扩展到 `session` 与 `signOut`，并保持一致的错误语义和槽位归还逻辑。

## 附录错误返回路径说明

| 阶段 | 错误类型 | 返回状态 | 说明 |
|---|---|---|---|
| JSON 解析 | `requestError` | `400` | 用户名、密码或请求体不符合要求 |
| `authSlots` | `requestError` | `429` | 超过进程内认证并发上限 |
| pbkdf2 | 数据库或库错误 | `500` | 由 `serve` 转为服务器内部错误 |
| 登录校验 | `requestError` | `401` | 用户名或密码不正确 |
| 会话查询 | `sql.ErrNoRows` | 视作未登录 | `requireUser` 返回 `401` |
| 会话查询 | 其他数据库错误 | `500` | 透传给 `serve` 返回 |
| 事务 | 数据库错误 | `500` | 过期删除、旧令牌删除或写入失败 |
| Cookie 写出 | 编码器错误 | 先写入状态与响应头 | 写入错误会被记录但不覆盖已有响应 |

**章节来源**
- [auth.go:35-165](file://auth.go#L35-L165)
- [auth.go:167-205](file://auth.go#L167-L205)
- [main.go:210-230](file://main.go#L210-L230)