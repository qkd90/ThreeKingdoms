#!/usr/bin/env python3
"""生成 wiki/武将技能/*.md（总览与按包分册），按武将登记规则参照和当前技能。

用法：
  python scripts/gen-hero-docs.py                       校验数据并覆盖写入总览与各分册
  python scripts/gen-hero-docs.py --check               只校验并与现有文档比对，不写文件；有差异时退出码为 1
  python scripts/gen-hero-docs.py --fetch-official-text 先重抓官网文本表，再照常生成

输出：
  wiki/武将技能/总览.md       武将包目录、「魏势力裁定补充」与「模式与版本说明」
  wiki/武将技能/标准.md       标准包
  wiki/武将技能/风林火山.md   风、林、火、山四个包，各占一节
  wiki/武将技能/一将成名.md   一将成名
  wiki/武将技能/界限突破.md   界限突破，含界一将成名
  wiki/武将技能/SP.md         SP 包，官网图鉴归入「其他」
  wiki/武将技能/国战.md       国战，体力按阴阳鱼标注
  wiki/武将技能/神将.md       神将
  wiki/武将技能/门阀士族.md   门阀士族
  wiki/武将技能/谋.md         谋
  wiki/武将技能/魔.md         魔
  wiki/武将技能/其他.md       官网图鉴「其他」，以及 Go 名册归入 other 的阴/雷版本

输入：
  scripts/roster.json         当前名册：武将、包、势力、体力与技能顺序；ol_/guo_ 条目另存
                              与 official_roster.go、kingdom_war_roster.go 一致的官网技能文本
  scripts/heroes.json         三国杀 OL 官网武将库，按中文名精确匹配
  scripts/hero-notes/*.json   该目录下的全部 JSON：人工差异表按文件名顺序合并；其中 format 为
                              "official-text" 的文件是官网文本表。两种写法见下
  wiki/武将技能/ 下的现有文档  文首说明与各包导语由脚本生成，武将条目由数据生成；
                              「魏势力裁定补充」「模式与版本说明」两节和各武将表格下方的说明段落
                              属于人工维护的内容，每次生成时从现有文档原样带过来

条目结构（各包一致）：

  ### 武将名

  势力 · 体力　｜　官网 · [武将名](https://www.sanguosha.com/hero/编号)

  | 技能 | 官方描述 |
  | --- | --- |
  | 技能名 | 官方文本，原文的分段用 <br> 连接在同一格 |

  > 本作结算：……（可选）

  单包分册里武将条目标题用二级标题；风林火山分册的四个包各占一节，武将条目标题用三级标题。

沿用其他版本的武将，元信息行写成「势力 · 体力　｜　OL Wiki · [版本名](https://wiki.xiaochao.org/generals/编号/)」。

人工差异表是一个对象，键为名册里的武将 ID，值可含：
  "note"        「本作结算」说明，不带前缀，只写实质差异（漏掉的效果、被简化的条件、不同的数值）
  "source"      "official"（默认，官网武将库）或 "olwiki"（OL Wiki 上的其他版本）
  "hero"        来源记录的 id：官网武将 id，或 OL Wiki 武将 id
  "link"        链接文字，默认用来源页面的武将名
  "extra_links" 追加的链接，每项为 {"source", "hero", "link"} 或 {"url", "label", "link"}
  "skills"      {"技能 ID": "替代描述"}：换用其他版本的官方文本
  "acquired"    {"技能名（觉醒后）": "官方描述"}：觉醒后才获得、不在名册里的技能，列在名册技能之后
  "runtime"     true 时使用名册技能说明，表头写为「本作技能说明」
olwiki 来源的武将，名册里的每项技能都要在 "skills" 里给出文本。替代描述必须是核实过的来源文本。

官网文本表（scripts/hero-notes/official-text.json）：
  {"format": "official-text", "source": …, "fetched": …, "heroes": {"官网武将编号": {"name": 中文名, "skills": {"技能名": "官网原文"}}}}
  heroes.json 抓取时把详情页里的 <br> 分段并成了一行，官网来源的技能因此优先取表里的原文。
  表与 heroes.json 去掉空白、<br> 和 ### 之后的部分后对不上，或表里缺少技能时，脚本报错并指出是哪名武将的哪个技能。
  表里没有的官网武将退回 heroes.json 的文本，按条目符号和编号补分段（只是近似）并打印提示。
  详情页里个别技能带 ### 分隔的多段文本，只取第一段。
"""
import glob
import html
import io
import json
import os
import re
import sys
import time
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ROSTER = os.path.join(ROOT, "scripts", "roster.json")
HEROES = os.path.join(ROOT, "scripts", "heroes.json")
NOTES_DIR = os.path.join(ROOT, "scripts", "hero-notes")
OUTPUT_DIR = os.path.join(ROOT, "wiki", "武将技能")
OVERVIEW = os.path.join(OUTPUT_DIR, "总览.md")
# (分册文件名, 分册标题, [(名册包, 小节标题)])。包顺序沿用官网图鉴的分类。
PACK_FILES = [
    ("标准.md", "标准", [("standard", "标准包")]),
    ("风林火山.md", "风林火山", [("wind", "风包"), ("woods", "林包"), ("fire", "火包"), ("mountain", "山包")]),
    ("一将成名.md", "一将成名", [("yijiang", "一将成名")]),
    ("界限突破.md", "界限突破", [("jie", "界限突破")]),
    ("SP.md", "SP 包", [("sp", "SP 包")]),
    ("国战.md", "国战", [("kingdom", "国战")]),
    ("神将.md", "神将", [("god", "神将")]),
    ("门阀士族.md", "门阀士族", [("clan", "门阀士族")]),
    ("谋.md", "谋", [("mou", "谋")]),
    ("魔.md", "魔", [("mo", "魔")]),
    ("其他.md", "其他", [("other", "其他")]),
]

