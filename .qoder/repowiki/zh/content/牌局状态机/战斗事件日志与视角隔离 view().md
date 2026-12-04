# 战斗事件日志与视角隔离 view()

<cite>
**本文引用的文件**
- [game.go](file://game.go)
- [rooms.go](file://rooms.go)
- [flow.go](file://flow.go)
- [main.go](file://main.go)
</cite>

## 目录

1. [引言](#引言)
2. [项目结构中的位置](#项目结构中的位置)
3. [核心数据模型](#核心数据模型)
4. [架构总览](#架构总览)
5. [战斗事件 combatEvent](#战斗事件-combatevent)
6. Log 字符串日志与 CombatEvents 结构化日志的区别](#log-字符串日志与-combatevents-结构化日志的区别)
7. view(seat) 视角裁剪实现分析](#viewseat-视角裁剪实现分析)
8. 多玩家数据隔离为什么必要](#多玩家数据隔离为什么必要)
9. findMembership、apply、save、view 协作链](#findmembershipappliesaveview-协作链)
10. 前端调用示例](#前端调用示例)
11. [常见问题排查](#常见问题排查)
12. [结论](#结论)

## 引言

本节聚焦三个互相关联的机制：

- **战斗事件记录**：在伤害结算、出牌响应、技能发动等关键节点追加 `combatEvent`。
- **日志双通道**：人类可读的 `Log[]string` 和客户端可解析的 `CombatEvents []combatEvent`。
- **座位级视图裁剪**：`room.view(seat)` 返回的 JSON 中，不暴露对手手牌、按需暴露敌对方身份与血量、仅对当前玩家可见 `Choices[seat]`。

最终目标是解释“服务器如何安全地把房间状态传给每个席位对应的前端”，以及战斗回放所需的结构化事件来源。

## 项目结构中的位置

| 内容 | 主要文件 | 作用 |
|---|---|---|
| 内部牌局状态与事件结构 | [game.go](file://game.go) | 定义 `room`、`player`、`combatEvent`、`roomView` 及 `view(seat)` |
| HTTP 路由与会话 | [main.go](file://main.go) | 注册 `/api/room`、`/api/room/join`、`/api/room/action` |
| 读取写入、房间创建、加入、动作处理 | [rooms.go](file://rooms.go) | `findMembership`、`currentRoom`、`createRoom`、`joinRoom`、`roomAction` |
| 出牌流程、待决响应、AI 行动 | [flow.go](file://flow.go) | `applyPending`、`acceptPending`、`record`、`recordCombat`、`stepAI` |

```mermaid
graph TB
    HTTP["HTTP 客户端<br/>web/index.html"] --> Routes["HTTP 路由<br/>main.go"]
    Routes --> Current["GET /api/room<br/>currentRoom"]
    Routes --> Action["POST /api/room/action<br/>roomAction"]
    Current --> Membership["findMembership"]
    Action --> Membership
    Membership --> State["SQLite rooms.state BLOB"]
    Action --> Apply["apply / stepAI"]
    Apply --> Save["json.Marshal room → state"]
    Save --> View["view(seat)"]
    View --> JSON["JSON 响应"]
    Apply --> Combat["recordCombat"]
    Combat --> State
    Apply --> Human["record"]
    Human --> State
```

**图表来源**
- [main.go:135-157](file://main.go#L135-L157)
- [rooms.go:35-59](file://rooms.go#L35-L59)
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)
- [flow.go:430-453](file://flow.go#L430-L453)
- [game.go:1395-1519](file://game.go#L1395-L1519)

**小节来源**
- [main.go:135-157](file://main.go#L135-L157)
- [rooms.go:35-93](file://rooms.go#L35-L93)
- [flow.go:430-453](file://flow.go#L430-L453)
- [game.go:1395-1519](file://game.go#L1395-L1519)

## 核心数据模型

### 内存中的 room

`room` 是完整的服务器状态。它包含角色信息、回合顺序、牌堆、弃牌堆、待决状态、人类日志和结构化战斗事件。

| 字段类别 | 关键字段 | 说明 |
|---|---|---|
| 会话 | `Code`、`Revision`、`Version` | 房间号、版本号与 ETag 计算 |
| 模式 | `Solo`、`TwoVTwo` | 单人、标准 1v1、2v2 |
| 席位 | `Players[seatLimit]`、`Turn`、`TurnNumber` | 最多 4 个席位，当前回合 |
| 出牌流程 | `Pending*`、`PendingQueue` | 无懈、濒死、决斗等响应链 |
| 区域牌 | `Deck`、`Discard`、`TurnDiscards`、`LastDamageCard`、`LastSlashCard` | 牌堆与弃牌区 |
| 人类日志 | `Log []string` | 文本历史 |
| 结构化事件 | `CombatEvents []combatEvent` | 供前端回放与分析 |
| AI | `AINextAt`、`Winner`、`Surrendered`、`Closed` | AI 延迟、胜负与房间关闭标记 |

**小节来源**
- [game.go:140-200](file://game.go#L140-L200)

### 面向前端的 roomView

`roomView` 不是直接序列化 `room`，而是一个专门设计的输出对象。它只包含前端需要的字段，并做座位级裁剪。

| 前端语义 | 字段 |
|---|---|
| 房间标识 | `Code`、`Revision`、`Phase` |
| 自身座位 | `You`、`Hand` |
| 其他玩家 | `Seats` |
| 非 2v2 对手 | `Rival` |
| 可选武将池 | `Choices` |
| 出牌交互 | `Skills`、`HandLimit`、`Responding`、`CanQuestion`、`CanDraw` |
| 回合与胜负 | `TurnNumber`、`YourTurn`、`Winner`、`Won` |
| 人类可读历史 | `Log` |
| 结构化事件 | `CombatEvents` |
| AI 等待 | `AIWaitMS` |

**小节来源**
- [game.go:1343-1394](file://game.go#L1343-L1394)

## 架构总览

服务器采用“完整状态 BLOB + 视图裁剪”的方式。数据库保存的是整个 `room`；但每次返回给客户端之前，都经过 `view(seat)` 裁剪。这是理解本节的中心设计。

```mermaid
flowchart TD
    Start(["HTTP 请求"]) --> Find["findMembership 反序列化 state"]
    Find --> HasRoom{"是否属于该房间？"}
    HasRoom -->|"否"| Empty["返回空房间"]
    HasRoom -->|"是"| Action{"写操作？"}
    Action -->|"否"| SaveNoop["无需保存"]
    Action -->|"是"| Apply["apply 或 stepAI 更新 room"]
    Apply --> Save["save json.Marshal(room)"]
    SaveNoop --> View["view(seat)"]
    Save --> View
    View --> Return(["JSON 响应"])
```

**图表来源**
- [rooms.go:35-59](file://rooms.go#L35-L59)
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)
- [game.go:1395-1519](file://game.go#L1395-L1519)

**小节来源**
- [rooms.go:35-93](file://rooms.go#L35-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)

## 战斗事件 combatEvent

### 结构含义

`combatEvent` 是客户端可解析的战斗事实，用于回放界面展示“谁对谁打出了什么牌、使用了什么技能”。

| 字段 | 类型 | 前端用途 |
|---|---|---|
| `ID` | int | 递增编号，便于定位时间戳与重放序号 |
| `Source` | int | 来源座位，1v1 时会按当前座位异或反转 |
| `Target` | int | 目标座位，同样受 1v1 对称变换 |
| `Card` | string | 牌的 `Kind` |
| `Suit` | string | 花色，出牌时可补充 |
| `Rank` | int | 点数 |
| `Skill` | string | 特殊场景下记录技能名称 |
| `Response` | bool | 是否为对某个待决响应的回应 |

```mermaid
classDiagram
    class Room {
        +int Version
        +string Code
        +int Revision
        +string Phase
        +[]player Players
        +int Turn
        +[]string Log
        +[]combatEvent CombatEvents
        +view(seat) *roomView
        +record(message) void
        +recordCombat(event) void
    }

    class Player {
        +int ID
        +string Name
        +string Role
        +int HP
        +int MaxHP
        +[]card Hand
        +bool Dead
        +int SlashPlayed
    }

    class CombatEvent {
        +int ID
        +int Source
        +int Target
        +string Card
        +string Suit
        +int Rank
        +string Skill
        +bool Response
    }

    class RoomView {
        +[]seatView Seats
        +playerView You
        +playerView Rival
        +[]handView Hand
        +[]string Log
        +[]combatEvent CombatEvents
    }

    Room "1" o-- "4" Player
    Room "1" o-- "0..*" CombatEvent
    Room "1" o-- "1" RoomView
    Player "1" o-- "0..*" Card
```

**图表来源**
- [game.go:140-200](file://game.go#L140-L200)
- [game.go:1258-1264](file://game.go#L1258-L1264)
- [game.go:1343-1394](file://game.go#L1343-L1394)

### 赋值来源

战斗事件主要在四类时机产生：

1. **普通伤害或攻击路径**：在造成或尝试造成伤害时插入事件。
2. **出牌响应**：玩家在对“杀”“决斗”“无懈可击”“火攻”等待决状态打出响应牌时追加。
3. **AI 或被动技能触发**：例如「朱雀羽扇」「酒」、「朱雀之血」之类影响伤害结算的逻辑。
4. **特殊判定结果**：死亡、回桃、决斗胜负等。

`recordCombat` 会分配下一个自增 `ID`，并将窗口限制在约 32 条事件中。这意味着：

- 长期对战不会让日志无限增长。
- 前端仍可获得最近一段清晰、连续的回放序列。
- 旧事件会被有序覆盖，因此它适合作为“当前对局近况”的播放源，而不是永远不变的审计表。

`ID` 的赋值规则是：如果已有事件，则取最后一条的 `ID + 1`；首次出现则为 1。随后根据长度决定是否滑动窗口。

```mermaid
flowchart TD
    Entry(["recordCombat 被调用"]) --> Init["计算新 ID"]
    Init --> CheckLen{"事件数已达到上限？"}
    CheckLen -->|"否"| Append["追加到 CombatEvents"]
    CheckLen -->|"是"| Slide["复制末尾事件到新头部"]
    Slide --> Truncate["截断至窗口大小"]
    Truncate --> Append
    Append --> Exit(["返回"])
```

**图表来源**
- [flow.go:440-453](file://flow.go#L440-L453)

**小节来源**
- [game.go:140-160](file://game.go#L140-L160)
- [flow.go:440-453](file://flow.go#L440-L453)

## Log 字符串日志与 CombatEvents 结构化日志的区别

两者都是日志，但使用场景完全不同。

| 维度 | Log | CombatEvents |
|---|---|---|
| Go 类型 | `[]string` | `[]combatEvent` |
| 写入方式 | `record(message)` | `recordCombat(event)` |
| 典型用途 | 界面中显示“已选定武将”“双方开始对战”“X 获得装备” | 按钮动画、伤害数字、出牌轨迹、回放出牌列表 |
| 客户端消费 | 直接渲染文本 | 解析 `source`、`target`、`card`、`skill`、`response` |
| 数据一致性要求 | 低，允许人类语言变化 | 高，需要稳定字段用于 UI 状态机 |
| 保留策略 | 最长约 80 条 | 最长约 32 条 |
| 1v1 座位方向 | 不修改 | 会在 `view(seat)` 中按 `seat` 进行 `Source` 与 `Target` 异或翻转 |

人类日志的优势是简洁易读，适合界面顶部提示栏；结构化事件的优势是稳定字段，方便前端把事件映射为出牌、掉血、回血等具体 UI 行为。

**小节来源**
- [flow.go:430-453](file://flow.go#L430-L453)
- [game.go:1343-1394](file://game.go#L1343-L1394)
- [game.go:1395-1519](file://game.go#L1395-L1519)

## view(seat) 视角裁剪实现分析

### 设计原则

`view(seat)` 的职责是：把完整 `room` 转换成“当前席位只能看到的东西”。

核心规则如下：

1. **自身手牌总是可见**。
2. **自身身份、血量、装备、武将技能相关区域，总是按自身座位完整展开。**
3. **其他座位只公开姓名、准备状态、存活状态、手牌数量、是否为 AI。**
4. **敌方身份和血量只在进入 playing 或 finished 阶段时才显示。**
5. **2v2 队友在 playing 阶段即可看到相对少部分的战场信息。**
6. **`Choices[seat]` 只对当前席位存在，因为 `view` 直接读取 `g.Choices[seat]`。**
7. **`Log` 本身会作为全局字符串列出，但结构化 `CombatEvents` 会按席位重新编码 1v1 方向。**

```mermaid
flowchart TD
    Start(["view(seat) 开始"]) --> Self["提取自己 player"]
    Self --> Base["填充基本信息、手牌数量、胜负状态"]
    Base --> Choices["写入 Choice[seat]"]
    Choices --> Loop["遍历所有席位"]
    Loop --> Other{"是其他席位？"}
    Other -->|"是"| PublicOnly["默认只输出公共字段"]
    PublicOnly --> RoleCheck{"要展示角色吗？"}
    RoleCheck -->|"否"| SeatAppend["加入 Seats"]
    RoleCheck -->|"是"| FullRole["添加身份、HP、装备、延时牌"]
    FullRole --> SeatAppend
    SeatAppend --> OtherDone{"遍历完成？"}
    OtherDone -->|"否"| Loop
    OtherDone -->|"是"| Rival{"是否 1v1？"}
    Rival -->|"是"| RivalLogic["生成 Rival"]
    Rival -->|"否"| Events
    RivalLogic --> Events["遍历 CombatEvents"]
    Events --> Flip["非 2v2 时对 Source、Target 进行 seat 异或"]
    Flip --> Final["返回 roomView"]
```

**图表来源**
- [game.go:1395-1519](file://game.go#L1395-L1519)

### 字段可见性规则

| 目标 | 字段 | 当前席位可见？ | 条件 |
|---|---|---|---|
| 自己 | 身份、HP、装备、场上区域、延时牌 | 是 | 由 `public(self, true)` 生成 |
| 自己 | 手牌真实卡片 | 是 | `v.Hand` 直接来自自己的 `Hand` |
| 自己 | `Choices[seat]` | 是 | 直接取值当前位数组 |
| 其他席位 | 姓名、准备状态、存活状态、手牌数量 | 是 | `seatView` 基本项 |
| 对手 | 身份、HP | 否 | 非 1v1 且非 playing/finished 时隐藏 |
| 对手 | 手牌 | 否 | 只输出 `HandCount` |
| 敌对阵营 | 部分身份信息 | 条件可见 | playing 或 finished 才展示 |
| 2v2 | 队友 | 条件可见 | 根据 `sameTeam` 决定 |

1v1 下的“是否展示角色”取决于游戏阶段。在 `choosing` 阶段不应暴露对手武将身份；`playing` 与 `finished` 阶段则可公开。

2v2 中，同一队伍成员之间的信息暴露程度更高，但代码仍通过团队索引 `teamIndex` 和阵营判断控制 `Roles` 与 `IsAlly`。

**小节来源**
- [game.go:1395-1519](file://game.go#L1395-L1519)

### 伪实现参考

以下伪代码仅表达逻辑层次，不等同于源码，但能直接帮助前端和后端共同理解字段来源。

```text
函数 view(座位 seat):
    自己 = room.Players[座位]

    创建房间视图:
        房间号     = room.Code
        版本号     = room.Revision
        阶段       = room.Phase
        个人座位   = public(自己, 显示身份=true)
        手牌列表   = 从自己的 Hand 转换为 handView
        Choices    = room.Choices[座位]
        Log        = room.Log
        战斗事件   = 空列表

    遍历所有席位 i:
        如果 room.Players[i] 无效: 跳过
        临时席位视图 = 基础公共字段

        显示身份 = 
            i == 座位
            或 room.Phase == playing
            或 room.Phase == finished
            或 room 是 2v2 且 sameTeam(i, 座位)

        如果显示身份:
            填入身份、HP、MaxHP
            填入场上牌区数量
            填入布阵、装备、延时牌
            填入技能觉醒标记

        放入 房间视图.Seats

    如果不是 2v2:
        对手 = room.Players[1 - 座位]
        如果对手存在:
            房间视图.Rival = public(对手, 阶段 != choosing)

    遍历 room.CombatEvents:
        如果不是 2v2:
            事件.Source = 事件.Source XOR 座位
            事件.Target  = 事件.Target  XOR 座位

        放入 房间视图.CombatEvents

    返回 房间视图
```

**图表来源**
- [game.go:1395-1519](file://game.go#L1395-L1519)

## 多玩家数据隔离为什么必要

### 根本原因

房间状态保存在 SQLite 的 `state BLOB` 中。写路径对完整 `room` 执行 `json.Marshal`：

```mermaid
sequenceDiagram
    participant Client as "客户端"
    participant RoomAction as "roomAction"
    participant Game as "room"
    participant DB as "SQLite"

    Client->>RoomAction: POST /api/room/action
    RoomAction->>Game: apply(seat, action)
    Game->>Game: 修改 Players、HP、牌堆等
    Game->>DB: 写入 CombatEvents、Log
    RoomAction->>Game: save(ctx, tx)
    Game->>DB: json.Marshal(room).写入 state
    RoomAction->>Game: view(seat)
    Game-->>RoomAction: 裁剪后的 roomView
    RoomAction-->>Client: JSON room
```

如果 `save` 之后没有 `view(seat)`，那么 `room.Players[i].Hand` 这类字段会被整体发给所有玩家。即使前端不主动渲染，恶意用户也能通过抓包拿到全场手牌。

因此，序列化前必须完成视图裁剪：

1. `findMembership` 只负责读。
2. `roomAction` 先执行 `apply` 或 `stepAI`。
3. `save` 将完整 `room` 持久化。
4. `view(seat)` 再裁剪。
5. 只有裁剪后的 `roomView` 被写进响应。

```mermaid
flowchart LR
    Read["反序列化 state"] --> Update["apply 或 stepAI"]
    Update --> Persist["json.Marshal 完整 room"]
    Persist --> Isolate["view(seat) 只裁剪"]
    Isolate --> Output["返回 JSON"]
```

**图表来源**
- [rooms.go:35-59](file://rooms.go#L35-L59)
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)
- [game.go:1395-1519](file://game.go#L1395-L1519)

**小节来源**
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)
- [game.go:1395-1519](file://game.go#L1395-L1519)

## findMembership、apply、save、view 协作链

### 读端流程：GET /api/room

`currentRoom` 的流程可以理解为“只读快照 + 座位视图”。

```mermaid
sequenceDiagram
    participant Browser as "浏览器"
    participant API as "currentRoom"
    participant Member as "findMembership"
    participant DB as "SQLite rooms"
    participant View as "room.view"

    Browser->>API: GET /api/room
    API->>Member: 查询 user_id 对应的 seat 和 state
    Member->>DB: SELECT state FROM rooms JOIN room_seats
    DB-->>Member: BLOB + seat
    Member->>Member: json.Unmarshal + normalize
    Member-->>API: *room + seat
    API->>View: game.view(seat)
    View-->>API: *roomView
    API-->>Browser: { room: roomView }
```

**图表来源**
- [main.go:146-148](file://main.go#L146-L148)
- [rooms.go:35-59](file://rooms.go#L35-L59)
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [game.go:1395-1519](file://game.go#L1395-L1519)

### 写端流程：POST /api/room/action

写端需要在事务内保证状态一致，并在提交后返回该席位视图。

```mermaid
sequenceDiagram
    participant Browser as "浏览器"
    participant API as "roomAction"
    participant Member as "findMembership"
    participant Game as "room"
    participant Save as "save"
    participant View as "view"

    Browser->>API: { code, revision, action, cardIDs }
    API->>Member: 读取当前房间状态
    Member-->>API: *room + seat
    API->>Game: apply(seat, move)
    alt 电脑回合
        API->>Game: chooseAI()
    end
    API->>Save: json.Marshal(room)
    Save-->>API: 写入 rooms.state
    API->>View: game.view(seat)
    View-->>API: roomView
    API-->>Browser: { room: roomView }
```

**图表来源**
- [rooms.go:215-308](file://rooms.go#L215-L308)

**小节来源**
- [rooms.go:35-93](file://rooms.go#L35-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)

## 前端调用示例

### GET /api/room

请求示例：

```text
GET /api/room
Authorization: Cookie 或会话令牌
```

成功响应结构：

| 键名 | 类型 | 含义 |
|---|---|---|
| `room.code` | string | 房间号 |
| `room.revision` | int | 版本号，用于下一次请求携带 |
| `room.phase` | string | waiting / choosing / playing / finished |
| `room.you` | object | 当前席位全部身份与装备 |
| `room.seats[]` | array | 所有席位的可见信息 |
| `room.rival` | object \| null | 1v1 对手，仅在允许时暴露 |
| `room.hand` | array | 自己手牌的 `id`、`kind`、`suit`、`rank`、`playable` |
| `room.choices` | array \| undefined | 本席位可选武将 |
| `room.log` | string[] | 人类可读的历史提示 |
| `room.combatEvents` | array | 结构化事件，含 `id`、`source`、`target`、`card`、`skill` |
| `room.aiWaitMs` | number\|null | AI 还需等待的毫秒数 |

1v1 下 `combatEvents` 中的 `source` 和 `target` 已经是按当前玩家坐标系调整过的结果，所以前端可以统一按“0 表示自己，1 表示对手”渲染。

### POST /api/room/action

请求体通常包含：

| 字段 | 类型 | 说明 |
|---|---|---|
| `code` | string | 房间号 |
| `revision` | int | 上一次收到的版本号 |
| `action` | string | 如 play、skill、question、choose、advance-ai |
| `role` | string | 选择武将时使用 |
| `cardId` | int | 出牌或响应时使用 |

成功响应仍然只包含 `room: roomView`，因此前端应直接使用 `revision` 替代本地对象作为下一轮版本依据。

**小节来源**
- [main.go:146-157](file://main.go#L146-L157)
- [rooms.go:72-93](file://rooms.go#L72-L93)
- [rooms.go:215-308](file://rooms.go#L215-L308)
- [game.go:1343-1394](file://game.go#L1343-L1394)

## 常见问题排查

### 前端收到对手手牌

可能原因：

1. 直接透传了 `room`，没有调用 `view(seat)`。
2. 使用了 `get` 接口但没有按 `seat` 调用视图方法。
3. 手动合并了多个玩家的响应 JSON。

修复方式是始终使用 `currentRoom` 或 `roomAction` 的返回值，不要在客户端组装对手手牌。

### 1v1 回放方向错乱

结构化事件的 `Source` 和 `Target` 依赖 `view(seat)` 的异或变换。若前端自行存储原始事件，应在显示时传入相同 `seat` 再做坐标翻转。

### 战斗事件过短

服务端保留最近的约 32 条。这是有意设计的窗口缓存。如果需要更长的回放，前端应：

- 对每帧增量接收事件。
- 不要依赖单次请求恢复整场回放。
- 对胜负后的事件做归档。

### 历史文本过长

`Log` 最多保留约 80 条。超过后会移除最旧的一条。这不会影响战斗事件，但会影响长局的文字回顾。

### 并发与冲突

`roomAction` 使用 `Revision` 防止陈旧更新。如果客户端使用过期 `revision`，服务器返回冲突错误。前端应：

- 失败后重新拉取最新 `/api/room`。
- 不再重试旧 `revision`。
- 将 `Advance-AI` 视为独立流程。

**小节来源**
- [flow.go:430-453](file://flow.go#L430-L453)
- [rooms.go:215-308](file://rooms.go#L215-L308)

## 结论

战斗事件记录与视角隔离是这个房间系统安全性与可用性的两个支柱：

1. `combatEvent` 以稳定的结构体保存伤害、出牌和技能效果，使前端可以实现一致的出牌动画与伤害播报。
2. `Log` 和 `CombatEvents` 分别服务于人类可读历史和机器可解析回放。
3. `view(seat)` 是唯一对外出口，在序列化前完成对手手牌、身份暴露、选项范围等裁剪。
4. `findMembership`、`apply`、`save`、`view(seat)` 形成“读状态 → 改状态 → 持久化 → 视图裁剪 → 返回”的闭环。
5. 1v1 的 `Source` 与 `Target` 在 `view` 中被重新映射为相对于当前玩家的坐标系，避免客户端维护复杂的坐标对照表。

只要坚持“状态完整落库、视图按席位裁剪”这一约定，新的技能、新模式和额外日志都可以接入现有结构而不破坏多玩家隔离。