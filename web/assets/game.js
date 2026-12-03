const $ = (id) => document.getElementById(id);

const roomsPath = "/api/room";
const offlineMessage = "与服务器的连接中断，正在重试。";
const inviteCode = new URL(location.href).searchParams.get("room");
if (/^[A-Z2-9]{6}$/i.test(inviteCode ?? "")) $("join-code").value = inviteCode.toUpperCase();

let profile = null;
let room = null;
let roomTag = "";
let roles = new Map();
let cards = new Map();
let loaded = false;
let busy = false;
let syncing = false;
let mutation = 0;
let authMode = "login";
let selectedRole = "";
let selectedSkill = null;
let discarding = false;
let targeting = null;
const selectedCards = new Set();
const skillCards = new Set();
const combatQueue = [];
const logQueue = [];
let logPumpTimer = 0;
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
const hpCache = new Map();
const packNames = { standard: "标准包", wind: "风包", woods: "林包", fire: "火包", mountain: "山包" };
const kingdomNames = { wei: "魏", shu: "蜀", wu: "吴", qun: "群" };
const suitNames = { spade: "♠", heart: "♥", club: "♣", diamond: "♦" };
const rankNames = ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];
const targetedCards = new Set(["slash", "snatch", "dismantlement", "duel", "collateral", "indulgence"]);
const typeNames = { basic: "基本牌", trick: "锦囊牌", delayed: "延时锦囊", weapon: "武器", armor: "防具", "horse+1": "+1 坐骑", "horse-1": "-1 坐骑" };
const typeShort = { basic: "基本", trick: "锦囊", delayed: "延时", weapon: "武器", armor: "防具", "horse+1": "+1马", "horse-1": "-1马" };
const responseTitles = { strike: "应对杀", archery: "应对万箭齐发", savage: "应对南蛮入侵", duel: "应对决斗", guhuo: "是否质疑蛊惑", luanwu: "响应乱武", tiaoxin: "响应挑衅", collateral: "应对借刀杀人", nullify: "是否使用无懈可击", dying: "濒死求桃" };
let noticeTimer;
let calloutTimer;
let combatTimer = 0;
let cardFlight;

function element(tag, classes, content = "") {
  const node = document.createElement(tag);
  node.className = classes;
  node.textContent = content;
  return node;
}

function skillDisplayName(id) {
  for (const role of roles.values()) {
    const skill = role.skills.find((item) => item.id === id);
    if (skill) return skill.name;
  }
  return id;
}

function heroPortrait(role, battle = false) {
  const portrait = element("span", `portrait kingdom-${role.kingdom}`, role.name.slice(0, 2));
  portrait.setAttribute("aria-hidden", "true");
  const image = document.createElement("img");
  image.alt = "";
  image.loading = battle ? "eager" : "lazy";
  image.decoding = "async";
  image.addEventListener("error", () => {
    if (!image.dataset.fallback) {
      image.dataset.fallback = "1";
      image.src = `/assets/portraits/${role.id}.webp`;
      return;
    }
    image.remove();
  });
  image.src = `/assets/generals/${role.id}.jpg`;
  portrait.append(image);
  return portrait;
}

function notify(message, persistent = false) {
  if (message !== offlineMessage) clearTimeout(noticeTimer);
  const notice = $("notice");
  notice.textContent = message;
  notice.hidden = !message;
  if (message && !persistent) noticeTimer = setTimeout(() => notify(""), 6500);
}

async function request(path, data, tag) {
  const options = { cache: "no-store", signal: AbortSignal.timeout(7000) };
  if (data !== undefined) {
    options.method = "POST";
    options.headers = { "Content-Type": "application/json" };
    options.body = JSON.stringify(data);
  } else if (tag) {
    options.headers = { "If-None-Match": tag };
  }
  let response;
  try {
    response = await fetch(path, options);
  } catch {
    throw new Error("无法连接服务器，请稍后重试。");
  }
  if (response.status === 304 || response.status === 204) return undefined;
  const body = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(body.error ?? `请求失败（${response.status}）`);
    error.status = response.status;
    throw error;
  }
  return { ...body, tag: response.headers.get("ETag") ?? "" };
}

function mySeat() {
  return room?.seats?.find((seat) => seat.isYou)?.seat ?? 0;
}

function seatOf(rel) {
  return room?.twoVTwo ? rel : rel ^ mySeat();
}

function seatName(seat) {
  return room?.seats?.find((item) => item.seat === seat)?.name ?? "";
}

function seatNode(seat) {
  return $("arena").querySelector(`.seat[data-seat="${seat}"]`);
}

function setRoom(next, tag = "", handOrigin = null) {
  const previous = room;
  if (room?.code !== next?.code || room?.phase !== next?.phase) selectedRole = "";
  if (!next || next.phase !== "choosing" || previous?.code !== next?.code) renderedChoices = "";
  if (room?.revision !== next?.revision || room?.code !== next?.code) {
    discarding = false;
    selectedSkill = null;
    selectedCards.clear();
    skillCards.clear();
    if (targeting && room?.revision !== next?.revision) targeting = null;
  }
  const url = new URL(location.href);
  if (next && !next.solo && url.searchParams.get("room") !== next.code) {
    url.searchParams.set("room", next.code);
    history.replaceState(null, "", url);
  } else if ((!next || next.solo) && url.searchParams.has("room")) {
    url.searchParams.delete("room");
    history.replaceState(null, "", url);
    $("join-code").value = "";
  }
  room = next;
  roomTag = tag;
  render();

  const hasBoard = next?.phase === "playing" || next?.phase === "finished";
  const events = next?.combatEvents ?? [];
  if (!hasBoard || previous?.code !== next.code) {
    clearTimeout(combatTimer);
    clearTimeout(logPumpTimer);
    combatTimer = 0;
    logPumpTimer = 0;
    combatQueue.length = 0;
    logQueue.length = 0;
    cardFlight?.cancel();
    $("combat-fx").replaceChildren();
    renderPlayedCard(events.at(-1));
    return;
  }
  const previousEvent = previous.combatEvents?.at(-1)?.id ?? 0;
  let newEvents = 0;
  for (const event of events) {
    if (event.id <= previousEvent) continue;
    combatQueue.push({ event, handOrigin: seatOf(event.source) === mySeat() && !event.skill ? handOrigin : null });
    newEvents++;
  }
  if (combatQueue.length > 10) combatQueue.splice(0, combatQueue.length - 10);
  for (const line of collectLogBeats(previous, next, newEvents > 0)) logQueue.push(line);
  if (logQueue.length > 12) logQueue.splice(0, logQueue.length - 12);
  if (!combatTimer) {
    if (combatQueue.length) animateCombat();
    else pumpLogs();
  }
}