OFFICIAL = "official"
OLWIKI = "olwiki"
LABELS = {OFFICIAL: "官网", OLWIKI: "OL Wiki"}
OFFICIAL_URL = "https://www.sanguosha.com/hero/{}"
OLWIKI_URL = "https://wiki.xiaochao.org/generals/{}/"
KINGDOMS = {"wei": "魏", "shu": "蜀", "wu": "吴", "qun": "群", "jin": "晋", "god": "神"}
OFFICIAL_ROLE_ID = re.compile(r"(?:ol|guo)_(\d+)")
# 官网用字与名册不同的武将：名册名 → 官网名。
OFFICIAL_ALIASES = {"张昭张纮": "张昭张弘"}
PACKS = [item for _, _, packs in PACK_FILES for item in packs]
RULING_TITLE = "魏势力裁定补充"
MODE_TITLE = "模式与版本说明"
LEGACY_MARKERS = ("当前实现对照", "〔差异", "〔模式", "〔版本")

NOTE_PREFIX = "本作结算："
NOTE_FIELDS = ("note", "source", "hero", "link", "extra_links", "skills", "acquired", "runtime")
OFFICIAL_TEXT_FORMAT = "official-text"
OFFICIAL_TEXT_FILE = "official-text.json"
USER_AGENT = "Mozilla/5.0"
FETCH_DELAY = 1.3

# 各包开头统一说明的一句：系统自动结算是全工程共性，不在逐个武将条目里重复。
AUTO_NOTE = "可以发动的技能由系统自动结算，无需玩家选择时不弹出询问；与官方文本有出入的结算写在对应武将表格下方的「本作结算」一行。"
SOURCE_NOTE = ("技能描述采用条目所链接页面的官方文本；ol_/guo_ 条目按服务端名册保存的官网文本生成，"
               "沿用其他版本的武将链接到三国杀 OL Wiki 上与实际结算一致的版本。")
FILE_NAV = ("[武将技能总览](总览.md) · [总规则](../总规则.md) · [卡牌说明](../卡牌说明.md) · "
            "[界与 SP 武将实现核对](../界与SP武将实现核对.md)")
ACQUIRED_NOTE = "觉醒后才获得的技能在表中标注「觉醒后」，描述取自 OL Wiki 收录的官方文本。"
YIJIANG_NOTE = ("本节文本取自三国杀 OL 官网武将库（<https://www.sanguosha.com/hero>，包「一将成名」，共 {count} 名）。"
                "本作按一将成名 2011–2017 的各包补齐武将技能，具体可用技能和模式限制见 "
                "[模式与版本说明](总览.md#模式与版本说明)。"
                "实际结算以牌桌显示的目标、手牌范围、阶段和当局状态为准。")
FENGLIN_NOTE = "风、林、火、山四包合为一册，依次列出。"
JIE_NOTE = "界限突破含界一将成名版本，收录范围见 [界与 SP 武将实现核对](../界与SP武将实现核对.md)。"
SP_NOTE = ("官网图鉴把 SP 系列归入「其他」。本册收录显示名以「SP」开头的武将，"
           "收录范围见 [界与 SP 武将实现核对](../界与SP武将实现核对.md)。")
OFFICIAL_TEXT_NOTE = ("官网武将详情页的技能原文，保留官网的分段（<br>）。heroes.json 抓取时丢掉了分段，"
                      "官网来源的技能优先用这里的文本；两边去掉空白和 <br> 后不一致时 gen-hero-docs.py 会报错。"
                      "用 python scripts/gen-hero-docs.py --fetch-official-text 重新抓取。")

