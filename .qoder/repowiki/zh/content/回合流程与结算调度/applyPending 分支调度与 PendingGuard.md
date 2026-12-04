# applyPending 分支调度与 PendingGuard

<cite>
**本文档引用的文件**   
- [flow.go](file://flow.go)
- [rooms.go](file://rooms.go)
- [game.go](file://game.go)
- [skills.go](file://skills.go)
- [skill_actions.go](file://skill_actions.go)
- [main.go](file://main.go)
</cite>

## 目录

1. [引言](#引言)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 引言

本文档聚焦 `applyPending` 的分支调度机制，围绕响应式锦囊、技能发动与牌局状态之间的调用链展开说明。读者将了解：

- `action.Action == "skill" / "question" / "accept" / "play" / "leave"` 在 `rooms.go roomAction → game.apply → flow.go applyPending` 中的完整流转路径；
- `pendingState` 各关键字段如何驱动 `useSkill`、`resolveQuestion`、`acceptPending`、`advancePending`、`resolveNullify`；
- `PendingGuard` 防御倍率的计算规则及其对 `play`/`use` 动作的影响；
- `resolveQuestion`、`acceptPending`、`advancePending` 的输入参数、前置校验、返回值与循环等待语义。

## 项目结构

本仓库是一个基于 Go 的单进程服务器实现，房间状态以 JSON 形式持久化到 SQLite。与 `applyPending` 相关的文件职责划分如下：

| 文件 | 角色 | 与 `applyPending` 的关系 |
|---|---|---|
| [main.go](file://main.go) | HTTP 路由入口 | 挂载 `/api/room/action`，最终调用房间处理函数 |
| [rooms.go](file://rooms.go) | 房间写入接口 | `roomAction` 解析请求、校验版本，并转发到 `game.apply` |
| [game.go](file://game.go) | 牌局结构与通用方法 | 定义 `pendingState`、`room`、`move` 等类型；`apply` 是动作分发中枢 |
| [flow.go](file://flow.go) | 流程与响应逻辑 | 核心实现 `applyPending` 以及 `acceptPending`、`yajiaoCheck` 等 |
| [skills.go](file://skills.go) | 技能相关流程 | 提供 `startPending`、`setPending`、`advancePending`、`clearPending`、`startTrick`、`resolveNullify` 等 |
| [skill_actions.go](file://skill_actions.go) | 技能动作生成与 `useSkill` | 生成可发动技能列表，并在部分技能中主动挂起待决响应 |

```mermaid
graph TB
    HTTP["HTTP 客户端"]
    Main["main.go<br/>路由与请求入口"]
    Rooms["rooms.go<br/>roomAction 写房"]
    Game["game.go<br/>apply 分发"]
    Flow["flow.go<br/>applyPending 分支调度"]
    Skills["skills.go<br/>pending 队列与无懈结算"]
    SkillActions["skill_actions.go<br/>useSkill 与技能动作"]

    HTTP --> Main
    Main --> Rooms
    Rooms --> Game
    Game --> Flow
    Flow --> Skills
    Flow --> SkillActions
    Skills --> Flow
```

**图表来源**   
- [main.go:130-190](file://main.go#L130-L190)
- [rooms.go:216-300](file://rooms.go#L216-L300)
- [flow.go:10-130](file://flow.go#L10-L130)
- [game.go:150-200](file://game.go#L150-L200)
- [skills.go:29-110](file://skills.go#L29-L110)
- [skill_actions.go:375-677](file://skill_actions.go#L375-L677)

**章节来源**   
- [main.go:130-190](file://main.go#L130-L190)
- [rooms.go:216-300](file://rooms.go#L216-L300)
- [game.go:150-200](file://game.go#L150-L200)

## 核心组件

`applyPending` 是玩家在当前待决响应阶段提交动作的统一入口。它同时承担四件事：

1. 权限校验：确认席位等于 `g.PendingTarget`；
2. 动作分流：根据 `action.Action` 分别走向 `useSkill`、`resolveQuestion`、`acceptPending` 或 `play`；
3. 出牌校验：当为 `play` 时，检查手牌是否存在、能否用于当前响应；
4. 结果推进：根据 `g.PendingKind`、`g.PendingGuard`、`g.PendingSource` 完成伤害、丢弃、转移决斗发起者或重新挂起。

与之协作的底层组件包括：

| 组件 | 所在文件 | 责任 |
|---|---|---|
| `move` | [game.go](file://game.go) | 客户端动作载体，包含 `Code`、`Revision`、`Action`、卡牌、目标等字段 |
| `pendingState` | [game.go](file://game.go) | 描述一个待决响应的快照，供队列和恢复使用 |
| `setPending` | [skills.go](file://skills.go) | 把 `pendingState` 同步到 `room` 的全局 pending 标记 |
| `advancePending` | [skills.go](file://skills.go) | 消费 `PendingQueue` 并切换到下一个待决目标 |
| `clearPending` / `resetPending` | [skills.go](file://skills.go) | 清理待决卡与全部 pending 标志 |
| `resolveNullify` | [skills.go](file://skills.go) | 依据无懈可击计数奇偶决定锦囊生效或被抵消 |

**章节来源**   
- [flow.go:10-120](file://flow.go#L10-L120)
- [game.go:130-200](file://game.go#L130-L200)
- [skills.go:29-110](file://skills.go#L29-L110)

## 架构总览

以下序列图展示从 HTTP 请求到 `applyPending` 分发的端到端调用链。

```mermaid
sequenceDiagram
    participant Client as "HTTP 客户端"
    participant Main as "main.go 路由层"
    participant Room as "rooms.go roomAction"
    participant Game as "game.go apply"
    participant Flow as "flow.go applyPending"
    participant Skill as "skill_actions.go useSkill"
    participant Skil as "skills.go advancePending"

    Client->>Main: POST /api/room/action
    Main->>Room: 调用 roomAction
    Room->>Room: 读取 JSON 与用户座位
    Room->>Game: 调用 game.apply(seat, action)
    Game->>Flow: 进入 applyPending(seat, action)
    alt 动作是 skill
        Flow->>Skill: useSkill(seat, action)
        Skill->>Skil: 可能调用 startPending 或 advancePending
        Skill-->>Flow: 返回 nil 或错误
    else 动作是 question
        Flow->>Flow: resolveQuestion(seat)
    else 动作是 accept
        Flow->>Flow: acceptPending(seat)
    else 动作为 play
        Flow->>Flow: 校验手牌与有效效果
        Flow->>Skil: advancePending()
        Flow-->>Client: 返回最新房间状态
    end
```

**图表来源**   
- [main.go:130-190](file://main.go#L130-L190)
- [rooms.go:216-300](file://rooms.go#L216-L300)
- [flow.go:10-130](file://flow.go#L10-L130)
- [skill_actions.go:375-677](file://skill_actions.go#L375-L677)
- [skills.go:71-110](file://skills.go#L71-L110)

**章节来源**   
- [main.go:130-190](file://main.go#L130-L190)
- [rooms.go:216-300](file://rooms.go#L216-L300)
- [flow.go:10-130](file://flow.go#L10-L130)

## 详细组件分析

### pending 结构体关键字段

`pendingState` 是待决响应的不可变快照，`setPending` 将其读入全局 pending 字段，而 `advancePending` 则把它当作下一项任务执行。`currentSpec` 会从中再生成一个快照，便于序列化与回放。

| 字段 | 类型 | 含义 | 典型来源 |
|---|---|---|---|
| `Kind` | `string` | 待决类型，如 `strike`、`archery`、`savage`、`duel`、`luanwu`、`tiaoxin`、`collateral`、`nullify`、`guhuo`、`dying` | `startPending`、`startPendingMulti`、`startAttack` |
| `Source` | `int` | 发起方座号 | `startPending(kind, source, target, damage)` |
| `Target` | `int` | 当前需要响应的座号 | `startPending(kind, source, target, damage)` |
| `Aim` | `int` | 原始目标，尤其在 `duel` 中保留决斗对象 | `startPending(kind, source, target, damage)` |
| `Damage` | `int` | 默认伤害量 | `startPending(kind, source, target, damage)`、`startAreaTrick` |
| `Guard` | `int` | 防御倍率：`strike` 或 `archery` 需打出多少张闪，`duel` 需多少张杀 | `startPending` 初始为 `1`，被 `wushuang` 修改为 `2` |
| `Declared` | `string` | 已声明的动作名称，例如 `"slash"`、`"duel"`、`"tiaoxin"`、`"collateral"` | `startAttack`、`startTrick`、`applyTrickEffect` |
| `Card` | `*card` | 关联牌，如 `guhuo`、`dismantlement`、`indulgence`、`supply_shortage` | `startTrick`、`skill_actions.go guhuo` |
| `Followup` | `bool` | 是否为群体锦囊中的后续条目 | `startAreaTrick` |

除快照外，`room` 上还维护实时 pending 标记，供前端判断是否处于响应状态。

| `room.pending` 字段 | 类型 | 含义 |
|---|---|---|
| `Pending` | `bool` | 牌局是否处于待决响应 |
| `PendingKind` | `string` | 与 `pendingState.Kind` 同步 |
| `PendingSource` | `int` | 与 `pendingState.Source` 同步 |
| `PendingTarget` | `int` | 实际允许提交请求的座号 |
| `PendingAim` | `int` | 原始目标 |
| `PendingDamage` | `int` | 与 `pendingState.Damage` 同步 |
| `PendingGuard` | `int` | 剩余需打出的次数 |
| `PendingCard` | `*card` | 待决牌，如判定的延时锦囊 |
| `PendingDeclared` | `string` | 与 `pendingState.Declared` 同步 |
| `PendingNullCount` | `int` | 已提交的无懈可击数量 |
| `PendingQueue` | `[]pendingState` | 批量待决目标的有序队列 |

**章节来源**   
- [game.go:130-200](file://game.go#L130-L200)
- [skills.go:29-110](file://skills.go#L29-L110)
- [game.go:1350-1505](file://game.go#L1350-L1505)

### applyPending 分支流程图

```mermaid
flowchart TD
    Entry(["应用 applyPending"]) --> CheckSeat{"座位等于<br/>PendingTarget?"}
    CheckSeat -- "否" --> RejectSeat["返回冲突错误<br/>请等待其他角色响应"]
    CheckSeat -- "是" --> ActionKind{"action.Action 类型"}

    ActionKind -- "skill" --> UseSkill["调用 useSkill 进入技能响应"]
    ActionKind -- "question" --> Question{"PendingKind 为 guhuo?"}
    Question -- "否" --> RejectQuestion["返回冲突错误<br/>当前不能质疑"]
    Question -- "是" --> ResolveQ["调用 resolveQuestion"]
    ActionKind -- "accept" --> Accept["调用 acceptPending"]
    ActionKind -- "play" --> PlayStep["进入 play 响应逻辑"]
    ActionKind -- "其他值" --> RejectOther["返回冲突错误<br/>请先完成当前响应"]

    PlayStep --> FindCard["按 CardID 查找手牌"]
    FindCard --> CardFound{"手牌存在?"}
    CardFound -- "否" --> RejectCard["返回参数错误<br/>这张牌不在手牌中"]
    CardFound -- "是" --> EffCheck["调用 playableAs 判定效果"]
    EffCheck --> EffValid{"效果非空?"}
    EffValid -- "否" --> RejectEff["返回冲突错误<br/>这张牌不能用于当前响应"]
    EffValid -- "是" --> RemoveCard["弃置手牌并记录事件"]
    RemoveCard --> NullifyCheck{"PendingKind 为 nullify?"}

    NullifyCheck -- "是" --> Nullify["递增 PendingNullCount<br/>追加弃牌，必要时 resolveNullify"]
    NullifyCheck -- "否" --> KindSwitch{"按 PendingKind 分支"}

    KindSwitch -- "strike 或 archery" --> Strike{"PendingGuard 大于 1?"}
    Strike -- "是" --> GuardDec["递减 PendingGuard<br/>不推进"]
    Strike -- "否" --> AdvanceStrike["advancePending + afterGuard"]

    KindSwitch -- "duel" --> DuelCheck{"打出了 slash?"}
    DuelCheck -- "否" --> RejectDuel["返回冲突错误<br/>决斗需要打出杀"]
    DuelCheck -- "是" --> DuelGuard{"PendingGuard 大于 1?"}
    DuelGuard -- "是" --> DuelGuardDec["递减 PendingGuard"]
    DuelGuard -- "否" --> DuelSwitch["转移决斗发起者<br/>并按无双设置新 PendingGuard"]

    KindSwitch -- "savage / luanwu / tiaoxin / collateral / dying" --> OtherAdvance["advancePending<br/>再按效果执行"]

    OtherAdvance --> End(["返回 nil 或错误"])
    RejectSeat --> End
    RejectQuestion --> End
    ResolveQ --> End
    Accept --> End
    RejectCard --> End
    RejectEff --> End
    GuardDec --> End
    AdvanceStrike --> End
    DuelGuardDec --> End
    DuelSwitch --> End
```

**图表来源**   
- [flow.go:10-130](file://flow.go#L10-L130)

**章节来源**   
- [flow.go:10-130](file://flow.go#L10-L130)

### action 类型枚举与调用链

`applyPending` 只显式识别四种上层动作，并将其它未匹配动作视为“未完成当前响应”。

| `action.Action` | 行为 | 返回语义 | 主要副作用 |
|---|---|---|---|
| `skill` | 委派给 `useSkill` | 直接返回 `useSkill` 的结果 | 可能生成新的待决或推进队列 |
| `question` | 仅允许 `guhuo` 类型 | 总是返回 `nil` | 调用 `resolveQuestion` |
| `accept` | 表示接受本次待决 | 总是返回 `nil` | 调用 `acceptPending` |
| `play` | 打出当前手牌参与响应 | 成功时返回 `nil` | 弃牌、记录战斗事件、更新 `PendingGuard` 或推进 |
| 其它值 | 被视为无效响应 | 返回冲突错误 | 无副作用 |

HTTP 层的动作路由由 `roomAction` 负责。其关键约束是：

- `ai-step` 类动作会走 AI 流程而不触发普通响应；
- 非 AI 动作会校验 `code` 与 `revision`；
- `leave` 不会继续进入 `game.apply`，而是在 `rooms.go` 中直接做房间成员或房间删除；
- 成功应用的请求会在事务内 `save` 后回推 `chooseAI`。

因此，`play` 不是独立 API，而是通过同一个 `POST /api/room/action` 传入 `Action` 为 `play` 的动作来完成响应。

```mermaid
classDiagram
    class Move {
        +string Code
        +int Revision
        +string Action
        +string Skill
        +string Choice
        +int Target
        +[]int Targets
        +[]int CardIDs
    }

    class PendingState {
        +string Kind
        +int Source
        +int Target
        +int Aim
        +int Damage
        +int Guard
        +string Declared
        +*card Card
        +bool Followup
    }

    class Room {
        +bool Pending
        +string PendingKind
        +int PendingSource
        +int PendingTarget
        +int PendingDamage
        +int PendingGuard
        +*card PendingCard
        +string PendingDeclared
        +int PendingNullCount
        +[]PendingState PendingQueue
    }

    Room "1" o-- "*" PendingState : "PendingQueue"
    Move --> Room : "由 apply 分发到 applyPending"
```

**图表来源**   
- [game.go:130-200](file://game.go#L130-L200)
- [flow.go:10-130](file://flow.go#L10-L130)
- [rooms.go:216-300](file://rooms.go#L216-L300)

**章节来源**   
- [flow.go:10-130](file://flow.go#L10-L130)
- [rooms.go:216-300](file://rooms.go#L216-L300)

### PendingGuard 防御倍率与 on-guard 语义

`PendingGuard` 控制“同一效果还需重复消耗多少次”，而非简单的有无防御。其典型场景有两条路径：

**路径一：`strike` 与 `archery`**

- 每打出一张有效的闪，若 `PendingGuard > 1`，则只递减并立即返回，不再推进到下一个目标；
- 当 `PendingGuard` 归零后，才调用 `advancePending()`，然后执行 `afterGuard(source, seat, played, kind)`；
- 这意味着群体锦囊可以要求多个目标各自付出一次闪，且每个目标的 `Guard` 单独递减。

**路径二：`duel`**

- 响应时必须打出杀，否则会返回冲突错误；
- 若 `PendingGuard > 1`，同样只递减并结束本次响应；
- 否则交换决斗发起者与当前响应者，并以 `source` 成为新发起者，`seat` 成为新目标；
- 基础倍率为 `1`，但若新发起者拥有 `wushuang`，则把 `PendingGuard` 设为 `2`；
- 这使“无双”下的决斗变为每次需要两张杀。

此外，`startTrick` 与 `applyTrickEffect` 在遇到真正需要响应的目标时会调用 `startNullify`，此时 `PendingGuard` 不参与；无懈可击计数完全由 `PendingNullCount` 控制。

| 场景 | 初始 `PendingGuard` | 每轮 `play` 变化 | 归零后的行为 |
|---|---|---|---|
| `strike` | `1` | 满足时减 1 | `advancePending` 并执行 `afterGuard` |
| `archery` | `1` | 满足时减 1 | `advancePending` 并执行 `afterGuard` |
| `duel` | `1`，源发 `wushuang` 时 `2` | 满足时减 1 | 转移发起者并重置守卫 |
| `savage`、`luanwu`、`tiaoxin`、`collateral`、`dying` | `1` | 通常一次响应即推进 | 直接 `advancePending` |
| `nullify` | 不使用 | 不适用 | 由 `PendingNullCount` 决定是否取消 |
| `guhuo` | 不适用 | 不适用 | 由 `acceptPending` 决定 |

**章节来源**   
- [flow.go:60-115](file://flow.go#L60-L115)
- [skills.go:29-35](file://skills.go#L29-L35)
- [skills.go:245-285](file://skills.go#L245-L285)

### resolveQuestion 的行为

`resolveQuestion` 只在 `action.Action == "question"` 且 `g.PendingKind == "guhuo"` 时被调用。此时前置条件由 `applyPending` 保证，因此内部无需再次校验席位和类型。

其行为特点如下：

- 不接受 `hit`、`pass` 之类的额外选择；
- 一旦调用就立即返回 `nil`；
- 具体业务逻辑位于 `resolveQuestion`，通常用于处理“古锭刀”的额外响应，例如根据已声明牌名进一步推进行为。

由于它不设置新的 `Pending`，也不修改 `PendingQueue`，正常情况下不会自行导致循环等待；真正的待决状态由上游调用点控制。

**章节来源**   
- [flow.go:15-25](file://flow.go#L15-L25)
- [skills.go:1205-1250](file://skills.go#L1205-L1250)

### acceptPending 的行为

`acceptPending` 的核心语义是“接受本次待决但不打出任何牌”。它先取出 `PendingKind`、`PendingSource`、`PendingDamage`、`PendingDeclared` 和 `PendingCard`，再按类型分流：

| `PendingKind` | 行为 | 是否再次写入 pending |
|---|---|---|
| `nullify` | 立即进入 `resolveNullify` | 由 `resolveNullify` 决定 |
| `dying` | 对 `PendingSource` 执行 `eliminate` | 不调用 `advancePending` |
| `guhuo` | 清空 `PendingCard`，调用 `advancePending`，然后在 `pendingCard` 非空时重新进入 `resolveGuhuo` | 明确再次写入 pending |
| 其他 | 调用 `advancePending` 后按类型执行效果 | 取决于上游 `PendingQueue` |

其中 `guhuo` 是少数会“先推进、再重新挂起”的路径，体现了待决与二次响应的分离设计。对于 `strike`、`archery`、`savage`、`duel`，`acceptPending` 还会把 `PendingDamage` 应用到目标；对于 `luanwu`、`tiaoxin`、`collateral` 则执行相应的失败后果。

**章节来源**   
- [flow.go:130-175](file://flow.go#L130-L175)

### advancePending 的行为

`advancePending` 是唯一真正消费 `PendingQueue` 的方法，因此它是批量待决的主要推进器。

其行为顺序为：

1. 若队列为空，则调用 `resetPending()` 结束整个待决阶段；
2. 取出 `PendingQueue[0]`；
3. 若下一条为 `effect`，则对存活目标执行 `applyTrickEffect`，随后继续处理下一条；
4. 若目标已死亡，则跳过该项并继续；
5. 否则把该项 `setPending` 激活，然后返回；
6. 当队列耗尽时才真正结束。

值得注意的是，`advancePending` 本身并不接收 `kind`、`source`、`target` 等显式参数——所有信息都来自 `PendingQueue`。这也解释了为什么 `applyPending` 在多数分支中只需调用它就能切换目标。

| 调用者 | 调用时机 | 期望结果 |
|---|---|---|
| `applyPending(strike/archery)` | 打完第 `PendingGuard` 次闪之后 | 切换到下一个目标 |
| `applyPending(savage)` | 收到一次响应 | 切换到下一个目标 |
| `applyPending(luanwu/tiaoxin/collateral)` | 收到一次响应 | 切换到下一个目标 |
| `applyPending(dying)` | 目标存活 | 切换到下一个目标 |
| `acceptPending` | 普通待决完成后 | 切换到下一个目标 |
| `resolveNullify` | 无懈结算后 | 继续处理无懈或真实效果 |
| `startAreaTrick` | 群体锦囊初始化后 | 一次性激活第一个条目 |

**章节来源**   
- [skills.go:71-90](file://skills.go#L71-L90)

### 与 skill_actions.go 的交互

`skill_actions.go` 中的 `useSkill` 是 `action.Action == "skill"` 的唯一实现。它的校验顺序是：

1. 在 `g.skillActions(seat)` 中查找匹配的 `skillAction`，找不到则返回冲突错误；
2. 校验多目标数量；
3. 根据 `Target`、`Targets` 和 `selectedAction.Aim` 解析目标；
4. 用 `validSkillCards` 校验选牌是否符合技能约束；
5. 特殊技能如 `dimeng` 再核对手牌差值；
6. 对非豁免技能执行 `takeSkillCards`；
7. 对部分技能标记“每回合仅限一次”；
8. 最后按 `id` 分发到具体技能实现。

许多技能会通过 `startPending` 或 `startTrick` 重新接入 `applyPending` 的调度：

| 技能 | 待决行为 | 与 `applyPending` 的关系 |
|---|---|---|
| `shensu` / `longdan` / `spear` | 通过 `startAttack` 进入决斗或杀响应 | 触发后续的 `strike`、`duel`、`guard` 流程 |
| `qixi` | 通过 `startTrick` 启动拆牌或 `nullify` | 可能进入 `resolveNullify` |
| `guose` | 通过 `startTrick` 启动判定类响应 | 可能进入延迟锦囊响应 |
| `luanwu` | 通过 `startPendingMulti` 依次针对全体目标 | 通过 `advancePending` 逐个推进 |
| `tiaoxin` | 通过 `startPending("tiaoxin", ...)` | 进入 `applyPending` 的 `tiaoxin` 分支 |
| `fangquan` | 直接返回 `endTurn` | 不产生新的待定响应 |
| `zhijian` | 直接装备 | 不产生待定响应 |
| `guhuo` | 通过 `startPending("guhuo", ...)` 并把 `PendingCard` 指向原牌 | 进入 `acceptPending` 的特殊分支 |
| `shuangxiong` | `draw` 走判定，`play` 转为决斗 | 决斗时使用 `PendingDeclared = duel` |

此外，`skillActions` 内部有一个重要短路：当 `g.Pending` 为真时，一般不再暴露常规技能按钮，仅在 `kanpo`、`nullify` 这类与无懈相关的场景下保持特定行为。这样防止玩家在待决阶段滥用常规技能，把注意力集中在当前必需响应上。

**章节来源**   
- [skill_actions.go:375-677](file://skill_actions.go#L375-L677)
- [skill_actions.go:745-790](file://skill_actions.go#L745-L790)
- [skill_actions.go:870-930](file://skill_actions.go#L870-L930)

### resolveNullify 的奇偶语义

虽然 `resolveNullify` 不在 `applyPending` 主分支里直接调用，但它受 `play` 分支中的 `PendingNullCount` 驱动，因此也是本机制的重要组成部分。

规则要点为：

- 每次响应时 `PendingNullCount++`；
- `resolveNullify` 中以 `count%2 == 1` 表示被抵消；
- 被抵消时，若有延迟锦囊则转入弃牌堆，并优先跳过后续同目标条目；
- 未被抵消时，如果还有 `PendingQueue`，先进入下一条；只有队列为空才最终 `resetPending()` 并执行真实效果。

这一奇偶设计支持多名角色连续无懈或多人被无懈的目标级连锁。

**章节来源**   
- [flow.go:52-70](file://flow.go#L52-L70)
- [skills.go:145-165](file://skills.go#L145-L165)
- [skills.go:202-250](file://skills.go#L202-L250)

### applyPending 何时再次写入 pending

`applyPending` 本身只有一处直接重新调用 `setPending`，发生在 `nullify` 分支中。该分支会把 `PendingNullCount++`、记录弃牌、检查 `canNullify(owner)`，若对方仍可无懈，则重新设置 `pendingState{Kind: "nullify", ...}`，形成无懈响应循环。

除此之外，`advancePending` 也会调用 `setPending(next)`，但这是推进到队列中的下一项，并非原地重入。

真正可能导致“看起来像在原地等待”的是 `acceptPending` 中对 `guhuo` 的处理：先 `advancePending()` 清空队列头，再以原始 `pendingCard` 调用 `resolveGuhuo`，从而在新的待决状态下继续处理。

| 位置 | 是否重新写入 pending | 目的 |
|---|---|---|
| `applyPending(nullify)` | 是 | 让下一个目标继续无懈 |
| `advancePending` | 是 | 推进到 `PendingQueue` 中的下一项 |
| `acceptPending(gu )` | 间接是 | 从旧队列过渡到新 `guhuo` 响应 |
| `acceptPending(nullify)` | 否 | 委托给 `resolveNullify` |
| `acceptPending(dying)` | 否 | 直接淘汰目标 |
| `resolveQuestion` | 否 | 由调用方负责后续状态 |

**章节来源**   
- [flow.go:52-70](file://flow.go#L52-L70)
- [flow.go:130-175](file://flow.go#L130-L175)
- [skills.go:71-90](file://skills.go#L71-L90)

## 依赖关系分析

```mermaid
graph LR
    Move["move<br/>game.go"] --> Apply["apply<br/>game.go"]
    Apply --> Pending["applyPending<br/>flow.go"]
    Pending --> UseSkill["useSkill<br/>skill_actions.go"]
    Pending --> ResolveQuestion["resolveQuestion<br/>flow.go"]
    Pending --> AcceptPending["acceptPending<br/>flow.go"]
    Pending --> Advance["advancePending<br/>skills.go"]
    Advance --> Set["setPending<br/>skills.go"]
    Advance --> Reset["resetPending<br/>skills.go"]
    AcceptPending --> Advance
    ResolveQuestion --> Resolve["resolve 系列<br/>skills.go"]
    UseSkill --> StartP["startPending<br/>skills.go"]
    StartP --> Set
    Pending --> Nullify["resolveNullify<br/>skills.go"]
    Set --> Room["room<br/>game.go"]
```

**图表来源**   
- [game.go:130-200](file://game.go#L130-L200)
- [flow.go:10-180](file://flow.go#L10-L180)
- [skills.go:29-110](file://skills.go#L29-L110)
- [skill_actions.go:375-677](file://skill_actions.go#L375-L677)

依赖特点可以总结为：

- `flow.go` 是调度中心，不持有技能目录数据；
- `skills.go` 只维护状态机与队列，不包含 HTTP 或请求解析；
- `skill_actions.go` 专注“某技能如何改变牌局”；
- `game.go` 提供共享数据结构，是状态跨层传递的共同契约；
- `rooms.go` 只做事务边界、权限与会话校验。

这种分层降低了 `applyPending` 的认知负担：它只需要关心“谁在什么情况下能提交哪种动作”，而具体效果交给下游模块。

**章节来源**   
- [flow.go:10-180](file://flow.go#L10-L180)
- [skills.go:29-110](file://skills.go#L29-L110)
- [game.go:130-200](file://game.go#L130-L200)
- [rooms.go:216-300](file://rooms.go#L216-L300)

## 性能考量

从算法角度看，`applyPending` 的分支复杂度整体为常数级别：

- 席位校验为常量；
- `play` 分支中的手牌查找使用线性扫描，时间复杂度为 `O(handSize)`；
- `validSkillCards` 在技能维度可能再次做手牌遍历，因此单个技能响应最坏接近 `O(handSize × selectedCount)`；
- `advancePending` 的时间复杂度为 `O(queueSize)`，队列来源于当前效果的合法目标数，通常为少量；
- `normalizeRoom` 在加载旧存档时对 `PendingQueue` 做一次线性清洗。

优化建议：

| 关注点 | 现状 | 建议 |
|---|---|---|
| 手牌查找 | 线性扫描 | 在手牌索引较深时可建立 ID 到索引的临时映射 |
| 日志长度 | 固定 80 条 | 已做截断，避免长期增长 |
| 战斗事件 | 固定 32 条 | 已做截断，避免内存无限扩张 |
| `advancePending` | 队列头部切片的反复复用 | 可改为游标索引以避免切片复制 |
| `validSkillCards` | 每次调用都会遍历可选牌 | 可在 `skillActions` 生成阶段缓存可用牌集合 |

这些改动不应影响现有语义，因为当前 `applyPending` 的分支仍是一次性同步处理单条动作。

**章节来源**   
- [flow.go:25-130](file://flow.go#L25-L130)
- [skill_actions.go:490-560](file://skill_actions.go#L490-L560)
- [game.go:450-510](file://game.go#L450-L510)

## 故障排查指南

| 错误信息 | 触发位置 | 常见原因 | 处理方式 |
|---|---|---|---|
| 请等待其他角色响应 | `applyPending` 开头 | 该座位不是 `PendingTarget` | 前端应禁用非当前响应席位的提交按钮 |
| 当前不能质疑 | `action == question` | `PendingKind` 不是 `guhuo` | 确认上游是否正确设置了 `guhuo` 待决 |
| 请先完成当前响应 | 未匹配的动作类型 | 提交了非 `skill`、`question`、`accept`、`play` 的动作 | 检查客户端发送的 `action.Action` |
| 这张牌不在你的手牌中 | `play` 分支 | `CardID` 与手牌不一致 | 刷新前端手牌列表并重试 |
| 这张牌不能用于当前响应 | `play` 分支 | `playableAs` 为空 | 检查 `PendingKind` 与实际使用的牌是否匹配 |
| 决斗需要打出杀 | `play` 中 `duel` 分支 | 没打出杀 | 只能打出杀来响应决斗 |
| 借刀杀人需要打出杀 | `play` 中 `collateral` 分支 | 没打出杀 | 只能通过弃置武器达成效果 |
| 当前不能发动此技能 | `useSkill` | `skillActions` 中没有对应动作 | 确认技能状态、冷却、目标与手牌是否合法 |

另外需要注意两个容易混淆的状态：

- `PendingGuard > 1` 并不代表响应失败，而是代表“还需继续”，应继续允许同一目标提交新的 `play`；
- `PendingNullCount` 与 `PendingGuard` 不同：前者用于“无懈可击”计数，后者用于“杀/闪/决斗”的次数限制。

**章节来源**   
- [flow.go:10-120](file://flow.go#L10-L120)
- [skill_actions.go:375-430](file://skill_actions.go#L375-L430)

## 结论

`applyPending` 的设计可以概括为“一个统一入口、四条主分支、一个外部队列”。

- `skill`、`question`、`accept`、`play` 构成清晰的决策树；
- `pendingState` 提供了稳定的快照契约，使 `advancePending` 可以安全地消费队列；
- `PendingGuard` 把“防御次数”抽象为一个可递减整数，同时支撑了 `strike`、`archery` 的重复闪与 `duel` 的双杀需求；
- `resolveQuestion`、`acceptPending`、`advancePending` 三者的分工很明确：前者处理单次询问，后者接受不行动，第三个推进批量队列；
- 只有 `nullify` 与 `guhuo` 两条路径会重新写入 pending，其余路径最终依赖 `advancePending` 或 `resetPending` 收敛状态。

这套机制避免了在单个函数中嵌套过多状态分支，把“谁能响应”“响应多少次”“下次是谁”三部分解耦到了 `applyPending`、`skills.go` 和 `skill_actions.go` 中。

## 附录

### 推荐的前端状态呈现

为了让客户端理解 `applyPending` 的语义，建议将下列字段组合后显示为响应界面：

| 前端字段 | 来源 | 用途 |
|---|---|---|
| `pending` | `room.Pending` | 判断是否应该锁定 UI |
| `responding` | `g.Pending && g.PendingTarget == seat` | 判断是否是当前答题人 |
| `canQuestion` | `g.Pending && g.PendingKind == "guhuo" && g.PendingTarget == seat` | 是否显示“质疑”按钮 |
| `pendingKind` | `room.PendingKind` | 提示当前响应类型 |
| `pendingDeclared` | `room.PendingDeclared` | 告知对手声明的动作名称 |
| `pendingSourceSeat` / `pendingTargetSeat` | `PendingSource` / `PendingTarget` | 渲染来源和目标 |
| `pendingGuards` | `PendingGuard` | 提示还需完成的防御次数 |
| `awaitingDraw` | `AwaitingDraw` | 控制摸牌阶段的可发动技能列表 |

**章节来源**   
- [game.go:1350-1505](file://game.go#L1350-L1505)