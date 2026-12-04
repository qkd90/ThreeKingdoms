## 1. 使用的体系/方法

- **纯原生 CSS，无预处理器**：项目未引入 SCSS/Less/Sass，也不含 `tailwind.config.*`、PostCSS 配置或 npm 包依赖；所有样式均为原生 CSS，通过 `<link rel="stylesheet">` 在 `web/index.html` 的 `<head>` 中依次加载。
- **Design Tokens（设计令牌）**：颜色、字号、间距、动效时长、字体族、z-index 层叠等全部以 CSS Custom Properties 集中在 `web/assets/tokens.css` 的 `:root` 块中声明（`--space-*`、`--text-*`、`--color-*`、`--ease-*`、`--dur-*`、`--font-*`、`--container`、`--gutter`、`--gap-columns`、`--section-gap*`、`--z-*`、`--layout-*` 等），并在 base 与业务样式里通过 `var(--name)` 消费。当前文件仅 `:root` 一个块，共约 51 行。
- **深色主题默认**：`tokens.css` 中显式设置 `color-scheme: dark`，配合 `--color-paper` / `--color-ink` / `--color-accent` 等令牌定义暗色基底与金色主强调色（`#e2bb76`），全局一致呈现古风深色调 UI。
- **响应式策略**：不使用断点变量库，直接在 `base.css` 中用 `@media (max-width: 60rem)` 与 `40rem` 调整 `--gutter`、`--section-gap-*` 等令牌；布局尺寸大量使用 `clamp()`（如 `--layout-gutter: clamp(16px, 4vw, 48px)`、`--panel-pad: clamp(24px, 4.5vw, 58px)`）和 `minmax()` 实现弹性布局。
- **无 UI 组件库**：按钮、表单、面板等通过自有语义 class（`pill`、`pill-gold`、`pill-danger`、`cta`、`panel-head`、`stacked-form`、`seg`、`field-note`、`topbar`、`arena`、`timeline-round`…）实现，未在 CSS 中引用第三方库。

## 2. 关键文件

| 文件 | 作用 |
| --- | --- |
| `web/assets/tokens.css` | 设计令牌集中定义区（颜色、排版、间距、层级、字体、方向），仅一个 `:root` 块 |
| `web/assets/base.css` | 全局 reset / 容器 `.container` / 响应式与无障碍基础样式（`prefers-reduced-motion`、`[data-slot]` 图片覆瓦） |
| `web/assets/game.css` | 游戏主样式入口：`@import` tokens 与 base，定义顶栏、通用按钮、牌桌区域结构 |
| `web/assets/style-v2.css` | v2：牌桌状态、回合时间线、血量条、动效等 |
| `web/assets/style-v3.css` | v3：桌面背景纹理、己方武将技能牌匾、逐牌/逐技能特效配色（`fx-trick`、`fx-slash`、`fx-jink`…） |
| `web/assets/game.js` | 客户端逻辑：席位渲染、选将/布阵阶段、`teamTurn`、装备槽 `gearClass`/`buildSeatGear`、座次顺序取 `room.threeVThree.seatOrder` |
| `web/index.html` | 单页骨架，按固定顺序引入 `game.css`、`style-v2.css`、`style-v3.css` 并注入 `assets/game.js` 模块脚本 |

## 3. 架构与约定

- **导入顺序即覆盖顺序**：`game.css` 首行 `@import url("./tokens.css"); @import url("./base.css");`，再自行定义 `:root` 局部令牌（如重设 `--font-display` 为 `"STKaiti"`, `"KaiTi"` … 及 `--gold`、`--parchment` 等游戏专属变量），从而在 token 基础上做变体扩展。这种“token → global reset → app root”的分层是项目固定的结构约定。
- **多版本共存**：`index.html` 同时加载 `game.css`、`style-v2.css`、`style-v3.css`，v2/v3 并非通过构建期切换，而是通过 class 名称（如 `.arena`、`.self-zone`、`.hand-dock`、`.combat-slash.fx-*`）增量叠加特性；同一元素可通过加 `fx-*` 类名切换到不同特效配色。
- **命名组织**：class 名采用短横线小写 BEM 风格（如 `timeline-round-text`、`tl-hp-fill`、`skill-btn`、`played-card`），业务组件（牌堆、弃牌堆、席位、技能牌匾、回合时间线、HP 轨道）各自拥有独立区块注释分区。
- **可访问性基准**：`base.css` 提供 `visually-hidden`、`[hidden]` 隐藏、`aria-label` / `role="tablist"` / `role="tabpanel"` / `aria-live` / `aria-describedby` 等 ARIA 标记，HTML 中广泛复用；同时提供 `prefers-reduced-motion: reduce` 媒体查询将非 `.keep-motion` 元素的动画时长压到 0.01ms，确保辅助功能友好。
- **动效体系**：统一使用 `cubic-bezier` 缓动与 `--dur-micro` / `--dur-short` / `--dur-long` 时长令牌；卡片弹入用 `@keyframes played-pop`，技能就绪闪烁用 `@keyframes skill-ready`，特效通过 `--fx1`/`--fx2`/`--fxglow` CSS 变量 + `conic-gradient` + `drop-shadow` 驱动。
- **新增 AI 设置区的样式沿用既有设计词表**：AI 出牌速度滑块与难度单选组由 `settings-field`、`settings-range`、`settings-range-labels`、`settings-hint`、`settings-difficulty`（`fieldset`）、`settings-actions` 等 class 构成，其样式已在既有 CSS 文件中定义（`web/assets/game.css`），未引入新的 token 或新的 CSS 文件；对应 DOM 中 `<output id="ai-delay-value" aria-live="off">`、`<input type="range" id="ai-delay">`、radio 组 `name="aiDifficulty"` 均已添加 `aria-describedby` / `aria-label` / `role="group"`，符合无障碍基线。
- **虎牢关状态的视觉呈现复用既有时序组件**：`#hulao-status`（`class="hulao-status"`）置于 `#turn-timeline` 内，与 `#three-clock` 并列，说明其展示位继承回合时间线布局而不单独新建区块。

