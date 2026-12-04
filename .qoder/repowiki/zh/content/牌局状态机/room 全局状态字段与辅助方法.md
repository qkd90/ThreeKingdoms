# room 全局状态字段与辅助方法

<cite>
**本文档引用的文件**
- [rooms.go](file://rooms.go)
- [game.go](file://game.go)
- [flow.go](file://flow.go)
- [skills.go](file://skills.go)
</cite>

## 目录
1. [介绍](#介绍)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖分析](#依赖分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)

## 介绍

本文聚焦 **`room` 结构体**（位于 `game.go`）的**全局字段**及其**配套辅助方法**。`room` 是整个三国杀在线牌局的状态容器，它同时充当：

- **持久化单元**：整个结构被序列化为 JSON 存入 `rooms` 表（见 `rooms.go` 的 `save`/`findMembership`），因此每个字段都参与数据库写入。
- **并发保护契约**：`Code` + `Revision` 组成 ETag，客户端通过 `If-None-Match` 和 `revision` 字段实现乐观锁。
- **待处理动作队列**：一系列 `Pending*` 字段承载"等待其他玩家响应"的状态机（如决斗、决斗的连环结算、无懈可击连锁等）。
- **牌堆与弃牌堆**：`Deck` / `Discard` / `TurnDiscards` 是实际卡牌数据的存储。
- **回合与胜负控制**：`Turn` / `TurnNumber` / `Winning` / `Winner` / `Surrendered` 控制对战流程。

本文逐一解析上述字段的语义、取值范围、读写契约，以及围绕这些字段的辅助方法族。

## 项目结构

`room` 定义在 `game.go`，其字段与方法分散在三处：

- **`game.go`**：`room` 结构体定义、回合/座位/距离/攻击范围/胜负类辅助方法（`seatCount`、`sameTeam`、`alive`、`enemies`、`allies`、`nextSeat`、`nextAliveSeat`、`victorySeat`、`startGame` 等）。
- **`flow.go`**：`applyPending`（待处理链消费入口）、`draw` / `takeTop`（抽牌内部实现）、日志/战斗事件记录、回合结束逻辑。
- **`skills.go`**：`pendingState` 结构、`setPending`、`advancePending`、`resetPending`、`clearPending`（待处理链装配与清空）。

```mermaid
graph TB
    subgraph "状态定义"
        ROOM["room 结构体<br/>game.go"]
        PENDING["pendingState 结构<br/>game.go"]
    end

    subgraph "持久化与 HTTP"
        SAVE["save / findMembership<br/>rooms.go"]
        ACTION["roomAction / apply<br/>rooms.go"]
        VIEW["view(seat)<br/>rooms.go"]
    end

    subgraph "流程控制"
        APPLY_PEND["applyPending<br/>flow.go"]
        DRAW["draw / takeTop<br/>flow.go"]
        SETPND["setPending / advancePending<br/>skills.go"]
        RESET["resetPending / clearPending<br/>skills.go"]
    end

    subgraph "辅助方法"
        HELP["seatCount / sameTeam / alive<br/>distance / attackRange<br/>startGame / dealChoices<br/>game.go"]
    end

    ROOM --> PENDING
    SAVE --> ROOM
    ACTION --> ROOM
    VIEW --> ROOM
    APPLY_PEND --> PENDING
    APPLY_PEND --> ROOM
    DRAW --> ROOM
    SETPND --> PENDING
    RESET --> ROOM
    HELP --> ROOM
```

**图表来源**
- [game.go:200-300](file://game.go#L200-L300)
- [flow.go:1-200](file://flow.go#L1-L200)
- [skills.go:50-90](file://skills.go#L50-L90)

**章节来源**
- [game.go:1-300](file://game.go#L1-L300)
- [rooms.go:1-200](file://rooms.go#L1-L200)

## 核心组件

本节给出 `room` 结构体的完整字段清单与语义，分为若干组。

### 字段分组一览

| 分组 | 字段 | 类型 | 语义说明 |
| --- | --- | --- | --- |
| 版本与会话 | `Version` | `int` | 房间数据格式版本号，反序列化后交由 `normalizeRoom` 做兼容性迁移。 |
| 版本与会话 | `Code` | `string` | 6 位房间号，由 `roomAlphabet` 生成，作为数据库主键。 |
| 版本与会话 | `Revision` | `int` | 每次 `save` 自增，用于客户端 ETag（`"Code-Revision-seat"`）与 `If-None-Match` 条件请求。 |
| 版本与会话 | `Closed` | `bool` | 房间已关闭/已退出大厅（单人对战或两人非对局场景）。 |
| 版本与会话 | `Surrendered` | `bool` | 已有玩家认输。 |
| 待处理链 | `Pending` | `bool` | 是否有"等待响应"的动作正在进行。 |
| 待处理链 | `PendingKind` | `string` | 当前待处理的动作种类（如 `duel`、`nullify`、`dying`、`guhuo`、`strike` 等）。 |
| 待处理链 | `PendingSource` | `int` | 发起该动作的席位。 |
| 待处理链 | `PendingTarget` | `int` | 必须响应的目标席位；`applyPending` 以 `seat != PendingTarget` 做访问控制。 |
| 待处理链 | `PendingAim` | `int` | 需要目标确认的技能目标（如「借刀杀人」中的目标）。 |
| 待处理链 | `PendingDamage` | `int` | 本次待判定的伤害量。 |
| 待处理链 | `PendingGuard` | `int` | 剩余守卫/计数（决斗中 `wushuang` 翻倍、连环推进计数等）。 |
| 待处理链 | `PendingCard` | `*card` | 尚未放入弃牌堆的出牌（响应时暂存于此处）。 |
| 待处理链 | `PendingDeclared` | `string` | 技能声明文本（如「过穿」「古锭刀」声明）。 |
| 待处理链 | `PendingNullCount` | `int` | 无懈可击连锁累计次数，用于判定是否还能继续无懈。 |
| 待处理链 | `PendingQueue` | `[]pendingState` | 待处理链队列，按顺序逐条 `setPending` + 响应完自动 `advancePending`。 |
| 抽牌/等待 | `AwaitingDraw` | `bool` | 当前正在等待客户端返回抽牌结果。 |
| 抽牌/等待 | `DrawCount` | `int` | 待抽取数量（服务端下发给客户端）。 |
| 抽牌/等待 | `ResumeEnd` | `bool` | 主将回合结束后触发（例如「朱雀羽扇」的额外回合），下次 `apply` 时恢复丢弃阶段。 |
| 抽牌/等待 | `ResumeDiscard` | `[]int` | 恢复丢弃阶段时需要弃置的牌 ID 列表。 |
| 牌堆 | `Deck` | `[]card` | 牌堆（牌顶在切片尾部，见 `takeTop`）。 |
| 牌堆 | `Discard` | `[]card` | 弃牌堆（洗牌时整体搬到 `Deck` 并 shuffle）。 |
| 牌堆 | `TurnDiscards` | `[]card` | 当前回合的弃牌缓存（供结算使用，随回合结束清理）。 |
| 最近动作缓存 | `LastDamageCard` | `*card` | 最近造成伤害的牌，供技能联动查询。 |
| 最近动作缓存 | `LastSlashCard` | `*card` | 最近打出的杀，供「诸葛连弩」「青龙偃月刀」等联动。 |
| 最近动作缓存 | `ZhuhaiDone` | `bool` | 界周瑜「英魂」（海瑞/界孙尚香？）等一次性效果标记。 |
| 其他 | `Solo` | `bool` | 是否为单人模式。 |
| 其他 | `TwoVTwo` | `bool` | 是否为 2v2 模式（影响座次顺序 `0→2→1→3`）。 |
| 其他 | `Turn` | `int` | 当前行动者席位。 |
| 其他 | `TurnNumber` | `int` | 当前回合数。 |
| 其他 | `Choices[seatLimit][]string` | `[4][]string` | 为每位玩家分发候选武将 ID 列表，`dealChoices` 填充。 |
| 其他 | `Winning` | `?` | 获胜方相关字段（见下节）。 |
| 其他 | `Log` | `[]string` | 历史消息队列（`record` 维护上限 80 条）。 |
| 其他 | `CombatEvents` | `[]combatEvent` | 公开战斗事件序列（上限 32 条，见 `recordCombat`）。 |
| 其他 | `AINextAt` | `int64` | 下一次 AI 行动的 Unix 毫秒时间戳。 |
| 其他 | `Winner` | `int` | 胜利席位。 |

> 注：`Winning` 字段名在原始结构中未出现，实际生效的是 `Winner`、`Surrendered`、`Closed` 三个布尔/整型字段共同描述"谁赢/是否认输"。若上层视图层另有 `Winning` 派生字段，则属于 view 计算范畴，而非持久化字段。

**章节来源**
- [game.go:200-300](file://game.go#L200-L300)
- [flow.go:400-460](file://flow.go#L400-L460)
- [rooms.go:60-90](file://rooms.go#L60-L90)

## 架构总览

下图展示 `room` 字段与各模块之间的读写关系：**HTTP 接口**调用 `apply` → `applyAction` → `applyPending` / `startTurn` / `endTurn`，其中 `applyPending` 是最复杂的"响应链"处理器；`save` 负责把 `Revision` 自增后落库；`view(seat)` 负责按席位裁剪可见字段。

```mermaid
sequenceDiagram
    participant Client as "客户端"
    participant Server as "server.roomAction"
    participant Room as "room.apply / applyAction"
    participant Pend as "applyPending"
    participant Save as "room.save"
    participant DB as "rooms 表"

    Client->>Server: POST move{code, revision, action}
    Server->>Server: findMembership() 取出 room
    Server->>Server: 校验 code/revision 并发冲突
    Server->>Room: apply(seat, action)
    alt action == skill / question / accept / play
        Room->>Pend: applyPending(seat, action)
        Note over Pend: 读取 Pending* 字段<br/>写回 Discard / draw 手牌
    else action == choose / use
        Room->>Room: applyAction(seat, action)
    end
    Room->>Save: save(ctx, tx)
    Save->>Save: AINextAt = 0; Revision++
    Save->>DB: UPDATE rooms SET state=...
    Save-->>Server: nil
    Server-->>Client: roomResponse{Room: game.view(seat)}
```

**图表来源**
- [rooms.go:230-309](file://rooms.go#L230-L309)
- [flow.go:1-140](file://flow.go#L1-L140)
- [rooms.go:60-90](file://rooms.go#L60-L90)

## 详细组件分析

### 1. 版本与会话字段：`Version`、`Code`、`Revision`、`Closed`、`Surrendered`

- `Version`：初始值为常量 `roomVersion`（当前为 2），仅在创建房间时设置。反序列化后由 `normalizeRoom` 校验；若版本不一致，旧版存档会被重建为 `waiting` 或 `choosing`，并保留 `Code` / `Revision`。
- `Code`：6 位随机字符串，取自 `roomAlphabet`（排除易混淆字符），建表时 `ON CONFLICT(code) DO NOTHING` 保证唯一性。
- `Revision`：每轮 `save` 末尾执行 `g.Revision++`，是乐观锁版本号；客户端通过 HTTP `ETag`（`"Code-Revision-seat"`）与 `If-None-Match` 头实现强一致同步。`roomAction` 中若 `g.Revision != action.Revision`，返回 `StatusConflict`。
- `Closed`：玩家离开大厅且非 `Solo` / `Finished` 时置 `true`，表示房间已关闭但会话仍在。
- `Surrendered`：某玩家认输时置 `true`，用于提前结束牌局。

**章节来源**
- [rooms.go:60-90](file://rooms.go#L60-L90)
- [rooms.go:230-309](file://rooms.go#L230-L309)
- [game.go:12-18](file://game.go#L12-L18)

### 2. 待处理链字段：`Pending*` 族与 `pendingState`

#### 数据结构

`pendingState` 是 `PendingQueue` 的元素类型，包含单个待处理步骤的快照。

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `Kind` | `string` | 动作种类（如 `duel`、`nullify`、`effect`、`guhuo` 等）。 |
| `Source` | `int` | 动作发起者。 |
| `Target` | `int` | 必须响应的目标。 |
| `Aim` | `int` | 需要目标确认的目标。 |
| `Damage` | `int` | 伤害量。 |
| `Guard` | `int` | 守卫计数。 |
| `Declared` | `string` | 技能声明。 |
| `Card` | `*card` | 尚未弃掉的牌（`clearPending` 时会将其送入弃牌堆）。 |
| `Followup` | `bool` | 是否需要后续跟进。 |

`PendingQueue` 的类型即 `[]pendingState`，`json:",omitempty"` 表示空时不序列化。

#### 读写契约（`setPending` / `advancePending` / `resetPending`）

`setPending(p pendingState)` 会同时写入 `Pending`、`PendingKind`、`PendingSource`、`PendingTarget`、`PendingAim`、`PendingDamage`、`PendingGuard`、`PendingDeclared`，并在 `p.Card != nil` 时赋值 `PendingCard`。

`advancePending()` 从 `PendingQueue` 头部取出一项：若为 `effect` 类型则直接 `applyTrickEffect` 并跳过；否则检查 `alive(Target)`，通过 `setPending` 激活，`return` 终止循环；队列耗尽则调用 `resetPending()`。

`resetPending()` 会把 `Pending`、`PendingKind`、`PendingSource`、`PendingTarget`、`PendingAim`、`PendingDamage`、`PendingGuard`、`PendingCard`、`PendingDeclared`、`PendingNullCount` 全部归零。

```mermaid
flowchart TD
    Start(["advancePending"]) --> HasQ{"PendingQueue 非空?"}
    HasQ -->|否| Reset["resetPending() 全字段清零"]
    HasQ -->|是| Take["取出队首 next"]
    Take --> IsEffect{"next.Kind == effect?"}
    IsEffect -->|是| ApplyEffect["applyTrickEffect(Source, Target, Declared)"]
    ApplyEffect --> Continue["continue 取下一条"]
    IsEffect -->|否| Alive{"alive(next.Target)?"}
    Alive -->|否| Continue
    Alive -->|是| Set["setPending(next) 写入 Pending* 字段"]
    Set --> End(["返回"])
```

**图表来源**
- [skills.go:71-98](file://skills.go#L71-L98)

#### 消费入口（`applyPending`）

`applyPending(seat int, action move) error` 是客户端响应待处理动作的统一入口，其关键逻辑包括：

1. **权限校验**：`seat != g.PendingTarget` 时直接返回 `StatusConflict("请等待其他角色响应")`。
2. **action 分派**：`skill` → `useSkill`；`question` → `resolveQuestion`（仅 `PendingKind == "guhuo"`）；`accept` → `acceptPending`；其他非法值返回 `StatusConflict("请先完成当前响应")`。
3. **play 分支**：校验手牌存在性与 `playableAs` 有效性；从手牌移除并加入弃牌堆；根据 `PendingKind` 决定目标 `target`（`strike/archery/savage/duel/luanwu/tiaoxin/collateral/nullify` 时 target = `PendingSource`）。
4. **`longdan` 特例**：若当前玩家有 `longdan` 且打出内容为 `jink↔slash`，则调用 `chongzhen`。
5. **`nullify` 连锁**：`PendingNullCount++`，将牌加入弃牌堆、调用 `yajiaoCheck`、`onCardLost`、`setPending(pendingState{..., Kind:"nullify", ...})`，再调用 `canNullify(owner)` 判断是否继续连锁。
6. **通用收尾**：`Discard` 追加、`afterHandLost`、`yajiaoCheck`、`onCardLost`，然后根据 `kind` 分支：`strike/archery`（`PendingGuard--` 或 `afterGuard`）、`savage`（`advancePending`）、`duel`（需打出杀、`wushuang` 使 `guard=2`）、`luanwu/tiaoxin`（`advancePending`）、`collateral`（需杀、`startAttack`）、`dying`（`heal(1)` 后存活则 `advancePending`）。

**章节来源**
- [flow.go:1-140](file://flow.go#L1-L140)
- [skills.go:50-98](file://skills.go#L50-L98)

### 3. 抽牌/等待字段：`AwaitingDraw`、`DrawCount`、`ResumeEnd`、`ResumeDiscard`

- `AwaitingDraw`：当服务端需要客户端选择要抽取的牌时置 `true`，避免其他请求干扰。
- `DrawCount`：服务端下发的抽牌数量，与 `AwaitingDraw` 成对使用。
- `ResumeEnd`：`endTurn` 中若 `zhuhaiTrigger(seat)` 返回真，则置 `true` 并保存 `ResumeDiscard`，延后到下一次 `apply` 成功后再走 `endTurn`。
- `ResumeDiscard`：`[]int` 形式的弃牌 ID 列表，供 `endTurn` 中校验 `len(discardIDs) == excess`。

`normalDraw(seat int)` 会将 `AwaitingDraw` 复位为 `false` 并调用 `draw(seat, DrawCount)`；`draw(seat, count)` 循环调用 `takeTop` 把手牌追加到手牌；`takeTop()` 在 `Deck` 为空时把 `Discard` 洗回 `Deck` 并 shuffle。

```mermaid
flowchart TD
    ND(["normalDraw"]) --> SetFalse["AwaitingDraw = false"]
    SetFalse --> Loop["draw(seat, DrawCount) 循环"]
    Loop --> Top["takeTop()"]
    Top --> Empty{"Deck 为空?"}
    Empty -->|是| DiscardEmpty{"Discard 也为空?"}
    DiscardEmpty -->|是| ReturnNo["返回 false 不抽到牌"]
    DiscardEmpty -->|否| Shuffle["Discard 移入 Deck 并 shuffle"]
    Shuffle --> Pop["弹出牌顶"]
    Empty -->|否| Pop
    Pop --> Hand["append 手牌"]
    Hand --> Loop
```

**图表来源**
- [flow.go:400-425](file://flow.go#L400-L425)

**章节来源**
- [flow.go:400-425](file://flow.go#L400-L425)

### 4. 牌堆字段：`Deck`、`Discard`、`TurnDiscards`

- `Deck`：`[]card`，牌顶位于切片尾部（`takeTop` 中 `last := len(g.Deck)-1`），首次构建在 `startGame` 中由 `standardDeck` 拼接而成并 `rand.Shuffle`。
- `Discard`：`[]card`，弃牌堆；在 `applyPending` 中统一 `append` 进入弃牌堆；在 `takeTop` 中被整体替换为新的 `Deck`。
- `TurnDiscards`：`[]card`，当前回合弃牌收集器，`endTurn` 中 `append` 进弃牌堆与 `TurnDiscards`。

**章节来源**
- [game.go:463-485](file://game.go#L463-L485)
- [flow.go:405-425](file://flow.go#L405-L425)

### 5. 最近动作缓存：`LastDamageCard`、`LastSlashCard`、`ZhuhaiDone`

这三个指针/布尔字段用于技能联动追踪最近一次出牌与特殊标志：

- `LastDamageCard *card`：最近造成伤害的那张牌。
- `LastSlashCard *card`：最近打出的杀。
- `ZhuhaiDone bool`：某种一次性效果的完成标记（如特定技能的单次触发）。

它们在出牌路径中被读写（如 `applyPending` 中 `recordCombat` 记录战斗事件后，技能逻辑会回填到这两个字段）。

**章节来源**
- [flow.go:50-140](file://flow.go#L50-L140)

### 6. 其他字段：`Solo`、`TwoVTwo`、`Turn`、`TurnNumber`、`Choices`、`Winning`、`Log`、`CombatEvents`、`AINextAt`、`Winner`

- `Solo`：`createRoom` 时按 `input.Mode == "solo"` 设置；`removeComputer` 中会反转它为 `false`。
- `TwoVTwo`：`createRoom` 按 `input.Mode == "team"` 设置；也决定 `seatCount()` 返回值与 `nextSeat` 的顺序。
- `Turn` / `TurnNumber`：`startGame(first)` 中 `startTurn(first)` 初始化，`endTurn` 结束时切换。
- `Choices`：`[seatLimit][]string`，`dealChoices` 填充每名玩家的 5 个候选武将 ID。
- `Log`：`record` 维护，超过 80 条时前移覆盖（滑动窗口）。
- `CombatEvents`：`recordCombat` 维护，超过 32 条时前移覆盖。
- `AINextAt`：`save` 中根据用户设置 `ai_delay_ms` 重置为"现在+延迟"；`roomAction` 的 `advance-ai` 路径用 `<= time.Now().UnixMilli()` 判定已到点。
- `Winner`：胜利席位，用于胜负判定。

**章节来源**
- [game.go:463-485](file://game.go#L463-L485)
- [game.go:567-600](file://game.go#L567-L600)
- [flow.go:430-460](file://flow.go#L430-L460)

### 7. 辅助方法族

下表汇总各辅助方法的签名与返回值语义。

| 方法 | 签名 | 返回值与语义 |
| --- | --- | --- |
| `seatCount` | `(g *room) seatCount() int` | 2v2 返回 4（`seatLimit`），否则返回 2。 |
| `sameTeam` | `(g *room) sameTeam(a, b int) bool` | 非 2v2 时 `a==b` 同队；2v2 时 `(a<2)==(b<2)`。 |
| `alive` | `(g *room) alive(seat int) bool` | 索引合法且 `Players[seat].Dead` 为假时返回真。 |
| `enemies` | `(g *room) enemies(seat int) []int` | 返回当前活着的敌方席位切片。 |
| `allies` | `(g *room) allies(seat int) []int` | 返回当前活着的友方席位切片。 |
| `nextSeat` | `(g *room) nextSeat(seat int) int` | 非 2v2 返回 `1-seats`；2v2 返回 `0→2→1→3`。 |
| `nextAliveSeat` | `(g *room) nextAliveSeat(seat int) int` | 沿 `nextSeat` 跳找到下一个活着的人，找不到返回 -1。 |
| `ringDistance` | `(g *room) ringDistance(a, b int) int` | 环形距离：`min(|a-b|, n-|a-b|)`。 |
| `distance` | `(g *room) distance(from, to int) int` | 基于 `ringDistance` 并叠加马/技能修正后最小为 1。 |
| `attackRange` | `(g *room) attackRange(seat int) int` | 等价 `weaponRange(seat)`。 |
| `maxEnemyHP` | `(g *room) maxEnemyHP(seat int) int` | 所有敌方 HP 的最大值（默认 0）。 |
| `teamAlive` | `(g *room) teamAlive(seat int) bool` | 队伍中任意席位活着返回真。 |
| `victorySeat` | `(g *room) victorySeat(defeated int) int` | 击败者的对手方席位（2v2 按半场，非 2v2 返回 `1-defeated`）。 |
| `startGame` | `(g *room) startGame(first int)` | 构造 `Deck`、shuffle、每人发 4 张、`Phase=playing`、`startTurn(first)`。 |
| `draw` | `(g *room) draw(seat, count int)` | 循环 `takeTop` 把牌追加到手牌。 |
| `takeTop` | `(g *room) takeTop() (card, bool)` | 弹牌顶；空时把 `Discard` 洗回 `Deck` 再弹。 |
| `record` | `(g *room) record(message string)` | 维护日志滑动窗口（上限 80）。 |
| `recordCombat` | `(g *room) recordCombat(event combatEvent)` | 维护战斗事件滑动窗口（上限 32）。 |
| `setPending` | `(g *room) setPending(p pendingState)` | 写入 `Pending*` 全部字段。 |
| `advancePending` | `(g *room) advancePending()` | 从 `PendingQueue` 推进一条，耗尽则 `resetPending`。 |
| `resetPending` | `(g *room) resetPending()` | 清零 `Pending*` 全字段。 |
| `clearPending` | `(g *room) clearPending()` | 把 `PendingCard` 打入弃牌堆、清空 `PendingQueue`、`resetPending`。 |
| `dealChoices` | `(g *room) dealChoices()` | 为每位在座玩家分配 5 个不重复候选武将。 |

#### 座次与距离算法

`distance` 的修正规则如下：

- 基础距离 = `ringDistance(from, to)`。
- `from` 拥有 `mashu`（吗啡/马术类）→ `-1`。
- `from` 拥有 `yicong`（衣冠）且 `Players[from].HP > 2` → `-1`。
- `from` 持有 `HorseMinus`（-1 马）→ `-1`。
- `to` 持有 `HorsePlus`（+1 马）→ `+1`。
- `to` 拥有 `yicong` 且 `Players[to].HP <= 2` → `+1`。
- 最终至少为 1。

```mermaid
flowchart TD
    Start(["distance(from, to)"]) --> Base["d = ringDistance(from, to)"]
    Base --> Mashu{"from 有 mashu?"}
    Mashu -->|是| Dec1["d--"]
    Mashu -->|否| YCFrom{"from 有 yicong 且 HP>2?"}
    Dec1 --> YCFrom
    YCFrom -->|是| Dec2["d--"]
    YCFrom -->|否| HMin{"from 有 HorseMinus?"}
    Dec2 --> HMin
    HMin -->|是| Dec3["d--"]
    HMin -->|否| HPlus{"to 有 HorsePlus?"}
    Dec3 --> HPlus
    HPlus -->|是| Inc1["d++"]
    HPlus -->|否| YCTo{"to 有 yicong 且 HP<=2?"}
    Inc1 --> YCTo
    YCTo -->|是| Inc2["d++"]
    YCTo -->|否| Clamp["d = max(d, 1)"]
    Inc2 --> Clamp
    Clamp --> Return(["返回 d"])
```

**图表来源**
- [game.go:424-459](file://game.go#L424-L459)

#### `startGame` 流程

`startGame(first)` 先清空 `Deck`，再从 `standardDeck` 逐个拼 `card{ID: len(Deck)+1, Kind, Suit, Rank}`，随后 `rand.Shuffle`，然后对 `range seatCount()` 每人调用 `draw(i, 4)`，最后 `Phase = playing`、按 2v2 打印不同开场日志并 `startTurn(first)`。

```mermaid
flowchart TD
    Start(["startGame(first)"]) --> Init["Deck = nil"]
    Init --> Build["遍历 standardDeck 拼接 card"]
    Build --> Shuffle["rand.Shuffle(len(Deck), ...)"]
    Shuffle --> Deal["for i in range seatCount(): draw(i, 4)"]
    Deal --> Phase["Phase = playing"]
    Phase --> Log{"TwoVTwo?"}
    Log -->|是| Log2["record('四方入席，对战开始')"]
    Log -->|否| Log1["record('双方已选定武将，对战开始')"]
    Log2 --> Turn["startTurn(first)"]
    Log1 --> Turn
    Turn --> End(["返回"])
```

**图表来源**
- [game.go:463-485](file://game.go#L463-L485)

**章节来源**
- [game.go:211-460](file://game.go#L211-L460)
- [skills.go:50-98](file://skills.go#L50-L98)

## 依赖分析

`room` 字段与方法之间的依赖关系如下：`roomAction` 依赖 `findMembership` 与 `save`；`save` 依赖 `AI N extAt` 与 `Revision`；`applyPending` 依赖 `Pending*`、`Discard`、`hand`、`playableAs`；`draw` / `takeTop` 依赖 `Deck` / `Discard`；`distance` 依赖 `ringDistance` 与装备/技能查询；`startGame` 依赖 `deck` 数据源与 `draw`。

```mermaid
classDiagram
    class room {
        +int Version
        +string Code
        +int Revision
        +string Phase
        +[]string Choices
        +bool Solo
        +bool TwoVTwo
        +player Players
        +int Turn
        +int TurnNumber
        +bool Pending
        +string PendingKind
        +int PendingSource
        +int PendingTarget
        +int PendingAim
        +int PendingDamage
        +int PendingGuard
        +card PendingCard
        +string PendingDeclared
        +int PendingNullCount
        +[]pendingState PendingQueue
        +bool AwaitingDraw
        +int DrawCount
        +[]card Deck
        +[]card Discard
        +[]card TurnDiscards
        +card LastDamageCard
        +card LastSlashCard
        +bool ResumeEnd
        +[]int ResumeDiscard
        +bool ZhuhaiDone
        +[]string Log
        +[]combatEvent CombatEvents
        +int64 AINextAt
        +int Winner
        +bool Surrendered
        +bool Closed
        +seatCount() int
        +sameTeam(a,b) bool
        +alive(seat) bool
        +enemies(seat) []int
        +allies(seat) []int
        +nextSeat(seat) int
        +nextAliveSeat(seat) int
        +ringDistance(a,b) int
        +distance(from,to) int
        +attackRange(seat) int
        +maxEnemyHP(seat) int
        +teamAlive(seat) bool
        +victorySeat(defeated) int
        +startGame(first)
        +draw(seat,count)
        +dealChoices()
    }

    class pendingState {
        +string Kind
        +int Source
        +int Target
        +int Aim
        +int Damage
        +int Guard
        +string Declared
        +card Card
        +bool Followup
    }

    class player {
        +int64 ID
        +string Name
        +string Role
        +int HP
        +int MaxHP
        +[]card Hand
        +card Weapon
        +card Armor
        +card HorsePlus
        +card HorseMinus
    }

    class combatEvent {
        +int ID
        +int Source
        +int Target
        +string Card
        +string Suit
        +int Rank
        +string Skill
        +bool Response
    }

    room --> pendingState : "PendingQueue 元素"
    room --> player : "Players[]"
    room --> combatEvent : "CombatEvents[]"
```

**图表来源**
- [game.go:200-300](file://game.go#L200-L300)

## 性能考量

- **日志与事件滑动窗口**：`record` 与 `recordCombat` 使用固定上限（80 与 32）的数组拷贝实现 O(n) 前移，避免无界增长；这对频繁落盘的 JSON 序列化有显著收益。
- **`save` 中的 `Revision++`**：每次持久化必然伴随 JSON 序列化开销，应尽量减少同一帧内多次 `save`（应用层已通过事务批量操作）。
- **`Deck` / `Discard` shuffle**：`takeTop` 中当牌堆为空时会把整段 `Discard` 搬入 `Deck` 并调用 `rand.Shuffle`，复杂度 O(n)；极端长局中应关注弃牌堆总量。
- **`nextAliveSeat` 循环**：最坏 O(seatCount)，由于席位最多 4，可视为常数。
- **`distance` 的纯函数特性**：无副作用、只做算术比较，适合在 AI 决策内大量调用（`aiAttackTarget` 中即为每敌一次）。

## 故障排查指南

| 现象 | 可能原因 | 排查位置 |
| --- | --- | --- |
| 客户端报 `Revision 冲突` | 多端同时操作同一房间，`roomAction` 检测到 `g.Revision != action.Revision`。 | [rooms.go:260-290](file://rooms.go#L260-L290) |
| 客户端报 `请等待其他角色响应` | 响应了非自己的 `PendingTarget` 的待处理动作。 | [flow.go:5-10](file://flow.go#L5-L10) |
| 客户端报 `这张牌不在你的手牌中` | `applyPending` 中手牌查不到指定 `CardID`。 | [flow.go:30-40](file://flow.go#L30-L40) |
| 客户端报 `这张牌不能用于当前响应` | `playableAs` 返回空字符串。 | [flow.go:35-42](file://flow.go#L35-L42) |
| 无懈可击无法连锁 | `PendingNullCount` 未被正确递增或未重新 `setPending`。 | [flow.go:55-80](file://flow.go#L55-L80) |
| 抽牌失败 | `Deck` 与 `Discard` 均为空，`takeTop` 返回 `false`。 | [flow.go:415-425](file://flow.go#L415-L425) |
| 日志/事件丢失 | 超过上限后被滑动覆盖（`record` 80、`recordCombat` 32）。 | [flow.go:430-460](file://flow.go#L430-L460) |
| 旧版存档无法加载 | `Version != roomVersion`，`normalizeRoom` 会把牌局重置为 `waiting` / `choosing`。 | [game.go:485-560](file://game.go#L485-L560) |

**章节来源**
- [rooms.go:260-290](file://rooms.go#L260-L290)
- [flow.go:5-460](file://flow.go#L5-L460)
- [game.go:485-560](file://game.go#L485-L560)

## 结论

`room` 结构体是一个**自包含的牌局状态机**：`Version` / `Code` / `Revision` 提供了可复现、可并发保护的持久化身份；一整套 `Pending*` 字段与 `pendingState` / `setPending` / `advancePending` / `resetPending` 构成了完整的"待处理动作链"语义；`Deck` / `Discard` / `TurnDiscards` 承载实际卡牌流；`startGame`、`draw`、`takeTop` 实现了标准化的发牌与洗牌；而 `seatCount`、`sameTeam`、`alive`、`enemies`、`allies`、`nextSeat`、`nextAliveSeat`、`ringDistance`、`distance`、`attackRange`、`maxEnemyHP`、`teamAlive`、`victorySeat` 则把"座位模型"与"距离/攻击模型"封装为纯函数式工具，让上层业务逻辑保持清晰。理解这些字段与方法之间的读写契约，是阅读与维护本项目的关键。