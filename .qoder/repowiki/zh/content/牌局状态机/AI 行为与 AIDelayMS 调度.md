# AI 行为与 AIDelayMS 调度

<cite>
**本文档引用的文件**
- [main.go](file://main.go)
- [auth.go](file://auth.go)
- [rooms.go](file://rooms.go)
- [game.go](file://game.go)
- [flow.go](file://flow.go)
- [skill_actions.go](file://skill_actions.go)
- [web/assets/game.js](file://web/assets/game.js)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)

## 简介

本文说明「江关对弈」服务端中 **AI 自动推进机制** 的完整工作流程：客户端通过 `POST /api/room/action` 发送 `advance-ai` 动作，服务端在事务内校验房间编号（`Code`）与版本号（`Revision`），若满足条件则执行一次 AI 决策（摸牌 / 出牌 / 结束回合 / 响应技能等），并通过 `save` 写入下一次可由客户端推进的最早时间戳 `AINextAt`。前端在每次轮询 `GET /api/room` 时读取视图中的 `aiWaitMs`，据此决定是否渲染「继续」按钮；当计时到期后再次触发 `advance-ai`，形成稳定闭环。

同时本文详述：
- `AIDelayMS` 档位体系（范围 1.2–4.0s，步长 0.2s）及其在保存、会话载入、房间状态更新中的使用路径；
- 单人模式（Solo）下电脑对手的目标选择逻辑：`defaultEnemy`、`targetEnemy`、`targetOther`、`targetAny`、`allyTarget`、`targetMale`、`slashProhibited`；
- `chooseAI` 在未指定武将时的随机挑选流程；
- `computerID = -1` / `computerName = "电脑对手"` 在席位判断与显示中的作用；
- 常见问题定位方法（AI 不动、重复推进报错「牌局已更新，请在同步后重试」、AIDelayMS 未生效）。

## 项目结构

与 AI 自动推进机制直接相关的代码分布在以下文件中：

| 文件 | 职责 |
| --- | --- |
| `main.go` | 创建 SQLite 表（含 `user_settings.ai_delay_ms`）、注册 `/api/settings`、`/api/room`、`/api/room/action` 等路由 |
| `auth.go` | 定义 `defaultAIDelayMS = 2000`、`minAIDelayMS = 1200`、`maxAIDelayMS = 4000`、`aiDelayStepMS = 200`；实现 `saveSettings` 校验与持久化 |
| `game.go` | 定义 `computerID = -1`、`computerName = "电脑对手"`、`roomView.AIWaitMS` 及目标选择函数族 |
| `flow.go` | 实现 `stepAI`、`chooseAI` 等 AI 决策流程 |
| `rooms.go` | 实现 `roomAction`（含 `advance-ai` 分支）与 `save`（计算并写入 `AINextAt`） |
| `web/assets/game.js` | 前端轮询、读取 `aiWaitMs`、发起 `advance-ai`、编辑/保存 `aiDelayMs` |

```mermaid
graph TB
    subgraph "前端"
        Browser["浏览器<br/>game.js"]
    end

    subgraph "Go 服务"
        Routes["路由映射<br/>main.go"]
        Auth["认证与设置<br/>auth.go"]
        Rooms["房间操作<br/>rooms.go"]
        Game["游戏状态<br/>game.go"]
        Flow["AI 决策<br/>flow.go"]
        DB[("SQLite")]
    end

    Browser --> Routes
    Routes --> Auth
    Routes --> Rooms
    Rooms --> Game
    Rooms --> Flow
    Rooms --> DB
    Auth --> DB
    Game --> DB
    Flow --> Game
```

**图表来源**
- [main.go:120-200](file://main.go#L120-L200)
- [auth.go:22-33](file://auth.go#L22-L33)
- [rooms.go:230-300](file://rooms.go#L230-L300)
- [game.go:16-17](file://game.go#L16-L17)
- [flow.go:490-680](file://flow.go#L490-L680)

**章节来源**
- [main.go:120-200](file://main.go#L120-L200)
- [auth.go:22-33](file://auth.go#L22-L33)

## 核心组件

### roomAction 中的 advance-ai 分支

`roomAction` 是 `POST /api/room/action` 的处理函数，所有房间内动作都走该入口。其关键逻辑如下：

1. 解析请求体为 `move`，开启事务。
2. 通过 `findMembership` 读取当前用户所在房间的快照（含 `Code`、`Revision`、`Phase`、`Players` 等）。
3. 判断 `aiStep := action.Action == "advance-ai"`。
4. **仅对 `advance-ai` 执行严格校验**：要求 `game.Code == action.Code && game.Revision == action.Revision && game.Phase == playing && game.AINextAt <= time.Now().UnixMilli()`。全部命中时才取 `botSeat = game.aiSeat()`。
5. 若 `botSeat < 0`（即任意一项不满足），属于并发或时机未到，直接返回当前房间视图，实现「其他并发请求退化为读」。
6. 非 `advance-ai` 的动作需要满足 `game != nil && game.Code == action.Code` 以及 `game.Revision == action.Revision`，否则返回冲突错误「牌局已更新，请在同步后重试」。
7. `advance-ai` 分支调用 `game.stepAI(botSeat)`，然后统一 `game.save(ctx, tx)` 提交事务。

`save` 负责重新计算 `AINextAt`：先置 0；当处于 `playing` 阶段且 `aiSeat() >= 0` 时，从 `user_settings` 读取 `ai_delay_ms`（不存在则回退到 `defaultAIDelayMS`），并把 `AINextAt` 设为「现在 + delay」，随后自增 `Revision`。

**章节来源**
- [rooms.go:230-300](file://rooms.go#L230-L300)
- [rooms.go:40-65](file://rooms.go#L40-L65)

### AINextAt 的含义

`AINextAt` 是一个 `int64` 型的 Unix 毫秒时间戳，表示「下一次 AI 可被推进的最早时刻」。它由 `save` 根据用户的 `ai_delay_ms` 计算得出（单位毫秒），并在 `view(seat)` 中以 `aiWaitMs` 字段返回给前端（剩余等待毫秒数 = `max(0, AINextAt - now)`）。

- 前端在 `syncRoom` 中读取 `aiWaitMs`，记入 `aiDueAt = performance.now() + aiWaitMs`。
- 下次轮询时若 `performance.now() >= aiDueAt`，则主动请求 `advance-ai`；否则只做普通 `GET /api/room`。

这意味着：即使前端不渲染按钮，轮询也会按档位持续推进 AI，只是交互上会隐藏「继续」按钮直到倒计时归零。

**章节来源**
- [rooms.go:40-65](file://rooms.go#L40-L65)
- [game.go:1430-1440](file://game.go#L1430-L1440)
- [web/assets/game.js:139-160](file://web/assets/game.js#L139-L160)

### AIDelayMS 档位体系

常量定义于 `auth.go`：

| 常量 | 值 | 含义 |
| --- | --- | --- |
| `defaultAIDelayMS` | 2000 | 默认延迟（2.0 秒） |
| `minAIDelayMS` | 1200 | 最小延迟（1.2 秒） |
| `maxAIDelayMS` | 4000 | 最大延迟（4.0 秒） |
| `aiDelayStepMS` | 200 | 步长（0.2 秒） |

用户设置经 `POST /api/settings` 提交 `{ "aiDelayMs": N }`，`saveSettings` 会校验：

- 必须在 `[minAIDelayMS, maxAIDelayMS]` 范围内；
- 必须满足 `(delay - minAIDelayMS) % aiDelayStepMS == 0`，即仅允许 1.2 / 1.4 / ... / 4.0 这些档位；
- 校验失败返回「电脑行动间隔须为 1.2 至 4.0 秒，每档 0.2 秒」。

成功后以 `INSERT ... ON CONFLICT(user_id) DO UPDATE` 覆盖 `user_settings.ai_delay_ms`，并刷新本地 `account.AIDelayMS`。

该值在多处消费：

- **会话载入**：`signedInUser` 用 `COALESCE(p.ai_delay_ms, defaultAIDelayMS)` 回填到 `user.AIDelayMS`，使前端下拉框初始值正确。
- **房间 `save`**：每次 AI 推进后根据 `g.Players[0].ID` 读取 `ai_delay_ms` 重新计算 `AINextAt`。

前端 UI：`open-settings` 将滑块初始值为 `profile.aiDelayMs`；`input` 事件触发 `renderAIDelay()` 更新提示；提交时把 `ai-delay.valueAsNumber` 发往 `/api/settings`。

**章节来源**
- [auth.go:22-33](file://auth.go#L22-L33)
- [auth.go:160-180](file://auth.go#L160-L180)
- [auth.go:149-153](file://auth.go#L149-L153)
- [web/assets/game.js:1576-1612](file://web/assets/game.js#L1576-L1612)

### computerID 与 computerName 的作用

在 `game.go` 中定义：

```
computerID   = -1
computerName = "电脑对手"
```

这两处作为「电脑」的标识符，贯穿多个位置：

| 用途 | 位置 | 说明 |
| --- | --- | --- |
| 单人模式席位填充 | `createRoom` | `game.Players[1] = player{ID: computerID, Name: computerName}` |
| 座位判断 | `isComputer` | `seat >= 0 && seat < seatLimit && g.Players[seat].ID == computerID` |
| 席位补全 | `joinRoom` / `leave` | 筛选 `p.ID == computerID` 的电脑席位 |
| view 显示 | `view(seat)` | `Bot: p.ID == computerID` |
| 目标过滤 | `enemies` / `defaultEnemy` | `p.ID > 0 && p.ID != computerID && p.Role != ""` |
| 角色池展开 | `roles` 展开 | `P.Role == ""` 且 `p.ID == computerID` 时用候选填充 |

因此，`-1` 作为一个不可能出现的真实玩家 ID，被用来标记「本席是电脑」，便于统一判断与展示。

**章节来源**
- [game.go:16-17](file://game.go#L16-L17)
- [game.go:590-640](file://game.go#L590-L640)
- [game.go:1221](file://game.go#L1221)

### 单人模式下 AI 的目标选择逻辑

以下为各目标解析函数的语义与优先级：

| 函数 | 输入 | 返回值 | 说明 |
| --- | --- | --- | --- |
| `defaultEnemy(seat)` | 当前座次 | 敌方存活角色的最低 HP 座次（无则为 -1） | AI 默认的优先攻击目标 |
| `targetEnemy(seat, requested)` | 当前座次、期望目标 | 确认是否为敌方；为空返回冲突 | 仅允许敌方目标 |
| `targetOther(seat, requested)` | 当前座次、期望目标 | 非自身存活者；无则冲突，其次队友，最后任意他人 | 排除自身的目标 |
| `allyTarget(seat)` | 当前座次 | 队友 → 敌方 → -1 | 友方目标 |
| `targetMale(seat, requested)` | 当前座次、期望目标 | 存活男性（含自己） | 用于特定锦囊目标 |
| `targetAny(seat, requested)` | 当前座次、期望目标 | 非自身存活者；为空则冲突，其次 `defaultEnemy` | 最宽松的非自身目标 |
| `slashProhibited(source, target)` | 出牌者、目标 | bool | 「同疾」效果：手牌数大于体力值且具有「同疾」的角色若在出牌者攻击范围内，则该杀禁止指定其他目标 |

这些函数在 `flow.go` 的 `stepAI` 和 `skill_actions.go` 中被广泛调用，构成 AI 的通用目标解析层。

**章节来源**
- [game.go:252-370](file://game.go#L252-L370)
- [skill_actions.go:452-480](file://skill_actions.go#L452-L480)

### chooseAI：未指定武将时随机挑选

`chooseAI` 在 `POST /api/room/action` 的非 `advance-ai` 分支中被调用，确保选择阶段的电脑立即落将。其流程：

```mermaid
flowchart TD
    Start(["进入 chooseAI"]) --> CheckPhase{"phase == choosing ?"}
    CheckPhase -->|否| End(["返回"])
    CheckPhase -->|是| GetSeat["botSeat = aiSeat()"]
    GetSeat --> SeatValid{"botSeat >= 0 ?"}
    SeatValid -->|否| End
    SeatValid -->|是| Pool["pool = Choices[botSeat]"]
    Pool --> PoolEmpty{"pool 为空 ?"}
    PoolEmpty -->|是| FullRoles["pool 展开全部 roles"]
    PoolEmpty -->|否| Choose
    FullRoles --> Choose["role = pool[rand.IntN(len(pool))]"]
    Choose --> Apply["apply(seat, {Action: 'choose', Role: role})"]
    Apply --> CheckPhase
```

**图表来源**
- [flow.go:493-512](file://flow.go#L493-L512)

注意：若 `Choices[seat]` 为空，则会先用全部 `roles` 构建候选池，再从中随机选取一张。选择完成后递归循环，直到没有待选电脑为止。

**章节来源**
- [flow.go:493-512](file://flow.go#L493-L512)

### stepAI：单次 AI 决策

`stepAI(seat)` 是 AI 的一个「原子决策步」，每次调用只完成一个动作，避免一次性跑完一整回合：

```mermaid
flowchart TD
    Entry(["stepAI(seat)"]) --> Self["self = Players[seat]"]
    Self --> PendingCheck{"Pending ?"}
    PendingCheck -->|是| GuhuoCheck{"kind == guhuo 且 HP > 1 ?"}
    GuhuoCheck -->|是| Question["apply(question)"]
    GuhuoCheck -->|否| SkillActions["actions = skillActions(seat)"]
    SkillActions --> HasAction{"actions 非空 ?"}
    HasAction -->|是| PlaySkill["apply(skill, 首条可用技能)"]
    HasAction -->|否| BestCard["扫描手牌找出可出的最优牌"]
    BestCard --> PlayOrAccept{"有牌可出 ?"}
    PlayOrAccept -->|是| PlayCard["apply(play)"]
    PlayOrAccept -->|否| Accept["apply(accept)"]
    PendingCheck -->|否| DrawCheck{"AwaitingDraw ?"}
    DrawCheck -->|是| DrawSkill["drawSkillActions(seat)"]
    DrawSkill --> PickDraw{"找到可用 draw 技能 ?"}
    PickDraw -->|是| DrawApply["apply(draw 技能)"]
    PickDraw -->|否| DrawApply2["apply(draw)"]
    DrawCheck -->|否| SkipPlayCheck{"SkipPlay ?"}
    SkipPlayCheck -->|是| EndTurn["apply(end, autoDiscardIDs)"]
    SkipPlayCheck -->|否| SkillLoop["遍历可用技能列表尝试施放"]
    SkillLoop --> HasSkill{"施放成功 ?"}
    HasSkill -->|是| ReturnNil(["返回 nil"])
    HasSkill -->|否| CardPriority["按优先级顺序枚举卡牌出牌"]
    CardPriority --> SlashCheck{"kind == slash 且有攻击目标 ?"}
    SlashCheck -->|是| OutSlash["out 杀"]
    SlashCheck -->|否| OtherCards["出其他卡牌"]
    OutSlash --> ReturnNil
    OtherCards --> ReturnNil
```

**图表来源**
- [flow.go:513-680](file://flow.go#L513-L680)

要点：

1. **响应阶段优先**：`Pending` 为真时，优先处理 `guhuo` 询问、技能响应，其次找出手牌中最优的可用牌回应，最后才 `accept`。
2. **摸牌阶段**：`AwaitingDraw` 时按固定优先级尝试 `tuxi`、`luoyi`、`zaiqi`、`shensu`、`shuangxiong`、`qiaobian`、`haoshi`、`xunxun`，未命中则直接 `draw`。
3. **弃牌结束**：`SkipPlay` 为真时直接 `end` 并自动弃牌。
4. **主动阶段**：按固定顺序尝试技能（如 `kurou`、`zhiheng`、`guanxing`、`rende` …），命中即 `apply` 并加入 `UsedSkills` 后立即返回，保证「一步一决策」。
5. 若无技能可用，则按优先级出牌：装备 > 锦囊 > 杀 > 桃 > 乐不思蜀。若 `kind == "slash"` 但 `attackSeat < 0` 则跳过该卡。

**章节来源**
- [flow.go:513-680](file://flow.go#L513-L680)

### 时序图：完整推进闭环

```mermaid
sequenceDiagram
    participant Client as "前端 game.js"
    participant Router as "路由 main.go"
    participant Action as "roomAction rooms.go"
    participant Step as "stepAI flow.go"
    participant Save as "save rooms.go"
    participant DB as "SQLite"

    Note over Client: 首次 GET /api/room
    Client->>Router: GET /api/room
    Router->>Action: currentRoom()
    Action->>DB: SELECT state FROM rooms
    DB-->>Action: room JSON
    Action-->>Client: { room.revision, aiWaitMs }

    loop 轮询同步
        Client->>Client: 检查 aiWaitMs 是否到期
    end

    Note over Client: 计时到期，点击“继续”
    Client->>Router: POST /api/room/action { code, revision, action: "advance-ai" }
    Router->>Action: roomAction()
    Action->>DB: 开启事务 + findMembership()
    DB-->>Action: room 快照
    Action->>Action: 校验 Code / Revision / Phase / AINextAt
    alt 校验通过
        Action->>Step: stepAI(botSeat)
        Step->>Action: apply(...)
        Action->>Save: save(ctx, tx)
        Save->>DB: SELECT ai_delay_ms
        DB-->>Save: ai_delay_ms
        Save->>DB: UPDATE rooms SET state = ?, Revision++
        DB-->>Action: ok
        Action-->>Client: { room, updated revision }
    else 任一校验失败
        Action-->>Client: 返回最新 room（退化为读）
    end

    Note over Client: 下次轮询发现 AINextAt 仍未来 → 仅 GET
    Client->>Router: GET /api/room
    Router->>DB: SELECT state
    DB-->>Client: { aiWaitMs 仍然有剩余 }
```

**图表来源**
- [web/assets/game.js:139-160](file://web/assets/game.js#L139-L160)
- [web/assets/game.js:206](file://web/assets/game.js#L206)
- [rooms.go:234-296](file://rooms.go#L234-L296)
- [rooms.go:40-65](file://rooms.go#L40-L65)
- [flow.go:513-680](file://flow.go#L513-L680)

## 依赖关系分析

```mermaid
graph LR
    main_go["main.go"] --> routes["HTTP 路由"]
    auth_go["auth.go"] --> settings["saveSettings"]
    auth_go --> user_model["user struct"]
    rooms_go["rooms.go"] --> action["roomAction"]
    rooms_go --> save_fn["save"]
    game_go["game.go"] --> view_fn["view(seat)"]
    game_go --> targets["defaultEnemy / targetXxx / slashProhibited"]
    flow_go["flow.go"] --> step["stepAI"]
    flow_go --> choose["chooseAI"]
    action --> step
    action --> choose
    action --> save_fn
    save_fn --> user_model
    view_fn --> targets
```

**图表来源**
- [main.go:120-200](file://main.go#L120-L200)
- [auth.go:160-180](file://auth.go#L160-L180)
- [rooms.go:40-65](file://rooms.go#L40-L65)
- [game.go:252-370](file://game.go#L252-L370)
- [flow.go:490-680](file://flow.go#L490-L680)

依赖特点：

- **低耦合**：`stepAI` 仅依赖 `g`（`room`）状态与纯函数式目标解析器，无需感知网络；
- **唯一写入口**：所有房间写操作都必须经过 `save`，保证了 `Revision` 自增和 `AINextAt` 重算的一致性；
- **串行写入**：`main.go` 中将 SQLite 连接数限制为 1，避免房间事务抢占写锁；
- **前端只读退化**：并发 `advance-ai` 请求在服务器端退化为 `GET /api/room`，天然防抖。

**章节来源**
- [main.go:130-135](file://main.go#L130-L135)
- [rooms.go:234-300](file://rooms.go#L234-L300)

## 性能考量

- **每次 `stepAI` 只执行一个动作**，避免了长时间持有事务与数据库行锁；
- **`AINextAt` 提供时间门控**，前端在倒计时期间不做 `POST`，减少不必要的写请求；
- **ETag / If-None-Match**：`currentRoom` 返回 `ETag`，当数据未变化时返回 `304 Not Modified`，节省带宽；
- **SQLite 串行化**：`SetMaxOpenConns(1)` 避免了多并发下的行锁竞争；
- **`ai_delay_ms` 查询仅在 `save` 内**，不会在每个轮询请求中重复读取数据库。

[本节为通用性能指导，不涉及具体源码片段]

## 故障排查指南

### 故障一：AI 一直不动

排查路径：

1. 打开浏览器开发者工具，观察 `GET /api/room` 的返回。若 `aiWaitMs` 始终为一个很大的数字或 `null`，说明 `AINextAt` 可能从未被写入（例如房间不在 `playing` 阶段，或 `aiSeat() < 0`）。
2. 检查房间阶段：只有 `Phase == "playing"` 时才会重算 `AINextAt`。可在日志或 `room.phase` 中确认。
3. 检查是否存在正在进行的 `Pending`：若 `Pending` 为真，AI 会先进入响应逻辑而不是主动出牌；这是预期的，需在响应结束后才继续推进。
4. 查看 `room.aiWaitMs` 是否为 `null`：只有在 `Phase == "playing" && aiSeat() >= 0` 时才设置 `v.AIWaitMS`。
5. 确认 `ai_delay_ms` 已成功保存（见「AIDelayMS 未生效」）。

**章节来源**
- [rooms.go:40-65](file://rooms.go#L40-L65)
- [game.go:1430-1440](file://game.go#L1430-L1440)

### 故障二：重复推进报错「牌局已更新，请在同步后重试」

原因：非 `advance-ai` 的 action 请求携带的 `Revision` 与服务端当前的 `game.Revision` 不一致。

排查路径：

1. 检查前端是否在收到新的 room 数据之前就发出了下一个 action；这通常是因为本地缓存了旧 `revision`。
2. 确认 `syncRoom` 中的 `setRoom(data.room, data.tag)` 确实更新了本地 `room.code` 与 `room.revision`。
3. 检查是否有两个标签页同时操作同一个房间，导致 `Revision` 递增而另一方持有旧版本。
4. 若是 `advance-ai` 场景，请确认 `Code` 与 `Revision` 一并提交——前者用于确认房间归属，后者用于幂等保护。

**章节来源**
- [rooms.go:234-296](file://rooms.go#L234-L296)
- [web/assets/game.js:139-160](file://web/assets/game.js#L139-L160)

### 故障三：AIDelayMS 未生效

排查路径：

1. **校验失败**：`saveSettings` 要求 `delay ∈ [minAIDelayMS, maxAIDelayMS]` 且 `(delay - minAIDelayMS) % aiDelayStepMS == 0`，否则返回「电脑行动间隔须为 1.2 至 4.0 秒，每档 0.2 秒」。确认前端传入的值是 1.2 / 1.4 / … / 4.0 之一。
2. **前端值未刷新**：登录/会话载入时，`signedInUser` 用 `COALESCE(p.ai_delay_ms, defaultAIDelayMS)` 回填 `user.AIDelayMS`。如果数据库里 `user_settings` 缺失，会回退到 2000ms。
3. **会话过期**：若 Cookie 过期或未登录，`requireUser` 会返回「请先登录」，导致设置无法保存。
4. **`save` 读取的 userId**：`save` 使用 `g.Players[0].ID` 读取 `ai_delay_ms`，单人模式下该位是房主。若配置的是另一位用户的 `ai_delay_ms`，AI 会沿用默认值。
5. **UI 未生效的假象**：若滑块数值与 `profile.aiDelayMs` 相同，`save-settings` 会被禁用（`disabled = busy || value === profile.aiDelayMs`），此时需修改滑块值再点击保存。

**章节来源**
- [auth.go:160-180](file://auth.go#L160-L180)
- [auth.go:149-153](file://auth.go#L149-L153)
- [web/assets/game.js:1511-1612](file://web/assets/game.js#L1511-L1612)
- [rooms.go:40-65](file://rooms.go#L40-L65)

## 结论

AI 自动推进机制围绕三个核心点设计：**时间门控（`AINextAt`）**、**版本控制（`Revision` + `Code`）** 与 **档位延迟（`AIDelayMS`）**。`roomAction` 中的 `advance-ai` 分支承担安全校验与事务边界，`stepAI` 负责单步决策，`save` 负责重置计时窗口，前端通过 `aiWaitMs` 决定交互与推送时机。`defaultEnemy` 系列函数提供了一套可扩展的目标解析抽象，`computerID = -1` 则以极简方式实现了电脑对手的识别。整体方案通过「前端推 + 服务端限流 + 数据库串行化」的组合，在保持简单性的同时获得了良好的并发安全性与用户体验。