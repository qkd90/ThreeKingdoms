# player 模型与装备槽位

<cite>
**本文引用的文件**
- [game.go](file://game.go)
- [cards.go](file://cards.go)
- [rooms.go](file://rooms.go)
</cite>

## 目录
1. [引言](#引言)
2. [项目结构与数据来源](#项目结构与数据来源)
3. [player 结构体字段分组详解](#player-结构体字段分组详解)
4. [装备槽映射：slot、hasEquip 与 equipment](#装备槽映射slothasequip-与-equipment)
5. [从内存到前端：view(seat) 过滤规则](#从内存到前端viewseat-过滤规则)
6. [使用示例与常见访问模式](#使用示例与常见访问模式)
7. [依赖关系分析](#依赖关系分析)
8. [常见问题排查](#常见问题排查)
9. [小结](#小结)

## 引言

本文聚焦三 Kingdoms（《三国杀》网页版）后端中一个关键的数据载体——`player` 结构体。它位于 `game.go`，承载单个席位上玩家的所有牌局状态：身份、体力、手牌、装备栏、标记位以及判定区和备用牌堆等。同时配套定义了三个与卡牌类型分类相关的常量 `typeWeapon`、`typeArmor`、`typeHorseUp`、`typeHorseDown`，以及把“牌”归入“装备栏位”的辅助方法 `slot`、`hasEquip`、`equipment`。

理解这张表对于阅读后续技能结算流程非常重要，因为几乎所有对单人的判断都会读取其中的某一个或几个字段。

## 项目结构与数据来源

| 组件 | 主要职责 |
|---|---|
| `player` 结构体 | 记录单个席位的全部内存状态，是牌局数据的核心载体 |
| `card` 与 `cardInfo` | 分别表示单张牌的运行时副本和卡牌静态定义（含 `Type`） |
| `room` 结构体 | 房间级容器，持有 `[seatLimit]player` 等共享数据 |
| `roomView` / `seatView` / `playerView` | 前端只读的序列化视图 |
| `view(seat)` | 按座位号把内存状态过滤为前端可见内容 |

```mermaid
graph TB
    Room["room<br/>牌局容器"] --> Players["Players[seatLimit]<br/>席位玩家数组"]
    Players --> PlayerA["player 0<br/>ID、Name、Role<br/>HP/MaxHP、Hand"]
    Players --> PlayerB["player 1<br/>Weapon、Armor<br/>Fields、Delayed"]
    PlayerA --> Slot["slot(kind)<br/>返回 **card 指针"]
    PlayerB --> Slot
    CardInfo["cardInfo<br/>ID、Name、Type"] --> Slot
    Slot --> WeaponSlot["Weapon"]
    Slot --> ArmorSlot["Armor"]
    Slot --> PlusSlot["HorsePlus"]
    Slot --> MinusSlot["HorseMinus"]
```

**图表来源**
- [game.go:53-122](file://game.go#L53-L122)
- [cards.go:1-150](file://cards.go#L1-L150)

本节为整体定位，不直接引用具体实现细节。

## player 结构体字段分组详解

`player` 在 `game.go` 中以一组顺序声明的字段呈现。为了方便理解，下面按语义分组说明这些字段的含义与作用域。

### 1. 身份类字段

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `ID` | `int64` | 玩家用户 ID；`0` 表示空席位，未加入的玩家 |
| `Name` | `string` | 显示名称 |
| `Role` | `string` | 已选武将名；空字符串表示尚未选定身份 |
| `FaceDown` | `bool` | 是否处于“化身隐面”状态 |
| `Broken` | `bool` | 角色是否被破坏 |

### 2. 体力类字段

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `HP` | `int` | 当前体力值 |
| `MaxHP` | `int` | 初始最大体力值，通常不会改变 |
| `Drunk` | `bool` | 醉酒状态相关标记 |
| `Luoyi` | `bool` | “落雁”或其他以该命名保存的状态 |
| `TishenHP` | `int` | 替身血量保护值 |
| `Dead` | `bool` | 是否已死亡 |
| `DealtDamage` | `bool` | 本回合是否已造成伤害 |

### 3. 手牌与技能类字段

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `Hand` | `[]card` | 该玩家的手牌 |
| `Discard` | `[]card` | 实际由 `room.Discard` 作为房间级弃牌堆；`player` 自身保留此字段以便扩展局部弃置逻辑 |
| `UsedSkills` | `[]string` | 本回合已使用的技能集合 |
| `LimitedSkills` | `[]string` | 本轮限次数技能 |
| `AcquiredSkills` | `[]string` | 已获得技能，用于如觉醒状态的附加判断 |
| `Incarnations` | `[]string` | 化身相关信息 |
| `IncarnationSkill` | `string` | 当前化身技能名 |

### 4. 装备槽字段

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `Weapon` | `*card` | 武器栏，指向武器牌 |
| `Armor` | `*card` | 防具栏 |
| `HorsePlus` | `*card` | +1 坐骑栏 |
| `HorseMinus` | `*card` | -1 坐骑栏 |

装备槽统一通过 `slot` 方法与 `typeWeapon`、`typeArmor`、`typeHorseUp`、`typeHorseDown` 建立映射。

### 5. 标记位

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `SlashUsed` | `int` | 本回合已使用杀的次数 |
| `ExtraSlash` | `int` | 额外杀次数，常用于“一杀伤害”“连弩”等场景 |
| `NoStrike` | `bool` | 屏蔽对万箭齐发的闪响应 |
| `SkipDiscard` | `bool` | 跳过弃牌阶段 |
| `SkipPlay` | `bool` | 跳过出牌阶段；也会被 `view` 暴露给前端 |
| `SkipDraw` | `bool` | 跳过摸牌阶段 |
| `Jushou` | `bool` | 据守相关标志 |
| `ExtraTurn` | `bool` | 是否额外获得一次回合 |
| `Shuangxiong` | `bool` | 双雄相关标志 |
| `JudgementColor` | `string` | 下一次判定颜色要求 |
| `HandGiven` | `int` | 手牌数量赠送计数 |
| `SlashPlayed` | `bool` | 是否已经打过杀 |
| `Rematch` | `bool` | 是否进入重赛状态 |

其中 `Rematch`、`Dead`、`SkipPlay` 会被 `roomView` 和 `seatView` 直接转发到前端。

### 6. 延时区域

| 字段名 | 类型 | 含义与作用域 |
|---|---|---|
| `Fields` | `[]card` | 判定区，如乐不思蜀、闪电、兵粮寸断 |
| `Buqu` | `[]card` | 备用牌堆 |
| `Delayed` | `[]card` | 延时的延迟类锦囊列表 |

`Delay` 列表会参与移除逻辑，例如从指定位置删除某个 `Kind`。

```mermaid
classDiagram
    class player {
        +int64 ID
        +string Name
        +string Role
        +int HP
        +int MaxHP
        +[]card Hand
        +*card Weapon
        +*card Armor
        +*card HorsePlus
        +*card HorseMinus
        +[]card Fields
        +[]card Buqu
        +[]card Delayed
        +[]string UsedSkills
        +[]string LimitedSkills
        +[]string AcquiredSkills
        +[]string Incarnations
        +string IncarnationSkill
        +bool FaceDown
        +bool Broken
        +int SlashUsed
        +int ExtraSlash
        +bool NoStrike
        +bool Drunk
        +bool Luoyi
        +bool SkipDiscard
        +bool SkipPlay
        +bool SkipDraw
        +bool Jushou
        +bool ExtraTurn
        +bool Shuangxiong
        +string JudgementColor
        +int HandGiven
        +bool SlashPlayed
        +int TishenHP
        +bool Rematch
        +bool Dead
        +bool DealtDamage
        +slot(kind) **card
        +hasEquip(kind) bool
        +equipment() []card
        +weaponRange() int
        +removeDelayed(kind) card,bool
    }
    class card {
        +int ID
        +string Kind
        +string Suit
        +int Rank
    }
    player "1" --> "*" card : "持有"
```

**图表来源**
- [game.go:53-170](file://game.go#L53-L170)

**小节来源**
- [game.go:53-170](file://game.go#L53-L170)

## 装备槽映射：slot、hasEquip 与 equipment

### 类型常数如何决定槽位

牌类型的分类常量定义在 `cards.go`：

| 常量 | 值 | 目标装备栏 |
|---|---|---|
| `typeWeapon` | `"weapon"` | `Weapon` |
| `typeArmor` | `"armor"` | `Armor` |
| `typeHorseUp` | `"horse+1"` | `HorsePlus` |
| `typeHorseDown` | `"horse-1"` | `HorseMinus` |

`slot(kind)` 会先调用 `cardByID(kind).Type`，再把卡牌类型分支到对应的 `*card` 字段地址。非装备类卡牌返回 `nil`。

| 牌类型常量 | 对应 `slot` 返回值 |
|---|---|
| `typeWeapon` | `&p.Weapon` |
| `typeArmor` | `&p.Armor` |
| `typeHorseUp` | `&p.HorsePlus` |
| `typeHorseDown` | `&p.HorseMinus` |
| 其他类型 | `nil` |

### hasEquip 的短路行为

`hasEquip(kind)` 先调用 `slot`。若返回 `nil`，立即返回 `false`；否则再比较“指针是否为 nil”。这个两层判断避免了对非装备牌做无意义的间接访问。

### equipment 的扁平化输出

`equipment()` 遍历 `Weapon`、`Armor`、`HorsePlus`、`HorseMinus` 四个指针，跳过 `nil`，并返回 `[]card` 形式的扁平卡片列表。这正好成为 `view(seat)` 中的 `GearCards` 输入来源。

```mermaid
flowchart TD
    Start["传入牌 kind"] --> GetInfo["cardByID(kind).Type"]
    GetInfo --> TypeCheck{"牌类型"}
    TypeCheck -->|"weapon"| WeaponPtr["返回 &p.Weapon"]
    TypeCheck -->|"armor"| ArmorPtr["返回 &p.Armor"]
    TypeCheck -->|"horse+1"| PlusPtr["返回 &p.HorsePlus"]
    TypeCheck -->|"horse-1"| MinusPtr["返回 &p.HorseMinus"]
    TypeCheck -->|"其他"| Nil["返回 nil"]
    HasEquip["hasEquip(kind)"] --> Slot["p.slot(kind)"]
    Slot --> IsNil{"指针是否为 nil"}
    IsNil -->|"是"| False["返回 false"]
    IsNil -->|"否"| Deref["返回 *slot != nil"]
```

**图表来源**
- [game.go:88-122](file://game.go#L88-L122)
- [cards.go:1-150](file://cards.go#L1-L150)

**小节来源**
- [game.go:88-122](file://game.go#L88-L122)
- [cards.go:10-150](file://cards.go#L10-L150)

## 从内存到前端：view(seat) 过滤规则

`room.view(seat int)` 是内存状态对外暴露的唯一安全出口。其核心机制是：**用本地变量构造 `roomView`，而不是直接把 `room.Players` 序列化成 JSON**。这样做可以把每个玩家的隐私信息严格控制在 `seat` 之外。

### view(seat) 的基本结构

| 前端字段 | 数据来源 | 过滤方式 |
|---|---|---|
| `you` | `g.Players[seat]` | 始终允许查看自身完整可见信息 |
| `hand` | `self.Hand` | 逐张封装为 `handView`，并计算 `Suit`、`Rank`、`Playable` |
| `seats` | 遍历全部席位 | `ID == 0` 的空位跳过 |
| `role/HP/MaxHP` | `SeatView` 内部条件 | 只在同队、自己或已进入 `playing/finished` 阶段时显示 |
| `fieldCards` | `pileCards(p.Fields)` | 仅在 `showRole` 分支赋值 |
| `buquCards` | `pileCards(p.Buqu)` | 同上 |
| `gearCards` | `pileCards(p.equipment())` | 同上 |
| `delayed` | 遍历 `p.Delayed` | 同上 |

### role 可见性判断

`view` 内部使用闭包 `public(p, showRole)`。对 `Seats` 而言，`showRole` 的条件为：

1. 自己；
2. 游戏处于 `playing`；
3. 游戏处于 `finished`；
4. 2v2 模式下属于同一队伍。

因此，在等待身份选择阶段，其他玩家只能看到姓名、手牌数量和存活状态，看不到身份、体力、装备和判定区。

```mermaid
flowchart TD
    Entry["进入 room.view(seat)"] --> Self["取出 g.Players[seat]"]
    Self --> SeatsLoop["遍历 g.seatCount()"]
    SeatsLoop --> SeatEmpty{"p.ID == 0？"}
    SeatEmpty -->|"是"| NextSeat["跳过空位"]
    SeatEmpty -->|"否"| ShowRole{"showRole？"}
    ShowRole -->|"否"| BuildSeat["只填充姓名/手牌数/存活/队伍信息"]
    ShowRole -->|"是"| FillRole["填充角色、HP、字段、备用牌、装备、延迟"]
    FillRole --> AppendSeat["追加到 v.Seats"]
    BuildSeat --> AppendSeat
    AppendSeat --> MoreSeats{"还有席位？"}
    MoreSeats -->|"是"| SeatsLoop
    MoreSeats -->|"否"| ViewDone["返回 roomView"]
    NextSeat --> MoreSeats
```

**图表来源**
- [game.go:1395-1519](file://game.go#L1395-L1519)
- [cards.go:1-150](file://cards.go#L1-L150)

### 哪些玩家字段不会被前端看到

以下 `player` 字段虽然存在于内存中，但 `view` 并未写入 `roomView`、`seatView` 或 `playerView`：

| 不在前端视图中的字段 | 原因 |
|---|---|
| `UsedSkills` | 仅服务端结算状态 |
| `LimitedSkills` | 仅服务端结算状态 |
| `AcquiredSkills` | 主要用于服务端的觉醒等条件判断 |
| `Incarnations` | 服务端的化身跟踪 |
| `IncarnationSkill` | 除了自己且部分情况外，不直接随普通席位公开 |
| `FaceDown` | 仅在自己或允许显示角色时对 `you` 发送 |
| `Broken` | 仅对自己或显示角色时传递 |
| `Drunk` | 同左 |
| `SlashUsed` | 回合内计数，无需前台持久展示 |
| `ExtraSlash` | 临时加成计数 |
| `NoStrike` | 响应屏蔽逻辑 |
| `SkipDiscard` | 阶段性状态 |
| `SkipDraw` | 阶段性状态 |
| `Jushou` | 标记状态 |
| `ExtraTurn` | 回合控制 |
| `Shuangxiong` | 标记状态 |
| `JudgementColor` | 判定条件 |
| `HandGiven` | 赠送计数 |
| `SlashPlayed` | 出牌标记 |
| `TishenHP` | 替身剩余血量 |
| `DealtDamage` | 本次伤害标记 |
| `Weapon` / `Armor` / `HorsePlus` / `HorseMinus` | 前端改为看 `Gear` 与 `GearCards` 的牌类型 |
| `Fields` / `Buqu` / `Delayed` | 前端通过 `Fields`、`Buqu`、`FieldCards`、`BuquCards`、`GearCards`、`Delayed` 获取 |

### 特殊字段处理：SkipPlay 与 Delayed

`SkipPlay` 会在 `view` 中被显式写出：只有同时满足“正在游戏”“当前是该玩家回合”“自身 `SkipPlay` 为真”时才显示。而 `Delayed` 只在 `showRole` 分支逐条追加 `c.Kind`。

### 延迟判定区的移除路径

`removeDelayed` 通过 `kind` 查找 `Delayed` 切片，并用 `slices.Delete` 删除匹配项。这是 `Delayed` 字段在服务端修改的主要入口之一。

**小节来源**
- [game.go:1274-1519](file://game.go#L1274-L1519)
- [game.go:146-167](file://game.go#L146-L167)

## 使用示例与常见访问模式

以下为仓库风格的语法示意，用于说明常见的 `player` 访问方式。

- 读取某玩家手牌数量：`len(room.Players[i].Hand)`
- 判断某玩家武器栏是否有装备：`room.Players[i].hasEquip("crossbow")`
- 获取武器攻击范围：`room.Players[i].weaponRange()`
- 获取该玩家当前所有装备卡片：`room.Players[i].equipment()`
- 向某个装备栏位写入指针：`*room.Players[i].slot("double_sword") = &someCard`
- 查看判定区中是否有延迟锦囊：遍历 `room.Players[i].Fields`
- 查看延迟锦囊列表：`room.Players[i].Delayed`
- 从延迟列表中删除某一张牌：`room.Players[i].removeDelayed("indulgence")`

需要注意：直接写 `room.Players[i].Hand` 可以追加或删除元素；但读取其他玩家的身份、体力、装备、判定区必须通过 `room.view(seat)` 生成的 `seatView`，不能直接暴露内存结构。

**小节来源**
- [game.go:53-170](file://game.go#L53-L170)
- [game.go:1395-1519](file://game.go#L1395-L1519)

## 依赖关系分析

`player` 本身不引入外部包，但其运行语义依赖 `cards.go` 中的卡牌信息。

```mermaid
graph LR
    Cards["cards.go<br/>cardInfo 与类型常量"] --> GamePlayer["game.go<br/>player"]
    Cards --> GamePlayer
    GamePlayer --> Rooms["rooms.go<br/>room 与前端接口"]
    Rooms --> Frontend["HTTP JSON 客户端"]
```

**图表来源**
- [cards.go:1-150](file://cards.go#L1-L150)
- [game.go:53-170](file://game.go#L53-L170)
- [rooms.go:1-100](file://rooms.go#L1-L100)

**小节来源**
- [cards.go:1-150](file://cards.go#L1-L150)
- [game.go:53-170](file://game.go#L53-L170)
- [rooms.go:1-100](file://rooms.go#L1-L100)

## 常见问题排查

| 现象 | 可能原因 | 建议检查点 |
|---|---|---|
| 前端看不到对手身份 | 当前阶段不是 `playing`，也不是 `finished`，且不是 2v2 同队 | 检查 `view(seat)` 中 `showRole` 条件 |
| `hasEquip` 总是假 | `slot` 返回了 `nil` | 确认传入的是 `weapon`、`armor`、`horse+1`、`horse-1` 之一 |
| 装备出现在前端却读不到 `Weapon` | 前端使用的是 `Gear` 或 `GearCards` | 对照 `roomView.GearCards` 与 `seatView.Gear` 输出 |
| 延迟锦囊没有生效 | `Delayed` 未被正确插入或被 `removeDelayed` 提前清理 | 检查插入位置、`Kind` 是否完全一致 |
| 空席位出现异常 | `ID == 0` 的席位不应参与战斗 | 确认遍历时跳过空位 |
| `SkipPlay` 在前端显示不正确 | 只有在当前回合才能显示 | 检查 `You`、`YourTurn` 与服务端 `SkipPlay` 的组合 |

**小节来源**
- [game.go:88-170](file://game.go#L88-L170)
- [game.go:1395-1519](file://game.go#L1395-L1519)

## 小结

`player` 是这份代码中少数几个长期承载玩家全部内存状态的类型。它的价值在于把身份信息、体力、手牌、装备槽、标记位和延时区域集中管理，并通过 `slot`、`hasEquip`、`equipment` 把“牌类型 → 装备槽位”这条业务规则收敛成可复用的映射。与此同时，`view(seat)` 承担了最关键的安全边界：只向不同座位提供必要的信息，把敏感字段保留在服务端。

如果要扩展新的装备栏位或标记位，建议优先补充到 `player`，并在 `slot`、`equipment` 和 `view` 中一并处理，以保持内存模型与前端视图的一致性。