#!/usr/bin/env python3
"""从三国杀 OL Wiki 抓取每名武将的技能与阵亡配音。

用法：python scripts/fetch-voices.py [--pack jie --pack sp] [--dry-run]
--pack 可重复指定，只更新所选武将包；--dry-run 只打印匹配结果，不下载。
产物：web/assets/sfx/generals/<武将ID>/<技能ID>_<序号>.mp3、death_<序号>.mp3 与 voices.json（台词清单）。
技能按中文名对应 Wiki 记录；OL 本体没有的技能回退到同一武将的其他版本（如界版）。
"""
import argparse
import json
import os
import re
import sys
import time
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SERVER_DIR = ROOT / "internal" / "server"
CATALOG_URL = "https://wiki.xiaochao.org/browse/catalog.json"
DETAIL_URL = "https://wiki.xiaochao.org/browse/generals/{}/detail.json"
VOICE_HOST = "web.sanguosha.com"
OUT_DIR = ROOT / "web" / "assets" / "sfx" / "generals"
PACK_COLLECTION = {
    "standard": "标准版", "jie": "界限突破", "sp": "SP",
    "wind": "神话再临", "fire": "神话再临", "woods": "神话再临", "mountain": "神话再临", "yijiang": "一将成名",
}
BITRATES = {
    3: [0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320],  # MPEG1 Layer III
    2: [0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160],      # MPEG2/2.5 Layer III
}
SAMPLE_RATES = {3: [44100, 48000, 32000], 2: [22050, 24000, 16000], 0: [11025, 12000, 8000]}


def fetch(url):
    request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return response.read()


def mp3_seconds(data):
    """逐帧校验 MPEG Layer III 并返回时长（秒），不是有效音频时返回 None。"""
    offset = 0
    if data[:3] == b"ID3" and len(data) >= 10:
        size = data[6:10]
        offset = 10 + (size[0] << 21 | size[1] << 14 | size[2] << 7 | size[3])
        # 有些旧录音的 ID3 长度偏短，向后找到第一个 MPEG Layer III 帧。
        for frame in range(offset, min(offset + 4096, len(data) - 3)):
            if data[frame] == 0xFF and data[frame + 1] & 0xE6 == 0xE2:
                offset = frame
                break
    seconds, frames = 0.0, 0
    while offset + 4 <= len(data) and data[offset] == 0xFF and data[offset + 1] & 0xE0 == 0xE0:
        version, layer = data[offset + 1] >> 3 & 3, data[offset + 1] >> 1 & 3
        bitrate, rate, padding = data[offset + 2] >> 4, data[offset + 2] >> 2 & 3, data[offset + 2] >> 1 & 1
        if version == 1 or layer != 1 or not 0 < bitrate < 15 or rate == 3:
            break
        kbps, hz = BITRATES[version][bitrate], SAMPLE_RATES[version][rate]
        if version == 3:
            offset += 144 * kbps * 1000 // hz + padding
            seconds += 1152 / hz
        else:
            offset += 72 * kbps * 1000 // hz + padding
            seconds += 576 / hz
        frames += 1
    return seconds if frames >= 2 and offset <= len(data) else None


def skill_names():
    """skillCatalog：技能 ID → 技能名，含各武将包用 registerPackSkills 登记的技能。"""
    names = {}
    pattern = r'^\s*"?([a-z_0-9]+)"?\s*:\s*\{\s*ID:\s*"?[a-z_0-9]+"?,\s*Name:\s*"([^"]+)"'
    for path in sorted(SERVER_DIR.glob("*.go")):
        for skill_id, skill_name in re.findall(pattern, path.read_text(encoding="utf-8"), re.MULTILINE):
            names.setdefault(skill_id, skill_name)
    return names


