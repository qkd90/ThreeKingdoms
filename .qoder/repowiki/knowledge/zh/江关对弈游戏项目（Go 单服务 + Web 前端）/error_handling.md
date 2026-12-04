## 1. 使用的系统与约定

该仓库是一个 Go 单进程 Web 服务（`net/http` + SQLite），没有引入第三方错误库。错误处理集中在 `main.go`，配合每个业务文件的返回值传播；3v3 模式的相关代码同样遵循同一套约定。

- **单一用户可见的错误类型**：`requestError`（定义于 `main.go`）实现了 `error` 接口，携带 HTTP 状态码与中文消息，是前端协议的唯一入口。
- **统一的错误分发中间件**：`serve(handler func(http.ResponseWriter, *http.Request) error)`（`main.go`）将 handler 的 `error` 返回值转为 JSON 响应；非 `requestError` 的错误统一返回 `500 / {"error":"服务器暂不可用，请重试"}`，并写入日志（排除 `context.Canceled`）。
- **参数校验集中返回**：`readJSON` 在 `Decode` 失败或出现多余字段时返回 `400 / {"error":"请求内容有误"}`。
- **标准库 `errors` 做分类**：通过 `errors.As` 区分可对外暴露的 `requestError`，通过 `errors.Is(err, sql.ErrNoRows)` 判断数据库无记录，通过 `errors.Is(err, http.ErrServerClosed)` 区分正常关闭。
- **启动期退出策略**：配置解析、DB 打开等致命错误使用 `log.Fatal` / `log.Fatalf`，由 Dockerfile HEALTHCHECK 子命令 `healthcheck` 检测 `/healthz` 验证进程存活。
- **异常路径走 panic**：仅静态文件挂载前的 `fs.Sub(webFiles, "web")` 失败用 `panic` 直接终止进程（视为程序自身 bug，不应恢复）。
- **无 recover**：全局未注册 `recover`，也没有在业务逻辑中使用 `defer recover`。

## 2. 关键文件与位置

| 文件 | 职责 |
| --- | --- |
| `main.go` | `requestError`、`serve` 中间件、`readJSON`、`run`、`routes`、`writeJSON`、路由表 |
| `auth.go` | `sql.ErrNoRows` 分支与 signIn/signOut/session/savedSettings 的错误返回 |
| `rooms.go` | 房间查询/创建/加入中对 `sql.ErrNoRows` 的判断与错误传播 |
| `admin.go` | 管理员操作中的 `errors.Is(err, sql.ErrNoRows)` 用法 |
| `skill_actions.go` | 技能副作用中的 `fmt.Errorf`（无结构化错误码） |
| `flow.go` | 选将阶段与通用出牌流程；`applyPending` 中 `teamTurn` 分支使用 `requestError` 校验目标合法性 |
| `game.go` | `apply`/`applyAction` 中心调度；对 `slash`/`collateral` 在 3v3 场景下做 `cardTarget` 三方校验与目标回退；`threeVThree != nil` 分支下的额外校验（如借刀被攻击者必须在攻击范围内、杀的多目标数量约束） |
| `three_v_three.go` | 3v3 阶段机与 `applyThreeVThreeChoice`：用 `requestError` 表达“当前无法进行该选将操作”“该项操作由指定的主帅完成”“本方阵容已锁定”“请从本次分发的候选武将中选择”等语义错误 |
| `three_v_three_test.go` | 以断言 `requestError` 对应 status 的方式覆盖 draftOrder/draftPick/deployTeam/openBattle 的非法调用路径（如错误席位执行、重复角色选择、重复阵容角色等） |
| `cmd/package-image/main.go` | 打包辅助入口的错误传播 |

## 3. 架构与约定

- **Handler 契约**：所有 API handler 签名统一为 `func(http.ResponseWriter, *http.Request) error`，通过 `serve(...)` 包装后注册到 `mux.HandleFunc`，例如 `/api/login`、`/api/room/join`、`/api/admin/users/{id}`。
- **认证/权限守卫**：`requireUser`、`requireAdmin`、`s.requireUser(s.saveSettings)` 等组合函数包裹真实 handler，内部若检查失败返回 `requestError{..., "..."}`。
- **错误分类三态**：
  1. `errors.As(err, &public)` 命中 `requestError` → 原样写对应 status + message。
  2. `errors.Is(err, context.Canceled)` → 不打印日志，仍转 500（客户端主动断开不算报错）。
  3. 其他 → 打一条 `log.Printf`，再回 `500 / 服务器暂不可用，请重试`。
