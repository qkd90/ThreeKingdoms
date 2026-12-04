## 1. 使用的系统
本仓库未引入任何第三方日志框架（如 `logrus`、`zap`、`slog`），全部日志通过 Go 标准库 `log` 包完成：
- `main.go` 中使用 `import "log"`，调用 `log.Fatal`、`log.Fatalf`、`log.Printf` 输出启动错误与健康检查失败。
- HTTP 中间层 `serve` 包装器（`main.go`）中在非 `context.Canceled` 且非 `requestError` 类型错误时打印请求方法+路径+错误信息。
- `writeJSON` 响应写入失败时通过 `log.Printf` 记录。

前端侧 `web/assets/game.js` 中的 `log` 引用是游戏内“历史动作日志”变量的本地变量名，与后端日志无关。

## 2. 关键文件
- `main.go` —— 唯一的日志使用点（`log.Fatal`/`log.Printf`），集中在服务启动、健康检查、`serve` 错误包装与 `writeJSON` 失败分支。

## 3. 架构与约定
- 没有统一的 Logger 初始化模块、日志级别开关、日志等级常量或结构化字段定义；日志输出为人类可读的字符串拼接。
- 错误到日志的转换集中在 `serve` 中间件：对业务错误（`requestError`）不写日志，仅对用户态异常写一行包含 `Method + URL.Path + error` 的信息。
- 进程级致命错误（数据库打开失败、healthcheck 失败等）直接使用 `log.Fatal` 退出进程。

## 4. 约束与观察到的规则
- **不存在**仓库范围内的日志等级配置、结构化字段规范、多 sink（文件/控制台分离）或异步队列。所有输出都走标准库默认输出。
- 代码中对 `context.Canceled` 做了刻意跳过（`!errors.Is(err, context.Canceled)`），避免连接关闭这类预期行为刷屏——这是已实现的唯一“过滤”规则，来源见 `main.go` 的 `serve` 函数。
- 由于只有 `standard lib/log`，日志内容固定为前缀时间戳 + 文本消息，无法按结构体字段区分上下文。
- 本轮新增的 `scripts/deploy-nas.sh`、`.deploy.env.example`、`.run/Jiangguan-deploy-nas.run.xml`、`wiki/.obsidian`、`wiki/武将技能.md` 以及 Dockerfile HEALTHCHECK 改为 `CMD /jiangguan healthcheck`、compose.yaml 镜像名同步 `jiangguan:v1.1`，均属于部署脚本与环境配置变更，不涉及任何日志输出逻辑的改动。