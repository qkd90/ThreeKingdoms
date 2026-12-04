## 1. 使用的系统
本仓库未引入任何第三方日志框架（如 `logrus`、`zap`、`slog`），全部日志通过 Go 标准库 `log` 包完成，且仅由 `main.go` 一个文件使用。
- `import "log"`，调用 `log.Fatal`、`log.Fatalf`、`log.Printf`。
- `serve` HTTP 包装器在 `context.Canceled` 与 `requestError` 类型错误之外的非业务错误时打印 `Method + URL.Path + error`。
- `writeJSON` 响应写入失败时通过 `log.Printf` 记录。

前端侧 `web/assets/game.js` 中的 `log.slice(-2)` / `log.lastIndexOf(last)` 是游戏内“历史动作日志”变量的本地变量名，与后端日志无关。

## 2. 关键文件
- `main.go` —— 唯一的日志使用点：
  - `log.Fatal(err)`：解析参数失败、DB 打开失败等情况；以及 healthcheck GET 请求失败分支（约行 51/56）。
  - `log.Fatalf("健康检查返回 %s", res.Status)`（约行 60）。
  - `log.Printf("江关对弈监听 %s", addr)`（约行 104）。
  - `serve` 中间件写 `"%s %s: %v"` 形式的错误日志（约行 299）。
  - `writeJSON` 编码失败时 `log.Printf("发送响应失败: %v", err)`（约行 312）。
- `cmd/package-image/main.go` 中使用的是 `fmt.Printf`（打包产物 SHA 打印），不属于 `log` 子系统。
- 本轮新增的 `ai.go`（电脑战术、弃牌记忆、响应概率估算）与 `hulao.go`（虎牢关两阶段战斗）均未引入新的 `log` 调用——grep `hulao.go`、`ai.go` 中无匹配。

## 3. 架构与约定
- 没有统一的 Logger 初始化模块、日志级别开关、日志等级常量或结构化字段定义；所有日志输出为人类可读的字符串拼接。
- 错误到日志的转换集中在 `serve` 中间件：对业务错误（`requestError`）不写日志，仅对用户态异常写一行包含 `Method + URL.Path + error` 的信息。
- 进程级致命错误直接使用 `log.Fatal` 退出进程，再由 Dockerfile HEALTHCHECK `/jiangguan healthcheck` 子命令检测 `/healthz` 判定进程存活。
- 本轮新增的 `auth.go` 暴露 `AIDelayMS` / `AIDifficulty` 设置项（默认延迟 2000ms、范围 [1200, 4000]、步长校验），`flow.go` 处理 `team-turn` 分支，均为数据/流程变更，不改变日志策略。

## 4. 约束与观察到的规则
- **不存在**仓库范围内的日志等级配置、结构化字段规范、多 sink（文件/控制台分离）或异步队列。所有输出走标准库默认输出。
- 代码中对 `context.Canceled` 做了刻意跳过（`!errors.Is(err, context.Canceled)`），避免连接关闭这类预期行为刷屏——这是已实现的唯一“过滤”规则，来源见 `main.go` 的 `serve` 函数。
- 由于只有 `standard lib/log`，日志内容固定为前缀时间戳 + 文本消息，无法按结构体字段区分上下文。
- 本轮变更（`ai.go`、`hulao.go`/`hulao_test.go`、`auth.go`、`flow.go`、README 增加“虎牢关联军挑战”及难度入口）属于游戏逻辑扩展，未引入新的日志输出点，日志策略保持不变。