## 4. 观察到的约定与约束

- **样式入口**：页面样式必须通过 `game.css` 引入（它负责先引入 tokens 与 base）；新增样式应放在 `style-v2.css` 或 `style-v3.css` 对应版本文件中，以保持按版本划分的职责清晰。（依据：`web/index.html` 的 `<link>` 列表顺序）
- **Token 优先**：颜色、字号、间距、层级、动画时长应引用 `:root` 中的 CSS 变量而非硬编码字面量；新颜色需加入 `tokens.css` 的 `--color-*` 命名空间（`paper`/`ink`/`muted`/`rule`/`accent`/`alert`/`danger`/`card-*` 系列已体现该集合）。（依据：`tokens.css` 中 `:root` 的完整变量定义与全仓 `var(--...)` 引用）
- **全局 Reset 不可绕过**：盒模型（`box-sizing`）、`scrollbar-color`、`body` 基础排版、`img/video/svg` 表现、`[hidden]` 行为均由 `base.css` 强制注入；新增规则不应重复覆盖这些基础语义。
- **默认响应式断点**：`60rem` 与 `40rem` 是项目中用于缩减边距与段间距的既中断点，新增响应式调整建议沿用这两个阈值，避免引入新断点造成不一致。（依据：`base.css` 末尾两个 `@media` 块）
- **无障碍优先**：所有交互控件应带 `aria-label`/`aria-controls`/`role`，消息提示使用 `role="status"` 或 `aria-live`，文本视觉隐藏使用 `.visually-hidden`；减少动效必须被 `prefers-reduced-motion` 覆盖。（依据：`base.css` 的媒体查询与 HTML 中各 `<button>`/`<input>` 的 aria 标注）
- **图标/照片滤镜**：`[data-slot] > img` 统一施加 `filter: grayscale(1) contrast(1.3)` 作为照片的统一冷调风格，除非显式添加 `[data-keep]`（参考 `base.css` 中相关规则）。
- **字体选择**：展示级标题走 `--font-display`（回退链含 `Noto Serif SC`/`Songti SC`/`SimSun`），正文走 `--font-body`（Microsoft YaHei/PingFang SC/system-ui），代码走 `--font-code`；`game.css` 中针对游戏字体额外追加了 `STKaiti`/`KaiTi`，覆盖时不得破坏该回退链。（依据：`tokens.css` 与 `game.css` 两处 `--font-display` 定义）
- **3v3 阵营标识延续既有配色体系**：阵营标签通过 `warm`/`cool` 类（`#teamName-warm`、`#teamName-cool`）结合 `--color-card-guard`、`--color-card-supply` 等卡牌家族色来区分阵营，不新增独立的阵营 token，仍复用 token 层既有色板。（依据：`game.js` 中 `tagColor = room.threeVThree ? (info.team === 1 ? "cool" : "warm") : tag[0]` 与座位渲染逻辑）

## 5. 结论

该项目是一个**自研、基于 CSS Custom Properties 的轻量级设计令牌 + 原声 CSS** 前端样式方案：无构建工具、无组件库、无预处理器；通过 `tokens.css` 统一抽象视觉变量、`base.css` 承担 reset 与响应式、`game.css` 组织应用级样式并按版本拆分 `style-v2.css` / `style-v3.css`，辅以丰富的 ARIA 与 `prefers-reduced-motion` 处理实现一致的三国古风暗色界面。本轮后端新增的虎牢关两阶段战斗（`hulao.go`、`hulao_test.go`）、电脑战术（`ai.go`）以及 `auth.go` 暴露的 `AIDelayMS` / `AIDifficulty`、`flow.go` 的 `team-turn` 分支、README 中的虎牢关联军挑战入口，均未改动前端样式体系：新增的 AI 难度设置区（`settings-field` / `settings-range` / `settings-difficulty`）复用了既有 CSS class 与 token 层配色，虎牢关状态节点 `#hulao-status.hulao-status` 直接嵌入已有 `#turn-timeline` 时间线布局，故本样式体系的内容保持不变。