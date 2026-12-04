# 江关对弈项目指令

- 项目参考：[GitHub - Mogara/QSanguosha-v2: Main Repository of QSanguosha V2 · GitHub](https://github.com/Mogara/QSanguosha-v2) 新增或调整武将、技能、卡牌和回合结算时，先对照参考项目的规则文本与实现，核对触发时机、目标限制和结算顺序。本项目的 1v1、2v2 自定义规则以仓库中的既有约定为准
- 项目架构以go作为后端，前端可以采用核实的技术
- 项目同名资料先查询[三国杀 OL Wiki · 武将、皮肤与卡牌资料库](https://wiki.xiaochao.org/) 资料，如果有同名就同步过来
- 打包命名固定为 `jiangguan` 加版本号（形如 `v1.0`）：归档 `jiangguan-v1.0.tar`、镜像 `jiangguan:v1.0`。每次修改代码后把 `cmd/package-image/main.go` 里的 `version` 常量加 1（v1.0 → v1.1 → v1.2），并同步 `compose.yaml` 的 `image`
- 武将立绘/头像从[三国杀 OL 官网武将库](https://www.sanguosha.com/hero) 拉取：页面内嵌 JSON-LD 的 `itemListElement[].item` 给出 `name`（中文名）、`genre`（包）、`characterClass`（势力）、`strength`（体力）和立绘直链 `https://web.sanguosha.com//220/miniGame/release/laya2/res/runtime/m/general/big/static/<编号>00.png`（750×950 PNG，落库统一转成 600×760 JPG 存 `web/assets/generals/<id>.jpg`）。同名武将按包区分；官网缺人时用近名或界版顶替（李典→界李典，张昭张纮→张昭张弘）