async function syncRoom() {
  if (!profile || busy || syncing || document.hidden) return;
  syncing = true;
  const startedAt = mutation;
  try {
    const data = await request(roomsPath, undefined, roomTag);
    if (startedAt !== mutation) return;
    if ($("notice").textContent === offlineMessage) notify("");
    if (data && (room || data.room)) setRoom(data.room, data.tag);
  } catch (error) {
    if (startedAt !== mutation) return;
    if (error.status === 401) {
      profile = null;
      setRoom(null);
      notify("登录已过期，请重新登录。");
    } else {
      notify(offlineMessage, true);
    }
  } finally {
    syncing = false;
  }
}

async function submit(path, payload, onSuccess) {
  if (busy) return;
  busy = true;
  mutation++;
  notify("");
  render();
  try {
    onSuccess(await request(path, payload));
  } catch (error) {
    if (error.status === 401 && profile) {
      profile = null;
      setRoom(null);
      notify("登录已过期，请重新登录。");
    } else {
      notify(error.message);
    }
  } finally {
    busy = false;
    render();
    void syncRoom();
  }
}

function action(type, fields = {}, handOrigin = null) {
  if (!room) return;
  void submit(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: type, ...fields }, (data) => setRoom(data.room, "", handOrigin));
}

/* ---------------- 目标选择 ---------------- */

function targetCandidates(payload, aim) {
  const seats = (room.seats ?? []).filter((seat) => !seat.dead && !seat.isYou);
  let list = aim === "enemy" ? seats.filter((seat) => !seat.isAlly) : seats;
  if (payload.type !== "card") return list;
  const handCard = (room.hand ?? []).find((c) => c.id === payload.cardId);
  const kind = handCard?.kind;
  if (!kind) return list;
  const weaponKinds = new Set([...cards.values()].filter((c) => c.type === "weapon").map((c) => c.id));
  return list.filter((seat) => {
    const role = roles.get(seat.role);
    const skillIds = new Set((role?.skills ?? []).map((skill) => skill.id));
    const gear = seat.gear ?? [];
    switch (kind) {
      case "collateral":
        return gear.some((g) => weaponKinds.has(g));
      case "snatch":
      case "dismantlement":
        if (skillIds.has("qianxun")) return false;
        return (seat.handCount ?? 0) + gear.length > 0;
      case "indulgence":
        return !skillIds.has("qianxun") && !skillIds.has("weimu");
      case "slash":
      case "duel":
        return !(skillIds.has("kongcheng") && !(seat.handCount ?? 0));
      default:
        return true;
    }
  });
}

function beginTarget(payload, aim, label = "") {
  if (!room) return;
  // 需要指定对象的牌与技能始终进入选择状态，即使只有一名可选目标。
  const candidates = targetCandidates(payload, aim);
  if (!candidates.length) {
    notify("当前没有可选的目标");
    return;
  }
  targeting = { ...payload, aim, candidates: candidates.map((seat) => seat.seat) };
  $("target-copy").textContent = label
    ? `为「${label}」选择目标，点击高亮武将`
    : aim === "enemy" ? "点击一名敌方武将" : "点击一名角色";
  render();
}

function fireTarget(target) {
  targeting = null;
  selectedSkill = null;
  skillCards.clear();
  if (target.type === "skill") {
    action("skill", { skill: target.skill, choice: target.choice, cardIds: target.cardIds ?? [], target: target.seat });
    return;
  }
  action("play", { cardId: target.cardId, target: target.seat });
}

function cancelTargeting() {
  targeting = null;
  render();
}

/* ---------------- 大厅渲染 ---------------- */

let renderedChoices = "";

function renderRoleChoices() {
  const ids = room?.choices ?? [];
  const key = ids.join("|");
  if (key === renderedChoices) return;
  renderedChoices = key;
  const box = $("roles");
  box.replaceChildren();
  if (!ids.length) return;
  const section = element("section", "role-pack");
  section.append(element("h3", "", "候选武将 · 五选一"));
  const grid = element("div", "role-grid");
  for (const id of ids) {
    const role = roles.get(id);
    if (!role) continue;
    const button = element("button", "role-choice");
    button.type = "button";
    button.value = role.id;
    button.setAttribute("aria-pressed", "false");
    const portrait = heroPortrait(role);
    const details = element("span", "role-details");
    details.append(
      element("span", "role-name", role.name),
      element("span", "role-skill", `${packNames[role.pack] ?? ""} · ${kingdomNames[role.kingdom]} · ${role.hp} 点体力`)
    );
    for (const skill of role.skills) {
      const description = element("span", "role-description");
      description.append(element("strong", "", `${skill.name}：`), document.createTextNode(skill.text));
      details.append(description);
    }
    button.append(portrait, details);
    button.addEventListener("click", () => {
      selectedRole = role.id;
      renderRoleControls();
    });
    grid.append(button);
  }
  section.append(grid);
  box.append(section);
}

function renderRoleControls() {
  if (room?.phase !== "choosing") return;
  const chosen = room.you.role || selectedRole;
  for (const option of $("roles").querySelectorAll(".role-choice")) {
    option.setAttribute("aria-pressed", String(option.value === chosen));
    option.disabled = busy || room.you.ready;
  }
  $("lock-role").textContent = room.you.ready ? "已锁定" : "锁定武将";
  $("lock-role").disabled = busy || room.you.ready || !selectedRole;
}

function renderTopbar() {
  const chip = $("room-chip");
  const turn = $("turn-chip");
  chip.hidden = !room;
  turn.hidden = !room;
  if (!room) return;
  chip.textContent = room.solo ? "单人对弈" : room.twoVTwo ? `2v2 · 房间 ${room.code}` : `房间 ${room.code}`;
  if (room.phase === "waiting") turn.textContent = "等待入席";
  else if (room.phase === "choosing") turn.textContent = "选将中";
  else if (room.phase === "playing") turn.textContent = `第 ${room.turnNumber} 回合`;
  else turn.textContent = "对局结束";
}

