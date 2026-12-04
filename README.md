# 江关对弈

江关对弈是一款三国题材的回合制卡牌对战游戏，支持 1v1 人机、1v1 好友、2v2、3v3 和虎牢关联军挑战。玩家使用各自的账号，在电脑或手机浏览器里凭房间号入席，也可由房主安排电脑补位。不同房间可以同时开局。Go 服务负责发牌、校验出牌和结算，SQLite 保存账号、房间和牌局。

## PyCharm 一键打包

在 PyCharm 打开项目，在运行配置列表选择 **江关对弈 · 打包 amd64**，再点运行。也可直接在项目根目录的 Terminal 执行同一条命令。打包需要 Go 1.25 或更高版本。 [PyCharm Shell Script 运行配置](https://www.jetbrains.com/help/pycharm/run-debug-configuration-shell-script.html)

```powershell
go run ./cmd/package-image
```

生成的文件为 `dist/jiangguan-v2.2.tar`，镜像名为 `jiangguan:v2.2`。版本号在 `cmd/package-image/main.go` 的 `version` 常量里，每次改动代码后加 1，并同步 `compose.yaml` 的 `image`。新归档生成成功后会替换上一次的同名包，并清理能确认是本项目生成的旧 amd64、arm64 包和只有生成文件的旧归档目录。打包可在 Windows 上直接完成。

## 极空间 Docker 运行

把该 `.tar` 上传到极空间的 `docker/jiangguan`。在 amd64 的极空间上进入存放归档的目录，执行以下命令。 [Docker 镜像导入](https://docs.docker.com/reference/cli/docker/image/load/) · [Docker 容器启动参数](https://docs.docker.com/reference/cli/docker/container/run/)

```sh
docker load -i jiangguan-v2.2.tar
docker run -d --name jiangguan-duel --pull never --restart unless-stopped \
  --security-opt no-new-privileges \
  -p 28647:28647/tcp \
  --mount type=volume,source=jiangguan-duel_jiangguan-data,target=/data \
  jiangguan:v2.2
docker exec jiangguan-duel /jiangguan healthcheck
```

局域网访问地址是 `http://<极空间局域网 IP>:28647`。也可以在极空间界面导入镜像，再创建容器并映射 TCP `28647:28647`，给 `/data` 挂载持久化卷。使用 NAS 文件夹做目录映射时，目录需允许 UID/GID `10001:10001` 读写。

使用 Compose 时，把项目的 `compose.yaml` 一并上传，导入镜像后执行 `docker compose -p jiangguan-duel up -d`。相同的项目名会使用 `jiangguan-duel_jiangguan-data`。已有部署更新时，沿用原容器的 `/data` 挂载。

## 好友如何从外网加入

- **节点小宝设备组网**适合两边的设备已经获准加入同一组网的情况。好友连接后，用浏览器打开 `http://<极空间的节点小宝组网 IP>:28647`。官方的设备组网流程使用同一个节点小宝账号，帮助中心目前说明个人版暂不支持多人分享。 [节点小宝设备组网](https://iepose.com/helpcenter_v3/docs/7.1-%E8%AE%BE%E5%A4%87%E7%BB%84%E7%BD%91.html) · [节点小宝常见问题](https://iepose.com/helpcenter_v3/docs/11-%E5%B8%B8%E8%A7%81%E9%97%AE%E9%A2%98.html)
- **好友只用浏览器**时，可以在节点小宝的「内网穿透」中只映射游戏的 `<极空间局域网 IP>:28647`，访问规则选择密码认证。把生成的 HTTPS 游戏网址和访问密码发给好友。部署入口固定为 HTTPS 时，可设置 `COOKIE_SECURE=1`，并将 `TRUSTED_ORIGIN` 填为该入口的完整来源，例如 `https://你的游戏域名`。 [节点小宝内网穿透和访问规则](https://iepose.com/helpcenter_v3/docs/9-%E5%86%85%E7%BD%91%E7%A9%BF%E9%80%8F.html)
- **极空间普通账号**可以作为另一个入口。给好友单独添加普通账号，在普通账号可使用「远程访问」的前提下，把游戏地址配置成该账号可用的网页入口。若客户端支持将该入口固定到桌面，由好友在自己的账号里固定。用手机流量验证能打开游戏并登录后，再把它作为常用入口。 [极空间远程访问与多用户功能](https://www.zspace.cn/software/)

每位玩家分别注册游戏账号。房主从大厅选择模式创建房间，再把房间号发给好友。复制邀请链接时，使用好友也能打开的游戏地址进入房间。

## 从源码运行

在项目根目录执行 `go run .`，然后访问 `http://localhost:28647`。也可以用 Docker 构建后通过 Compose 启动。

```sh
docker build --platform linux/amd64 -t jiangguan:v2.2 .
docker compose -p jiangguan-duel up -d
```

| 环境变量 | 作用 | 默认值 |
| --- | --- | --- |
| `GAME_PORT` | Compose 发布到宿主机的 TCP 端口 | `28647` |
| `LISTEN_ADDR` | Go 服务监听地址 | `:28647` |
| `DATA_DIR` | SQLite 数据目录 | 容器为 `/data`，本地为 `./data` |
| `COOKIE_SECURE` | 仅通过 HTTPS 提供入口时可设为 `1` | 未设置 |
| `ADMIN_NAMES` | 后台管理的管理员用户名，逗号分隔，忽略大小写；未设置时没有人能进入后台 | 未设置 |
| `TRUSTED_ORIGIN` | 信任一个明确的反向代理入口，填写协议和主机名，非默认端口也写上 | 未设置 |

健康检查地址为 `/healthz`。备份时先停止容器，再复制数据卷内容。

## 玩法

共用的回合流程、响应和续局机制见 [规则说明](wiki/规则说明.md)。牌堆和技能见 [卡牌说明](wiki/卡牌说明.md) 与 [武将技能](wiki/武将技能.md)。

在「设置」中可选基础、高手或地狱难度。房主保存后，房间里的电脑会从下一步行动采用该难度。[电脑难度说明](wiki/规则说明.md#续局与电脑)

管理员可在「后台管理 → 武将与技能」启用或停用武将。状态保存在服务端，停用后会刷新尚未选定的候选。[候选武将规则](wiki/规则说明.md#候选武将)

对局中点击自己头像旁的「肤」可更换该武将的皮肤，选择保存在账号上，房间里的其他人也会看到。[皮肤来源与更新](README.md#插画)

| 模式 | 开局方式 |
| --- | --- |
| [1v1 单人对弈](wiki/玩法/1v1-单人对弈.md) | 单独挑战电脑。 |
| [1v1 好友对战](wiki/玩法/1v1-好友对战.md) | 创建房间并凭房间号邀友。 |
| [2v2 组队](wiki/玩法/2v2-组队.md) | 与好友或电脑队友迎战两台电脑。 |
| [3v3 组队](wiki/玩法/3v3-组队.md) | 六席入座后由房主开始，六席各自从五名候选中选将。阵营交替行动，击败对方全队获胜。 |
| [虎牢关](wiki/玩法/虎牢关.md) | 邀友或带电脑队友组成三席联军，在两阶段挑战中击败吕布。 |

武将名单：

- 标准：曹操、司马懿、夏侯惇、张辽、许褚、郭嘉、甄姬、李典、刘备、关羽、张飞、赵云、徐庶、马超、诸葛亮、黄月英、孙权、甘宁、吕蒙、黄盖、周瑜、大乔、陆逊、孙尚香、华佗、吕布、貂蝉、华雄、袁术、公孙瓒。
- 界限突破：界赵云。
- SP：SP赵云。
- 风：夏侯渊、曹仁、黄忠、魏延、张角、小乔、周泰、于吉。
- 林：曹丕、徐晃、孟获、祝融、孙坚、鲁肃、贾诩、董卓。
- 火：荀彧、典韦、卧龙诸葛亮、庞统、太史慈、袁绍、颜良文丑、庞德。
- 山：张郃、邓艾、刘禅、姜维、孙策、张昭张纮、蔡文姬、左慈。
- 一将成名：新增 70 个选将条目，各模式默认启用。徐庶和华雄沿用标准包版本。[完整名单与原创技能](wiki/武将技能.md#一将成名原创)

## 插画

既有武将卡面与卡牌插画包含来自 QSanguosha-v2（太阳神三国杀）的素材，分别位于 `web/assets/generals/` 和 `web/assets/card-art/`。一将成名武将的默认头像位置显示姓名标识。扩展包头像位于 `web/assets/portraits/`，大厅插画位于 `web/assets/fort.webp`。

皮肤立绘位于 `web/assets/skins/`，每名武将一款，取自[三国杀 OL Wiki](https://wiki.xiaochao.org/skins/) 的皮肤图鉴（最高品质的静态皮肤，裁成 600×760）。新增武将后运行 `python scripts/fetch-skins.py` 重新抓取并生成 `skins.go`。