def roster(names):
    """武将清单取自 generals.go 与一将成名名册，返回 (ID, 中文名, 包, [(技能 ID, 技能名)])。"""
    generals = (SERVER_DIR / "generals.go").read_text(encoding="utf-8")
    roles = {}
    for m in re.finditer(r'^\s*general\("([a-z_0-9]+)",\s*"([^"]+)",\s*"([a-z_]+)",\s*"(?:wei|shu|wu|qun)",\s*"(?:male|female)",\s*\d+((?:,\s*"[a-z_0-9]+")+)\)', generals, re.MULTILINE):
        roles[m.group(1)] = (m.group(1), m.group(2), m.group(3), re.findall(r'"([a-z_0-9]+)"', m.group(4)))
    yijiang = (SERVER_DIR / "yijiang_roster.go").read_text(encoding="utf-8")
    skills = (SERVER_DIR / "yijiang_skills.go").read_text(encoding="utf-8")
    for m in re.finditer(r'^\s*\{"([a-z_0-9]+)",\s*"([^"]+)",\s*"(?:wei|shu|wu|qun)",\s*"(?:male|female)",\s*\d+\}', yijiang, re.MULTILINE):
        entry = re.search(r'"%s":\s*\{((?:\s*"[a-z_0-9]+",?)+)\}' % m.group(1), skills)
        if entry is None:
            raise RuntimeError(f"一将成名名册里的 {m.group(1)} 没有技能")
        roles[m.group(1)] = (m.group(1), m.group(2), "yijiang", re.findall(r'"([a-z_0-9]+)"', entry.group(1)))
    # 界限突破、SP 等后续武将包写在各自的批次文件里，包名是字面量或 packJie / packSP 常量。
    pattern = r'general\("([a-z_0-9]+)",\s*"([^"]+)",\s*(?:"([a-z_]+)"|(packJie|packSP)),\s*"(?:wei|shu|wu|qun)",\s*"(?:male|female)",\s*\d+((?:,\s*"[a-z_0-9]+")+)\)'
    for path in sorted(SERVER_DIR.glob("*.go")):
        if path.name in ("generals.go", "yijiang_roster.go"):
            continue
        for m in re.finditer(pattern, path.read_text(encoding="utf-8")):
            pack = m.group(3) or {"packJie": "jie", "packSP": "sp"}[m.group(4)]
            roles[m.group(1)] = (m.group(1), m.group(2), pack, re.findall(r'"([a-z_0-9]+)"', m.group(5)))
    grants = {}
    for skill_id, granted in re.findall(r'^\s*"([a-z_0-9]+)":\s*\{"[^"]+",\s*\[\]string\{([^}]*)\}\}', generals, re.MULTILINE):
        grants[skill_id] = re.findall(r'"([a-z_0-9]+)"', granted)
    roster_with_grants = []
    for role_id, name, pack, ids in roles.values():
        granted = [skill_id for source in ids for skill_id in grants.get(source, [])]
        skills = [(skill_id, names[skill_id]) for skill_id in dict.fromkeys(ids + granted)]
        roster_with_grants.append((role_id, name, pack, skills))
    return roster_with_grants


def pool(catalog, name, pack):
    """Wiki 记录的查找顺序：同名记录优先，其次同一人物的其他版本（界版优先）。"""
    def rank(general, wanted):
        collections = {c["name"] for c in general.get("collections", [])}
        return general.get("status") != "available", wanted not in collections, general["id"]

    own = sorted((g for g in catalog["generals"] if g["name"] == name), key=lambda g: rank(g, PACK_COLLECTION[pack]))
    own = [g for g in own if g.get("status") == "available"] or own
    base = own[0].get("baseName") if own else None
    others = sorted((g for g in catalog["generals"] if base and g.get("baseName") == base and g["name"] != name
                     and g.get("status") == "available"), key=lambda g: rank(g, "界限突破"))
    return [(True, g) for g in own] + [(False, g) for g in others]