function renderPreGame() {
  const choosing = room.phase === "choosing";
  const team = room.twoVTwo;
  const seats = room.seats ?? [];
  const bots = seats.filter((seat) => seat.bot);
  const humans = seats.filter((seat) => !seat.bot);
  const host = mySeat() === 0;
  const locked = humans.some((seat) => seat.ready);
  const waitingOnly = room.phase === "waiting";
  $("pre-kicker").textContent = team ? "2v2 组队" : room.solo ? "单人对弈" : "好友对战";
  $("pre-heading").textContent = team ? "2v2 房间" : room.solo ? "单人对弈" : "双人房间";
  $("pre-status").textContent = choosing
    ? `${seats.length} 人就座 · ${humans.filter((seat) => seat.ready).length} 人已锁定武将`
    : team ? `${humans.length} / 2 位玩家已入席` : "当前 1 / 2 人";
  $("invite-strip").hidden = Boolean(room.solo);
  $("invite-code-text").textContent = room.code;
  $("leave-early").disabled = busy;
  const seatOneEmpty = !seats.some((seat) => seat.seat === 1);
  $("add-teammate").hidden = !(host && team && seatOneEmpty && !locked && (waitingOnly || choosing));
  $("add-ai").hidden = !(host && (team
    ? bots.filter((seat) => seat.seat >= 2).length < 2 && !locked && (waitingOnly || choosing)
    : waitingOnly && seats.length === 1));
  $("add-ai").textContent = team ? "添加两个电脑" : "添加电脑对手";
  $("remove-ai").hidden = !(host && ((team && bots.length > 0 && !locked) || (room.solo && choosing)));
  $("add-teammate").disabled = busy;
  $("add-ai").disabled = busy;
  $("remove-ai").disabled = busy;

  let hint = "";
  if (room.solo) hint = choosing ? "从五名候选武将中选择一名，锁定后立即开局，电脑会自动行动。" : "请选择武将。";
  else if (team) {
    if (waitingOnly) {
      hint = seatOneEmpty
        ? "把房间号发给好友；也可点「添加电脑队友」「添加两个电脑」，直接 2v2 开战。"
        : bots.filter((seat) => seat.seat >= 2).length < 2 ? "好友已入席，添加两个电脑即可开始选将。" : "正在准备牌局…";
    } else hint = "各自从五名候选武将中选择一名，全部锁定后开局。";
  } else hint = choosing ? "从五名候选武将中各选一名，双方锁定后开局。" : "等待好友凭房间号加入，或添加电脑对手立即对战。";
  $("pre-hint").textContent = hint;

  renderPreSeats(team ? 4 : 2, seats);
  $("choosing-room").hidden = !choosing;
  if (choosing) {
    $("choose-status").textContent = room.solo
      ? "从五名候选武将中选择一名，电脑也会从自己的候选中自动选择。"
      : room.you.ready
        ? "已锁定，等待其他玩家。"
        : "每名玩家随机分发五名候选武将，各自选一名，锁定后开局。";
    renderRoleChoices();
    renderRoleControls();
  }
}

function renderPreSeats(count, seats) {
  const container = $("pre-seats");
  container.replaceChildren();
  const team = room.twoVTwo;
  const labels = team ? ["你", "队友", "电脑对手", "电脑对手"] : ["你", room.solo ? "电脑对手" : "对手"];
  for (let i = 0; i < count; i++) {
    const info = seats.find((seat) => seat.seat === i);
    const slot = element("div", "pre-seat");
    if (!info) {
      slot.classList.add("empty");
      slot.append(element("span", "pre-seat-tag", labels[i]));
      container.append(slot);
      continue;
    }
    const owner = info.bot ? "电脑" : info.isYou ? "你" : labels[i];
    slot.append(element("span", "pre-seat-tag", `${i + 1} 号位 · ${owner}`));
    const role = roles.get(info.role);
    if (role) {
      slot.append(heroPortrait(role, true));
      slot.append(element("span", "pre-seat-role", role.name));
      slot.append(element("span", "pre-seat-name", info.name));
      slot.append(element("span", "pre-seat-tag", kingdomNames[role.kingdom] + " · " + role.hp + " 体力"));
    } else {
      slot.append(element("span", "pre-seat-role", info.ready ? "已锁定" : info.bot ? "待选将" : "未选将"));
      slot.append(element("span", "pre-seat-name", info.name));
    }
    if (info.isYou) slot.classList.add("self");
    container.append(slot);
  }
}

/* ---------------- 牌桌渲染 ---------------- */

function buildSeat(info) {
  const seat = element("div", "seat");
  seat.dataset.seat = info.seat;
  if (info.isYou) seat.classList.add("you");
  if (info.inTurn) seat.classList.add("in-turn");
  if (info.responding) seat.classList.add("responding");
  if (info.dead) seat.classList.add("dead");

  const role = roles.get(info.role);
  const card = element("div", "seat-card");
  if (role) {
    card.append(heroPortrait(role, true));
    card.classList.add(`kingdom-${role.kingdom}`);
    card.append(element("span", "seat-strip", role.name));
    card.append(element("span", "seat-kingdom", kingdomNames[role.kingdom]));
  } else {
    card.append(element("span", "seat-strip", info.ready ? "已锁定" : "未选将"));
  }
  const tag = info.isYou ? ["you", "你"] : info.isAlly ? ["ally", "队友"] : ["foe", "对手"];
  card.append(element("span", `seat-tag ${tag[0]}`, tag[1]));
  if (info.maxHp) {
    const hp = element("span", "seat-hp");
    hp.setAttribute("aria-hidden", "true");
    hp.title = `体力 ${info.hp}/${info.maxHp}`;
    for (let i = 0; i < info.maxHp; i++) hp.append(element("i", i < info.hp ? "hp-pip full" : "hp-pip"));
    card.append(hp);
  }
  const hand = element("span", "seat-hand", String(info.handCount));
  hand.title = `手牌 ${info.handCount} 张`;
  card.append(hand);

  if (info.gear?.length) {
    const gear = element("div", "seat-gear");
    for (const kind of info.gear) {
      const chip = element("span", "gear-chip", gearShort(kind));
      chip.title = cards.get(kind)?.name ?? kind;
      gear.append(chip);
    }
    card.append(gear);
  }
  const pileDefs = [];
  if (info.fieldCards?.length) pileDefs.push(["田", info.fieldCards]);
  if (info.buquCards?.length) pileDefs.push(["不屈", info.buquCards]);
  if (pileDefs.length) {
    const piles = element("div", "seat-piles");
    for (const [label, list] of pileDefs) {
      const chip = element("button", "pile-chip", `${label} ${list.length}`);
      chip.type = "button";
      chip.title = `查看${label}牌`;
      chip.addEventListener("click", (event) => {
        event.stopPropagation();
        showPileDialog(`${info.name} 的${label}`, list);
      });
      piles.append(chip);
    }
    card.append(piles);
  }
  const avatar = element("div", "seat-avatar");
  avatar.append(card);
  const meta = element("div", "seat-meta");
  const name = element("div", "seat-name", info.name);
  name.title = info.name;
  meta.append(name);

  if (info.zaoxian) {
    const awakened = info.zaoxian === "awakened";
    const wake = element("span", `seat-wake ${info.zaoxian}`, awakened ? "凿险已觉醒" : "凿险待觉醒");
    wake.title = awakened ? "已获得急袭" : "下次进入准备阶段时自动觉醒";
    meta.append(wake);
  }
  const states = [];
  if (info.faceDown) states.push("翻面");
  if (info.drunk) states.push("酒");
  if (info.broken) states.push("技能失效");
  if (states.length) meta.append(element("div", "seat-sub", states.join(" · ")));

  if (info.delayed?.length) {
    const zone = element("div", "seat-delayed");
    for (const kind of info.delayed) {
      const chip = element("span", "gear-chip delayed-chip", delayedShort(kind));
      chip.title = cards.get(kind)?.name ?? kind;
      zone.append(chip);
    }
    meta.append(zone);
  }
  seat.append(avatar, meta);
  seat.addEventListener("mouseenter", () => showHeroTip(info, seat));
  seat.addEventListener("mouseleave", hideHeroTip);
  seat.addEventListener("focusin", () => showHeroTip(info, seat));
  seat.addEventListener("focusout", hideHeroTip);
  return seat;
}