# 总览的文首说明与导航行；通用结算规则写在总规则里，不再在这里重复。
OVERVIEW_NAV = ("[总规则](../总规则.md) · [卡牌说明](../卡牌说明.md) · [武将技能详细说明](../武将技能详细说明.md) · "
                "[界与 SP 武将实现核对](../界与SP武将实现核对.md) · [武将包目录](#武将包目录)")
OVERVIEW_INTRO = ("按武将包整理初始技能、觉醒后新增的技能和可继承技能。武将名下方给出规则参照；"
                  "表头为「官方描述」时引用对应版本的资料，表头为「本作技能说明」时按当前代码说明结算。"
                  "将包及势力沿用本项目名册。同名技能有多个版本时，优先按技能组合与现有机制确定参照。")

PACK_DOCS = {pack: (filename, title) for filename, title, packs in PACK_FILES for pack, _ in packs}
HEADING = re.compile(r"^(#{1,3})\s+(.+?)\s*$")
SKILL_TAB = re.compile(r'<div class="character-tab(?: on)?\s*">([^<]*)</div>')
SKILL_BLOCK = re.compile(r'<p class="skill-text">(.*?)</p>', re.S)
SKILL_SPAN = re.compile(r"<span[^>]*>(.*?)</span>", re.S)
HERO_TITLE = re.compile(r'<h1 class="hero-name">(.*?)<noscript>', re.S)


def rel(path):
    return os.path.relpath(path, ROOT).replace(os.sep, "/")


def read(path):
    with io.open(path, encoding="utf-8") as handle:
        return handle.read()


def load_json(path):
    with io.open(path, encoding="utf-8") as handle:
        return json.load(handle)


def squash(text):
    """去掉空白、<br> 和 ### 之后的部分，用来比较两份来源文本是否一致。"""
    text = text.split("###")[0].replace("\xa0", "")
    return re.sub(r"\s+|<br\s*/?>", "", text)


def cell(text):
    """来源文本写成表格单元格：取 ### 之前的第一段，原文的换行和 <br> 分段用 <br> 连接，竖线转义。"""
    text = text.split("###")[0].replace("\xa0", " ")
    text = re.sub(r"\s*<br\s*/?>\s*", "\n", text)
    lines = [re.sub(r"[ \t]+", " ", line).strip() for line in text.split("\n")]
    return "<br>".join(line.replace("|", "\\|") for line in lines if line)


def restore_breaks(text):
    """官网文本表里没有这名武将时的近似还原：heroes.json 把分段并成了一行，条目符号「•」和紧跟在冒号、分号后的编号另起一段。"""
    cuts = [match.start() for match in re.finditer("•", text)]
    for match in re.finditer(r"(?<=[：；]) ?(?=\d+\.)", text):
        opened = text.count("（", 0, match.start()) - text.count("）", 0, match.start())
        if opened <= 0:
            cuts.append(match.start())
    lines, start = [], 0
    for cut in sorted(cuts):
        lines.append(text[start:cut])
        start = cut
    lines.append(text[start:])
    return [line.strip() for line in lines if line.strip()]


def parse_official_page(markup):
    """官网武将详情页 → {"name", "skills": {技能名: 保留 <br> 分段的原文}}；页面结构与预期不符时返回 None。"""
    blocks = SKILL_BLOCK.findall(markup)
    names = [html.unescape(name).strip() for name in SKILL_TAB.findall(markup)]
    spans = SKILL_SPAN.findall(blocks[0]) if len(blocks) == 1 else []
    title = HERO_TITLE.search(markup)
    if not spans or len(names) != len(spans) or not title:
        return None
    skills = {}
    for name, span in zip(names, spans):
        text = re.sub(r"(?i)<br\s*/?>", "\n", span)
        text = html.unescape(re.sub(r"<[^>]+>", "", text)).replace("\xa0", " ")
        lines = [re.sub(r"[ \t]+", " ", line).strip() for line in text.split("\n")]
        skills[name] = "<br>".join(line for line in lines if line)
    return {"name": html.unescape(re.sub(r"<[^>]+>", "", title.group(1))).strip(), "skills": skills}


