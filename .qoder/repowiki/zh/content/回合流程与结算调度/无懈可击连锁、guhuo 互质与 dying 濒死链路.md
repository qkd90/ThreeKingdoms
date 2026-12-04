# 无懈可击连锁、蛊惑互质与濒死链路

<cite>
**本文引用的文件**
- [game.go](file://game.go)
- [flow.go](file://flow.go)
- [skills.go](file://skills.go)
- [skill_actions.go](file://skill_actions.go)
</cite>

## 目录

1. [总览](#总览)
2. [项目结构与核心数据结构](#项目结构与核心数据结构)
3. [结算状态建模](#结算状态建模)
4. [无懈可击连锁](#无懈可击连锁)
5. [蛊惑互质链路](#蛊惑互质链路)
6. [濒死链路](#濒死链路)
7. [完整事件序列示例](#完整事件序列示例)
8. [三条链路的状态转换对比](#三条链路的状态转换对比)
9. [常见问题排查](#常见问题排查)

## 总览

本项目的三条关键结算链路共享同一套响应式框架：使用“待定（Pending）”机制让其他角色依次给出响应，通过队列 `PendingQueue` 维护多目标顺序，并用 `combatEvent` 把关键出牌与响应写入 `CombatEvents` 供客户端渲染。

三条链路各自有不同的入口与退出条件：

- **无懈可击连锁**：由锦囊结算先检查是否有非队友能够“无懈”，进入 `nullify` 待定；每次使用无懈都把原目标的无懈资格再次询问，并在无人应答后用奇偶计数判定是否抵消。
- **蛊惑互质链路**：由蛊惑技能声明一张手牌内容后发起 `guhuo` 待定；质疑方决定真假，真牌按声明效果执行，假牌置入弃牌堆但不产生声明效果。
- **濒死链路**：伤害结算使 HP≤0 后进入 `dying` 待定；自救优先，他人可以辅助救；无人救则阵亡并触发移除角色、掉装备、摸弃牌堆等结束结算。

```mermaid
flowchart TD
    Start["回合或锦囊/伤害阶段"] --> CheckPending{"是否存在待定项"}
    CheckPending -->|是| ResolvePending["等待目标玩家提交响应"]
    CheckPending -->|否| ApplyEffect["应用实际效果"]
    ResolvePending --> KindCheck{"待定类型"}
    KindCheck -->|nullify| NullifyChain["处理无懈可击连锁"]
    KindCheck -->|guhuo| GuhuoChain["处理蛊惑互质"]
    KindCheck -->|dying| DyingChain["处理濒死求桃"]
    NullifyChain --> DecideNullify{"无懈数量为奇数或偶数"}
    DecideNullify -->|奇数| CancelTrick["抵消锦囊"]
    DecideNullify -->|偶数| KeepTrick["维持锦囊"]
    KeepTrick --> ApplyEffect
    GuhuoChain --> TruthCheck{"牌面与声明一致？"}
    TruthCheck -->|真| ApplyDeclared["按声明执行效果"]
    TruthCheck -->|假| DiscardGu["牌入弃牌堆"]
    ApplyDeclared --> End["清空待定并推进"]
    DiscardGu --> End
    DyingChain --> HealCheck{"能自救或有人救？"}
    HealCheck -->|是| SelfSave["扣牌自救或他人救人"]
    HealCheck -->|否| Eliminate["阵亡结算"]
    SelfSave --> End
    Eliminate --> RemoveCards["清空手牌与装备区"]
    RemoveCards --> UpdateKiller["确定击杀者并弃置全部牌"]
    UpdateKiller --> TeamCheck{"队伍是否全灭"}
    TeamCheck -->|是| FinishGame["结束对局"]
    TeamCheck -->|否| AdvancePending["推进待定队列"]
```

这张流程图展示的是整体结算流程，不对应单一源文件，因此不附加来源注释。

## 项目结构与核心数据结构

代码以房间（`room`）为中心组织三个层次的数据：

1. **卡牌与战斗事件模型**：位于 [game.go](file://game.go)，其中 `card` 记录牌的 ID、花色与点数；`player` 记录血量、手牌、装备、延时锦囊、死亡标志以及大量状态标记；`combatEvent` 记录来源、目标、打出牌、技能标识和是否为响应。
2. **待定状态与队列**：同样位于 [game.go](file://game.go)，`pendingState` 包含类型、来源、目标、真正目的位置、伤害值、保护次数和声明内容；`room` 中有一整组 Pending 前缀字段负责当前待定，以及 `PendingQueue` 用于串联多个目标或后续待办事项。
3. **流转逻辑**：[flow.go](file://flow.go) 负责收到客户端 move 后的分支处理，包括校验请求人是否等于 `PendingTarget`、调用技能、质疑、接受、打出一张牌，以及按 PendingKind 分派对应结算。
4. **能力与通用结算**：[skills.go](file://skills.go) 提供待定初始化、取消重置、前进推进、开始/清理待定、无懈判定、失血与不死判定、濒死启动与阵亡结算；[skill_actions.go](file://skill_actions.go) 提供技能动作创建、选择验证、发动处理及战斗事件记录。

```mermaid
classDiagram
    class room {
        +int Version
        +string Phase
        +bool Pending
        +string PendingKind
        +int PendingSource
        +int PendingTarget
        +int PendingAim
        +int PendingDamage
        +int PendingGuard
        +int PendingNullCount
        +[]pendingState PendingQueue
        +[]combatEvent CombatEvents
        +applyPending(seat, action) error
        +clearPending() void
        +advancePending() void
        +resetPending() void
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

    class card {
        +int ID
        +string Kind
        +string Suit
        +int Rank
    }

    class player {
        +string Name
        +string Role
        +int HP
        +int MaxHP
        +[]card Hand
        +card Weapon
        +card Armor
        +card HorsePlus
        +card HorseMinus
        +[]card Delayed
        +bool Dead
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

    room "1" o-- "*" pendingState : "管理待办队列"
    room "1" o-- "*" card : "管理手牌与弃牌堆"
    room "1" o-- "*" player : "管理所有角色"
    room "1" o-- "*" combatEvent : "记录战斗流水"
```

**图表来源**
- [game.go:22-33](file://game.go#L22-L33)
- [game.go:43-52](file://game.go#L43-L52)
- [game.go:54-115](file://game.go#L54-L115)
- [game.go:142-151](file://game.go#L142-L151)
- [game.go:160-204](file://game.go#L160-L204)

本节涉及的类结构定义在以下文件中。

**章节来源**
- [game.go:1-204](file://game.go#L1-L204)

## 结算状态建模

待定状态由四组数据构成：

| 字段 | 含义 | 说明 |
|---|---|---|
| `Pending` | 游戏是否处于待定响应期 | 为真时禁止普通出牌行为，强制走 `applyPending` 通道 |
| `PendingKind` | 待定业务类型 | 例如 strike、duel、savage、archery、luanwu、tiaoxin、collateral、guhuo、dying、nullify |
| `PendingSource/PendingTarget` | 来源席位与第一响应席位 | 决定谁必须回应以及谁来打出的牌 |
| `PendingAim` | 真正生效的目的位置 | 在无懈场景下尤为重要 |
| `PendingDeclared` | 被声明或被询问的内容 | 蛊惑用于比对牌面，锦囊用于记录被无懈的种类 |
| `PendingNullCount` | 已响应的无懈数量 | 奇数最终抵消，偶数不抵消 |
| `PendingQueue` | 后续待处理条目 | 用于按顺序处理多个目标或挂起当前状态 |

`startPending`、`setPending`、`advancePending`、`clearPending`、`resetPending` 共同实现待定生命周期；`startNullify` 把 `nullify` 推入同一体系；`startDying` 允许濒死打断当前待定并把其压回队列顶部，以保证现有响应不会丢失。

**章节来源**
- [skills.go:28-115](file://skills.go#L28-L115)
- [flow.go:7-22](file://flow.go#L7-L22)

## 无懈可击连锁

### 触发时机

无懈不是由玩家主动发起的独立流程，而是由锦囊启动时的自动检查决定。`startTrick` 先计算初始质疑者：默认为目标位置，但如果锦囊是施放者自己成为自身目标，则改为用其默认敌人代替；若该角色存活且具备无懈手段，才进入 `startNullify`，否则直接调用 `applyTrickEffect`。

对于群体锦囊，`startAreaTrick` 会逐个检查非来源且不同队伍的存活角色，只要满足 `canNullify` 就构造一条 `nullify` 条目加入 `PendingQueue`；随后立即调用 `advancePending()`，从而按队列逐项进入待定。

`canNullify` 的判断条件是角色未死亡、已有角色身份，并且手牌中包含无懈或符合看破条件的黑色牌。

### 反方向再次询问

真正的关键点在于 [flow.go](file://flow.go) 中处理 `play` 且 `PendingKind == "nullify"` 的分支：当一位被认定为无懈者的玩家打出一张合法无懈时，代码并不会立刻完成结算，而是保存 `owner` 与 `asked`、保留原始 `PendingAim` 和 `PendingDeclared`，然后递增 `PendingNullCount`，将牌进弃牌堆、触发失去牌相关逻辑，再用**反向关系**重新设置待定：

- 新的 Source 是原来的 asked；
- 新的 Target 是原来的 owner；
- Aim 保持指向真正目标。

这意味着原本要求 owner 提供无懈的待定，现在又去问 owner 的对手——即再次询问原来那位能否继续无懈。这就是所谓的反方向再次询问。

如果此时 `owner` 已经没有任何有效无懈，`canNullify(owner)` 返回假，直接进入 `resolveNullify()` 提前退出，避免再浪费一次空循环。

### PendingNullCount 增长规则

每一次真实打出无懈都会执行 `g.PendingNullCount++`。值得注意的是 `startNullify` 会在每次新的无懈待定开始时把计数归零；而链式反问仍复用同一个待定对象，所以 `PendingNullCount` 反映的是**当前这条 nullify 待定链**内已经发生的真实无懈数量。`resolveNullify` 取出该数值并清零，之后用奇偶判断是否抵消。

### chainID 语义

源码中没有名为 `chainID` 的显式字段。与之等价的结构化概念是待定对象中的 `Declaired` 与 `PendingAim`：

- `PendingDeclared` 表示“被无懈的那张锦囊名称”，也充当这次无懈链的语义编号；
- `PendingAim` 保存真正要生效的位置，保证多次来回无懈仍然落到正确目标；
- `PendingNullCount` 充当本次链路上的计数器。

此外，在批量效果中还存在 `Followup` 标志，用于在被无懈时跳过队列中同条目的后续效果，而不是重新应用整套效果。

### resolveNullify 的退出条件

`resolveNullify` 的核心步骤是：

1. 快照 `PendingNullCount`、`PendingDeclared`、`PendingAim`、`PendingSource`、`PendingTarget` 和 `PendingCard`。
2. 按奇偶确定是否取消。
3. 若未取消且被无懈者是延时锦囊且尚有 `PendingCard`，则将牌放入目的角色的判定区。
4. 若取消：先将 `PendingCard` 丢弃，再根据队列头部的 `Followup` 决定是否跳过后继条目；打印抵消日志；如果有更多排队项则推进，否则重置待定。
5. 若不取消但有剩余队列项，则推进；否则重置待定并调用 `applyTrickEffect` 正式落盘。

因此，**无人应答的退出条件就是 `advancePending` 消费完 `PendingQueue` 后调用 `resetPending`**。而在链式中，只有当 `setPending` 反查后发现 `canNullify` 为假时才会提前调用 `resolveNullify`。

### 在不同锦囊中的差异

| 触发场景 | 初始质疑者 | 目标集合 | 特殊行为 |
|---|---|---|---|
| 决斗 | 使用者自己 | 决斗对手 | 需要杀，可使用无双提高每轮须打出的杀数 |
| 南蛮入侵 | 使用者之外 | 除使用者以外的存活角色 | 没有无懈选项，只承受伤害 |
| 万箭齐发 | 使用者之外 | 除使用者以外的存活角色 | 没有无懈选项，只闪避 |
| 单条锦囊 | 目标或默认敌人 | 单个目标 | 只有具备无懈的非队友会进入待定 |

```mermaid
stateDiagram-v2
    [*] --> 锦囊启动
    锦囊启动 --> 无懈待定 : "存在可无懈的非队友"
    锦囊启动 --> 直接生效 : "无可无懈者"
    无懈待定 --> 反方向再次询问 : "目标玩家打出无懈"
    反方向再次询问 --> 无懈待定 : "另一方仍可无懈"
    反方向再次询问 --> 判定奇偶 : "双方均无法继续无懈"
    判定奇偶 --> 抵消 : "奇数"
    判定奇偶 --> 正常生效 : "偶数"
    抵消 --> 队尾推进 : "有 Followup 条目"
    正常生效 --> 执行锦囊 : "队列为空"
    执行锦囊 --> [*]
```

**图表来源**
- [skills.go:166-198](file://skills.go#L166-L198)
- [flow.go:38-70](file://flow.go#L38-L70)

**章节来源**
- [skills.go:145-198](file://skills.go#L145-L198)
- [flow.go:51-70](file://flow.go#L51-L70)
- [skills.go:199-235](file://skills.go#L199-L235)

## 蛊惑互质链路

### 发动流程

蛊惑的动作生成位于 [skill_actions.go](file://skill_actions.go)。若角色拥有 `guhuo` 技能且手牌非空，会根据战场条件提示若干声明形式：对敌方当杀、桃、过河拆桥、南蛮入侵、借刀杀人或决斗。

发动时，程序：

1. 计算响应者：默认为目标；若目标是自身，则转为默认敌人。
2. 从弃牌堆移除已准备使用的底牌。
3. 调用 `startPending("guhuo", ...)`，并保存 `PendingCard` 与 `PendingDeclared`。

因此 `guhuo` 的待定项同时携带“声明内容”和“真实底牌”。

### 谁受益

判断依据不是“先发动者受益”或“受害者受益”，而是**声明内容的字面含义与实际结算函数**。

`resolveGuhuo` 统一接收来源、目标、真实底牌和声明：

- 若声明为杀，则在双方存活的情况下调用 `startAttack`，由杀的实际伤害流程决定结果，不在此处直接给来源加血；
- 若声明为桃，则只对来源使用 `heal(source, 1)`，来源直接恢复；
- 若声明为过河拆桥，则由 `draw(target, 2)` 对**目标**实施收益；
- 若声明为南蛮入侵，则走 `stealArea(source, target)`，由该函数的具体实现决定抢夺归属；
- 若声明为决斗，则建立新的决斗待定。

也就是说，**桃与过河拆桥在声明上偏向声明者或目标，而非由“谁先发动”这一抽象原则决定**；真实伤害由杀的后续攻击流程承载。

### 与判定的配合

虽然 `guhuo` 本身不进行花色判定，但两条路径会间接影响判定环境：

1. 声明为桃的 `heal` 会把 `Buqu` 区的牌全部移入弃牌堆，这在某些判定与体力上限联动场景中存在交互。
2. `resolveGuhuo` 只处理真实底牌对应的声明；虚假底牌直接丢弃并不产生声明效果，因此不会产生依赖声明内容的判定变化。
3. 若在蛊惑流程结束后又发生伤害导致 HP≤0，则会进入 `dying`；但若蛊惑本身造成伤害并使其死亡，则由 `loseHP` 的 `checkDeath` 统一接管。

### 结束后是否触发新待定

`resolveGuhuo` 内部明确不主动重置待定：它只在声明为决斗时新建 `duel` 待定，或在声明为杀时发起新的攻击待定。其余分支只是丢弃底牌并输出日志。

相比之下，质疑失败时也会调用 `resolveGuhuo`，但前提是真实底牌是红桃，才会继续执行声明；否则底牌直接进弃牌堆，不再产生声明效果。

```mermaid
sequenceDiagram
    participant User as "蛊惑使用者"
    participant Room as "房间待定系统"
    participant Questioner as "质疑者"
    participant Logic as "蛊惑结算函数"

    User->>Room: "发动蛊惑并提交底牌与声明"
    Room->>Room: "startPending(guhuo)"
    Room->>Questioner: "等待是否质疑"
    Questioner-->>Room: "选择质疑"
    Room->>Logic: "resolveGuhuo(来源, 目标, 底牌, 声明)"
    Logic->>Logic: "比较真实内容与声明"
    alt "内容为真"
        Logic->>Questioner: "质疑者失去一点体力"
        alt "真实底牌为红桃"
            Logic->>Logic: "按声明执行效果"
        else "非红桃真牌"
            Logic->>Room: "底牌进弃牌堆"
        end
    else "内容为假"
        Logic->>Room: "质疑者摸一张牌"
        Logic->>Room: "底牌进弃牌堆，不产生声明效果"
    end
```

**图表来源**
- [skill_actions.go:520-546](file://skill_actions.go#L520-L546)
- [skill_actions.go:760-772](file://skill_actions.go#L760-L772)
- [skills.go:1210-1256](file://skills.go#L1210-L1256)

**章节来源**
- [skill_actions.go:302-324](file://skill_actions.go#L302-L324)
- [skill_actions.go:760-772](file://skill_actions.go#L760-L772)
- [skills.go:1210-1256](file://skills.go#L1210-L1256)

## 濒死链路

### 触发点

HP 下降函数 `loseHP` 会记录失去体力的日志，并调用 `checkDeath`。`checkDeath` 首先过滤非 playing 阶段、HP>0 或已死亡的情况。

### 不屈与涅槃

在确认 HP≤0 后：

1. 不屈先亮一张牌并与 `Buqu` 区中的牌比较重复点数；若成功且不重复则中止死亡流程，此时并未进入 `dying`。
2. 涅槃若可用，则清出手牌、装备区和 `Buqu`，调整最大体力与当前体力，抽取三张牌，然后直接返回，也不进入 `dying`。

这两条路径都是在不进入濒死的前提下完成生存或转型。

### applyDying 与 startDying

本项目没有命名为 `applyDying` 的公开方法，但濒死流程集中在 `startDying` 与 `checkDeath` 的配合中。`startDying` 有一个重要设计：如果当前已经存在待定，则把当前待定复制成一个新的 `pendingState` 插入 `PendingQueue` 头部，再设置 `dying` 待定。这样可以在求桃期间保留上层待定，避免中断原有响应链。

真正进入 `dying` 的条件是：

- 角色不能自救，或
- 不屈与涅槃都没有成功。

### 桃的使用顺序

`checkDeath` 在最终判断时先检查 `canSelfSave(target)`，也就是搜索手牌中能作为桃使用的牌。若可以自救，则调用 `startDying` 并输出“濒死，可使用桃自救”。

这里的关键点是：**自救机会先于他人救助机会暴露给 UI**。界面通过 `Responding` 与响应标题展示，客户端把 `dying` 视为“濒死求桃”；一旦目标有能力自救，游戏会先生成自救通道。如果目标没有桃，则直接进入 `eliminate`，阵亡结算完成后再由 `eliminate` 检查：若 `PendingTarget == target`，则推进剩余待定。

注意：当前版本的直接实现中并没有独立的“其他角色抢桃”分支；他人救人的能力主要通过其他途径介入，例如其他技能、受伤事件或外部模块补充。文档中应保持准确表述：**自救优先判定先发生，但是否存在他人救援取决于上层扩展实现**。

### 最终死亡结算

`eliminate` 负责最终收尾：

1. 决定击杀者：若来源无效、来源等于目标、来源已死亡或与目标同队，则击杀者设为 -1。
2. 收集手牌、装备区和判定区所有牌。
3. 清空目标的手牌、武器、铠甲、正马、负马与判定区。
4. 标记目标死亡并输出阵亡日志。
5. 若有击杀者且持有行殇，则击杀者获得该玩家的全部牌；否则全部进弃牌堆。
6. 若目标有断肠，击杀者失去已获得技能和变身状态。
7. 若目标所属队伍全灭，立即结束游戏。
8. 若仍有待定项且目标正是待定目标，则推进待定。

阵亡后的牌流向可以用下面的分支图表示。

```mermaid
flowchart TD
    Death["HP 降至 0"] --> NotPhase{"是否处于对战阶段"}
    NotPhase -->|否| Stop(["暂停结算"])
    NotPhase -->|是| HasHp{"HP 是否大于 0 或已死亡"}
    HasHp -->|是| Stop
    HasHp -->|否| BuquCheck{"不屈是否可用"}
    BuquCheck -->|成功| Survived["不死，不清空状态"]
    BuquCheck -->|失败| NiepanCheck{"涅槃是否可用"}
    NiepanCheck -->|成功| NiepanAlive["回到 3 点体力并摸牌"]
    NiepanCheck -->|失败| CanSelfSave{"手牌能当桃吗"}
    CanSelfSave -->|是| EnterDying["进入 dying 待定"]
    CanSelfSave -->|否| Eliminate["进入阵亡结算"]
    EnterDying --> HealOrDead{"是否有人或自身自救成功"}
    HealOrDead -->|是| Survived
    HealOrDead -->|否| Eliminate
    Eliminate --> ClearRole["清空手牌与全部装备与判定区"]
    ClearRole --> AssignKiller["确定击杀者"]
    AssignKiller --> SkillXingshang{"击杀者是否有行殇"}
    SkillXingshang -->|是| GiveToKiller["击杀者拿走全部牌"]
    SkillXingshang -->|否| ToDiscard["全部进入弃牌堆"]
    GiveToKiller --> TeamAlive{"队伍是否存活"}
    ToDiscard --> TeamAlive
    TeamAlive -->|是| PushPending["推进待定"]
    TeamAlive -->|否| EndGame(["结束比赛"])
```

### 流出的 combatEvent

战斗事件通过 [flow.go](file://flow.go) 中的 `recordCombat` 写入房间末尾的 `CombatEvents` 切片，并为新事件分配递增 ID。该函数还会做边界处理：事件超过限制时把旧数据左移覆盖，保证列表始终保留最近若干条。

在濒死链路中，伤害本身通常已在更早的伤害函数中发出过事件；`dying` 本身不新增一个“濒死”事件类型，而是借助已有的伤害事件、桃事件或技能事件组合描述整个流程。客户端从 `CombatEvents` 读取最近一条事件来高亮显示刚完成的出牌或响应。

**章节来源**
- [skills.go:804-937](file://skills.go#L804-L937)
- [flow.go:440-450](file://flow.go#L440-L450)
- [game.go:43-52](file://game.go#L43-L52)

## 完整事件序列示例

下面用一个“杀 → 闪 → 无懈 → 蛊惑”的组合场景描述三条链路的衔接方式。注意这是概念流程，仅对应通用响应机制，不绑定特定源码位置。

```mermaid
sequenceDiagram
    participant A as "角色 A"
    participant B as "角色 B"
    participant C as "角色 C"
    participant Room as "房间待定系统"
    participant Events as "战斗事件队列"

    Note over A,C: "第一条链路：单挑响应"
    A->>B: "打出杀"
    B->>Room: "响应闪"
    Room->>Events: "写入来源、目标和响应标志"
    Note over B,Events: "杀的目标是 B，响应目标仍是 B"

    Note over A,C: "第二条链路：无懈连锁"
    A->>C: "锦囊指向 C"
    C->>Room: "使用无懈"
    Room->>Room: "source = C, target = 最初无懈者，aim = C"
    Room->>Room: "PendingNullCount 自增"
    Room->>C: "反向再次询问能否继续无懈"
    C-->>Room: "无人应答"
    Room->>Room: "resolveNullify 按奇偶判断"

    Note over A,B: "第三条链路：蛊惑互质"
    A->>Room: "发动蛊惑，声明为杀并盖牌"
    Room->>B: "等待是否质疑"
    B->>Room: "选择质疑"
    Room->>Room: "resolveGuhuo 根据声明执行"
    Room->>Room: "声明为杀时调用 startAttack"

    Note over Events: "每次响应与效果都通过 recordCombat 输出"
```

这个示例把三种链路串在一起，但具体哪条链路先出现取决于上游调用的先后顺序。真正的先后由调用栈和 `PendingQueue` 决定。

下表总结每条链路的端点语义。

| 链路 | Source 端 | Target 端 | 第三个端点 | 典型退出点 |
|---|---|---|---|---|
| 无懈连锁 | 原锦囊来源 | 第一位能无懈者 | `Aim` 才是真正生效位置 | 无人可无懈并调用 `resolveNullify` |
| 蛊惑互质 | 蛊惑使用者 | 质疑者或默认敌人 | `PendingCard` 承载真实底牌 | 真牌按声明结算，假牌进弃牌堆 |
| 濒死求生 | 伤害来源 | 濒死目标 | `PendingQueue` 中可能挂起原待定 | 自救、无人救、阵亡推进待定 |

**章节来源**
- [flow.go:38-115](file://flow.go#L38-L115)
- [skills.go:145-198](file://skills.go#L145-L198)
- [skills.go:804-937](file://skills.go#L804-L937)
- [skill_actions.go:760-772](file://skill_actions.go#L760-L772)

## 三条链路的状态转换对比

| 维度 | 无懈可击连锁 | 蛊惑互质 | 濒死求生 |
|---|---|---|---|
| 待定类型 | `nullify` | `guhuo` | `dying` |
| 计数器 | `PendingNullCount` | 不使用 | 不使用 |
| 方向规则 | 反查无懈者，交换 source 与 target | 目标为自己时换默认敌人 | 先插队原待定再设置濒死 |
| 退出触发 | 无人可无懈 | 明确选择质疑或不质疑 | 自救成功或阵亡 |
| 奇偶语义 | 奇数抵消，偶数生效 | 不适用 | 不适用 |
| 最终效果入口 | `applyTrickEffect` | `resolveGuhuo` | `eliminate` |
| 流出的事件 | 每次 `play` 写入 `combatEvent` | 选择质疑后写入事件 | 由前置伤害或技能事件表达 |

```mermaid
graph TB
    subgraph 无懈连锁
        N1["无懈待定"]
        N2["source 与 target 互换"]
        N3["PendingNullCount 自增"]
        N4["resolveNullify 奇偶判定"]
        N1 --> N2 --> N3 --> N4
    end

    subgraph 蛊惑互质
        G1["声明手牌内容"]
        G2["等待质疑"]
        G3["解析真实底牌"]
        G4["按声明执行"]
        G1 --> G2 --> G3 --> G4
    end

    subgraph 濒死链路
        D1["HP 降至 0"]
        D2["不屈或涅槃"]
        D3["startDying 插队原待定"]
        D4["消除目标或推进待定"]
        D1 --> D2 --> D3 --> D4
    end
```

**图表来源**
- [flow.go:38-115](file://flow.go#L38-L115)
- [skills.go:145-235](file://skills.go#L145-L235)
- [skills.go:804-937](file://skills.go#L804-L937)

## 常见问题排查

**问题一：无懈连锁一直重复询问**

检查 `PendingAim` 是否被更新，以及 `canNullify` 是否正确反映当前手牌。若一方仍有看破或无懈，链会继续反转；只有 `canNullify` 返回假时才进入 `resolveNullify`。

**问题二：`PendingNullCount` 没有按预期增长**

确认玩家走的是 `play` 分支并满足 `PendingKind == "nullify"`。质疑按钮分支走 `question`，不接受 `play` 类型的无懈；若操作不符合 `actionFor` 声明的渠道，会被拒绝。

**问题三：蛊惑真牌但没有执行声明效果**

查看真实底牌颜色。只有真牌且为红桃时，`resolveGuhuo` 才会继续执行声明；其他情况一律把底牌丢弃，不产生声明效果。

**问题四：濒死后没有立即阵亡**

检查不屈是否亮起相同点数的重复牌，或者涅槃是否能激活。两者都能阻止 `dying` 流程。

**问题五：阵亡后还有其他待定没有继续**

`eliminate` 只有在 `Pending && PendingTarget == target` 时才会推进。若待定目标不是刚刚阵亡的角色，需要上层业务另行处理。

**问题六：战斗事件缺失**

确认对应分支调用了 `recordCombat`。单次攻击、响应出牌和技能发动都应写入事件；单独进入 `dying` 不一定追加“濒死”事件，应以前置伤害或技能事件为准。

**章节来源**
- [flow.go:7-115](file://flow.go#L7-L115)
- [skills.go:145-235](file://skills.go#L145-L235)
- [skill_actions.go:760-772](file://skill_actions.go#L760-L772)
- [skills.go:804-937](file://skills.go#L804-L937)