function renderSeats() {
  hideHeroTip();
  const container = $("seats");
  const self = $("your-seat");
  container.replaceChildren();
  self.replaceChildren();
  $("arena").classList.toggle("targeting", Boolean(targeting));
  const order = room.twoVTwo ? [0, 2, 1, 3] : [0, 1];
  const mine = mySeat();
  const myPos = Math.max(0, order.indexOf(mine));
  for (const info of room.seats ?? []) {
    const node = buildSeat(info);
    const rel = (order.indexOf(info.seat) - myPos + order.length) % order.length;
    node.classList.add(`rel-${rel}`);
    if (targeting?.candidates.includes(info.seat)) {
      node.classList.add("can-target");
      node.setAttribute("role", "button");
      node.tabIndex = 0;
      node.setAttribute("aria-label", `${info.name}，选为目标`);
    }
    (info.isYou ? self : container).append(node);
  }
}

function cardArt(kind) {
  const art = element("span", "card-art");
  const img = document.createElement("img");
  img.alt = "";
  img.decoding = "async";
  img.src = `/assets/card-art/${kind}.png`;
  img.addEventListener("error", () => img.remove(), { once: true });
  art.append(img);
  return art;
}

const fxKinds = {
  slash: "slash", jink: "jink", peach: "peach", duel: "duel",
  snatch: "snatch", dismantlement: "dismantle", collateral: "duel",
  ex_nihilo: "nihilo", nullification: "nullify", amazing_grace: "grace",
  god_salvation: "salvation", savage_assault: "savage", archery_attack: "archery",
  indulgence: "indulge", lightning: "lightning", supply_shortage: "supply",
};
const equipTypes = new Set(["weapon", "armor", "horse+1", "horse-1"]);

function fxKeyFor(card) {
  if (!card) return "skill";
  if (equipTypes.has(card.type)) return "equip";
  return fxKinds[card.id] ?? "trick";
}

function typeClass(info) {
  return "t-" + info.type.replace("+", "plus").replace("-", "minus");
}

function cardKindName(info) {
  return typeNames[info.type] ?? "锦囊牌";
}

function buildCardFace(info, { suit, rank, badge } = {}) {
  const parts = [cardArt(info.id)];
  if (suit !== undefined) {
    const corner = element("span", "card-corner");
    corner.append(element("span", suit === "heart" || suit === "diamond" ? "card-suit red" : "card-suit", suitNames[suit] ?? ""), element("span", "card-rank", rankNames[rank] ?? ""));
    parts.push(corner);
  }
  if (badge) parts.push(element("span", "card-badge", badge));
  return parts;
}

function showHeroTip(info, anchor) {
  const tip = $("hero-tip");
  const role = roles.get(info.role);
  tip.replaceChildren();
  tip.append(element("h4", "", role ? role.name : "武将未揭晓"));
  if (role) {
    tip.append(element("p", "tip-meta", `${kingdomNames[role.kingdom]} · ${role.hp} 点体力`));
    if (info.maxHp) tip.append(element("p", "tip-meta", `${info.name} · 体力 ${info.hp}/${info.maxHp} · 手牌 ${info.handCount}`));
    for (const skill of role.skills) {
      const box = element("div", "tip-skill");
      box.append(element("strong", "", skill.name), element("p", "", skill.text));
      tip.append(box);
    }
  } else {
    tip.append(element("p", "tip-empty", `${info.name} 尚未揭晓武将`));
  }
  tip.style.left = "-9999px";
  tip.style.top = "0px";
  tip.hidden = false;
  const rect = anchor.getBoundingClientRect();
  const size = tip.getBoundingClientRect();
  let left = rect.left - size.width - 14;
  if (left < 10) left = rect.right + 14;
  if (left + size.width > innerWidth - 10) left = Math.max(10, innerWidth - size.width - 10);
  let top = rect.top + (rect.height - size.height) / 2;
  top = Math.max(66, Math.min(top, innerHeight - size.height - 12));
  tip.style.left = `${left}px`;
  tip.style.top = `${top}px`;
}

function hideHeroTip() {
  $("hero-tip").hidden = true;
}

function gearShort(kind) {
  const name = cards.get(kind)?.name ?? kind;
  const table = { crossbow: "连弩", double_sword: "双剑", qinggang_sword: "青釭", ice_sword: "寒冰", blade: "青龙", spear: "蛇矛", axe: "贯石", halberd: "画戟", kylin_bow: "麒麟", eight_diagram: "八卦", renwang_shield: "仁王" };
  return table[kind] ?? name.slice(0, 2);
}

function delayedShort(kind) {
  return { indulgence: "乐", lightning: "电", supply_shortage: "兵" }[kind] ?? cards.get(kind)?.name ?? kind;
}

function showPileDialog(title, list) {
  $("pile-heading").textContent = title;
  const box = $("pile-list");
  box.replaceChildren();
  for (const item of list) {
    const info = cards.get(item.kind);
    const row = element("div", "pile-row");
    const red = item.suit === "heart" || item.suit === "diamond";
    row.append(
      element("span", `pile-suit${red ? " red" : ""}`, `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`),
      element("strong", "pile-name", info?.name ?? item.kind),
      element("span", "pile-type", info ? cardKindName(info) : "")
    );
    box.append(row);
  }
  $("pile-dialog").showModal();
}

function renderPlayedCard(event) {
  const played = $("played-card");
  played.hidden = !event;
  $("played-empty").hidden = Boolean(event);
  if (!event) {
    $("played-caption").textContent = "等待出牌";
    played.replaceChildren();
    played.classList.remove("pop");
    return;
  }
  const card = cards.get(event.card);
  const skill = event.skill ? skillDisplayName(event.skill) : "";
  const name = skill || card?.name || "";
  if (skill) {
    played.className = "played-card skill-card";
    played.replaceChildren(element("span", "skill-mark", skill.slice(0, 1) || "技"), element("span", "skill-name", skill));
  } else if (card) {
    played.className = `played-card ${typeClass(card)} ${card.id}`;
    played.replaceChildren(...buildCardFace(card));
  } else {
    played.className = "played-card";
    played.replaceChildren();
  }

  const source = seatName(seatOf(event.source));
  const target = seatName(seatOf(event.target));
  $("played-caption").textContent = source === target ? `${source} · ${name}` : `${source} → ${target}`;
  played.classList.remove("pop");
  void played.offsetWidth;
  played.classList.add("pop");
}

function showCallout(text, hold = 4200) {
  const callout = $("combat-callout");
  if (!text) {
    clearTimeout(calloutTimer);
    callout.classList.remove("show");
    return;
  }
  callout.textContent = text;
  callout.classList.add("show");
  clearTimeout(calloutTimer);
  calloutTimer = setTimeout(() => callout.classList.remove("show"), hold);
}