def main():
    parser = argparse.ArgumentParser(description="同步三国杀 OL 武将配音")
    parser.add_argument("--pack", action="append", choices=PACK_COLLECTION, help="只同步指定的武将包，可重复指定")
    parser.add_argument("--dry-run", action="store_true", help="只打印匹配结果")
    args = parser.parse_args()
    dry_run = args.dry_run
    names = skill_names()
    by_name = {}
    for skill_id, skill_name in names.items():
        by_name.setdefault(skill_name, skill_id)
    catalog = json.loads(fetch(CATALOG_URL))
    if not dry_run:
        OUT_DIR.mkdir(parents=True, exist_ok=True)
    manifest_path = OUT_DIR / "voices.json"
    manifest = json.loads(manifest_path.read_text(encoding="utf-8")) if args.pack and manifest_path.exists() else {}
    planned, updated = set(), set()
    counts, bytes_total, gaps = {"skill": 0, "extra": 0, "death": 0}, 0, []
    for role_id, name, pack, skills in roster(names):
        if args.pack and pack not in args.pack:
            continue
        updated.add(role_id)
        # 依次查看 Wiki 记录，直到凑齐全部技能与阵亡配音，顺带收下项目技能库里已有的其他技能配音；
        # 音源与本武将已有配音相同的条目（如挂在别的技能上的锁定技）不算独立配音。
        found, death, pending, claimed = {}, None, dict(skills), set()
        for is_own, general in pool(catalog, name, pack):
            row = json.loads(fetch(DETAIL_URL.format(general["id"])))["row"]
            time.sleep(0.15)
            voices = [v for v in row.get("voices", []) if v.get("sources")]
            wanted = set(pending.values())
            voices.sort(key=lambda v: v.get("skillName") not in wanted)  # 本体技能优先，免得音源被其他技能先占
            for voice in voices:
                skill_name, sources = voice.get("skillName"), tuple(voice["sources"])
                if voice.get("type") == "death" and death is None:
                    death = (row["name"], voice)
                elif voice.get("type") == "skill" and sources not in claimed:
                    skill_id = next((key for key, wanted in pending.items() if wanted == skill_name), None)
                    if skill_id is None and (not is_own or skill_name not in by_name):
                        continue
                    skill_id = skill_id or by_name[skill_name]
                    if skill_id in found:
                        continue
                    found[skill_id] = (row["name"], voice)
                    pending.pop(skill_id, None)
                    claimed.add(sources)
            if not pending and death:
                break
        # OL 为标准黄月英的奇才和集智使用同一组录音，两项技能均须能播放。
        if role_id == "huangyueying" and "qicai" not in found and "jizhi" in found:
            found["qicai"] = found["jizhi"]
        extras = {skill_id: found[skill_id] for skill_id in found if skill_id not in dict(skills)}
        parts = [f"{skill_name}×{len(found[skill_id][1]['sources'])}" + (f"←{found[skill_id][0]}" if found[skill_id][0] != name else "")
                 for skill_id, skill_name in skills if skill_id in found]
        parts += [f"阵亡×{len(death[1]['sources'])}" + (f"←{death[0]}" if death[0] != name else "")] if death else []
        parts += [f"+{names[skill_id]}×{len(voice['sources'])}" for skill_id, (_, voice) in extras.items()]
        notes = [f"{skill_name} 无配音" for skill_id, skill_name in skills if skill_id not in found]
        if not death:
            notes.append("阵亡 无配音")
        gaps += [(role_id, note) for note in notes]
        print(f"{role_id} {name}: " + " ".join(parts) + (f"  // {'，'.join(notes)}" if notes else ""))

        # 配音分组写入：death 对应阵亡，其余以技能 ID 命名。
        entry = {"skills": {}, "death": []}
        groups = [("death", "death", death)] if death else []
        groups += [(skill_id, "skill", found[skill_id]) for skill_id, _ in skills if skill_id in found]
        groups += [(skill_id, "extra", found[skill_id]) for skill_id in extras]
        for key, kind, (source, voice) in groups:
            items = []
            lines = voice.get("lines", [])
            for index, url in enumerate(voice["sources"], 1):
                line = lines[index - 1] if index <= len(lines) else ""
                filename = f"{key}_{index}.mp3"
                planned.add(f"{role_id}/{filename}")
                if not dry_run:
                    if urllib.parse.urlparse(url).hostname != VOICE_HOST:
                        raise RuntimeError(f"配音地址不在预期站点：{url}")
                    try:
                        data = fetch(url)
                    except OSError as error:  # 单条配音下载失败不影响其余
                        print(f"    跳过 {url}: {error}", file=sys.stderr)
                        continue
                    if not mp3_seconds(data):
                        print(f"    跳过 {url}: 不是有效的 MP3", file=sys.stderr)
                        continue
                    target = OUT_DIR / role_id / filename
                    if not target.exists() or target.read_bytes() != data:
                        target.parent.mkdir(parents=True, exist_ok=True)
                        target.with_suffix(".part").write_bytes(data)
                        os.replace(target.with_suffix(".part"), target)
                    bytes_total += len(data)
                items.append({"file": filename, "line": line, **({"from": source} if source != name else {})})
            if key == "death":
                entry["death"] = items
            else:
                entry["skills"][key] = items
            counts[kind] += len(items)
        manifest[role_id] = entry
    if gaps:
        print("缺少配音：" + "；".join(f"{role_id} {note}" for role_id, note in gaps))
    summary = f"共 {counts['skill']} 条技能配音、{counts['extra']} 条未挂载技能配音、{counts['death']} 条阵亡配音"
    if dry_run:
        print(summary)
        return
    manifest_path.write_bytes((json.dumps(manifest, ensure_ascii=False, indent=1) + "\n").encode("utf-8"))
    local_files = (p.relative_to(OUT_DIR) for p in OUT_DIR.rglob("*.mp3"))
    stale = sorted(p.as_posix() for p in local_files if (not args.pack or p.parts[0] in updated) and p.as_posix() not in planned)
    if stale:
        summary += f"；清单外的旧配音 {len(stale)} 个可手动删除：" + " ".join(stale)
    print(f"{summary}，{bytes_total / 1e6:.0f} MB")


if __name__ == "__main__":
    main()