- **DB 语义错误归一化**：多处通过 `errors.Is(err, sql.ErrNoRows)` 把“查不到”映射为业务上“不存在”，避免把 SQL 细节泄漏给前端（如 `auth.go`、`rooms.go`、`admin.go`）。 
- **JSON 解码严格模式**：`decoder.DisallowUnknownFields()` + 二次 decode 兜底重复字段，都统一走 `400` 的 `requestError`。
- **启动阶段 vs 运行阶段**：`main.run` 返回 error 后由 `log.Fatal` 终止；`run` 内部 `ListenAndServe` 的错误在非 `http.ErrServerClosed` 时向上返回给调用方。`Dockerfile` 中通过 `HEALTHCHECK CMD /jiangguan healthcheck` 验证 `/healthz`，其内部 DB Ping 失败也返回非零退出码。
- **Content-Type 强制校验**：`routes` 内对 `/api/*` 且 `Method == POST` 的请求强制要求 `Content-Type: application/json`，否则直接通过 `writeJSON` 返回 415 并提前 return，不走 `serve` 包装——这是少数直接在 handler 内写响应、绕过 `serve` 的情况。静态资源 `/assets/` 路由同样在 `serve` 之外初始化（`fs.Sub` 失败时用 `panic`）。

## 4. 观察到的约束（基于代码实现）

- 业务 handler 必须返回 `error` 而非直接在 response 上写状态码——所有业务路由均经 `serve` 包装，handler 中直接 `w.Write` 会被中间件忽略（因为中间件只在 `err != nil` 时才写 body）。这是代码事实层面的隐式约定。
- 任何想返回给前端的错误都应构造 `requestError`，否则会被降级为 500 并隐藏真实原因（由 `serve` 中的 `errors.As` 分支决定）。
- 需要表达“数据库无行”时，应返回原始 `*sqlite.Conn.QueryRow`/`Query` 的错误让上层 `errors.Is(err, sql.ErrNoRows)` 判断，不要自己包装成普通错误——各层都是按这一方式组合的。
- `readJSON` 对非法 JSON、未知字段、重复字段一律返回相同的 400 `requestError`，不做更细的分野。
- 只有 `main.go` 中存在一次 `panic(fs.Sub(...))`，属于初始化期 fatal；其余错误均通过返回值或 `log.Fatal` 传播，未见 `recover`。
- 运行时除 `/api/*` POST 和静态资源加载外，无其他直接 writeJson 的路径。
- 3v3 模式下错误文案需体现阵营语义：`applyThreeVThreeChoice` 在“当前无法进行该选将操作”“这项操作由指定的主帅完成”“请为主帅和两名前锋各指定一名武将”“请从本方选中的武将中选出三名不同的武将”等处使用 `requestError`；`playCard` 在 3v3 时对 `slash`/`collateral` 增加了额外的 `Targets` 校验（多目标数量、目标不同、`cardTarget` 结果须等于 requested 等），失败统一返回 `http.StatusBadRequest` 或 `StatusConflict`。
- `collateral` 在 3v3 场景下增加 `g.ThreeVThree != nil || len(g.collateralVictims(other)) > 0` 条件，并通过 `g.collateralVictims(holder)` 过滤自身、不在攻击范围、无手牌的空城防等无效目标，使错误定位到“目标没有武器”这一根因信息。

## 5. 结论

错误处理采用“小类型 + 中心中间件 + `errors.Is/As` 分支”的经典 Go 模式：一个自定义 `requestError` 作为对外协议，`serve` 作为唯一出口，`auth`、`rooms`、`admin` 等业务模块只负责填充错误信息与传播 DB 语义错误，不感知 HTTP 协议细节。整体覆盖度较高，但尚未形成独立的 errors 包，错误文案多为手写字符串，新增 API 需自行遵循 `requestError` 约定。3v3 模式的引入并未改变既有约定，而是延续使用 `requestError` 表达阶段/权限/参数类错误，并在 `slash`/`collateral` 的出牌校验中补充 3v3 特判分支。