function collectLogBeats(previous, next, hasEvents) {
  const prev = previous?.log ?? [];
  const log = next?.log ?? [];
  if (!prev.length) return log.slice(-2);
  const last = prev[prev.length - 1];
  const start = log.lastIndexOf(last);
  let beats = start < 0 ? log.slice(-3) : log.slice(start + 1);
  if (hasEvents) beats = beats.filter((line) => !/(使用|打出|发动)「/.test(line) && !/对战开始|请选择武将/.test(line));
  return beats;
}

function pumpLogs() {
  if (logPumpTimer || combatTimer || combatQueue.length || !logQueue.length) return;
  showCallout(logQueue.shift(), 2600);
  logPumpTimer = setTimeout(() => {
    logPumpTimer = 0;
    pumpLogs();
  }, 1600);
}

function animateCombat() {
  if (!combatQueue.length) {
    combatTimer = 0;
    return;
  }
  const { event, handOrigin } = combatQueue.shift();
  renderPlayedCard(event);
  const src = seatOf(event.source);
  const dst = seatOf(event.target);
  const card = cards.get(event.card);
  const skill = event.skill ? skillDisplayName(event.skill) : "";
  const name = skill || card?.name || "";
  const sourceName = seatName(src);
  const targetName = seatName(dst);
  if (skill) showCallout(sourceName === targetName ? `${sourceName} 发动了「${skill}」` : `${sourceName} 对 ${targetName} 发动了「${skill}」`, 3200);
  else showCallout(sourceName === targetName ? `${sourceName} 使用了「${name}」` : `${sourceName} 对 ${targetName} 使用了「${name}」`, 3200);

  if (reducedMotion.matches) {
    combatQueue.length = 0;
    combatTimer = setTimeout(() => {
      combatTimer = 0;
      if (combatQueue.length) animateCombat();
      else pumpLogs();
    }, 900);
    return;
  }
  const sourceSeat = seatNode(src)?.querySelector(".seat-card");
  const targetSeat = seatNode(dst)?.querySelector(".seat-card");
  if (!sourceSeat || !targetSeat) {
    combatTimer = setTimeout(() => {
      combatTimer = 0;
      if (combatQueue.length) animateCombat();
      else pumpLogs();
    }, 700);
    return;
  }
  const anchor = $("played-card").getBoundingClientRect();
  const origin = handOrigin ?? sourceSeat.getBoundingClientRect();
  const hit = targetSeat.getBoundingClientRect();
  const fx = $("combat-fx");
  const bounds = fx.getBoundingClientRect();
  const x = anchor.left + anchor.width / 2;
  const y = anchor.top + anchor.height / 2;
  const dx = hit.left + hit.width / 2 - x;
  const dy = hit.top + hit.height / 2 - y;

  cardFlight = $("played-card").animate([
    { transform: `translate(${origin.left + origin.width / 2 - x}px, ${origin.top + origin.height / 2 - y}px) rotate(-14deg) scale(.55)`, opacity: .4 },
    { transform: "translateY(-5px) rotate(3deg) scale(1.06)", opacity: 1, offset: .82 },
    { transform: "none", opacity: 1 }
  ], { duration: 460, easing: "cubic-bezier(.18,.71,.33,1)" });

  const ray = element("span", "combat-ray");
  ray.style.left = `${x - bounds.left}px`;
  ray.style.top = `${y - bounds.top}px`;
  ray.style.width = `${Math.hypot(dx, dy)}px`;
  ray.style.transform = `rotate(${Math.atan2(dy, dx)}rad)`;
  const impact = element("span", "combat-impact");
  impact.style.left = `${x + dx - bounds.left}px`;
  impact.style.top = `${y + dy - bounds.top}px`;
  const fxKey = skill ? "skill" : fxKeyFor(card);
  const strike = element("span", `combat-slash fx-${fxKey}${event.response && card?.id === "jink" ? " shield" : ""}`);
  strike.style.left = `${x + dx - bounds.left}px`;
  strike.style.top = `${y + dy - bounds.top}px`;
  const glyphText = skill ? skill.slice(0, 1) : (card?.name ?? "").slice(0, 1);
  if (glyphText) strike.append(element("span", "combat-glyph", glyphText));
  fx.replaceChildren(ray, impact, strike);
  if (skill) {
    sourceSeat.animate([
      { boxShadow: "0 0 0 0 #ffe9b600" },
      { boxShadow: "0 0 0 3px #ffe9b6aa, 0 0 34px #ffd88488" },
      { boxShadow: "0 0 0 0 #ffe9b600" }
    ], { duration: 760, easing: "ease-out" });
  }
  targetSeat.animate([
    { filter: "brightness(1.6) saturate(1.4)" },
    { filter: "brightness(.6)" },
    { filter: "none" }
  ], { duration: 480, delay: 420 });
  targetSeat.animate([
    { transform: "translateX(0)" },
    { transform: "translateX(-5px)" },
    { transform: "translateX(5px)" },
    { transform: "translateX(-3px)" },
    { transform: "translateX(0)" }
  ], { duration: 340, delay: 420, easing: "ease-out" });
  combatTimer = setTimeout(() => {
    fx.replaceChildren();
    combatTimer = 0;
    if (combatQueue.length) animateCombat();
    else pumpLogs();
  }, 1700);
}

function timelineStage() {
  if (!room) return { active: 3, percent: 100, done: true };
  if (room.phase !== "playing") return { active: 3, percent: 100, done: true };
  if (room.pending) return { active: 1, percent: 50 };
  if (room.canDraw) return { active: 0, percent: 12 };
  if (discarding) return { active: 2, percent: 78 };
  return { active: 1, percent: 50 };
}

function renderTimeline() {
  const bar = $("turn-timeline");
  const show = Boolean(room) && room.phase !== "waiting" && room.phase !== "choosing";
  bar.hidden = !show;
  if (!show) return;
  const stage = timelineStage();
  const steps = $("timeline-steps").children;
  for (let i = 0; i < steps.length; i++) {
    steps[i].classList.toggle("done", i < stage.active || Boolean(stage.done));
    steps[i].classList.toggle("active", i === stage.active && !stage.done);
  }
  $("timeline-fill").style.width = `${stage.percent}%`;
  $("timeline-round").textContent = room.phase === "finished" ? "对局结束" : `第 ${room.turnNumber} 回合`;
  const current = (room.seats ?? []).find((seat) => seat.inTurn);
  let actor = current?.name ?? "";
  if (room.phase === "finished") actor = room.winner ? `${room.winner} 获胜` : "";
  else if (room.pending) actor = `${actor} · 响应中`;
  $("timeline-actor").textContent = actor;

  const hpBox = $("timeline-hp");
  hpBox.replaceChildren();
  for (const seat of room.seats ?? []) {
    const cell = element("div", "tl-hp-cell");
    cell.dataset.seat = seat.seat;
    cell.classList.toggle("you", Boolean(seat.isYou));
    cell.classList.toggle("ally", Boolean(seat.isAlly));
    cell.classList.toggle("dead", Boolean(seat.dead));
    const max = Math.max(1, seat.maxHp || 0);
    const hp = Math.max(0, seat.hp || 0);
    const pct = Math.max(0, Math.min(100, Math.round((hp / max) * 100)));
    cell.append(element("span", "tl-hp-name", seat.name));
    const track = element("span", "tl-hp-track");
    const fill = element("span", "tl-hp-fill");
    fill.style.width = `${pct}%`;
    track.append(fill);
    cell.append(track);
    cell.append(element("span", "tl-hp-num", `${hp}/${seat.maxHp || 0}`));
    hpBox.append(cell);
  }
  applyHpDeltas();
}

