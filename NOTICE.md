# 版权与素材声明

## 源代码

本仓库的源代码（Go 服务端、Web 前端、构建与部署脚本、文档）版权归 qkd90 所有，保留所有权利。
本项目不授予任何开源许可，许可条款见 [LICENSE](LICENSE)。

## 第三方素材

本项目仅用于个人学习和内网自用，不对外提供下载或在线服务。仓库中包含以下第三方素材，
版权归各自权利人所有；本项目未获得权利人授权，也不对外再分发：

| 素材 | 位置 | 来源 |
| --- | --- | --- |
| 武将卡面、卡牌插画 | `web/assets/generals/`、`web/assets/card-art/`、`web/assets/cards/` | QSanguosha-v2（太阳神三国杀） |
| 扩展包头像、大厅插画 | `web/assets/portraits/`、`web/assets/fort.webp` | 三国杀相关公开素材 |
| 界将与 SP 武将的默认立绘 | `web/assets/generals/` | [三国杀 OL 官网武将库](https://www.sanguosha.com/hero)、[三国杀 OL Wiki 武将图鉴](https://wiki.xiaochao.org/generals/) 指向的官方资源站 |
| 皮肤立绘 | `web/assets/skins/` | [三国杀 OL Wiki 皮肤图鉴](https://wiki.xiaochao.org/skins/) |
| 卡牌配音 | `web/assets/sfx/` | [爱给网「三国杀」音效分类](https://www.aigei.com/sound/class/san_guo_sh/) |
| 卡牌男女录音与桃的音效 | `web/assets/sfx/cards/` | [太阳神三国杀音频素材](https://github.com/Mogara/QSanguosha) 中 `audio/card/male`、`audio/card/female` 的录音 |
| 武将配音 | `web/assets/sfx/generals/` | [三国杀 OL Wiki](https://wiki.xiaochao.org/) 武将页的技能与阵亡配音（音频取自三国杀 OL 官方资源站） |
| 武将、技能、卡牌名称与规则文本 | `internal/server/generals.go`、`internal/server/skills.go`、`internal/server/cards.go`、`wiki/` | 三国杀（游卡） |

三国杀及相关名称、美术、音频素材的权利归其权利人所有。本项目与上述权利人没有任何关联或合作关系。

如果你是上述素材的权利人，认为本仓库的使用构成侵权，请通过仓库页面联系作者，作者会及时移除相关素材。

## 项目使用的授权音频

| 素材 | 位置 | 来源 |
| --- | --- | --- |
| 受伤及失去体力音效 | `web/assets/sfx/damage.mp3` | GreyFrogGames 的 [Player Hit (damage)](https://opengameart.org/content/player-hit-damage)，[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) |
| 背景音乐《三国战场》 | `web/assets/music/battlefield-of-the-three-kingdoms.mp3` | 日本一フリーBGM 的 [三国志風の戦場に](https://nihonichi-bgm.com/songs/battlefield-of-the-three-kingdoms_82d5dd32)，AI 生成，平台允许[嵌入游戏](https://nihonichi-bgm.com/en/#license) |

## 使用限制

- 未经许可，代码与素材都不得再分发、公开部署或用于商业用途。
- 克隆本仓库的人需要自行取得素材授权，或删除相关素材后再使用。
