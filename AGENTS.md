# 江关对弈项目指令

- 项目参考：[GitHub - Mogara/QSanguosha-v2: Main Repository of QSanguosha V2 · GitHub](https://github.com/Mogara/QSanguosha-v2) 新增或调整武将、技能、卡牌和回合结算时，先对照参考项目的规则文本与实现，核对触发时机、目标限制和结算顺序。本项目的 1v1、2v2 自定义规则以仓库中的既有约定为准
- 项目架构以go作为后端，前端可以采用核实的技术
- 项目同名资料先查询[三国杀 OL Wiki · 武将、皮肤与卡牌资料库](https://wiki.xiaochao.org/) 资料，如果有同名就同步过来
- 每个对战模式维护一份独立玩法文档，统一从 [玩法索引](wiki/规则说明.md) 进入。新增模式时，在 `wiki/玩法/` 建立对应文档并更新索引与 README。每次修改建房与座次、选将、行动、技能、卡牌、响应、胜负或其他玩法行为，必须随代码同步更新所有受影响模式的文档。涉及共用规则时，同时更新共用说明及受影响的模式文档，交付前核对文档与实际结算一致。
- 打包命名固定为 `jiangguan` 加版本号（形如 `v1.0`）：归档 `jiangguan-v1.0.tar`、镜像 `jiangguan:v1.0`。不要因每次修改而连续递增版本。极空间部署成功后，脚本将 `cmd/package-image/main.go` 中的 `version` 推进到部署版本加 1，当前常量已高于部署版本时沿用当前常量。需要打包时，先比较该常量与 `dist` 中最新的 `jiangguan-vX.Y.tar`：当前版本已大于最新归档版本则保持不变，否则仅调整为最新归档版本加 1（例如最新归档为 v1.1，则使用 v1.2）。`compose.yaml` 的镜像和容器名固定引用 `JIANGUAN_VERSION`，`scripts/start-docker.ps1` 自动读取版本并构建启动，不要随版本变化修改 Compose 或启动脚本
- 武将立绘/头像从[三国杀 OL 官网武将库](https://www.sanguosha.com/hero) 拉取：页面内嵌 JSON-LD 的 `itemListElement[].item` 给出 `name`（中文名）、`genre`（包）、`characterClass`（势力）、`strength`（体力）和立绘直链 `https://web.sanguosha.com//220/miniGame/release/laya2/res/runtime/m/general/big/static/<编号>00.png`（750×950 PNG，落库统一转成 600×760 JPG 存 `web/assets/generals/<id>.jpg`）。同名武将按包区分；官网缺人时用近名或界版顶替（李典→界李典，张昭张纮→张昭张弘）
- 项目不要自己生成头像和任何图片，如果缺失就告诉我 我来寻找合适的图片
- 所有模式开战后的牌桌必须在一个视口内同时容纳各席武将、当前回合、中央牌面、自己的手牌区和操作按钮。布局按可用高度缩小，玩家无需滚动整个页面。战报打开时固定在牌桌最右侧，长记录在面板内滚动。修改牌桌后须用实际浏览器检查一屏布局。
- 每次验证完成后，清理仓库中的所有测试文件（包括 `*_test.go`）以及生成的测试产物。交付前检查工作区，确保没有残留。