function applyHpDeltas() {
  if (!room || room.phase !== "playing") return;
  for (const seat of room.seats ?? []) {
    const prev = hpCache.get(seat.seat);
    const hp = seat.dead ? 0 : (seat.hp ?? 0);
    const damage = Math.min(prev ?? hp, seat.maxHp) - hp;
    if (damage > 0) {
      spawnDamageFloat(seat.seat, damage);
    }
    hpCache.set(seat.seat, hp);
  }
}

function spawnDamageFloat(seat, amount) {
  const seatCard = seatNode(seat)?.querySelector(".seat-card");
  if (seatCard) {
    const rect = seatCard.getBoundingClientRect();
    const float = element("span", "damage-float", `-${amount}`);
    float.style.left = `${rect.left + rect.width / 2}px`;
    float.style.top = `${rect.top + rect.height * 0.28}px`;
    document.body.append(float);
    float.addEventListener("animationend", () => float.remove(), { once: true });
    seatCard.classList.add("hurt");
    setTimeout(() => seatCard.classList.remove("hurt"), 640);
  }
  const cell = $("timeline-hp").querySelector(`.tl-hp-cell[data-seat="${seat}"]`);
  if (cell) {
    cell.classList.add("hurt");
    setTimeout(() => cell.classList.remove("hurt"), 720);
  }
  const field = document.querySelector(".arena-field");
  if (field) {
    field.classList.add("flash-hit");
    setTimeout(() => field.classList.remove("flash-hit"), 340);
  }
}

function renderTable() {
  const done = room.phase === "finished";
  const current = (room.seats ?? []).find((seat) => seat.inTurn);
  const active = !done && room.yourTurn && !room.pending && !room.you.dead;
  const responding = !done && room.responding;
  let title = "";
  let note = "";

  let responseTitle = responseTitles[room.pendingKind];
  if (room.pendingName && cards.has(room.pendingDeclared) && !["nullify", "dying"].includes(room.pendingKind)) {
    responseTitle = room.pendingKind === "guhuo" ? `蛊惑声明「${room.pendingName}」` : `应对「${room.pendingName}」`;
  }
  if (done) {
    title = room.won ? "对局胜利" : "对局结束";
    note = room.surrendered ? "已有一方认输。" : "一方武将全部阵亡。";
  } else if (responding) {
    title = responseTitle ?? "完成响应";
    const hasResponse = room.hand.some((card) => card.playable) || (room.skills ?? []).length;
    if (room.canQuestion) note = "选择质疑翻牌，或让声明生效。";
    else {
      note = hasResponse ? "选择可用的响应牌或技能，也可以直接结算。" : "没有可用响应，请直接结算。";
      if (room.pendingKind === "nullify") note = "可使用无懈可击抵消此锦囊，也可以允许其生效。";
      if (room.pendingKind === "dying") note = "使用桃自救，或放弃自救。";
      if (room.pendingGuards > 1) note += `需连续打出 ${room.pendingGuards} 张闪。`;
      if (room.pendingDamage) note += `基础伤害 ${room.pendingDamage} 点。`;
    }
  } else if (room.pending) {
    const target = (room.seats ?? []).find((seat) => seat.seat === room.pendingTargetSeat);
    title = `等待 ${target?.name ?? "对手"} 响应`;
    note = responseTitle ?? "对方正在响应。";
  } else if (room.you.dead) {
    title = "你已阵亡";
    note = "观战中，队友仍在作战。";
  } else if (active) {
    const excess = room.hand.length - room.handLimit;
    title = discarding ? `弃至 ${room.handLimit} 张` : selectedSkill ? `发动${selectedSkill.name}` : room.canDraw ? "摸牌阶段" : room.skipPlay ? "跳过出牌阶段" : "出牌阶段";
    note = discarding ? `已选择 ${selectedCards.size}/${excess} 张` : room.canDraw ? "正常摸牌，或选择一项阶段技能。" : room.skipPlay ? "本回合不能出牌，请结束回合。" : "可以使用手牌，或发动技能。";
  } else if (current) {
    title = `${current.name} 的回合`;
    note = "等待其行动。";
  } else {
    title = "等待开局";
  }
  if (selectedSkill) note = `${selectedSkill.text} 已选择 ${skillCards.size}/${selectedSkill.max || selectedSkill.cards} 张`;
  $("turn-title").textContent = title;
  $("turn-note").textContent = note;
  $("turn-note").hidden = Boolean(targeting);
  $("turn-title").parentElement.classList.toggle("active", active || responding || done);
  $("deck-count").textContent = room.deckCount;
  $("discard-count").textContent = room.discardCount;
  $("last-discard").textContent = cards.get(room.lastDiscard)?.name ?? "—";
  $("hand-count").textContent = `手牌 ${room.hand.length}/${room.handLimit}`;
  if (!combatTimer && !combatQueue.length) renderPlayedCard((room.combatEvents ?? []).at(-1));
  renderTimeline();
}

function renderHand() {
  const hand = $("hand");
  const scroll = hand.scrollLeft;
  const focusedCard = document.activeElement?.dataset.cardId;
  hand.replaceChildren();
  if (!room.hand.length) hand.append(element("p", "empty-hand", room.you.dead ? "已阵亡" : "当前没有手牌"));
  const excess = room.hand.length - room.handLimit;
  for (const c of room.hand) {
    const info = cards.get(c.kind);
    const button = element("button", `hand-card ${typeClass(info)} ${info.id}`);
    button.type = "button";
    button.dataset.cardId = c.id;
    button.disabled = busy || room.you.dead || (!discarding && !selectedSkill && !c.playable);
    let badge = typeShort[info.type] ?? "";
    if (room.responding && c.playable) badge = room.pendingKind === "dying" ? "自救" : room.pendingKind === "nullify" ? "无懈" : "应对";
    button.append(...buildCardFace(info, { suit: c.suit, rank: c.rank, badge }));
    button.title = `${info.name}：${info.text}`;
    button.setAttribute("aria-label", `${info.name} ${suitNames[c.suit] ?? ""}${rankNames[c.rank] ?? ""}`);
    const selected = discarding ? selectedCards.has(c.id) : selectedSkill && skillCards.has(c.id);
    button.classList.toggle("selected", Boolean(selected));
    if (discarding || selectedSkill) button.setAttribute("aria-pressed", String(Boolean(selected)));
    button.addEventListener("click", () => {
      if (selectedSkill) {
        const max = selectedSkill.max || selectedSkill.cards;
        const min = selectedSkill.max ? selectedSkill.min : selectedSkill.cards;
        if (skillCards.has(c.id)) skillCards.delete(c.id);
        else if (skillCards.size < max) skillCards.add(c.id);
        $("confirm-skill").disabled = skillCards.size < min || skillCards.size > max;
        $("turn-note").textContent = `${selectedSkill.text} 已选择 ${skillCards.size}/${max} 张`;
        renderHand();
        return;
      }
      if (!discarding) {
        if (!c.playable || busy) return;
        if (targetedCards.has(c.kind)) {
          beginTarget({ type: "card", cardId: c.id }, "enemy", cards.get(c.kind)?.name ?? "");
          return;
        }
        action("play", { cardId: c.id }, button.getBoundingClientRect());
        return;
      }
      if (selectedCards.has(c.id)) selectedCards.delete(c.id);
      else if (selectedCards.size < excess) selectedCards.add(c.id);
      $("confirm-discard").disabled = selectedCards.size !== excess;
      $("turn-note").textContent = `已选择 ${selectedCards.size}/${excess} 张`;
      renderHand();
    });
    hand.append(button);
  }
  hand.scrollLeft = scroll;
  if (focusedCard) hand.querySelector(`[data-card-id="${focusedCard}"]`)?.focus({ preventScroll: true });
}

