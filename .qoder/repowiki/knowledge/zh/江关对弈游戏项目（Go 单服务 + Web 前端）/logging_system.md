## 1. 使用的系统
本仓库未引入任何第三方日志框架（如 `logrus`、`zap`、`slog`），全部日志通过 Go 标准库 `log` 包完成，且仅由 `main.go` 一个文件使用。
- `import "log"`，调用 `log.Fatal`、`log.Fatalf`、`log.Printf`。
- `serve` HTTP 包装器在 `context.Canceled` 与 `requestError` 类型错误之外的非业务错误时打印 `Method + URL.Path + error`。
- `writeJSON` 响应写入失败时通过 `log.Printf` 记录。

前端侧 `web/assets/game.js` 中的 `log.slice(-2)` / `log.lastIndexOf(last)` 是游戏内“历史动作日志”变量的本地变量名，与后端日志无关。

## 2. 关键文件
- `main.go` —— 唯一的日志使用点：
  - 行 ~51/56：`log.Fatal(err)` 解析参数失败或 healthcheck GET 请求失败。
  - 行 ~60：`log.Fatalf("健康检查返回 %s", res.Status)`。
  - 行 ~104：`log.Printf("江关对弈监听 %s", addr)`。
  - 行 ~273：`serve` 中间件写 `"%s %s: %v"` 形式的错误日志。
  - 行 ~286：`writeJSON` 编码失败时 `log.Printf("发送响应失败: %v", err)`。

新增的 `flow.go`、`game.go`、`three_v_three.go`、`rooms.go` 等本轮变更中均未引入新的日志调用。

## 3. 架构与约定
- 没有统一的 Logger 初始化模块、日志级别开关、日志等级常量或结构化字段定义；所有日志输出为人类可读的字符串拼接。
- 错误到日志的转换集中在 `serve` 中间件：对业务错误（`requestError`）不写日志，仅对用户态异常写一行包含 `Method + URL.Path + error` 的信息。
- 进程级致命错误（参数解析失败、DB 打开失败、healthcheck 失败等）直接使用 `log.Fatal` 退出进程，再由 Dockerfile HEALTHCHECK `/jiangguan healthcheck` 子命令检测 `/healthz` 判定进程存活。

## 4. 约束与观察到的规则
- **不存在**仓库范围内的日志等级配置、结构化字段规范、多 sink（文件/控制台分离）或异步队列。所有输出走标准库默认输出。
- 代码中对 `context.Canceled` 做了刻意跳过（`!errors.Is(err, context.Canceled)`），避免连接关闭这类预期行为刷屏——这是已实现的唯一“过滤”规则，来源见 `main.go` 的 `serve` 函数。
- 由于只有 `standard lib/log`，日志内容固定为前缀时间戳 + 文本消息，无法按结构体字段区分上下文。
- 本轮新增的 `scripts/deploy-nas.sh`、`.deploy.env.example`、`.run/Jiangguan-deploy-nas.run.xml`、`wiki/.obsidian`、`wiki/武将技能.md` 以及 `Dockerfile` HEALTHCHECK 改为 `CMD /jiangguan healthcheck`、`compose.yaml` 镜像名同步 `jiangguan:v1.1`，均属于部署脚本与环境配置变更，不涉及任何日志输出逻辑的改动。
- 本轮新增的 `flow.go`、`game.go`、`three_v_three.go`、`rooms.go` 中的 3v3 选将阶段、阵容布阵、六席对战、`slash`/`collateral` 三方校验等新功能同样未引入新的日志输出点，日志策略保持不变。