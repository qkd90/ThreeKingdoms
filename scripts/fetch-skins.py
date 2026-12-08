#!/usr/bin/env python3
"""从三国杀 OL Wiki 的 catalog.json 为每名武将抓取一款皮肤立绘。

用法：python scripts/fetch-skins.py
产物：web/assets/skins/<武将ID>-<皮肤编号>.jpg（600x760）与 skins.go。
"""
import io
import json
import re
import sys
import urllib.request
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
SERVER_DIR = ROOT / "internal" / "server"
CATALOG_URL = "https://wiki.xiaochao.org/browse/catalog.json"
MINI_URL = "https://web.sanguosha.com/220/miniGame/release/laya2/res/runtime/m/general/big/static/{}.png"
FULL_URL = "https://web.sanguosha.com/220/h5_2/res/runtime/pc/general/big/static/{}.png"
OUT_DIR = ROOT / "web" / "assets" / "skins"
SIZE = (600, 760)
ASPECT = 750 / 950


def fetch(url):
    request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return response.read()


def heroes():
    found = {}
    for path in sorted(SERVER_DIR.glob("*.go")):
        source = path.read_text(encoding="utf-8")
        patterns = (
            r'general\("([a-z_0-9]+)",\s*"([^"]+)"',
            r'^\s*\{"([a-z_0-9]+)",\s*"([^"]+)",\s*"(?:wei|shu|wu|qun)",\s*"(?:male|female)",',
        )
        for pattern in patterns:
            for role_id, name in re.findall(pattern, source, re.MULTILINE):
                found.setdefault(role_id, name)
    return list(found.items())


def pick_skin(catalog, hero):
    general_ids = {g["id"] for g in catalog["generals"] if g["name"] == hero and g.get("status") == "available"}
    defaults = {f"{gid}00" for gid in general_ids}
    owned = [
        s for s in catalog["skins"]
        if s.get("status") == "available"
        and not s.get("dynamic")
        and "Q版" not in s["name"]
        and s["id"] not in defaults
        and (s["name"].endswith("*" + hero) or general_ids & set(s.get("ownerGeneralIds", [])))
    ]
    # 同名皮肤优先，避免选到同名其他版本（界/SP）的皮肤。
    pool = [s for s in owned if s["name"].endswith("*" + hero)] or owned
    if not pool:
        return None
    return max(pool, key=lambda s: (s.get("quality", 0), -int(s["id"])))


def load_portrait(skin_id):
    sources = []
    for url in (MINI_URL.format(skin_id), FULL_URL.format(skin_id)):
        try:
            image = Image.open(io.BytesIO(fetch(url))).convert("RGB")
        except Exception as error:  # 缺图时回退到另一个来源
            print(f"    跳过 {url}: {error}", file=sys.stderr)
            continue
        sources.append(image)
    if not sources:
        raise RuntimeError(f"皮肤 {skin_id} 没有可用的立绘")
    portrait = next((image for image in sources if image.height >= image.width), max(sources, key=lambda image: image.width))
    width, height = portrait.size
    if width / height > ASPECT:
        cropped = round(height * ASPECT)
        left = (width - cropped) // 2
        portrait = portrait.crop((left, 0, left + cropped, height))
    else:
        cropped = round(width / ASPECT)
        portrait = portrait.crop((0, 0, width, cropped))
    return portrait.resize(SIZE, Image.LANCZOS)


def main():
    catalog = json.loads(fetch(CATALOG_URL))
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    entries = []
    for role_id, hero in heroes():
        skin = pick_skin(catalog, hero)
        if skin is None:
            print(f"{role_id} {hero}: 没有可用皮肤")
            continue
        name = skin["name"].split("*")[0]
        target = OUT_DIR / f"{role_id}-{skin['id']}.jpg"
        load_portrait(skin["id"]).save(target, "JPEG", quality=85, optimize=True)
        entries.append((role_id, skin["id"], name))
        print(f"{role_id} {hero}: {name}（{skin['qualityName']}，{skin['id']}）{target.stat().st_size // 1024} KB")
    lines = [
        "package server",
        "",
        "// 本文件由 scripts/fetch-skins.py 生成，请勿手改。",
        "// Key 对应 web/assets/skins/<武将ID>-<Key>.jpg，默认立绘不计入。",
        "",
        "type skinInfo struct {",
        '\tKey  string `json:"key"`',
        '\tName string `json:"name"`',
        "}",
        "",
        "var roleSkins = map[string][]skinInfo{",
    ]
    lines += [f'\t"{role_id}": {{{{Key: "{key}", Name: "{name}"}}}},' for role_id, key, name in entries]
    lines += ["}", ""]
    (SERVER_DIR / "skins.go").write_text("\n".join(lines), encoding="utf-8")
    print(f"共写入 {len(entries)} 款皮肤")


if __name__ == "__main__":
    main()