function renderMatch() {
  const done = room.phase === "finished";
  const active = !done && room.yourTurn && !room.pending && !room.you.dead;
  const responding = !done && room.responding;
  if (selectedSkill && !(room.skills ?? []).some((skill) => skill.id === selectedSkill.id && skill.choice === selectedSkill.choice)) {
    selectedSkill = null;
    skillCards.clear();
  }
  renderTopbar();
  renderSeats();
  renderTable();

  const skillArea = $("skills");
  skillArea.replaceChildren();
  if (!discarding && !done) {
    for (const skill of room.skills ?? []) {
      const activeSkill = selectedSkill?.id === skill.id && selectedSkill?.choice === skill.choice;
      const countHint = skill.max ? `（选 ${skill.min}-${skill.max} 张）` : skill.cards ? `（选 ${skill.cards} 张）` : "";
      const button = element("button", `skill-btn${activeSkill ? " active" : ""}`, `发动${skill.name}${countHint}`);
      button.type = "button";
      button.disabled = busy;
      button.title = skill.text;
      button.addEventListener("click", () => {
        if (busy) return;
        if (activeSkill) {
          selectedSkill = null;
          skillCards.clear();
          renderMatch();
          return;
        }
        button.animate([
          { transform: "scale(1)" },
          { transform: "scale(1.08)" },
          { transform: "scale(1)" }
        ], { duration: 220, easing: "ease-out" });
        if (!skill.cards && !skill.max) {
          sendSkill(skill, []);
          return;
        }
        selectedSkill = skill;
        skillCards.clear();
        renderMatch();
      });
      skillArea.append(button);
    }
  }

  $("confirm-skill").hidden = !selectedSkill;
  const skillMin = selectedSkill ? (selectedSkill.max ? selectedSkill.min : selectedSkill.cards) : 0;
  const skillMax = selectedSkill ? (selectedSkill.max || selectedSkill.cards) : 0;
  $("confirm-skill").disabled = busy || !selectedSkill || skillCards.size < skillMin || skillCards.size > skillMax;
  $("normal-draw").hidden = !room.canDraw || discarding || Boolean(selectedSkill);
  $("normal-draw").disabled = busy;
  $("end-turn").hidden = !active || room.canDraw || discarding || Boolean(selectedSkill);
  $("end-turn").disabled = busy;
  $("accept-hit").hidden = !responding;
  $("accept-hit").disabled = busy;
  $("accept-hit").textContent = room.pendingKind === "guhuo" ? "不质疑" : room.pendingKind === "nullify" ? "允许生效" : room.pendingKind === "dying" ? "放弃自救" : room.pendingKind === "tiaoxin" ? "让对手弃牌" : room.pendingKind === "luanwu" ? "失去 1 点体力" : room.pendingKind === "collateral" ? "交出武器" : "承受伤害";
  $("question").hidden = !room.canQuestion;
  $("question").disabled = busy;
  $("cancel-discard").hidden = !discarding;
  $("cancel-discard").disabled = busy;
  $("confirm-discard").hidden = !discarding;
  $("confirm-discard").disabled = busy || selectedCards.size !== room.hand.length - room.handLimit;
  $("surrender").hidden = done;
  $("surrender").disabled = busy || room.you.dead;
  $("toggle-log").disabled = false;
  $("target-hint").hidden = !targeting;
  $("hand").classList.toggle("locked", done || room.you.dead);
  renderHand();
  renderLogPanel();
  renderResult(done);
}

function renderLogPanel() {
  $("battle-log").replaceChildren(...(room.log ?? []).slice().reverse().map((line) => element("li", "", line)));
}

function renderResult(done) {
  $("result").hidden = !done;
  if (!done) return;
  const card = $("result").querySelector(".result-card");
  card.classList.toggle("defeat", !room.won);
  $("result-kicker").textContent = room.twoVTwo ? (room.won ? "队伍获胜" : "队伍落败") : room.won ? "对局胜利" : "对局结束";
  $("result-title").textContent = room.won ? "胜" : "败";
  let note = "";
  if (room.surrendered) note = room.won ? "对方认输。" : "已认输。";
  else if (room.twoVTwo) note = room.won ? "敌方武将全部阵亡。" : "我方武将全部阵亡。";
  else note = room.won ? "对手体力归零。" : "你的体力归零。";
  $("result-note").textContent = note;
  $("leave-result").disabled = busy;
  $("rematch").hidden = Boolean(room.closed);
  $("rematch").disabled = busy || room.you.rematch;
  let rematchStatus = "";
  if (room.closed) rematchStatus = "其他玩家已返回大厅。";
  else if (room.you.rematch) rematchStatus = room.twoVTwo ? "已发起再战，等待队友确认。" : "已发起再战，等待对手确认。";
  else if (room.twoVTwo && (room.seats ?? []).some((seat) => seat.rematch && !seat.isYou)) rematchStatus = "队友邀请你再战一局。";
  else if (room.rival?.rematch) rematchStatus = "对手邀请你再战一局。";
  $("rematch-status").textContent = rematchStatus;
  $("rematch-status").hidden = !rematchStatus;
}

function sendSkill(skill, cardIds) {
  if (skill.aim) {
    beginTarget({ type: "skill", skill: skill.id, choice: skill.choice, cardIds }, skill.aim, skill.name);
    return;
  }
  action("skill", { skill: skill.id, choice: skill.choice, cardIds });
}

