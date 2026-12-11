#!/usr/bin/env python3
"""从三国杀 OL 官网武将库抓取武将名单与官方技能文本，并补齐缺失的立绘。

用法：python scripts/fetch-heroes.py [--dry-run]
产物：scripts/heroes.json（名单与技能文本）、web/assets/generals/<武将ID>.jpg（600x760）。
"""
import html
import io
import json
import re
import sys
import time
import urllib.request
from PIL import Image
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SERVER_DIR = ROOT / "internal" / "server"
LIBRARY_URL = "https://www.sanguosha.com/hero"
DETAIL_URL = "https://www.sanguosha.com/hero/{}"
PORTRAIT_URL = "https://web.sanguosha.com/220/miniGame/release/laya2/res/runtime/m/general/big/static/{:02d}00.png"
OUT_JSON = ROOT / "scripts" / "heroes.json"
GENERAL_DIR = ROOT / "web" / "assets" / "generals"
SIZE = (600, 760)
KINGDOMS = {"魏": "wei", "蜀": "shu", "吴": "wu", "群": "qun", "晋": "jin", "神": "god"}


def fetch(url):
    request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return response.read()


def library():
    """官网武将库的 JSON-LD 完整名单；同名和不同玩法的版本按 gid 分开保留。"""
    page = fetch(LIBRARY_URL).decode("utf-8", "replace")
    blocks = re.findall(r'<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>', page, re.S)
    items = []
    for entry in json.loads(blocks[0])["itemListElement"]:
        item = entry["item"]
        items.append({"id": int(entry["url"].rsplit("/", 1)[-1]), "name": item["name"], "genre": item["genre"],
                      "kingdom": KINGDOMS.get(item["characterClass"], item["characterClass"]), "hp": item["strength"],
                      "image": item.get("image", "")})
    return sorted(items, key=lambda item: item["id"])


def skills(page):
    """详情页的技能名与官方描述；描述里的分段以 <br> 连接。"""
    names = re.findall(r'<div class="character-tab[^"]*">(.*?)</div>', page, re.S)
    texts = re.findall(r'<p class="skill-text">(.*?)</p>', page, re.S)
    spans = re.findall(r"<span[^>]*>(.*?)</span>", texts[0], re.S) if texts else []
    clean = lambda s: re.sub(r"\s*\n\s*", "<br>", html.unescape(re.sub(r"<[^>]+>", "", s)).strip())
    return [{"name": clean(n), "desc": re.sub(r"[ \t]+", " ", clean(d))} for n, d in zip(names, spans)]


def load_portrait(image_url):
    image = Image.open(io.BytesIO(fetch(image_url))).convert("RGB")
    width, height = image.size
    if width / height > SIZE[0] / SIZE[1]:
        cropped = round(height * SIZE[0] / SIZE[1])
        left = (width - cropped) // 2
        image = image.crop((left, 0, left + cropped, height))
    else:
        cropped = round(width * SIZE[1] / SIZE[0])
        image = image.crop((0, 0, width, cropped))
    return image.resize(SIZE, Image.LANCZOS)


def heroes():
    """武将清单取自各名册里的 general("ID", "中文名"…)。"""
    found = {}
    for path in sorted(SERVER_DIR.glob("*.go")):
        text = path.read_text(encoding="utf-8")
        for role_id, name in re.findall(r'general\("([a-z_0-9]+)",\s*"([^"]+)"', text):
            found.setdefault(role_id, name)
        prefix = {"kingdom_war_roster.go": "guo_", "official_roster.go": "ol_"}.get(path.name, "")
        if prefix:
            for gid, name in re.findall(r'\{gid:\s*(\d+),\s*name:\s*"([^"]+)"', text):
                found.setdefault(f"{prefix}{gid}", name)
    return found


def main():
    dry_run = "--dry-run" in sys.argv[1:]
    catalog = {}
    if OUT_JSON.exists():
        catalog = {hero["id"]: hero for hero in json.loads(OUT_JSON.read_text(encoding="utf-8"))["heroes"]}
    heroes_list = library()
    for item in heroes_list:
        if item["id"] in catalog and catalog[item["id"]].get("skills"):
            catalog[item["id"]].update(item)
            continue
        page = fetch(DETAIL_URL.format(item["id"])).decode("utf-8", "replace")
        time.sleep(0.15)
        catalog[item["id"]] = {**item, "skills": skills(page)}
        print(f"{item['id']} {item['name']}：" + " / ".join(skill["name"] for skill in catalog[item["id"]]["skills"]))
    if not dry_run:
        OUT_JSON.write_bytes((json.dumps({"source": LIBRARY_URL, "heroes": [catalog[key] for key in sorted(catalog)]},
                                         ensure_ascii=False, indent=1) + "\n").encode("utf-8"))

    # 立绘按中文名对应官网武将，已有立绘的跳过。
    by_name = {hero["name"]: hero for hero in catalog.values()}
    missing, skipped = [], []
    for role_id, name in heroes().items():
        target = GENERAL_DIR / f"{role_id}.jpg"
        if target.exists():
            continue
        hero = by_name.get(name)
        if hero is None:
            missing.append(f"{role_id} {name}")
            continue
        print(f"立绘 {role_id} {name} ← 官网 {hero['id']}")
        if not dry_run:
            try:
                load_portrait(hero["image"] or PORTRAIT_URL.format(hero["id"])).save(target, "JPEG", quality=85, optimize=True)
            except Exception as error:
                target.exists() and target.unlink()
                missing.append(f"{role_id} {name}（下载失败：{error}）")
    if missing:
        print("官网没有对应武将或立绘下载失败：" + "；".join(missing))
    print(f"共 {len(catalog)} 名武将资料，{len(missing)} 名缺立绘")


if __name__ == "__main__":
    main()