def fetch_official_text():
    """重抓官网文本表。表里的页面与 heroes.json 一致时不再请求；抓到的页面与 heroes.json 对不上就中止，不改写表。"""
    heroes = load_json(HEROES).get("heroes")
    path = os.path.join(NOTES_DIR, OFFICIAL_TEXT_FILE)
    current = load_json(path) if os.path.exists(path) else {}
    pages = current.get("heroes") if isinstance(current, dict) else None
    pages = dict(pages) if isinstance(pages, dict) else {}
    fetched = 0
    for hero in heroes:
        listed = {skill["name"]: skill["desc"] for skill in hero.get("skills", [])}
        page = pages.get(str(hero["id"]))
        if page and page.get("name") == hero["name"] and all(
                name in page["skills"] and squash(text) == squash(page["skills"][name]) for name, text in listed.items()):
            continue
        request = urllib.request.Request(OFFICIAL_URL.format(hero["id"]), headers={"User-Agent": USER_AGENT})
        with urllib.request.urlopen(request, timeout=40) as response:
            markup = response.read().decode("utf-8", "replace")
        time.sleep(FETCH_DELAY)
        page = parse_official_page(markup)
        if not page or page["name"] != hero["name"] or sorted(page["skills"]) != sorted(listed) or any(
                squash(text) != squash(page["skills"][name]) for name, text in listed.items()):
            raise SystemExit("官网页面 %s 与 heroes.json 里的「%s」对不上（技能名或正文不同），没有改写 %s；请核对后重新抓取 heroes.json" % (
                OFFICIAL_URL.format(hero["id"]), hero["name"], rel(path)))
        page["name"] = hero["name"]
        pages[str(hero["id"])] = page
        fetched += 1
        print("已抓取 %s（%s）" % (hero["name"], hero["id"]))
    body = {"format": OFFICIAL_TEXT_FORMAT, "source": "https://www.sanguosha.com/hero", "fetched": time.strftime("%Y-%m-%d"),
            "note": OFFICIAL_TEXT_NOTE, "heroes": {key: pages[key] for key in sorted(pages, key=int)}}
    os.makedirs(NOTES_DIR, exist_ok=True)
    with io.open(path, "w", encoding="utf-8", newline="\n") as handle:
        handle.write(json.dumps(body, ensure_ascii=False, indent=1) + "\n")
    print("已更新 %s：共 %d 名武将，本次抓取 %d 名" % (rel(path), len(pages), fetched))


def trim(lines):
    start, end = 0, len(lines)
    while start < end and not lines[start].strip():
        start += 1
    while end > start and not lines[end - 1].strip():
        end -= 1
    return lines[start:end]


def entry_notes(lines):
    """取出一个现有条目里表格下方的说明段落。表格上方除元信息行以外的旧说明无法保留，交回调用方提示。"""
    notes, current, table, meta = [], [], False, False
    above = []
    for line in lines:
        text = line.strip()
        if not text:
            if current:
                notes.append("\n".join(current))
                current = []
            continue
        if text.startswith("|"):
            table = True
            continue
        if not table:
            if meta:
                above.append(text)
            meta = True
            continue
        if text.startswith(">"):
            notes.append(text.lstrip(">").strip())
            current = []
        else:
            current.append(text)
    if current:
        notes.append("\n".join(current))
    return notes, above


def move_links(text):
    """分册位于子目录，表格下方说明里的同目录文档链接改成上一级目录。"""
    for name in ("总规则.md", "卡牌说明.md", "规则说明.md", "界与SP武将实现核对.md"):
        text = text.replace("](%s" % name, "](../%s" % name)
    return text


def anchor_links(text, pack_of, prefix="武将技能/"):
    """总览里的同页武将链接改为对应分册的链接；魏势力裁定补充与模式两节留在总览里。"""
    def replace(match):
        target = match.group(1)
        if target not in pack_of:
            return match.group(0)
        filename = PACK_DOCS[pack_of[target]][0]
        return "](%s%s#%s)" % (prefix, filename, target)
    return re.sub(r"\]\(#([^)\s]+)\)", replace, text)


def overview_links(text, pack_of):
    """旧索引里的链接改成总览位于分册目录下的相对写法。"""
    text = move_links(text)
    text = text.replace("](../README.md", "](../../README.md")
    text = text.replace("](武将技能/", "](")
    return anchor_links(text, pack_of, prefix="")


def preserved(sources, pack_of):
    """从现有索引与分册取出需要原样保留的部分：两节人工维护的内容，以及各武将表格下方的说明段落。
    sources 为 [(说明, 文本)]；同一段说明出现在多处时只保留一次。"""
    names = set(pack_of)
    sections, notes, above = {}, {}, []
    for _, text in sources:
        lines = text.split("\n")
        index = 0
        while index < len(lines):
            heading = HEADING.match(lines[index])
            if not heading:
                index += 1
                continue
            title = heading.group(2)
            end = index + 1
            while end < len(lines) and not HEADING.match(lines[end]):
                end += 1
            body = lines[index + 1:end]
            if title in (RULING_TITLE, MODE_TITLE):
                sections[title] = trim(body)
            elif title in names:
                found, extra = entry_notes(body)
                above.extend((title, item) for item in extra)
                if found:
                    merged = notes.setdefault(title, [])
                    for paragraph in found:
                        if paragraph not in merged:
                            merged.append(paragraph)
            index = end
    return sections, notes, above