function render() {
  if (!room || room.phase === "waiting" || room.phase === "choosing") hpCache.clear();
  const preGame = Boolean(room && (room.phase === "waiting" || room.phase === "choosing"));
  $("entry").hidden = Boolean(room);
  $("auth").hidden = Boolean(profile);
  $("lobby").hidden = !profile;
  $("pre-game").hidden = !preGame;
  $("match").hidden = !room || preGame;
  $("account-name").hidden = !profile;
  $("account-name").textContent = profile?.name ?? "";
  $("logout").hidden = !profile;
  $("logout").disabled = busy;
  $("open-rules").disabled = !loaded;
  $("submit-auth").disabled = !loaded || busy;
  for (const id of ["create-solo", "create-room", "create-team"]) $(id).disabled = busy;
  $("join-form").querySelector("button").disabled = busy;
  for (const tab of $("auth-mode").children) tab.disabled = !loaded || busy;
  renderTopbar();
  if (preGame) renderPreGame();
  else if (room) {
    $("arena").classList.toggle("duel", !room.twoVTwo);
    renderMatch();
  } else {
    hideHeroTip();
  }
  if (targeting && (!room || room.phase !== "playing")) targeting = null;
}

/* ---------------- 交互 ---------------- */

async function copyInvite(value, success) {
  try {
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(value);
      notify(success);
      return;
    }
  } catch {
    // 局域网使用 HTTP 时，改用普通文本选区复制。
  }
  const input = element("input", "visually-hidden");
  input.value = value;
  input.readOnly = true;
  const focus = document.activeElement;
  document.body.append(input);
  input.select();
  let copied = false;
  try {
    copied = document.execCommand("copy");
  } catch {
    // 旧浏览器的复制命令不可用时，展示可手动复制的文本。
  } finally {
    input.remove();
    focus?.focus();
  }
  if (copied) notify(success);
  else window.prompt("请手动复制", value);
}

$("auth-mode").addEventListener("click", (event) => {
  if (!(event.target instanceof HTMLButtonElement)) return;
  authMode = event.target.value;
  for (const tab of $("auth-mode").children) tab.setAttribute("aria-pressed", String(tab.value === authMode));
  const registering = authMode === "register";
  $("passphrase").autocomplete = registering ? "new-password" : "current-password";
  $("register-note").hidden = !registering;
  $("submit-auth").textContent = registering ? "注册并入席" : "登录";
  notify("");
});
$("auth-form").addEventListener("submit", (event) => {
  event.preventDefault();
  if (!loaded) return;
  void submit(`/api/${authMode}`, { name: $("name").value, password: $("passphrase").value }, (data) => {
    profile = data.user;
    $("auth-form").reset();
  });
});
$("logout").addEventListener("click", () => void submit("/api/logout", {}, () => {
  profile = null;
  setRoom(null);
}));
$("create-solo").addEventListener("click", () => void submit(roomsPath, { mode: "solo" }, (data) => setRoom(data.room)));
$("create-room").addEventListener("click", () => void submit(roomsPath, { mode: "friend" }, (data) => setRoom(data.room)));
$("create-team").addEventListener("click", () => void submit(roomsPath, { mode: "team" }, (data) => setRoom(data.room)));
$("join-form").addEventListener("submit", (event) => {
  event.preventDefault();
  void submit(`${roomsPath}/join`, { code: $("join-code").value }, (data) => setRoom(data.room));
});
$("copy-code").addEventListener("click", () => void copyInvite(room.code, "已复制房间号。"));
$("copy-link").addEventListener("click", () => {
  const url = new URL("/", location.origin);
  url.searchParams.set("room", room.code);
  void copyInvite(url.href, "已复制邀请链接。");
});
$("lock-role").addEventListener("click", () => action("choose", { role: selectedRole }));
$("confirm-skill").addEventListener("click", () => {
  if (selectedSkill) sendSkill(selectedSkill, [...skillCards]);
});
$("normal-draw").addEventListener("click", () => action("draw"));
$("question").addEventListener("click", () => action("question"));
$("accept-hit").addEventListener("click", () => action("accept"));
$("end-turn").addEventListener("click", () => {
  if (room.hand.length <= room.handLimit) action("end");
  else {
    discarding = true;
    renderMatch();
    $("hand").querySelector("button")?.focus();
  }
});
$("cancel-discard").addEventListener("click", () => {
  discarding = false;
  selectedCards.clear();
  renderMatch();
  $("end-turn").focus();
});
$("confirm-discard").addEventListener("click", () => action("end", { discardIds: [...selectedCards] }));
$("leave-early").addEventListener("click", () => action("leave"));
$("add-ai").addEventListener("click", () => action("add-ai"));
$("add-teammate").addEventListener("click", () => action("add-ai", { target: 1 }));
$("remove-ai").addEventListener("click", () => action("remove-ai"));
$("leave-result").addEventListener("click", () => action("leave"));
$("rematch").addEventListener("click", () => action("rematch"));
$("toggle-log").addEventListener("click", () => {
  const panel = $("log-panel");
  panel.hidden = !panel.hidden;
});
$("close-log").addEventListener("click", () => { $("log-panel").hidden = true; });
$("surrender").addEventListener("click", () => {
  $("surrender-copy").textContent = room?.twoVTwo
    ? "认输会让整支队伍告负。只需暂时离开时，可以关闭页面，回来后仍可继续。"
    : "对手将赢得这局。只需暂时离开时，可以关闭页面，回来后仍可继续。";
  $("surrender-dialog").returnValue = "cancel";
  $("surrender-dialog").showModal();
});
$("surrender-dialog").addEventListener("click", (event) => {
  if (event.target instanceof HTMLButtonElement && event.target.value === "surrender") action("surrender");
});
$("open-rules").addEventListener("click", () => $("rules-dialog").showModal());
$("seats").addEventListener("click", (event) => {
  if (!targeting) return;
  const node = event.target.closest(".seat");
  if (!node) return;
  const seat = Number(node.dataset.seat);
  if (!targeting.candidates.includes(seat)) return;
  fireTarget({ ...targeting, seat });
});
$("seats").addEventListener("keydown", (event) => {
  if (!targeting || (event.key !== "Enter" && event.key !== " ")) return;
  const node = event.target.closest(".seat");
  if (event.target !== node) return;
  event.preventDefault();
  const seat = Number(node.dataset.seat);
  if (!targeting.candidates.includes(seat)) return;
  fireTarget({ ...targeting, seat });
});
$("cancel-target").addEventListener("click", cancelTargeting);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && targeting) {
    event.preventDefault();
    cancelTargeting();
  }
});
document.addEventListener("visibilitychange", () => void syncRoom());

/* ---------------- 启动 ---------------- */

async function start() {
  let data;
  try {
    data = await request("/api/session");
  } catch {
    notify(offlineMessage, true);
    setTimeout(start, 3000);
    return;
  }
  profile = data.user;
  roles = new Map(data.roles.map((role) => [role.id, role]));
  cards = new Map(data.cards.map((card) => [card.id, card]));
  for (const card of cards.values()) {
    const entry = element("div", "");
    entry.append(element("dt", "", `${card.name}（${typeNames[card.type] ?? "锦囊牌"}）`), element("dd", "", card.text));
    $("card-rules").append(entry);
  }
  loaded = true;
  notify("");
  render();
  void syncRoom();
  setInterval(() => void syncRoom(), 950);
}

void start();