def read_notes_dir(roster, skills_of, problems):
    """读取 hero-notes 下的全部 JSON：人工差异表按文件名顺序合并并校验，官网文本表单独交给调用方校验。

    写错的地方逐项记入 problems，并从合并结果里拿掉，保证后面照常走完、一次列出全部问题。"""
    names = {role["id"]: role["name"] for role in roster}

    def who(role_id):
        return "「%s」（%s）" % (role_id, names[role_id]) if role_id in names else "「%s」" % role_id

    notes, tables, origin = {}, [], {}
    for path in sorted(glob.glob(os.path.join(NOTES_DIR, "*.json"))):
        try:
            data = load_json(path)
        except (OSError, ValueError) as error:
            problems.append("%s 无法读取：%s" % (rel(path), error))
            continue
        if isinstance(data, dict) and data.get("format") == OFFICIAL_TEXT_FORMAT:
            tables.append((path, data))
            continue
        if not isinstance(data, dict):
            problems.append("%s 的顶层应是以武将 ID 为键的对象" % rel(path))
            continue
        for role_id, entry in data.items():
            if role_id not in names:
                problems.append("%s 引用了名册中不存在的武将 ID「%s」" % (rel(path), role_id))
                continue
            if not isinstance(entry, dict):
                problems.append("%s 里%s应是一个对象" % (rel(path), who(role_id)))
                continue
            unknown = sorted(set(entry) - set(NOTE_FIELDS))
            if unknown:
                problems.append("%s 里%s含未知字段：%s" % (rel(path), who(role_id), "、".join(unknown)))
            merged = notes.setdefault(role_id, {})
            seen = origin.setdefault(role_id, {})
            fields = []
            for key, value in entry.items():
                if isinstance(value, dict):
                    fields += [("%s.%s" % (key, name), item) for name, item in value.items()]
                else:
                    fields.append((key, value))
            for field, item in fields:
                earlier = seen.get(field)
                if earlier is not None and earlier[0] != item:
                    problems.append("%s 里%s的 %s 与 %s 里的内容不同" % (rel(path), who(role_id), field, rel(earlier[1])))
                seen[field] = (item, path)
            for key, value in entry.items():
                if isinstance(value, dict):
                    merged.setdefault(key, {}).update(value)
                else:
                    merged[key] = value
    for role_id, entry in notes.items():
        for key in ("note", "link"):
            value = entry.get(key)
            if value is not None and (not isinstance(value, str) or not value.strip() or "\n" in value):
                problems.append("%s的 %s 应是一行非空文字" % (who(role_id), key))
                entry.pop(key)
        if str(entry.get("note", "")).lstrip("> ").startswith(NOTE_PREFIX):
            problems.append("%s的 note 不要带「%s」前缀" % (who(role_id), NOTE_PREFIX))
        if "runtime" in entry and not isinstance(entry["runtime"], bool):
            problems.append("%s的 runtime 应为布尔值" % who(role_id))
        for key in ("skills", "acquired"):
            values = entry.get(key, {})
            if not isinstance(values, dict):
                problems.append("%s的 %s 应是以技能为键的对象" % (who(role_id), key))
                entry.pop(key, None)
                continue
            for name, value in list(values.items()):
                if not isinstance(value, str) or not value.strip() or "\n" in value:
                    problems.append("%s的 %s.%s 应是一段非空的来源文本" % (who(role_id), key, name))
                    values.pop(name)
            if key == "skills":
                for skill_id in list(values):
                    if skill_id not in skills_of[role_id]:
                        problems.append("%s的 skills 引用了该武将没有的技能 ID「%s」" % (who(role_id), skill_id))
                        values.pop(skill_id)
        if "hero" in entry and not str(entry["hero"]).isdigit():
            problems.append("%s的 hero 应是来源页面的数字 id" % who(role_id))
            entry.pop("hero")
        links = entry.get("extra_links", [])
        if not isinstance(links, list):
            problems.append("%s的 extra_links 应是一个数组" % who(role_id))
            links = []
        kept = []
        for item in links:
            if not isinstance(item, dict) or not item.get("link") or not (item.get("url") or item.get("hero")) \
                    or item.get("source", OFFICIAL) not in LABELS or ("hero" in item and not str(item["hero"]).isdigit()):
                problems.append("%s的 extra_links 每项需要 link，以及 url 或 hero；source 只能是 %s 或 %s" % (
                    who(role_id), OFFICIAL, OLWIKI))
            else:
                kept.append(item)
        if links != kept:
            entry["extra_links"] = kept
    return notes, tables


def official_text(tables, heroes_by_id, problems):
    """校验官网文本表，返回 {官网武将编号: {"name", "skills"}}。"""
    if not tables:
        return {}
    if len(tables) > 1:
        problems.append("hero-notes 下只能有一个 format 为 %s 的文件：%s" % (
            OFFICIAL_TEXT_FORMAT, "、".join(rel(path) for path, _ in tables)))
    path, data = tables[0]
    pages = data.get("heroes")
    if not isinstance(pages, dict):
        problems.append("%s 的 heroes 应是以官网武将编号为键的对象" % rel(path))
        return {}
    table = {}
    for key, page in pages.items():
        if not str(key).isdigit() or not isinstance(page, dict) or not isinstance(page.get("name"), str) \
                or not isinstance(page.get("skills"), dict):
            problems.append("%s 的「%s」应写成 {\"name\": 中文名, \"skills\": {技能名: 官网原文}}" % (rel(path), key))
            continue
        for name, text in page["skills"].items():
            if not isinstance(text, str) or not text.strip() or "\n" in text:
                problems.append("%s 里「%s」的技能「%s」应是一段非空的官网原文（分段写成 <br>）" % (rel(path), page["name"], name))
        table[str(int(key))] = page
        hero = heroes_by_id.get(int(key))
        if hero is None:
            continue
        if hero["name"] != page["name"]:
            problems.append("%s 里官网武将编号 %s 的名称「%s」与 heroes.json 的「%s」不同，请核对后重新抓取" % (
                rel(path), key, page["name"], hero["name"]))
            continue
        for skill in hero.get("skills", []):
            if skill["name"] not in page["skills"]:
                problems.append("%s 里官网武将「%s」（编号 %s）缺技能「%s」的原文，请用 --fetch-official-text 补抓" % (
                    rel(path), hero["name"], key, skill["name"]))
            elif squash(skill["desc"]) != squash(page["skills"][skill["name"]]):
                problems.append("%s 里「%s」的技能「%s」与 heroes.json 的文本对不上（比较时已忽略空白、<br> 和 ### 之后的部分），"
                                "请对照官网详情页更新其中一份" % (rel(path), hero["name"], skill["name"]))
    return table


def link_url(source, hero):
    if source == OLWIKI:
        return OLWIKI_URL.format(hero)
    return OFFICIAL_URL.format(hero)


def meta_line(role, note, source, hero):
    """元信息行：势力 · 体力／阴阳鱼　｜　出处 · 链接。"""
    parts = ["[%s](%s)" % (note.get("link") or hero["name"], link_url(source, hero["id"]))]
    label = LABELS[source]
    for extra in note.get("extra_links", []):
        extra_label = LABELS[extra.get("source", source)]
        if extra_label != label:
            parts.append(extra_label)
            label = extra_label
        url = extra["url"] if extra.get("url") else link_url(extra.get("source", source), extra["hero"])
        parts.append("[%s](%s)" % (extra["link"], url))
    if role["pack"] == "kingdom":
        hp = "%s 阴阳鱼" % format(role["hp"], "g")
    else:
        hp = "%d 体力" % role["hp"]
    return "%s · %s　｜　%s · %s" % (KINGDOMS[role["kingdom"]], hp, LABELS[source], " · ".join(parts))


def build():
    problems, fallback = [], []
    roster = load_json(ROSTER)
    heroes = load_json(HEROES).get("heroes")
    if not isinstance(roster, list) or not isinstance(heroes, list):
        raise SystemExit("生成失败：roster.json 与 heroes.json 的结构不符合预期")
    by_name, by_id = {}, {}
    for hero in heroes:
        by_name.setdefault(hero["name"], []).append(hero)
        by_id[hero["id"]] = hero
    skills_of = {role["id"]: [skill["id"] for skill in role["skills"]] for role in roster}
    if len(skills_of) != len(roster):
        ids = [role["id"] for role in roster]
        problems.append("roster.json 里有重复的武将 ID：%s" % "、".join(sorted({item for item in ids if ids.count(item) > 1})))
    names = [role["name"] for role in roster]
    if len(set(names)) != len(names):
        problems.append("roster.json 里有重名的武将：%s" % "、".join(sorted({item for item in names if names.count(item) > 1})))
    notes, tables = read_notes_dir(roster, skills_of, problems)
    pages = official_text(tables, by_id, problems)

    pack_of = {role["name"]: role["pack"] for role in roster}
    sources = []
    if os.path.exists(OVERVIEW):
        sources.append((rel(OVERVIEW), read(OVERVIEW)))
    for filename, _, _ in PACK_FILES:
        path = os.path.join(OUTPUT_DIR, filename)
        if os.path.exists(path):
            sources.append((rel(path), read(path)))
    sections, carried, above = preserved(sources, pack_of)
    for title in (RULING_TITLE, MODE_TITLE):
        if not sections.get(title):
            problems.append("现有 %s 里找不到「%s」一节，无法保留；请先补回这一节" % (rel(OVERVIEW), title))
    for title, text in above:
        print("提示：「%s」表格上方的旧说明没有保留：%s" % (title, text), file=sys.stderr)

    entries = {pack: [] for pack, _ in PACKS}
    official_count = olwiki_count = noted_count = 0
    for role in roster:
        note = notes.get(role["id"], {})
        label = "「%s」（%s）" % (role["id"], role["name"])
        hp = role.get("hp")
        if role.get("pack") == "kingdom":
            valid_hp = isinstance(hp, (int, float)) and not isinstance(hp, bool) and hp in (1.5, 2, 2.5)
        else:
            valid_hp = isinstance(hp, int) and not isinstance(hp, bool)
        if role.get("kingdom") not in KINGDOMS or not valid_hp:
            problems.append("名册武将%s的势力「%s」或体力／阴阳鱼「%s」不符合预期" % (label, role.get("kingdom"), hp))
            continue
        catalog = OFFICIAL_ROLE_ID.fullmatch(role["id"])
        source = note.get("source", OFFICIAL)
        if source not in LABELS:
            problems.append("%s的 source 应为 %s 或 %s" % (label, OFFICIAL, OLWIKI))
            continue
        if source == OLWIKI:
            if not note.get("hero"):
                problems.append("%s是 OL Wiki 来源，需要用 hero 指定武将 id" % label)
                continue
            hero = {"id": note["hero"], "name": role["name"]}
        elif note.get("hero"):
            hero = by_id.get(int(note["hero"]))
            if not hero:
                problems.append("%s用 hero 指定的官网武将编号「%s」在 heroes.json 里不存在" % (label, note["hero"]))
                continue
        elif catalog:
            hero = by_id.get(int(catalog.group(1)))
            if not hero:
                problems.append("%s按武将 ID 确定的官网编号「%s」在 heroes.json 里不存在" % (label, catalog.group(1)))
                continue
        else:
            found = by_name.get(OFFICIAL_ALIASES.get(role["name"], role["name"]))
            if not found:
                problems.append("名册武将「%s」在官网武将库中找不到同名武将，也没有在 hero-notes 指定来源" % role["name"])
                continue
            if len(found) > 1:
                problems.append("官网武将库里有 %d 个同名武将「%s」，请在 hero-notes 用 hero 指定「%s」的来源" % (len(found), role["name"], role["name"]))
                continue
            hero = found[0]
        rows = []
        for skill in role["skills"]:
            override = note.get("skills", {}).get(skill["id"])
            if note.get("runtime") and override is None:
                override = skill.get("text")
                if not override:
                    problems.append("名册武将%s的「%s」缺少本作技能说明" % (label, skill["name"]))
                    continue
            if source == OFFICIAL and catalog and override is None:
                override = skill.get("text")
                if not override:
                    problems.append("名册武将%s的「%s」缺少服务端名册保存的官网技能文本" % (label, skill["name"]))
                    continue
            if override is not None:
                rows.append((skill["name"], cell(override)))
                continue
            if source == OLWIKI:
                problems.append("名册武将「%s」的技能「%s」是 OL Wiki 来源，需在 hero-notes 的 skills 里给出文本" % (role["name"], skill["name"]))
                continue
            listed = [item["desc"] for item in hero.get("skills", []) if item["name"] == skill["name"]]
            if not listed:
                problems.append("名册武将「%s」的技能「%s」在官网武将库里没有同名技能，需在 hero-notes 的 skills 里给出替代描述" % (
                    role["name"], skill["name"]))
                continue
            page = pages.get(str(hero["id"]))
            if page and skill["name"] in page["skills"]:
                text = page["skills"][skill["name"]]
            else:
                text = "<br>".join(restore_breaks(listed[0].split("###")[0].replace("\xa0", " ")))
                fallback.append("%s／%s" % (role["name"], skill["name"]))
            rows.append((skill["name"], cell(text)))
        if not rows:
            problems.append("名册武将「%s」没有任何技能文本" % role["name"])
            continue
        rows += [(name, cell(text)) for name, text in note.get("acquired", {}).items()]
        settlement = [NOTE_PREFIX + move_links(note["note"])] if note.get("note") else []
        for paragraph in carried.get(role["name"], []):
            paragraph = move_links(paragraph.strip())
            if not paragraph.startswith(NOTE_PREFIX):
                paragraph = NOTE_PREFIX + paragraph
            if paragraph not in settlement:
                settlement.append(paragraph)
        if settlement:
            noted_count += 1
        if source == OFFICIAL:
            official_count += 1
        else:
            olwiki_count += 1
        if role["pack"] not in entries:
            problems.append("名册武将「%s」的包「%s」没有登记，请在脚本的 PACKS 里补上" % (role["name"], role["pack"]))
            continue
        entries[role["pack"]].append((role, meta_line(role, note, source, hero), rows, settlement, note.get("runtime", False)))

    if problems:
        raise SystemExit("生成失败：\n" + "\n".join("· " + item for item in problems))
    if fallback:
        print("提示：%s 里没有这些技能所在页面的原文，已退回 heroes.json 的文本并照条目符号和编号补了分段（只是近似）：%s" % (
            OFFICIAL_TEXT_FILE, "、".join(fallback)), file=sys.stderr)

    for title in carried:
        if title not in pack_of:
            print("提示：现有文档里「%s」的说明段落因该武将不在名册中而没有保留" % title, file=sys.stderr)

    index_rows = []
    for filename, title, packs in PACK_FILES:
        count = sum(len(entries[pack]) for pack, _ in packs)
        label = "[%s](%s)" % (title, filename)
        if len(packs) > 1:
            label += "（%s）" % " · ".join("%s %d" % (pack_title, len(entries[pack])) for pack, pack_title in packs)
        index_rows.append("| %s | %d | %s |" % (title, count, label))

    files = []
    overview_blocks = [
        ["# 武将技能", "", OVERVIEW_NAV],
        [OVERVIEW_INTRO],
        ["## 武将包目录", "", "| 武将包 | 武将数 | 分册 |", "| --- | ---: | --- |"] + index_rows,
        ["## " + RULING_TITLE, ""] + overview_links("\n".join(sections[RULING_TITLE]), pack_of).split("\n"),
        ["## " + MODE_TITLE, ""] + overview_links("\n".join(sections[MODE_TITLE]), pack_of).split("\n"),
    ]
    files.append((OVERVIEW, overview_blocks))

    for filename, title, packs in PACK_FILES:
        intro = []
        if len(packs) > 1:
            intro.append(FENGLIN_NOTE)
        if filename == "一将成名.md":
            intro.append(YIJIANG_NOTE.format(count=len(entries["yijiang"])))
        if filename == "界限突破.md":
            intro.append(JIE_NOTE)
        if filename == "SP.md":
            intro.append(SP_NOTE)
        rows = [row for pack, _ in packs for _, _, table, _, _ in entries[pack] for row in table]
        intro.append(SOURCE_NOTE + (ACQUIRED_NOTE if any(name.endswith("（觉醒后）") for name, _ in rows) else ""))
        intro.append(AUTO_NOTE)
        blocks = [["# " + title, "", FILE_NAV]] + [[paragraph] for paragraph in intro]
        entry_heading = "## " if len(packs) == 1 else "### "
        for pack, pack_title in packs:
            if len(packs) > 1:
                blocks.append(["## " + pack_title])
            for role, meta, rows, settlement, runtime in entries[pack]:
                text_header = "本作技能说明" if runtime else "官方描述"
                block = [entry_heading + role["name"], "", meta, "", "| 技能 | %s |" % text_header, "| --- | --- |"]
                block += ["| %s | %s |" % row for row in rows]
                if settlement:
                    block += [""] + ["> " + line for text in settlement for line in text.split("\n")]
                blocks.append(block)
        files.append((os.path.join(OUTPUT_DIR, filename), blocks))

    texts = []
    for path, blocks in files:
        text = "\n\n".join("\n".join(block) for block in blocks) + "\n"
        stale = sorted(set(marker for marker in LEGACY_MARKERS if marker in text))
        if stale:
            raise SystemExit("生成失败：%s 里还留有旧标记 %s，请检查保留段落和 hero-notes" % (rel(path), "、".join(stale)))
        texts.append((path, text))
    stats = "武将条目 %d（官网 %d，OL Wiki %d），带「本作结算」%d，分册 %d 个" % (
        len(roster), official_count, olwiki_count, noted_count, len(PACK_FILES))
    return texts, stats


def main():
    # 控制台编码里没有的字符用问号代替，避免提示信息打断生成。
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(errors="replace")
    if "--fetch-official-text" in sys.argv[1:]:
        fetch_official_text()
    texts, stats = build()
    if "--check" in sys.argv[1:]:
        stale = []
        for path, text in texts:
            if not os.path.exists(path) or read(path) != text:
                stale.append(rel(path))
        if stale:
            print("%s 与数据不一致，需要重新生成。%s" % ("、".join(stale), stats))
            return 1
        print("总览与分册共 %d 个文件与数据一致。%s" % (len(texts), stats))
        return 0
    os.makedirs(OUTPUT_DIR, exist_ok=True)
    for path, text in texts:
        with io.open(path, "w", encoding="utf-8", newline="\n") as handle:
            handle.write(text)
    print("已生成 %s 及 %d 个分册：%s" % (rel(OVERVIEW), len(texts) - 1, stats))
    return 0


if __name__ == "__main__":
    sys.exit(main())
