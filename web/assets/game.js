const $ = (id) => document.getElementById(id);

const roomsPath = "/api/room";
const offlineMessage = "与服务器的连接中断，正在重试。";
const inviteCode = new URL(location.href).searchParams.get("room");
if (/^[A-Z2-9]{6}$/i.test(inviteCode ?? "")) $("join-code").value = inviteCode.toUpperCase();

let profile = null;
let room = null;
let roomTag = "";
let aiDueAt = null;
let roomSyncTimer;
let roles = new Map();
let cards = new Map();
let loaded = false;
let busy = false;
let syncing = false;
let mutation = 0;
let authMode = "login";
let settingsOpen = false;
let settingsTab = "system";
let debugOnCreate = false;
const debugSelectedCards = new Set();
let debugHeroIDs = null;
let debugHeroError = "";
let debugHeroRequest = 0;
let adminOpen = false;
let adminTab = "heroes";
let adminUsers = [];
let adminDisabledHeroes = null;
let adminHeroesLoading = false;
let adminPending = null;
let adminUsersKey = "";
let adminReturnY = 0;
let settingsReturnY = 0;
let selectedRole = "";
let areaMove = null;
let selectedSkill = null;
let discarding = false;
let targeting = null;
const selectedCards = new Set();
const skillCards = new Set();
const combatQueue = [];
const logQueue = [];
let lastAnimatedEventId = 0;
let logPumpTimer = 0;
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
const shortLandscape = matchMedia("(orientation: landscape) and (max-width: 1100px) and (max-height: 500px)");
const phonePortrait = matchMedia("(orientation: portrait) and (max-width: 600px)");
let landscapeRequested = false;
let rotatedHandTouch = null;
const hpCache = new Map();
const packNames = { standard: "标准包", jie: "界限突破", sp: "SP包", wind: "风包", woods: "林包", fire: "火包", mountain: "山包", yijiang: "一将成名" };
const kingdomNames = { wei: "魏", shu: "蜀", wu: "吴", qun: "群" };
const suitNames = { spade: "♠", heart: "♥", club: "♣", diamond: "♦" };
const rankNames = ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];
const targetedCards = new Set(["slash", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage"]);
const directedCards = new Set(["savage_assault", "archery_attack", "god_salvation", "amazing_grace"]);
const teamNames = ["暖方", "冷方"];
const hulaoBossSeat = 3;
const typeNames = { basic: "基本牌", trick: "锦囊牌", delayed: "延时锦囊", weapon: "武器", armor: "防具", "horse+1": "+1 坐骑", "horse-1": "-1 坐骑" };
const typeShort = { basic: "基本", trick: "锦囊", delayed: "延时", weapon: "武器", armor: "防具", "horse+1": "+1马", "horse-1": "-1马" };
const responseTitles = {
  strike: "应对杀", archery: "应对万箭齐发", savage: "应对南蛮入侵", duel: "应对决斗",
  guhuo: "是否质疑蛊惑", luanwu: "响应乱武", tiaoxin: "响应挑衅", collateral: "应对借刀杀人",
  nullify: "是否使用无懈可击", dying: "濒死求桃", grace: "五谷丰登", double_sword: "雌雄双股剑",
  fenwei: "是否发动奋威", yijue: "义绝 · 展示一张手牌", "yijue-heal": "义绝 · 是否令目标回复", fanjian: "选择如何响应反间",
  "liyu-take": "利驭 · 选择要获得的牌", "liyu-duel": "利驭 · 指定决斗目标", qingjian: "是否发动清俭",
  gongxin: "攻心 · 查看目标手牌", tianxiang: "是否发动天香", "quhu-damage": "驱虎 · 指定受伤角色",
  benghuai: "选择崩坏的结算方式", fangzhu: "是否发动放逐", jieming: "是否发动节命",
  "shensu-judge": "判定阶段前 · 神速", "shensu-play": "出牌阶段前 · 神速", "shensu-discard": "弃牌阶段前 · 神速",
  "qiaobian-judge": "判定阶段前 · 巧变", "qiaobian-play": "出牌阶段前 · 巧变", "qiaobian-discard": "弃牌阶段前 · 巧变",
  "qiaobian-move": "巧变 · 移动场上的一张牌", "jushou-offer": "是否发动据守", "jushou-pick": "据守 · 选择一张手牌"
};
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

function skinURL(role, skin) {
  if (skin) return `/assets/skins/${role.id}-${skin}.jpg`;
  return `/assets/generals/${role.id}.jpg`;
}

function heroPortrait(role, battle = false, skin = "") {
  const portrait = element("span", `portrait kingdom-${role.kingdom}`, role.name.slice(0, 2));
  portrait.setAttribute("aria-hidden", "true");
  const defaultSource = skinURL(role, "");
  const sources = [
    skin && skinURL(role, skin),
    defaultSource,
    defaultSource && `/assets/portraits/${role.id}.webp`
  ].filter(Boolean);
  if (!sources.length) return portrait;

  const image = document.createElement("img");
  image.alt = "";
  image.loading = battle ? "eager" : "lazy";
  image.decoding = "async";
  image.addEventListener("error", () => {
    sources.shift();
    if (sources.length) {
      image.src = sources[0];
      return;
    }
    image.remove();
  });
  image.src = sources[0];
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
  return (room?.twoVTwo || room?.threeVThree || room?.hulao) ? rel : rel ^ mySeat();
}

function seatName(seat) {
  return room?.seats?.find((item) => item.seat === seat)?.name ?? "";
}

function seatNode(seat) {
  return $("arena").querySelector(`.seat[data-seat="${seat}"]`);
}

function skinSignature(state) {
  return state?.seats?.map((seat) => `${seat.seat}:${seat.skin ?? ""}`).join("|") ?? "";
}

function setRoom(next, tag = "", handOrigin = null) {
  const previous = room;
  aiDueAt = typeof next?.aiWaitMs === "number" ? performance.now() + next.aiWaitMs : null;
  roomTag = tag;
  if (previous && next && previous.code === next.code && previous.revision === next.revision
    && skinSignature(previous) === skinSignature(next)) return;
  const hasBoard = next?.phase === "playing" || next?.phase === "finished";
  const hadBoard = previous?.phase === "playing" || previous?.phase === "finished";
  const enteringBoard = hasBoard && (!hadBoard || previous.code !== next.code);
  if (!next || next.code !== previous?.code) landscapeRequested = false;
  if (enteringBoard) setLogOpen(!(shortLandscape.matches || (phonePortrait.matches && landscapeRequested)));
  if (room?.code !== next?.code || room?.phase !== next?.phase) selectedRole = "";
  if (!next || next.phase !== "choosing" || previous?.code !== next?.code) renderedChoices = null;
  if (room?.revision !== next?.revision || room?.code !== next?.code) {
    if (areaMove) {
      areaMove = null;
      $("direction-dialog").close();
    }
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
  render();

  const events = next?.combatEvents ?? [];
  const freshStart = previous?.phase === "choosing" && previous.code === next?.code;
  if (!hasBoard || (enteringBoard && !freshStart) || settingsOpen || adminOpen) {
    clearTimeout(combatTimer);
    clearTimeout(logPumpTimer);
    combatTimer = 0;
    logPumpTimer = 0;
    combatQueue.length = 0;
    logQueue.length = 0;
    cardFlight?.cancel();
    $("combat-fx").replaceChildren();
    showCallout("");
    lastAnimatedEventId = events.at(-1)?.id ?? 0;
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
  clearTimeout(roomSyncTimer);
  syncing = true;
  const startedAt = mutation;
  let retry = false;
  try {
    const aiReady = aiDueAt !== null && performance.now() >= aiDueAt;
    const data = aiReady
      ? await request(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: "advance-ai" })
      : await request(roomsPath, undefined, roomTag);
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
      retry = true;
      notify(offlineMessage, true);
    }
  } finally {
    syncing = false;
    if (room?.threeVThree && room.phase === "playing") renderTopbar();
    if (profile && !document.hidden) {
      const delay = retry || aiDueAt === null ? 950 : Math.min(400, Math.max(50, aiDueAt - performance.now()));
      roomSyncTimer = setTimeout(() => void syncRoom(), delay);
    }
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
  void submit(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: type, ...fields }, (data) => {
    if (type === "debug-end" && data.room?.debugEnded) settingsOpen = false;
    setRoom(data.room, "", handOrigin);
  });
}

/* ---------------- 目标选择 ---------------- */

function targetCandidates(payload, aim) {
  if (payload.collateral && payload.selectedTargets?.length) {
    const holder = room.seats.find((seat) => seat.seat === payload.selectedTargets[0]);
    return room.seats.filter((seat) => seat === holder || holder?.collateralTargets?.includes(seat.seat));
  }
  if (payload.eligibleTargets) {
    const selected = payload.selectedTargets ?? [];
    const chosen = (room.seats ?? []).filter((seat) => selected.includes(seat.seat));
    const factions = new Set(chosen.map((seat) => roles.get(seat.role)?.kingdom));
    return (room.seats ?? []).filter((seat) => {
      if ((seat.dead && payload.skill !== "hulao-rally") || !payload.eligibleTargets.includes(seat.seat)) return false;
      if (selected.includes(seat.seat)) return true;
      const role = roles.get(seat.role);
      if (payload.skill === "chuli") return !factions.has(role?.kingdom);
      if (payload.skill === "lijian" && selected.length) {
        return seat.handCount > 0 || !role?.skills?.some((skill) => skill.id === "kongcheng");
      }
      return true;
    });
  }
  if (aim === "male") {
    return (room.seats ?? []).filter((seat) => !seat.dead && roles.get(seat.role)?.gender === "male");
  }
  const seats = (room.seats ?? []).filter((seat) => !seat.dead && !seat.isYou);
  let list = aim === "enemy" ? seats.filter((seat) => !seat.isAlly) : seats;
  if (payload.type === "skill" && payload.skill === "dimeng" && payload.selectedTargets?.length) {
    const first = seats.find((seat) => seat.seat === payload.selectedTargets[0]);
    const cost = payload.cardIds?.length ?? 0;
    list = list.filter((seat) => !payload.selectedTargets.includes(seat.seat) && Math.abs((first?.handCount ?? 0) - seat.handCount) === cost);
  }
  if (payload.type !== "card") return list;
  const handCard = (room.hand ?? []).find((c) => c.id === payload.cardId);
  const kind = handCard?.kind;
  if (!kind) return list;
  if (kind === "collateral" && payload.selectedTargets?.length) {
    return list;
  }
  const weaponKinds = new Set([...cards.values()].filter((c) => c.type === "weapon").map((c) => c.id));
  return list.filter((seat) => {
    const role = roles.get(seat.role);
    const skillIds = new Set((role?.skills ?? []).map((skill) => skill.id));
    const gear = seat.gear ?? [];
    if (kind !== "slash" && skillIds.has("weimu") && ["spade", "club"].includes(handCard.suit)) return false;
    switch (kind) {
      case "collateral":
        return gear.some((g) => weaponKinds.has(g));
      case "snatch":
      case "dismantlement":
        if (skillIds.has("qianxun")) return false;
        return (seat.handCount ?? 0) + gear.length + (seat.delayed?.length ?? 0) > 0;
      case "indulgence":
      case "supply_shortage":
        return !skillIds.has("qianxun");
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
  const targetCount = payload.targetCount ?? 1;
  targeting = { ...payload, aim, label, targetCount, selectedTargets: [] };
  const candidates = targetCandidates(targeting, aim);
  if (candidates.length < (payload.collateral ? 1 : payload.minTargets ?? targetCount)) {
    targeting = null;
    notify("当前没有可选的目标");
    return;
  }
  targeting.candidates = candidates.map((seat) => seat.seat);
  render();
}

function updateTargetHint() {
  if (!targeting) return;
  if (targeting.type === "card" && targeting.targetCount > 1 && !targeting.minTargets) {
    $("target-copy").textContent = `借刀杀人：先选装备武器的角色，再选被攻击的角色（已选 ${targeting.selectedTargets.length}/2）`;
    return;
  }
  if (targeting.type === "card" && targeting.targetCount > 1) {
    $("target-copy").textContent = `按结算顺序为此杀选择 1 至 ${targeting.targetCount} 名目标（已选 ${targeting.selectedTargets.length}）`;
    return;
  }
  if (targeting.skill === "dimeng") {
    const chosen = targeting.selectedTargets.length;
    const cost = targeting.cardIds?.length ?? 0;
    $("target-copy").textContent = chosen === 1
      ? `缔盟：再选一名手牌数差为 ${cost} 的角色（已选 ${chosen}/2）`
      : `缔盟：选择两名其他角色，弃 ${cost} 张牌（已选 ${chosen}/2）`;
    return;
  }
  if (targeting.skill === "lijian") {
    $("target-copy").textContent = targeting.selectedTargets.length === 0
      ? "离间 · 先选发起决斗的男性角色"
      : "离间 · 选择应战的另一名男性角色";
    return;
  }
  if (selectedSkill?.targets) {
    const min = targeting.minTargets ?? targeting.targetCount;
    const count = min === targeting.targetCount ? min : `${min} 至 ${targeting.targetCount}`;
    $("target-copy").textContent = `为「${targeting.label}」选 ${count} 名角色（已选 ${targeting.selectedTargets.length}）`;
    return;
  }
  $("target-copy").textContent = targeting.label
    ? `为「${targeting.label}」选择目标，点击高亮武将`
    : targeting.aim === "enemy" ? "点击一名敌方武将" : "点击一名角色";
}

function selectTarget(seat) {
  if (!targeting) return;
  if (targeting.targetCount <= 1 && !selectedSkill?.targets) {
    fireTarget({ ...targeting, seat });
    return;
  }
  const selected = targeting.selectedTargets;
  if (selected.includes(seat)) targeting.selectedTargets = targeting.collateral && selected[0] === seat ? [] : selected.filter((item) => item !== seat);
  else if (targeting.candidates.includes(seat) && selected.length < targeting.targetCount) targeting.selectedTargets = [...selected, seat];
  targeting.candidates = targetCandidates(targeting, targeting.aim).map((item) => item.seat);
  render();
}

function fireTarget(target) {
  const targets = target.targets ?? [target.seat];
  targeting = null;
  selectedSkill = null;
  skillCards.clear();
  if (target.type === "skill") {
    action("skill", { skill: target.skill, choice: target.choice, cardIds: target.cardIds ?? [], target: targets[0], targets: target.targets });
    return;
  }
  action("play", { cardId: target.cardId, target: targets[0], targets: target.targets });
}

function cancelTargeting() {
  targeting = null;
  selectedSkill = null;
  skillCards.clear();
  render();
}

/* ---------------- 大厅渲染 ---------------- */

let renderedChoices = null;

function renderRoleChoices() {
  const ids = room?.choices ?? [];
  const key = ids.join("|");
  if (key === renderedChoices) return;
  renderedChoices = key;
  const box = $("roles");
  box.replaceChildren();
  if (!ids.length) return;
  const section = element("section", "role-pack");
  section.append(element("h3", "", `候选武将 · ${ids.length} 名`));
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
  box.scrollTop = 0;
}

function renderRoleControls() {
  if (room?.phase !== "choosing") return;
  if (!(room.choices ?? []).includes(selectedRole)) selectedRole = "";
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
  const clock = $("three-clock");
  clock.hidden = !room?.threeVThree || room.phase !== "playing";
  if (!room) return;
  const mode = room.hulao ? "虎牢关 · " : room.threeVThree ? "3v3 · " : room.twoVTwo ? "2v2 · " : "";
  chip.textContent = room.solo ? "单人对弈" : `${mode}房间 ${room.code}`;
  if (room.debugEnabled) chip.textContent += room.debugPausedAt ? " · 已暂停" : " · 调试";
  if (room.phase === "waiting") turn.textContent = room.threeVThree && room.seats.length === 6 ? "等待开始" : "等待入席";
  else if (room.phase === "choosing") turn.textContent = "选将中";
  else if (room.phase === "playing") turn.textContent = `第 ${room.turnNumber} 回合`;
  else turn.textContent = "对局结束";
  if (!clock.hidden) {
    const now = room.debugPausedAt || Date.now();
    const three = room.threeVThree;
    const overtime = now >= three.overtimeAt;
    const left = Math.max(0, Math.ceil(((overtime ? three.deadlineAt : three.overtimeAt) - now) / 1000));
    const time = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    clock.textContent = `第 ${three.round} 轮 · ${overtime ? "加时 " : ""}${time}`;
  }
}

function renderPreGame() {
  const three = Boolean(room.threeVThree);
  $("pre-avatar-credit").hidden = !three;
  if (three && room.phase === "waiting") {
    renderThreePreparation();
    return;
  }
  $("start-three").hidden = true;
  const team = room.twoVTwo;
  const hulao = room.hulao;
  const seats = room.seats ?? [];
  const bots = seats.filter((seat) => seat.bot && (!hulao || seat.seat !== hulaoBossSeat));
  const humans = seats.filter((seat) => !seat.bot);
  const host = room.isHost;
  const locked = humans.some((seat) => seat.ready);
  const seatOneEmpty = !seats.some((seat) => seat.seat === 1);
  $("pre-kicker").textContent = hulao ? "联军挑战" : three ? `${teamNames[room.yourTeam ?? 0]} · 3v3` : team ? "2v2 组队" : room.solo ? "单人对弈" : "好友对战";
  $("pre-heading").textContent = hulao ? "虎牢关" : three ? "3v3 房间" : team ? "2v2 房间" : room.solo ? "单人对弈" : "双人房间";
  $("pre-status").textContent = hulao
    ? `联军 ${seats.length - 1} / 3 席已就座`
    : team ? `${humans.length} / 2 位玩家已入席` : "当前 1 / 2 人";
  $("invite-strip").hidden = Boolean(room.solo);
  $("invite-code-text").textContent = room.code;
  renderRoomTab();
  $("leave-early").disabled = busy;
  $("add-teammate").hidden = !(host && team && seatOneEmpty && !locked);
  $("add-ai").hidden = !(host && !three && (hulao ? true : team
    ? bots.filter((seat) => seat.seat >= 2).length < 2 && !locked
    : seats.length === 1));
  $("add-ai").textContent = hulao ? "电脑补齐联军" : team ? "添加两个电脑" : "添加电脑对手";
  $("remove-ai").hidden = !(host && ((hulao && bots.length > 0) || (team && bots.length > 0 && !locked)));
  $("add-teammate").disabled = busy;
  $("add-ai").disabled = busy;
  $("remove-ai").disabled = busy;

  let hint = "";
  if (hulao) hint = "邀请好友加入联军，或由房主安排电脑补位。";
  else if (team) {
    hint = seatOneEmpty
      ? "把房间号发给好友；也可点「添加电脑队友」「添加两个电脑」，直接 2v2 开战。"
      : bots.filter((seat) => seat.seat >= 2).length < 2 ? "好友已入席，添加两个电脑即可开始选将。" : "正在准备牌局…";
  } else hint = "等待好友凭房间号加入，或添加电脑对手立即对战。";
  $("pre-hint").textContent = hint;

  renderPreSeats(three ? 6 : team || hulao ? 4 : 2, seats);
}

function renderChoosing() {
  renderTopbar();
  renderSeats();
  document.querySelector(".hand-dock").hidden = true;
  $("choose-dock").hidden = false;
  $("result").hidden = true;
  const seats = room.seats ?? [];
  const locked = seats.filter((seat) => seat.ready).length;
  const prompt = room.you.ready
    ? "已锁定，等待其他席位。"
    : room.choices?.length ? "请选择你的武将" : "暂无可选武将，等待管理员启用更多武将。";
  const own = seats.find((seat) => seat.isYou);
  $("choose-status").textContent = room.threeVThree && own
    ? `${teamNames[own.team ?? 0]} ${own.seat + 1} 号位 · ${prompt}` : prompt;
  $("choose-progress-fill").style.width = `${seats.length ? (locked / seats.length) * 100 : 0}%`;
  renderRoleChoices();
  renderRoleControls();
}

function renderPreSeats(count, seats) {
  const container = $("pre-seats");
  container.replaceChildren();
  const team = room.twoVTwo;
  const three = room.threeVThree;
  const hulao = room.hulao;
  container.classList.toggle("six", Boolean(three));
  container.classList.toggle("hulao", Boolean(hulao));
  const labels = team ? ["你", "队友", "电脑对手", "电脑对手"] : ["你", room.solo ? "电脑对手" : "对手"];
  for (let i = 0; i < count; i++) {
    const info = seats.find((seat) => seat.seat === i);
    const slot = element("div", "pre-seat");
    slot.dataset.seat = i;
    const teamLabel = hulao ? (i === hulaoBossSeat ? "守将 · 电脑" : `联军 · ${i + 1} 号位`)
      : three && `${teamNames[Math.floor(i / 3)]} ${i % 3 + 1} 号位`;
    const computerSlot = three || (hulao && i !== hulaoBossSeat);
    if (three) slot.classList.add(i < 3 ? "warm" : "cool");
    if (hulao && i === hulaoBossSeat) slot.classList.add("hulao-boss");
    const movable = three && !info && room.phase === "waiting";
    const card = element(movable ? "button" : "div", "pre-seat-card");
    if (!info) {
      slot.classList.add("empty");
      if (movable) {
        card.type = "button";
        card.disabled = busy;
        card.setAttribute("aria-label", `换到${teamLabel}`);
        card.addEventListener("click", () => action("move-seat", { target: i }));
      }
      card.append(element("span", "pre-seat-placeholder", movable ? "换到此席" : "空席"));
      slot.append(card, element("span", "pre-seat-name", teamLabel || labels[i]));
      if (computerSlot && room.isHost && room.phase === "waiting") {
        const add = element("button", "pill", "添加电脑");
        add.type = "button";
        add.disabled = busy;
        add.setAttribute("aria-label", `添加电脑至${teamLabel}`);
        add.addEventListener("click", () => action("add-ai", { target: i, choice: "seat" }));
        slot.append(add);
      }
      container.append(slot);
      continue;
    }
    const role = roles.get(info.role);
    if (three && info.lobbyAvatar) {
      const avatar = element("img", "pre-seat-avatar");
      avatar.src = `/assets/lobby-avatars/${info.lobbyAvatar}.jpg`;
      avatar.alt = "";
      avatar.decoding = "async";
      card.append(avatar);
    } else if (role) card.append(heroPortrait(role, true));
    else card.append(element("span", "pre-seat-placeholder", info.ready ? "已就绪" : "已入席"));
    if (!three || info.owner || info.ready || info.isYou) {
      const state = info.owner ? ["owner", "房主"] : info.isYou && three ? ["owner", "你"] : info.ready ? ["ready", "就绪"] : ["joined", "已入席"];
      card.append(element("span", `pre-seat-state ${state[0]}`, state[1]));
    }
    slot.append(card, element("span", "pre-seat-name", info.name));
    if (teamLabel) slot.append(element("span", "pre-seat-team", teamLabel));
    if (computerSlot && info.bot && room.isHost) {
      const remove = element("button", "pill", "移除电脑");
      remove.type = "button";
      remove.disabled = busy;
      remove.setAttribute("aria-label", `移除${teamLabel}的电脑`);
      remove.addEventListener("click", () => action("remove-ai", { target: i, choice: "seat" }));
      slot.append(remove);
    }
    if (info.isYou) slot.classList.add("self");
    container.append(slot);
  }
}

function renderThreePreparation() {
  const host = room.isHost;
  const full = room.seats.length === 6;
  $("pre-kicker").textContent = teamNames[room.yourTeam] + (host ? " · 房主" : "");
  $("pre-heading").textContent = "3v3 组队";
  $("pre-status").textContent = `${room.seats.length} / 6 席已就座`;
  $("pre-hint").textContent = full
    ? (host ? "点击开始，按当前座次进入选将。" : "六席已满，等待房主开始。")
    : "点击空席可换位置。六席齐备后由房主开始。";
  $("invite-strip").hidden = false;
  $("invite-code-text").textContent = room.code;
  renderRoomTab();
  $("leave-early").disabled = busy;
  $("add-teammate").hidden = true;
  $("add-ai").hidden = !host || full;
  $("add-ai").disabled = busy;
  $("add-ai").textContent = "电脑补齐空席";
  $("remove-ai").hidden = !host || !room.seats.some((seat) => seat.bot);
  $("remove-ai").disabled = busy;
  $("start-three").hidden = !host;
  $("start-three").disabled = busy || !full;
  renderPreSeats(6, room.seats);
}

function renderRoomTab() {
  const mode = room.hulao ? "虎牢关" : room.threeVThree ? "3v3演武" : room.twoVTwo ? "2v2演武" : room.solo ? "单骑演武" : "1v1演武";
  $("room-tab-title").textContent = mode;
  $("room-tab-code").textContent = room.code ?? "";
}

/* ---------------- 牌桌渲染 ---------------- */

const gearClass = { weapon: "weapon", armor: "armor", "horse+1": "horse-up", "horse-1": "horse-down" };

function buildSeatGear(info) {
  const list = info.gearCards?.length ? info.gearCards : (info.gear ?? []).map((kind) => ({ kind }));
  if (!list.length) return null;
  const gear = element("div", "seat-gear");
  for (const item of list) {
    const cardInfo = cards.get(item.kind);
    const type = cardInfo?.type ?? "";
    const row = element("div", `gear-row ${gearClass[type] ?? "gear"}`);
    if (cardInfo) row.title = `${typeNames[type] ?? "装备"}：${cardInfo.name}。${cardInfo.text}`;
    if (item.suit) {
      const red = item.suit === "heart" || item.suit === "diamond";
      row.append(element("span", `gear-rank${red ? " red" : ""}`, `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`));
    }
    row.append(
      element("span", "gear-name", cardInfo?.name ?? item.kind),
      element("span", "gear-type", typeShort[type] ?? "装备")
    );
    const range = cardInfo?.text?.match(/攻击范围：(\d+)/)?.[1];
    if (type === "weapon" && range) row.append(element("span", "gear-range", range));
    gear.append(row);
  }
  return gear;
}

function buildChainFx() {
  const fx = element("span", "chain-fx");
  fx.setAttribute("aria-hidden", "true");
  const sword = (rotate) => `<g transform="rotate(${rotate} 50 50)">
      <path d="M50 4 L55 14 L55 60 L45 60 L45 14 Z"/>
      <rect x="36" y="60" width="28" height="6" rx="3"/>
      <rect x="46.5" y="66" width="7" height="20" rx="3"/>
    </g>`;
  fx.innerHTML = `<svg class="chain-swords" viewBox="0 0 100 100">${sword(42)}${sword(-42)}</svg>`;
  fx.append(element("span", "chain-label", "连环"));
  return fx;
}

function buildSeat(info) {
  const seat = element("div", "seat");
  seat.dataset.seat = info.seat;
  if (info.isYou) seat.classList.add("you");
  if (info.inTurn) seat.classList.add("in-turn");
  if (info.responding) seat.classList.add("responding");
  if (info.dead) seat.classList.add("dead");
  if (info.chained) seat.classList.add("chained");
  const boss = room.hulao && info.seat === hulaoBossSeat;
  if (boss) seat.classList.add("hulao-boss");

  const role = roles.get(info.role);
  const card = element("div", "seat-card");
  if (role) {
    card.append(heroPortrait(role, true, info.skin));
    card.classList.add(`kingdom-${role.kingdom}`);
    card.append(element("span", "seat-strip", role.name));
    card.append(element("span", "seat-kingdom", kingdomNames[role.kingdom]));
  } else {
    card.append(element("span", "seat-strip", info.ready ? "已锁定" : "未选将"));
    if (room.phase === "choosing") {
      const label = info.ready ? "已锁定" : info.isYou ? "请选择武将" : info.bot ? "待选将" : info.isAlly ? "队友" : "对手";
      card.append(element("span", "seat-pending", label));
    }
  }
  const relation = info.isYou ? "you" : info.isAlly ? "ally" : "foe";
  const relationText = info.isYou ? "你" : info.isAlly ? "友" : "敌";
  if (room.threeVThree) {
    card.append(element("span", `seat-badge ${relation}`, relationText));
  } else {
    const identity = room.hulao ? (boss ? "守将" : "联军") : info.isYou ? "你" : info.isAlly ? "队友" : "对手";
    const tagColor = room.hulao ? (boss ? "warm" : "cool") : relation;
    card.append(element("span", `seat-tag ${tagColor}`, identity));
  }
  if (info.maxHp) {
    const hp = element("span", "seat-hp");
    hp.setAttribute("aria-hidden", "true");
    hp.title = `体力 ${info.hp}/${info.maxHp}`;
    for (let i = 0; i < info.maxHp; i++) hp.append(element("i", i < info.hp ? "hp-pip full" : "hp-pip"));
    hp.append(element("b", "hp-num", `${Math.max(0, info.hp)}/${info.maxHp}`));
    card.append(hp);
  }
  const hand = element("span", "seat-hand", String(info.handCount));
  hand.title = `手牌 ${info.handCount} 张`;
  card.append(hand);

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
  if (info.chained) avatar.append(buildChainFx());
  if (info.isYou && role?.skins?.length) {
    const skinButton = element("button", "skin-btn", "肤");
    skinButton.type = "button";
    skinButton.title = "更换皮肤";
    skinButton.setAttribute("aria-label", "更换皮肤");
    skinButton.addEventListener("click", (event) => {
      event.stopPropagation();
      showSkinDialog(role, info.skin ?? "");
    });
    avatar.append(skinButton);
  }
  const gear = buildSeatGear(info);
  if (gear) card.append(gear);
  const meta = element("div", "seat-meta");
  const name = element("div", "seat-name");
  name.title = `${relationText} · ${info.name}`;
  name.append(
    element("span", `seat-relation ${relation}`, room.threeVThree ? teamNames[info.team ?? 0] : relationText),
    element("span", "seat-player-name", info.name)
  );
  meta.append(name);

  meta.append(element("div", "seat-order", `${info.seat + 1} 号位${info.distance ? ` · 距离 ${info.distance}` : ""}`));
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
  seat.append(avatar);
  seat.append(meta);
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
  const order = room.threeVThree?.seatOrder ?? (room.hulao ? [0, 1, 2, 3] : room.twoVTwo ? [0, 2, 1, 3] : [0, 1]);
  const mine = mySeat();
  const myPos = Math.max(0, order.indexOf(mine));
  let allyCount = 0;
  let foeCount = 0;
  let allyColumn = null;
  for (const info of room.seats ?? []) {
    const node = buildSeat(info);
    if (room.threeVThree || room.twoVTwo) {
      // 队友排在靠近自己的一侧，敌人在对面。
      if (info.isAlly) node.classList.add("ally", `ally-${allyCount++}`);
      else node.classList.add("foe", `foe-${foeCount++}`);
    } else {
      const rel = (order.indexOf(info.seat) - myPos + order.length) % order.length;
      node.classList.add(`rel-${rel}`);
    }
    const selectedTarget = targeting?.selectedTargets?.includes(info.seat);
    if (targeting?.candidates.includes(info.seat) || selectedTarget) {
      node.classList.add("can-target");
      node.classList.toggle("selected-target", Boolean(selectedTarget));
      node.setAttribute("role", "button");
      node.tabIndex = 0;
      node.setAttribute("aria-label", `${info.name}，${selectedTarget ? "取消选择" : "选为目标"}`);
      if (selectedSkill?.targets) node.setAttribute("aria-pressed", String(Boolean(selectedTarget)));
    }
    if (info.isYou) {
      self.append(node);
    } else if (room.threeVThree && info.isAlly) {
      allyColumn ??= container.appendChild(element("div", "ally-column"));
      allyColumn.append(node);
    } else {
      container.append(node);
    }
  }
}

const equipmentSlots = [
  { type: "weapon", label: "武器" },
  { type: "armor", label: "防具" },
  { type: "horse+1", label: "+1 坐骑" },
  { type: "horse-1", label: "-1 坐骑" }
];

function renderEquipment() {
  const box = $("equipment");
  box.replaceChildren();
  const self = (room.seats ?? []).find((seat) => seat.isYou);
  const equipped = self?.gearCards ?? [];
  for (const slot of equipmentSlots) {
    const card = equipped.find((item) => cards.get(item.kind)?.type === slot.type);
    const selected = card && skillCards.has(card.id);
    const canRespond = card && room.responseEquipment?.includes(card.id);
    const button = element("button", `equipment-slot${card ? " equipped" : " empty"}${selected ? " selected" : ""}`);
    button.type = "button";
    button.disabled = !card || busy || (!selectedSkill?.equipment && !canRespond);
    const info = card ? cards.get(card.kind) : null;
    button.title = info ? `${info.name}：${info.text}` : `${slot.label}栏为空`;
    button.append(
      element("span", "equipment-type", slot.label),
      element("span", "equipment-name", info?.name ?? "空"),
      element("span", `equipment-rank${["heart", "diamond"].includes(card?.suit) ? " red" : ""}`, card ? `${suitNames[card.suit] ?? ""}${rankNames[card.rank] ?? ""}` : "")
    );
    if (slot.type === "weapon" && info) button.append(element("span", "equipment-range", `范围 ${info.range ?? 1}`));
    if (card) {
      button.dataset.cardId = card.id;
      button.setAttribute("aria-label", `${slot.label}：${info.name}${canRespond ? "，可用于响应" : selectedSkill?.equipment ? "，可为技能选用" : ""}`);
      button.setAttribute("aria-pressed", String(Boolean(selected)));
      button.addEventListener("click", () => {
        if (selectedSkill) toggleSkillCard(card.id);
        else if (canRespond && room.pendingKind === "luanwu") {
          beginTarget({ type: "card", cardId: card.id, eligibleTargets: room.pendingTargets }, "any", "乱武·杀");
        } else if (canRespond) action("play", { cardId: card.id });
      });
    }
    box.append(button);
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

/* ---------------- 音效 ---------------- */

const sfxStorageKey = "jiangguan.sfx";
const sfxPrefs = { enabled: true, volume: 0.7 };
try {
  const saved = JSON.parse(localStorage.getItem(sfxStorageKey) ?? "null");
  if (saved && typeof saved === "object") {
    if (typeof saved.enabled === "boolean") sfxPrefs.enabled = saved.enabled;
    if (typeof saved.volume === "number") sfxPrefs.volume = Math.min(1, Math.max(0, saved.volume));
  }
} catch {
  // 隐私模式下读不到本地存储时沿用默认值。
}

function saveSfxPrefs() {
  try {
    localStorage.setItem(sfxStorageKey, JSON.stringify(sfxPrefs));
  } catch {
    // 存不了就只在本次会话内生效。
  }
}

let sfxContext = null;
let sfxMaster = null;

function sfxAudio() {
  if (!sfxContext) {
    const Ctor = window.AudioContext ?? window.webkitAudioContext;
    if (!Ctor) return null;
    sfxContext = new Ctor();
    sfxMaster = sfxContext.createGain();
    sfxMaster.connect(sfxContext.destination);
  }
  if (sfxContext.state === "suspended") void sfxContext.resume();
  sfxMaster.gain.value = sfxPrefs.volume;
  return sfxContext;
}

function sfxTone(ctx, { type = "sine", from, to = from, duration, delay = 0, gain = 0.16 }) {
  const osc = ctx.createOscillator();
  const amp = ctx.createGain();
  const start = ctx.currentTime + delay;
  osc.type = type;
  osc.frequency.setValueAtTime(from, start);
  if (to !== from) osc.frequency.exponentialRampToValueAtTime(to, start + duration);
  amp.gain.setValueAtTime(0.0001, start);
  amp.gain.exponentialRampToValueAtTime(gain, start + 0.012);
  amp.gain.exponentialRampToValueAtTime(0.0001, start + duration);
  osc.connect(amp).connect(sfxMaster);
  osc.start(start);
  osc.stop(start + duration + 0.03);
}

function sfxNoise(ctx, { duration, delay = 0, gain = 0.18, highpass = 1200 }) {
  const length = Math.max(1, Math.floor(ctx.sampleRate * duration));
  const buffer = ctx.createBuffer(1, length, ctx.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < length; i++) data[i] = (Math.random() * 2 - 1) * (1 - i / length);
  const source = ctx.createBufferSource();
  source.buffer = buffer;
  const filter = ctx.createBiquadFilter();
  filter.type = "highpass";
  filter.frequency.value = highpass;
  const amp = ctx.createGain();
  amp.gain.value = gain;
  source.connect(filter).connect(amp).connect(sfxMaster);
  source.start(ctx.currentTime + delay);
}

const sfxVoices = {
  slash(ctx) {
    sfxNoise(ctx, { duration: 0.16, gain: 0.22, highpass: 1400 });
    sfxTone(ctx, { type: "sawtooth", from: 520, to: 170, duration: 0.16, gain: 0.1 });
  },
  jink(ctx) {
    sfxTone(ctx, { type: "triangle", from: 880, to: 1320, duration: 0.12, gain: 0.14 });
  },
  peach(ctx) {
    sfxTone(ctx, { from: 523, to: 784, duration: 0.18, gain: 0.14 });
    sfxTone(ctx, { from: 784, to: 1046, duration: 0.2, delay: 0.12, gain: 0.12 });
  },
  equip(ctx) {
    sfxTone(ctx, { type: "square", from: 240, to: 190, duration: 0.08, gain: 0.08 });
    sfxNoise(ctx, { duration: 0.08, delay: 0.02, gain: 0.1, highpass: 2600 });
  },
  trick(ctx) {
    sfxTone(ctx, { type: "triangle", from: 440, duration: 0.14, gain: 0.12 });
    sfxTone(ctx, { type: "triangle", from: 660, duration: 0.18, delay: 0.1, gain: 0.12 });
  }
};

// 卡牌配音文件，缺失时回退到合成提示音。
const sfxFiles = new Set([
  "slash", "jink", "peach", "duel", "ex_nihilo", "snatch", "dismantlement", "collateral", "nullification",
  "amazing_grace", "god_salvation", "savage_assault", "archery_attack", "iron_chain", "indulgence",
  "lightning", "supply_shortage", "equip"
]);
const sfxClips = new Map();
const sfxMissing = new Set();

function playSfxClip(kind) {
  let clip = sfxClips.get(kind);
  if (!clip) {
    clip = new Audio(`/assets/sfx/${kind}.mp3`);
    clip.preload = "auto";
    clip.addEventListener("error", () => sfxMissing.add(kind), { once: true });
    sfxClips.set(kind, clip);
  }
  clip.volume = sfxPrefs.volume;
  clip.currentTime = 0;
  const started = clip.play();
  if (started) started.catch(() => {});
}

function playSfx(kind) {
  if (!sfxPrefs.enabled || sfxPrefs.volume <= 0) return;
  if (sfxFiles.has(kind) && !sfxMissing.has(kind)) {
    playSfxClip(kind);
    return;
  }
  const ctx = sfxAudio();
  if (!ctx) return;
  (sfxVoices[kind] ?? sfxVoices.trick)(ctx);
}

// 浏览器要求先有用户操作才能出声，首次交互时解锁音频。
for (const type of ["pointerdown", "keydown"]) {
  window.addEventListener(type, () => { if (sfxPrefs.enabled) sfxAudio(); }, { once: true });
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

function tableRect(node) {
  const rect = node.getBoundingClientRect();
  if (!document.documentElement.classList.contains("table-rotated")) return rect;
  // 固定定位的牌桌浮层随页面一起旋转，先把屏幕坐标换回牌桌坐标。
  const body = document.body.getBoundingClientRect();
  const left = rect.top - body.top;
  const top = body.right - rect.right;
  return { left, top, right: left + rect.height, width: rect.height, height: rect.width };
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
  const rect = tableRect(anchor);
  const size = tableRect(tip);
  const rotated = document.documentElement.classList.contains("table-rotated");
  const width = rotated ? document.body.clientWidth : innerWidth;
  const height = rotated ? document.body.clientHeight : innerHeight;
  let left = rect.left - size.width - 14;
  if (left < 10) left = rect.right + 14;
  if (left + size.width > width - 10) left = Math.max(10, width - size.width - 10);
  let top = rect.top + (rect.height - size.height) / 2;
  const minTop = document.documentElement.classList.contains("table-landscape") ? 8 : 66;
  top = Math.max(minTop, Math.min(top, height - size.height - 12));
  tip.style.left = `${left}px`;
  tip.style.top = `${top}px`;
}

function hideHeroTip() {
  $("hero-tip").hidden = true;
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

function showSkinDialog(role, current) {
  $("skin-heading").textContent = `${role.name} · 选择皮肤`;
  const list = $("skin-list");
  list.replaceChildren();
  const defaultName = skinURL(role, "") ? "默认立绘" : "姓名标识";
  for (const option of [{ key: "", name: defaultName }, ...role.skins]) {
    const button = element("button", `skin-option${option.key === current ? " selected" : ""}`);
    button.type = "button";
    button.append(heroPortrait(role, false, option.key), element("span", "skin-name", option.name));
    button.addEventListener("click", () => {
      $("skin-dialog").close();
      void submit("/api/skin", { role: role.id, skin: option.key }, (data) => setRoom(data.room, data.tag));
    });
    list.append(button);
  }
  $("skin-dialog").showModal();
}

function renderPlayedCard(event, { flip = false, quiet = false, keepCard = false, caption = "" } = {}) {
  const played = $("played-card");
  played.hidden = !event;
  $("played-empty").hidden = Boolean(event);
  if (!event) {
    $("played-caption").textContent = "等待出牌";
    played.replaceChildren();
    played.classList.remove("pop", "judge-card");
    delete played.dataset.revealed;
    return;
  }
  const card = cards.get(event.card);
  const skill = event.skill ? skillDisplayName(event.skill) : "";
  const name = skill || card?.name || "";
  const face = `${event.card}:${event.suit ?? ""}:${event.rank ?? ""}`;
  const reveal = flip && played.dataset.revealed !== face;
  if (reveal) played.dataset.revealed = face;
  if (skill && !flip && !keepCard) {
    played.className = "played-card skill-card";
    played.replaceChildren(element("span", "skill-mark", skill.slice(0, 1) || "技"), element("span", "skill-name", skill));
  } else if (card) {
    played.className = `played-card ${typeClass(card)} ${card.id}`;
    played.replaceChildren(...buildCardFace(card, { suit: event.suit, rank: event.rank }));
    if (reveal) played.append(element("span", "judge-back"));
  } else {
    played.className = "played-card";
    played.replaceChildren();
  }

  const source = seatName(seatOf(event.source));
  const target = seatName(seatOf(event.target));
  $("played-caption").textContent = caption || (source === target ? `${source} · ${name}` : `${source} → ${target}`);
  played.classList.remove("pop", "judge-card");
  if (quiet) return;
  void played.offsetWidth;
  if (reveal) played.classList.add("judge-card");
  else played.classList.add("pop");
}

function flyToCenter(origin) {
  const played = $("played-card");
  const anchor = tableRect(played);
  const x = anchor.left + anchor.width / 2;
  const y = anchor.top + anchor.height / 2;
  cardFlight = played.animate([
    { transform: `translate(${origin.left + origin.width / 2 - x}px, ${origin.top + origin.height / 2 - y}px) rotate(-14deg) scale(.55)`, opacity: .4 },
    { transform: "translateY(-5px) rotate(3deg) scale(1.06)", opacity: 1, offset: .82 },
    { transform: "none", opacity: 1 }
  ], { duration: 460, easing: "cubic-bezier(.18,.71,.33,1)" });
}

function nextCombat(delay) {
  combatTimer = setTimeout(() => {
    combatTimer = 0;
    if (combatQueue.length) animateCombat();
    else pumpLogs();
  }, delay);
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
  if (!combatQueue.length || settingsOpen || adminOpen) {
    combatQueue.length = 0;
    combatTimer = 0;
    return;
  }
  const { event, handOrigin } = combatQueue.shift();
  lastAnimatedEventId = event.id;
  if (event.type) {
    animateSpecial(event);
    return;
  }
  renderPlayedCard(event);
  const src = seatOf(event.source);
  const dst = seatOf(event.target);
  const card = cards.get(event.card);
  if (card) playSfx(equipTypes.has(card.type) ? "equip" : card.id);
  const skill = event.skill ? skillDisplayName(event.skill) : "";
  const name = skill || card?.name || "";
  const sourceName = seatName(src);
  const targetName = seatName(dst);
  const fromAI = (room.seats ?? []).some((seat) => seat.seat === src && seat.bot);
  const verb = event.response ? "打出" : "使用";
  if (skill) showCallout(sourceName === targetName ? `${sourceName} 发动了「${skill}」` : `${sourceName} 对 ${targetName} 发动了「${skill}」`, 3200);
  else showCallout(sourceName === targetName ? `${sourceName} ${verb}了「${name}」` : `${sourceName} 对 ${targetName} ${verb}了「${name}」`, 3200);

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
  const anchor = tableRect($("played-card"));
  const origin = handOrigin ?? tableRect(sourceSeat);
  const hit = tableRect(targetSeat);
  const fx = $("combat-fx");
  const bounds = tableRect(fx);
  const x = anchor.left + anchor.width / 2;
  const y = anchor.top + anchor.height / 2;
  const dx = hit.left + hit.width / 2 - x;
  const dy = hit.top + hit.height / 2 - y;

  flyToCenter(origin);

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
  }, fromAI ? 1000 : 1700);
}

function cardFaceText(event) {
  return `${suitNames[event.suit] ?? ""}${rankNames[event.rank] ?? ""}`;
}

function animateSpecial(event) {
  $("combat-fx").replaceChildren();
  const src = seatOf(event.source);
  const dst = seatOf(event.target);
  const sourceName = seatName(src);
  const targetName = seatName(dst);
  const seatCard = seatNode(dst)?.querySelector(".seat-card");
  const fromAI = (room.seats ?? []).some((seat) => seat.seat === src && seat.bot);
  const calm = reducedMotion.matches;

  if (event.type === "lightning") {
    showCallout(`${targetName} 被「闪电」劈中`, 2800);
    if (calm || !seatCard) {
      nextCombat(900);
      return;
    }
    const rect = tableRect(seatCard);
    const fx = $("combat-fx");
    const bounds = tableRect(fx);
    const bolt = element("span", "lightning-bolt");
    bolt.style.left = `${rect.left + rect.width / 2 - bounds.left}px`;
    bolt.style.top = `${rect.top + rect.height * 0.15 - bounds.top}px`;
    bolt.style.height = `${Math.max(240, rect.height * 1.6)}px`;
    bolt.append(element("span", "lightning-bolt-core"));
    fx.replaceChildren(bolt);
    seatCard.classList.add("struck");
    setTimeout(() => seatCard.classList.remove("struck"), 720);
    setTimeout(() => fx.replaceChildren(), 900);
    nextCombat(fromAI ? 1100 : 1500);
    return;
  }

  const face = cardFaceText(event);
  if (event.type === "judge") {
    renderPlayedCard(event, { flip: true, caption: `${targetName} 的判定牌` });
    showCallout(`${targetName} 的判定牌为 ${face}`, 2600);
    nextCombat(fromAI ? 1000 : 1400);
    return;
  }
  if (event.type === "replace") {
    const skill = skillDisplayName(event.skill);
    renderPlayedCard(event, { flip: true, caption: `${sourceName} 替换判定牌` });
    showCallout(`${sourceName} 发动「${skill}」替换判定牌`, 2800);
    const sourceCard = seatNode(src)?.querySelector(".seat-card");
    if (!calm && sourceCard) flyToCenter(tableRect(sourceCard));
    nextCombat(fromAI ? 1100 : 1500);
    return;
  }
  if (event.type === "take") {
    const skill = skillDisplayName(event.skill);
    renderPlayedCard(event, { quiet: true, keepCard: true, caption: `${targetName} 获得判定牌` });
    showCallout(`${targetName} 发动「${skill}」获得判定牌`, 2800);
    if (calm || !seatCard) {
      renderPlayedCard(null);
      nextCombat(900);
      return;
    }
    const played = $("played-card");
    const anchor = tableRect(played);
    const hit = tableRect(seatCard);
    cardFlight = played.animate([
      { transform: "none", opacity: 1 },
      { transform: `translate(${hit.left + hit.width / 2 - anchor.left - anchor.width / 2}px, ${hit.top + hit.height / 2 - anchor.top - anchor.height / 2}px) scale(.3)`, opacity: .1 }
    ], { duration: 620, easing: "cubic-bezier(.5,0,.75,1)", fill: "forwards" });
    setTimeout(() => {
      cardFlight?.cancel();
      renderPlayedCard(null);
    }, 660);
    nextCombat(fromAI ? 1000 : 1300);
    return;
  }
  nextCombat(900);
}

function renderRoundBadge() {
  const badge = $("round-badge");
  const show = Boolean(room) && room.phase !== "waiting" && room.phase !== "choosing";
  badge.hidden = !show;
  if (!show) return;
  $("round-badge-round").textContent = room.phase === "finished" ? "对局结束" : `第 ${room.turnNumber} 回合`;
  $("round-badge-deck").textContent = `剩余牌 ${room.deckCount}`;
  const hulao = room.hulao;
  const hulaoStatus = $("hulao-status");
  hulaoStatus.hidden = !hulao;
  if (hulao) {
    const phase = hulao.stage === 2 ? "决战" : "守关";
    hulaoStatus.textContent = `${phase} · 洗牌 ${Math.min(2, hulao.reshuffles)}/2 · ${hulao.rallyUsed ? "救援已用" : "可救回一人"}`;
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
    const rect = tableRect(seatCard);
    const float = element("span", "damage-float", `-${amount}`);
    float.style.left = `${rect.left + rect.width / 2}px`;
    float.style.top = `${rect.top + rect.height * 0.28}px`;
    document.body.append(float);
    float.addEventListener("animationend", () => float.remove(), { once: true });
    seatCard.classList.add("hurt");
    setTimeout(() => seatCard.classList.remove("hurt"), 640);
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
  const active = room.phase === "playing" && room.yourTurn && !room.pending && !room.you.dead;
  const responding = !done && room.responding;
  let title = "";
  let note = "";

  let responseTitle = responseTitles[room.pendingKind];
  if (room.pendingName && cards.has(room.pendingDeclared) && !["nullify", "dying", "fenwei", "tianxiang"].includes(room.pendingKind)) {
    responseTitle = room.pendingKind === "guhuo" ? `蛊惑声明「${room.pendingName}」` : `应对「${room.pendingName}」`;
  }
  if (room.phase === "choosing") {
    title = "选择武将";
    note = "锁定武将后等待其余席位。";
  } else if (done) {
    title = room.won ? "对局胜利" : "对局结束";
    if (room.debugEnded) note = "房主已通过调试模式结束本局。";
    else if (room.hulao) note = room.won ? "联军攻破虎牢关。" : "吕布守住虎牢关。";
    else if (room.surrendered) note = "已有一方认输。";
    else if (room.threeVThree?.timedOut) note = "对局已按限时规则裁定。";
    else note = "一方武将全部阵亡。";
  } else if (room.debugPausedAt && !active && !responding) {
    title = "对局已暂停";
    if (!room.isHost) note = "等待房主继续对局。";
    else if (room.debugCanStep) note = "可让电脑响应一步，查看当前结算。";
    else if (room.pending) note = `继续后由 ${seatName(room.pendingTargetSeat)} 响应。`;
    else if (!room.you.dead) note = "可切到自己的回合试牌。";
  } else if (responding) {
    title = responseTitle ?? "完成响应";
    const hasResponse = room.hand.some((card) => card.playable) || (room.skills ?? []).length;
    if (room.canQuestion) note = "选择质疑翻牌，或让声明生效。";
    else {
      note = hasResponse ? "选择可用的响应牌或技能，也可以直接结算。" : "没有可用响应，请直接结算。";
      if (room.pendingKind === "nullify") {
        const trick = cards.get(room.pendingDeclared)?.name ?? "锦囊";
        note = room.pendingTrickBlocked
          ? `「${trick}」对 ${seatName(room.pendingAimSeat)} 暂时无效，可使用无懈可击恢复结算。`
          : `可使用无懈可击抵消「${trick}」对 ${seatName(room.pendingAimSeat)} 的效果。`;
      }
      if (room.pendingKind === "area-pick") note = `从 ${seatName(room.pendingAimSeat)} 的手牌区、装备区或判定区选一张牌。`;
      if (room.pendingKind === "yijue") note = "点击一张手牌展示，颜色决定接下来的结算。";
      if (room.pendingKind === "yijue-heal") note = "选择是否令对方回复 1 点体力。";
      if (room.pendingKind === "fanjian") note = "可以展示手牌并弃置同花色牌，也可以保留牌并失去 1 点体力。";
      if (room.pendingKind === "fenwei") note = `可选「${room.pendingName}」的一名或多名原目标，令锦囊对其无效。`;
      if (room.pendingKind === "liyu-take") note = "获得装备牌时，由受伤角色为你指定决斗目标。获得其他牌时，受伤角色摸一张牌。";
      if (room.pendingKind === "liyu-duel") note = "选择一名其他角色与吕布决斗。";
      if (room.pendingKind === "qingjian") note = "可展示并交给其他角色任意张牌。每种牌类使当前回合角色的手牌上限加 1。";
      if (room.pendingKind === "gongxin") note = "可选择一张红桃牌弃置或放到牌堆顶，也可以直接结束。";
      if (room.pendingKind === "tianxiang") note = "可弃一张红桃手牌防止伤害，再选择另一名角色和结算方式。";
      if (room.pendingKind === "quhu-damage") note = "从拼点对象的攻击范围内选择一名角色，由其对所选角色造成伤害。";
      if (room.pendingKind === "luanwu") note = "可对一名距离最近的角色使用杀，否则失去 1 点体力。";
      if (room.pendingKind === "benghuai") note = "失去 1 点体力，或减少 1 点体力上限。";
      if (room.pendingKind?.startsWith("shensu-")) note = "可支付本阶段对应的代价，视为对另一名角色使用一张无距离限制的杀。";
      if (room.pendingKind?.startsWith("qiaobian-")) note = room.pendingKind === "qiaobian-move"
        ? "选择一张装备区或判定区的牌，再选择接收者。"
        : "可弃一张手牌，跳过这个阶段。";
      if (room.pendingKind === "jushou-pick") note = "选择装备牌会使用它，选择其他牌会将其弃置。";
      if (room.pendingKind === "dying") note = room.pendingAimSeat === mySeat() ? "使用桃自救，或放弃自救。" : "使用桃救援，或不救。";
      if (room.pendingKind === "grace") note = "从亮出的牌中选择一张。";
      if (room.pendingKind === "double_sword") note = "弃置一张手牌，或让对方摸一张牌。";
      if (room.pendingGuards > 1) note += `需连续打出 ${room.pendingGuards} 张闪。`;
      if (room.pendingDamage) note += `基础伤害 ${room.pendingDamage} 点。`;
    }
  } else if (room.pending) {
    const target = (room.seats ?? []).find((seat) => seat.seat === room.pendingTargetSeat);
    title = `等待 ${target?.name ?? "对手"} 响应`;
    note = responseTitle ?? "对方正在响应。";
  } else if (room.you.dead) {
    title = "你已阵亡";
    note = room.hulao && !room.hulao.rallyUsed ? "队友仍可用本局的共享救援让你返回。" : "观战中，队友仍在作战。";
  } else if (active) {
    const excess = room.hand.length - room.handLimit;
    title = discarding ? `弃至 ${room.handLimit} 张` : selectedSkill ? `发动${selectedSkill.name}` : room.canDraw ? "摸牌阶段" : room.skipPlay ? "跳过出牌阶段" : "出牌阶段";
    note = discarding ? `已选择 ${selectedCards.size}/${excess} 张` : room.canDraw ? "正常摸牌，或选择一项阶段技能。" : room.skipPlay ? "本回合不能出牌，请结束回合。" : "可以使用手牌，或发动技能。";
  } else if (current) {
    title = `${current.name} 的回合`;
    note = current.bot ? "电脑正在行动。" : "等待其行动。";
  } else {
    title = "等待开局";
  }
  if (selectedSkill) {
    note = selectedSkill.targets
      ? `${selectedSkill.text} 已选 ${skillCards.size} 张牌、${targeting?.selectedTargets?.length ?? 0}/2 名角色`
      : `${selectedSkill.text} 已选择 ${skillCards.size}/${selectedSkill.max || selectedSkill.cards} 张`;
  }
  $("turn-title").textContent = title;
  $("turn-note").textContent = note;
  $("turn-note").hidden = Boolean(targeting);
  $("turn-title").parentElement.classList.toggle("active", active || responding || done);
  $("hand-count").textContent = `手牌 ${room.hand.length}/${room.handLimit}`;
  const latest = (room.combatEvents ?? []).at(-1);
  if (!combatTimer && !combatQueue.length && latest && (!latest.type || latest.id <= lastAnimatedEventId)) renderPlayedCard(latest);
  renderRoundBadge();
}

function toggleSkillCard(id) {
  if (!selectedSkill) return;
  const max = selectedSkill.max || selectedSkill.cards;
  if (skillCards.has(id)) skillCards.delete(id);
  else if (skillCards.size < max) skillCards.add(id);
  if (selectedSkill.targets && targeting) {
    targeting.cardIds = [...skillCards];
    targeting.selectedTargets = [];
    targeting.candidates = targetCandidates(targeting, targeting.aim).map((seat) => seat.seat);
  }
  renderMatch();
}

function validSkillSelection() {
  if (!selectedSkill) return false;
  const min = selectedSkill.max ? selectedSkill.min : selectedSkill.cards;
  const max = selectedSkill.max || selectedSkill.cards;
  if (skillCards.size < min || skillCards.size > max) return false;
  if (!selectedSkill.targets) return true;
  const chosen = targeting?.selectedTargets ?? [];
  if (chosen.length < (selectedSkill.minTargets ?? selectedSkill.targets) || chosen.length > selectedSkill.targets) return false;
  if (selectedSkill.id !== "dimeng") return true;
  const first = room.seats.find((seat) => seat.seat === chosen[0]);
  const second = room.seats.find((seat) => seat.seat === chosen[1]);
  return Boolean(first && second && skillCards.size === Math.abs(first.handCount - second.handCount));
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
    button.disabled = busy || room.you.dead || (discarding && c.discardExempt) || (!discarding && !selectedSkill && !c.playable) ||
      (selectedSkill?.id === "hulao-recast" && info.type !== "weapon");
    let badge = typeShort[info.type] ?? "";
    if (discarding && c.discardExempt) badge = "洛神 · 不计入";
    if (room.responding && c.playable) badge = room.pendingKind === "dying" ? (room.pendingAimSeat === mySeat() ? "自救" : "救援") : room.pendingKind === "nullify" ? "无懈" : "应对";
    button.append(...buildCardFace(info, { suit: c.suit, rank: c.rank, badge }));
    button.title = `${info.name}：${info.text}`;
    button.setAttribute("aria-label", `${info.name} ${suitNames[c.suit] ?? ""}${rankNames[c.rank] ?? ""}`);
    const selected = discarding ? selectedCards.has(c.id) : selectedSkill && skillCards.has(c.id);
    button.classList.toggle("selected", Boolean(selected));
    if (discarding || selectedSkill) button.setAttribute("aria-pressed", String(Boolean(selected)));
    button.addEventListener("click", () => {
      if (selectedSkill) {
        toggleSkillCard(c.id);
        return;
      }
      if (!discarding) {
        if (!c.playable || busy) return;
        if (room.responding && room.pendingKind === "luanwu") {
          beginTarget({ type: "card", cardId: c.id, eligibleTargets: room.pendingTargets }, "any", "乱武·杀");
          return;
        }
        if (!room.responding && targetedCards.has(c.kind)) {
          const slashTargets = c.maxTargets ?? (c.kind === "slash" && room.tianyiWon && room.twoVTwo ? 2 : 1);
          const collateral = c.kind === "collateral";
          beginTarget({ type: "card", cardId: c.id, targetCount: collateral ? 2 : slashTargets,
            minTargets: slashTargets > 1 ? 1 : undefined, eligibleTargets: c.eligibleTargets,
            collateral }, "any", info.name);
          return;
        }
        if (room.threeVThree && !room.responding && directedCards.has(c.kind)) {
          chooseAreaDirection("play", { cardId: c.id }, info.name, tableRect(button));
          return;
        }
        action("play", { cardId: c.id }, tableRect(button));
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

function renderGracePick() {
  const box = $("grace-pick");
  const cardsBox = $("grace-cards");
  const showRevealed = room.pendingKind === "gongxin" && room.responding;
  const pool = showRevealed ? room.revealedHand ?? []
    : room.pendingKind === "grace" && room.responding ? room.gracePool ?? [] : [];
  box.hidden = pool.length === 0;
  $("grace-title").textContent = showRevealed ? "攻心：仅你可见的目标手牌" : "五谷丰登：选择一张牌";
  cardsBox.replaceChildren();
  for (const c of pool) {
    const info = cards.get(c.kind);
    const button = element(showRevealed ? "div" : "button", `hand-card ${typeClass(info)} ${info.id}`);
    if (!showRevealed) {
      button.type = "button";
      button.disabled = busy;
      button.addEventListener("click", () => action("grace", { cardId: c.id }));
    }
    button.dataset.cardId = c.id;
    button.append(...buildCardFace(info, { suit: c.suit, rank: c.rank }));
    button.title = `${info.name}：${info.text}`;
    button.setAttribute("aria-label", `${info.name} ${suitNames[c.suit] ?? ""}${rankNames[c.rank] ?? ""}`);
    cardsBox.append(button);
  }
}

function renderMatch() {
  const done = room.phase === "finished";
  document.querySelector(".hand-dock").hidden = false;
  $("choose-dock").hidden = true;
  const active = room.phase === "playing" && room.yourTurn && !room.pending && !room.you.dead;
  const responding = !done && room.responding;
  if (selectedSkill && !(room.skills ?? []).some((skill) => skill.id === selectedSkill.id && skill.choice === selectedSkill.choice)) {
    selectedSkill = null;
    skillCards.clear();
  }
  renderTopbar();
  renderSeats();
  renderEquipment();
  renderTable();

  const skillArea = $("skills");
  skillArea.replaceChildren();
  const availableSkills = !discarding && !done ? room.skills ?? [] : [];
  const represented = new Set();
  for (const skill of availableSkills) {
    represented.add(skill.id);
    const activeSkill = selectedSkill?.id === skill.id && selectedSkill?.choice === skill.choice;
    const countHint = skill.max ? `（选 ${skill.min}-${skill.max} 张）` : skill.cards ? `（选 ${skill.cards} 张）` : "";
    const button = element("button", `skill-btn${activeSkill ? " active" : ""}`, `${skill.name}${countHint}`);
    button.type = "button";
    button.disabled = busy;
    button.title = skill.text;
    button.setAttribute("aria-pressed", String(activeSkill));
    button.addEventListener("click", () => {
      if (busy) return;
      if (activeSkill) {
        selectedSkill = null;
        targeting = null;
        skillCards.clear();
        renderMatch();
        return;
      }
      button.animate([
        { transform: "scale(1)" },
        { transform: "scale(1.08)" },
        { transform: "scale(1)" }
      ], { duration: 220, easing: "ease-out" });
      if (!skill.cards && !skill.max && !skill.targets) {
        sendSkill(skill, []);
        return;
      }
      selectedSkill = skill;
      skillCards.clear();
      if (skill.targets) sendSkill(skill, []);
      else renderMatch();
    });
    skillArea.append(button);
  }
  const selfRole = roles.get(room.you.role);
  for (const skill of selfRole?.skills ?? []) {
    if (represented.has(skill.id)) continue;
    const button = element("button", "skill-btn unavailable", skill.name);
    button.type = "button";
    button.disabled = true;
    button.title = `${skill.text}（当前不可发动）`;
    skillArea.append(button);
  }

  const cardSelection = targeting?.type === "card" && targeting.targetCount > 1;
  $("confirm-skill").hidden = !selectedSkill && !cardSelection;
  $("confirm-skill").disabled = busy || (cardSelection
    ? targeting.selectedTargets.length < (targeting.minTargets ?? targeting.targetCount)
    : !validSkillSelection());
  $("normal-draw").hidden = !room.canDraw || discarding || Boolean(selectedSkill);
  $("normal-draw").disabled = busy;
  $("end-turn").hidden = !active || room.canDraw || discarding || Boolean(selectedSkill) || Boolean(targeting);
  $("end-turn").disabled = busy;
  $("accept-hit").hidden = !responding || ["yijue", "liyu-duel", "quhu-damage", "benghuai", "jushou-pick", "area-pick"].includes(room.pendingKind);
  $("accept-hit").disabled = busy;
  const acceptLabels = {
    guhuo: "不质疑", nullify: "不出无懈", dying: room.pendingAimSeat === mySeat() ? "放弃自救" : "不救",
    grace: "自动选择", double_sword: "让对方摸牌", tiaoxin: "让对手弃牌", luanwu: "失去 1 点体力",
    collateral: "交出武器", fenwei: "不发动奋威", "yijue-heal": "不令其回复", fanjian: "失去 1 点体力",
    "liyu-take": "不发动利驭", qingjian: "不发动清俭", gongxin: "结束查看", fangzhu: "不发动放逐", jieming: "不发动节命",
    "shensu-judge": "进入判定阶段", "shensu-play": "进入出牌阶段", "shensu-discard": "进入弃牌阶段",
    "qiaobian-judge": "进入判定阶段", "qiaobian-play": "进入出牌阶段", "qiaobian-discard": "进入弃牌阶段", "qiaobian-move": "不移动",
    "jushou-offer": "不发动据守"
  };
  $("accept-hit").textContent = acceptLabels[room.pendingKind] ?? "承受伤害";
  $("question").hidden = !room.canQuestion;
  $("question").disabled = busy;
  $("cancel-discard").hidden = !discarding;
  $("cancel-discard").disabled = busy;
  $("confirm-discard").hidden = !discarding;
  $("confirm-discard").disabled = busy || selectedCards.size !== room.hand.length - room.handLimit;
  $("cancel-target").hidden = !targeting && !selectedSkill;
  $("cancel-target").disabled = busy;
  $("surrender").hidden = done || (Boolean(room.hulao) && mySeat() !== 0);
  $("surrender").disabled = busy || Boolean(room.debugPausedAt) || (room.you.dead && !room.hulao);
  $("end-game").hidden = done || (Boolean(room.threeVThree || room.hulao) && !room.isHost);
  $("end-game").disabled = busy;
  $("toggle-log").hidden = false;
  $("toggle-log").disabled = false;
  updateTargetHint();
  $("target-hint").hidden = !targeting;
  $("hand").classList.toggle("locked", done || (Boolean(room.debugPausedAt) && !active && !responding) || Boolean(room.you.dead));
  renderHand();
  renderGracePick();
  renderLogPanel();
  renderResult(done);
}

function setLogOpen(open) {
  $("log-panel").hidden = !open;
  $("toggle-log").setAttribute("aria-expanded", String(open));
  if (open) $("battle-log").scrollTop = 0;
}

function renderLogPanel() {
  $("battle-log").replaceChildren(...(room.log ?? []).slice().reverse().map((line) => element("li", "", line)));
}

function renderResult(done) {
  $("result").hidden = !done;
  if (!done) return;
  const card = $("result").querySelector(".result-card");
  const team = room.twoVTwo || room.threeVThree || room.hulao;
  const draw = room.threeVThree?.timedOut && !room.winner;
  const debugEnded = room.debugEnded;
  card.classList.toggle("defeat", !debugEnded && !room.won && !draw);
  $("result-kicker").textContent = debugEnded ? "调试模式" : room.hulao ? (room.won ? "虎牢关攻克" : "虎牢关失利")
    : draw ? "对局平分" : team ? (room.won ? "队伍获胜" : "队伍落败") : room.won ? "对局胜利" : "对局结束";
  $("result-title").textContent = debugEnded ? "已结束" : draw ? "平" : room.won ? "胜" : "败";
  let note = "";
  if (debugEnded) note = "房主已结束对局，可以在原房间再战。";
  else if (room.hulao) {
    if (room.hulao.supplyEnded) note = "第二次洗牌后的回合已结束，联军补给耗尽。";
    else if (room.surrendered) note = "联军已认输。";
    else note = room.won ? "联军在决战阶段击败了吕布。" : "三名联军全部阵亡。";
  } else if (room.surrendered) note = room.won ? "对方认输。" : "已认输。";
  else if (room.threeVThree?.timedOut) note = draw ? "双方存活人数和损失体力相同。" : `限时裁定，${room.winner}获胜。`;
  else if (room.threeVThree) note = room.won ? "敌方武将全部阵亡。" : "我方武将全部阵亡。";
  else if (room.twoVTwo) note = room.won ? "敌方武将全部阵亡。" : "我方武将全部阵亡。";
  else note = room.won ? "对手体力归零。" : "你的体力归零。";
  $("result-note").textContent = note;
  $("leave-result").disabled = busy;
  $("rematch").hidden = Boolean(room.closed);
  $("rematch").disabled = busy || room.you.rematch;
  let rematchStatus = "";
  if (room.closed) rematchStatus = "其他玩家已返回大厅。";
  else if (room.you.rematch) rematchStatus = room.threeVThree ? "已发起再战，等待其他玩家确认。" : room.twoVTwo || room.hulao ? "已发起再战，等待队友确认。" : "已发起再战，等待对手确认。";
  else if ((room.threeVThree || room.hulao) && room.seats.some((seat) => seat.rematch && !seat.isYou)) rematchStatus = "有玩家邀请你再战一局。";
  else if (room.twoVTwo && (room.seats ?? []).some((seat) => seat.rematch && !seat.isYou)) rematchStatus = "队友邀请你再战一局。";
  else if (room.rival?.rematch) rematchStatus = "对手邀请你再战一局。";
  $("rematch-status").textContent = rematchStatus;
  $("rematch-status").hidden = !rematchStatus;
}

function sendSkill(skill, cardIds) {
  if (skill.aim) {
    beginTarget({ type: "skill", skill: skill.id, choice: skill.choice, cardIds, targetCount: skill.targets ?? 1, minTargets: skill.minTargets, eligibleTargets: skill.eligibleTargets }, skill.aim, skill.name);
    return;
  }
  const fields = { skill: skill.id, choice: skill.choice, cardIds };
  if (room.threeVThree && skill.id === "luanji") {
    chooseAreaDirection("skill", fields, skill.name);
    return;
  }
  action("skill", fields);
}

function chooseAreaDirection(type, fields, name, origin) {
  const dialog = $("direction-dialog");
  areaMove = { type, fields, origin };
  $("direction-heading").textContent = `${name} · 选择结算方向`;
  dialog.returnValue = "cancel";
  dialog.showModal();
}

/* ---------------- 后台管理 ---------------- */

const adminPackOrder = ["standard", "jie", "sp", "wind", "woods", "fire", "mountain", "yijiang"];

async function adminRequest(path, method, body) {
  const options = { method, cache: "no-store", signal: AbortSignal.timeout(7000) };
  if (body !== undefined) {
    options.headers = { "Content-Type": "application/json" };
    options.body = JSON.stringify(body);
  }
  let response;
  try {
    response = await fetch(path, options);
  } catch {
    throw new Error("无法连接服务器，请稍后重试。");
  }
  if (response.status === 204) return undefined;
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error ?? `请求失败（${response.status}）`);
  return data;
}

async function adminRun(task, success) {
  if (busy) return;
  busy = true;
  mutation++;
  notify("");
  render();
  try {
    await task();
    if (success) notify(success);
  } catch (error) {
    notify(error.message);
  } finally {
    busy = false;
    render();
  }
}

async function loadAdminUsers() {
  try {
    const data = await adminRequest("/api/admin/users", "GET");
    adminUsers = data?.users ?? [];
  } catch (error) {
    adminUsers = [];
    notify(error.message);
  }
  if (adminOpen) render();
}

async function loadAdminHeroes() {
  if (adminHeroesLoading || busy) return;
  adminHeroesLoading = true;
  adminDisabledHeroes = null;
  render();
  try {
    const data = await adminRequest("/api/admin/heroes", "GET");
    adminDisabledHeroes = new Set(data.disabledHeroes);
  } catch (error) {
    notify(error.message);
  } finally {
    adminHeroesLoading = false;
    if (adminOpen) render();
  }
}

function adminResetPassword(id, password) {
  void adminRun(async () => {
    await adminRequest(`/api/admin/users/${id}/password`, "POST", { password });
    adminPending = null;
    await loadAdminUsers();
  }, "密码已重置，该用户需要重新登录。");
}

function adminDeleteUser(id) {
  void adminRun(async () => {
    await adminRequest(`/api/admin/users/${id}`, "DELETE");
    adminPending = null;
    await loadAdminUsers();
  }, "用户已删除。");
}

function renderAdminHeroes() {
  const box = $("admin-hero-list");
  $("admin-hero-status").textContent = adminHeroesLoading ? "正在读取启停状态…"
    : adminDisabledHeroes ? "" : "未读取到启停状态，可点击「武将与技能」重试。";
  const updateButtons = () => {
    for (const button of box.querySelectorAll(".admin-hero-toggle")) {
      const id = button.dataset.roleId;
      const role = roles.get(id);
      const disabled = adminDisabledHeroes?.has(id);
      button.disabled = busy || !adminDisabledHeroes;
      button.textContent = disabled ? "启用" : "停用";
      button.setAttribute("aria-label", button.textContent + role.name);
      button.previousElementSibling.textContent = disabled === undefined ? "状态未知" : disabled ? "已停用" : "已启用";
      button.closest(".admin-hero").classList.toggle("hero-disabled", Boolean(disabled));
    }
  };
  if (box.childElementCount) {
    updateButtons();
    return;
  }
  const groups = new Map();
  for (const role of roles.values()) {
    if (!groups.has(role.pack)) groups.set(role.pack, []);
    groups.get(role.pack).push(role);
  }
  const rank = (pack) => {
    const index = adminPackOrder.indexOf(pack);
    return index < 0 ? adminPackOrder.length : index;
  };
  for (const pack of [...groups.keys()].sort((a, b) => rank(a) - rank(b))) {
    const list = groups.get(pack);
    const section = element("section", "admin-pack");
    section.append(element("h2", "", `${packNames[pack] ?? pack}（${list.length} 名）`));
    const grid = element("div", "admin-hero-grid");
    for (const role of list) {
      const card = element("article", "admin-hero");
      const details = element("div", "admin-hero-details");
      details.append(
        element("h3", "", role.name),
        element("p", "admin-meta", `${kingdomNames[role.kingdom] ?? role.kingdom} · ${role.hp} 点体力 · ${role.gender === "female" ? "女" : "男"}`)
      );
      const skills = element("dl", "admin-skills");
      for (const skill of role.skills) {
        skills.append(element("dt", "", skill.name), element("dd", "", skill.text));
      }
      const actions = element("div", "admin-hero-actions");
      const toggle = element("button", "pill admin-hero-toggle", "停用");
      toggle.type = "button";
      toggle.dataset.roleId = role.id;
      toggle.addEventListener("click", () => {
        if (!adminDisabledHeroes) return;
        const enabled = adminDisabledHeroes.has(role.id);
        void adminRun(async () => {
          const data = await adminRequest(`/api/admin/heroes/${encodeURIComponent(role.id)}`, "POST", { enabled });
          adminDisabledHeroes = new Set(data.disabledHeroes);
        }, `已${enabled ? "启用" : "停用"}${role.name}`);
      });
      actions.append(element("span", "admin-meta"), toggle);
      details.append(actions, skills);
      card.append(heroPortrait(role), details);
      grid.append(card);
    }
    section.append(grid);
    box.append(section);
  }
  updateButtons();
}

function renderAdminUsers() {
  const key = JSON.stringify([adminUsers, adminPending, busy]);
  if (key === adminUsersKey) return;
  adminUsersKey = key;
  const box = $("admin-user-list");
  box.replaceChildren();
  if (!adminUsers.length) {
    box.append(element("p", "admin-note", "还没有注册用户。"));
    return;
  }
  const button = (classes, label, handler) => {
    const node = element("button", classes, label);
    node.type = "button";
    node.disabled = busy;
    node.addEventListener("click", handler);
    return node;
  };
  for (const user of adminUsers) {
    const row = element("div", "admin-user");
    const info = element("div", "admin-user-info");
    info.append(
      element("strong", "", user.name),
      element("span", "admin-meta", `#${user.id} · ${user.roomCode ? `房间 ${user.roomCode}` : "不在房间"} · ${user.sessions} 个有效会话${user.isSelf ? " · 当前账号" : ""}`)
    );
    const actions = element("div", "admin-user-actions");
    const pending = adminPending?.id === user.id ? adminPending : null;
    if (pending?.mode === "password") {
      const input = element("input", "admin-input");
      input.type = "password";
      input.autocomplete = "new-password";
      input.placeholder = "新密码（8–64 位）";
      input.setAttribute("aria-label", `为 ${user.name} 设置新密码`);
      actions.append(
        input,
        button("pill-gold", "保存", () => adminResetPassword(user.id, input.value)),
        button("pill", "取消", () => { adminPending = null; render(); })
      );
    } else if (pending?.mode === "delete") {
      actions.append(
        element("span", "admin-meta", user.roomCode ? "账号与所在房间都会被删除" : "账号及其数据会被删除"),
        button("pill-danger", "确认删除", () => adminDeleteUser(user.id)),
        button("pill", "取消", () => { adminPending = null; render(); })
      );
    } else {
      actions.append(button("pill", "重置密码", () => { adminPending = { id: user.id, mode: "password" }; render(); }));
      if (!user.isSelf) {
        actions.append(button("pill-danger", "删除", () => { adminPending = { id: user.id, mode: "delete" }; render(); }));
      }
    }
    row.append(info, actions);
    box.append(row);
  }
}

function renderAdmin() {
  hideHeroTip();
  const heroes = adminTab === "heroes";
  $("admin-tab-heroes").setAttribute("aria-selected", String(heroes));
  $("admin-tab-users").setAttribute("aria-selected", String(!heroes));
  $("admin-heroes").hidden = !heroes;
  $("admin-users").hidden = heroes;
  if (heroes) renderAdminHeroes();
  else renderAdminUsers();
}

function renderTableViewport() {
  const root = document.documentElement;
  const onTable = !$("match").hidden;
  const canTurn = onTable && phonePortrait.matches;
  const turned = canTurn && landscapeRequested;
  const compact = onTable && (shortLandscape.matches || turned);
  if (compact && !root.classList.contains("table-landscape")) setLogOpen(false);
  root.classList.toggle("table-mobile", canTurn || compact);
  root.classList.toggle("table-landscape", compact);
  root.classList.toggle("table-rotated", turned);
  $("landscape-toggle").hidden = !canTurn;
  $("landscape-toggle").textContent = turned ? "退出横屏" : "横屏对战";
}

function render() {
  if (!room || room.phase === "waiting" || room.phase === "choosing") hpCache.clear();
  if (!profile) {
    settingsOpen = false;
    debugOnCreate = false;
    adminOpen = false;
  }
  const overlay = settingsOpen || adminOpen;
  const waiting = Boolean(room && room.phase === "waiting");
  const choosing = Boolean(room && room.phase === "choosing");
  const preGame = waiting;
  $("entry").hidden = Boolean(room) || overlay;
  $("auth").hidden = Boolean(profile);
  $("lobby").hidden = !profile;
  $("pre-game").hidden = !preGame || overlay;
  $("match").hidden = !room || preGame || overlay;
  renderTableViewport();
  $("settings").hidden = !settingsOpen;
  $("admin").hidden = !adminOpen;
  $("open-settings").hidden = !profile || overlay;
  $("open-admin").hidden = !profile?.isAdmin || overlay;
  $("account-name").hidden = !profile;
  $("account-name").textContent = profile?.name ?? "";
  $("logout").hidden = !profile;
  $("logout").disabled = busy;
  $("submit-auth").disabled = !loaded || busy;
  for (const id of ["create-solo", "create-room", "create-team", "create-three", "create-hulao"]) $(id).disabled = busy;
  $("join-form").querySelector("button").disabled = busy;
  for (const tab of $("auth-mode").children) tab.disabled = !loaded || busy;
  renderTopbar();
  if (settingsOpen) {
    hideHeroTip();
    renderSettings();
  } else if (adminOpen) {
    renderAdmin();
  } else if (preGame) renderPreGame();
  else if (choosing) {
    $("arena").classList.toggle("duel", !room.twoVTwo && !room.threeVThree && !room.hulao);
    $("arena").classList.toggle("three-v-three", Boolean(room.threeVThree));
    $("arena").classList.toggle("two-v-two", Boolean(room.twoVTwo));
    $("arena").classList.toggle("hulao", Boolean(room.hulao));
    $("arena").classList.toggle("hulao-finale", false);
    renderChoosing();
  }
  else if (room) {
    $("arena").classList.toggle("duel", !room.twoVTwo && !room.threeVThree && !room.hulao);
    $("arena").classList.toggle("three-v-three", Boolean(room.threeVThree));
    $("arena").classList.toggle("two-v-two", Boolean(room.twoVTwo));
    $("arena").classList.toggle("hulao", Boolean(room.hulao));
    $("arena").classList.toggle("hulao-finale", room.hulao?.stage === 2);
    renderMatch();
  } else {
    hideHeroTip();
  }
  if (targeting && (!room || room.phase !== "playing")) targeting = null;
  renderDebugControls();
  renderDebugDeal();
  renderDebugHero();
}

/* ---------------- 交互 ---------------- */

function renderSettings() {
  for (const tab of document.querySelectorAll("#settings .settings-tabs [role=tab]")) {
    const active = tab.dataset.tab === settingsTab;
    tab.setAttribute("aria-selected", String(active));
    tab.tabIndex = active ? 0 : -1;
  }
  for (const panel of document.querySelectorAll("#settings .settings-panel")) {
    panel.hidden = panel.dataset.tab !== settingsTab;
  }

  const sfxToggle = $("sfx-enabled");
  const sfxSlider = $("sfx-volume");
  sfxToggle.checked = sfxPrefs.enabled;
  sfxSlider.value = String(Math.round(sfxPrefs.volume * 100));
  sfxSlider.disabled = !sfxPrefs.enabled;
  const sfxLabel = `${sfxSlider.value}%`;
  $("sfx-volume-value").value = sfxLabel;
  sfxSlider.setAttribute("aria-valuetext", sfxLabel);
  sfxSlider.style.setProperty("--range-fill", `${sfxSlider.value}%`);

  const slider = $("ai-delay");
  const delay = slider.valueAsNumber;
  const label = `${(delay / 1000).toFixed(1)} 秒 / 步`;
  $("ai-delay-value").value = label;
  slider.setAttribute("aria-valuetext", label);
  slider.style.setProperty("--range-fill", `${100 * (delay - Number(slider.min)) / (Number(slider.max) - Number(slider.min))}%`);
  slider.disabled = busy;
  $("ai-difficulty").disabled = busy;
  const difficulty = Number($("settings-form").elements.aiDifficulty.value);
  $("save-settings").disabled = busy || (delay === profile.aiDelayMs && difficulty === (profile.aiDifficulty ?? 1));

  const debugEnabled = room ? Boolean(room.debugEnabled) : debugOnCreate;
  $("toggle-debug").textContent = debugEnabled ? "关闭调试模式" : "打开调试模式";
  $("toggle-debug").disabled = busy || Boolean(room && (!room.isHost || room.closed));
  let status = debugEnabled ? "调试按钮显示在顶栏。" : "开启后可从顶栏操作调试。";
  if (!room) status = debugEnabled ? "下次建房时自动开启。" : "开启后对下一次建房生效。";
  else if (room.closed) status = "房间已关闭。";
  else if (!room.isHost) status = debugEnabled ? "本房间已开启调试，由房主操作。" : "房主可以开启调试模式。";
  $("debug-status").textContent = status;
}

function renderDebugControls() {
  const playing = room?.phase === "playing";
  const visible = !$("match").hidden && room?.isHost && room.debugEnabled && !room.closed
    && (playing || room.phase === "choosing");
  $("debug-actions").hidden = !visible;
  if (!visible) return;
  const paused = Boolean(room.debugPausedAt);
  const ownTools = paused && !room.you.dead;
  $("debug-pause").hidden = !playing;
  $("debug-pause").textContent = paused ? "继续对局" : "暂停对局";
  $("open-debug-deal").hidden = !playing;
  $("debug-turn").hidden = !ownTools || room.pending || room.yourTurn;
  $("debug-step-response").hidden = !room.debugCanStep;
  $("open-debug-hero").hidden = !ownTools;
  for (const id of ["debug-pause", "debug-turn", "debug-step-response", "open-debug-deal", "debug-end"]) {
    $(id).disabled = busy;
  }
  $("open-debug-hero").disabled = busy || room.pending;
  $("open-debug-hero").title = room.pending ? "完成当前响应后可换将" : "";
}

function renderDebugDeal() {
  const dialog = $("debug-deal-dialog");
  if (!dialog.open) return;
  if ($("match").hidden || !room?.isHost || !room.debugEnabled || room.phase !== "playing" || room.closed) {
    dialog.close();
    return;
  }

  const seats = (room.seats ?? []).filter((seat) => !seat.dead);
  const target = $("debug-deal-target");
  const previousTarget = target.value;
  target.replaceChildren(...seats.map((seat) => {
    const general = roles.get(seat.role);
    const option = element("option", "", `${seat.isYou ? "自己" : seat.name}${general ? ` · ${general.name}` : ""}`);
    option.value = seat.seat;
    return option;
  }));
  target.value = seats.some((seat) => String(seat.seat) === previousTarget)
    ? previousTarget : String(seats.find((seat) => seat.isYou)?.seat ?? seats[0]?.seat ?? "");
  target.disabled = busy;

  const deck = room.debugCards ?? [];
  const available = new Set(deck.map((card) => card.id));
  for (const id of debugSelectedCards) {
    if (!available.has(id)) debugSelectedCards.delete(id);
  }
  const filter = $("debug-deal-filter");
  const query = filter.value.trim().toLowerCase().split(/\s+/);
  const list = $("debug-card-list");
  const focused = document.activeElement?.dataset.debugCard;
  const scroll = list.scrollTop;
  const suitLabels = { spade: "黑桃", heart: "红桃", club: "梅花", diamond: "方块" };
  list.replaceChildren();
  for (const card of deck) {
    const name = cards.get(card.kind)?.name ?? card.kind;
    const rank = rankNames[card.rank] ?? "";
    const face = `${name} ${suitNames[card.suit] ?? ""}${rank}`;
    const keywords = `${face} ${suitLabels[card.suit] ?? ""}${rank}`.toLowerCase();
    if (!query.every((word) => keywords.includes(word))) continue;
    const label = element("label", "");
    const checkbox = element("input", "");
    checkbox.type = "checkbox";
    checkbox.dataset.debugCard = card.id;
    checkbox.checked = debugSelectedCards.has(card.id);
    checkbox.disabled = busy;
    label.append(checkbox, document.createTextNode(face));
    list.append(label);
  }
  if (!list.children.length) list.append(element("p", "settings-hint", deck.length ? "没有符合筛选条件的牌。" : "牌堆暂无可发的牌。"));
  list.scrollTop = scroll;
  if (focused) list.querySelector(`[data-debug-card="${focused}"]`)?.focus({ preventScroll: true });
  filter.disabled = busy;
  $("debug-deal-count").textContent = `已选 ${debugSelectedCards.size} 张`;
  $("debug-deal-submit").disabled = busy || !target.value || !debugSelectedCards.size;
}

function renderDebugHero() {
  const dialog = $("debug-hero-dialog");
  if (!dialog.open) return;
  if ($("match").hidden || !room?.isHost || !room.debugEnabled || room.phase !== "playing" ||
      !room.debugPausedAt || room.pending || room.closed || room.you.dead) {
    dialog.close();
    return;
  }
  const filter = $("debug-hero-filter");
  const choice = $("debug-hero-choice");
  const selected = choice.value;
  const query = filter.value.trim().toLowerCase();
  choice.replaceChildren();
  for (const id of debugHeroIDs ?? []) {
    const role = roles.get(id);
    if (!role || role.id === room.you.role) continue;
    const pack = packNames[role.pack] ?? role.pack;
    if (!`${role.name} ${pack} ${role.id}`.toLowerCase().includes(query)) continue;
    const option = element("option", "", `${role.name} · ${pack} · ${role.hp} 体力`);
    option.value = id;
    choice.append(option);
  }
  choice.value = selected;
  filter.disabled = busy;
  choice.disabled = busy || !choice.options.length;
  $("debug-hero-submit").disabled = busy || !choice.value;
  $("debug-hero-status").textContent = debugHeroError || (debugHeroIDs === null ? "正在读取已启用武将…"
    : choice.options.length ? "" : "没有符合条件的武将。");
}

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
$("open-settings").addEventListener("click", () => {
  settingsReturnY = window.scrollY;
  settingsOpen = true;
  $("ai-delay").value = profile.aiDelayMs;
  $("settings-form").elements.aiDifficulty.value = String(profile.aiDifficulty ?? 1);
  $("settings-status").textContent = "";
  render();
  $("settings-heading").focus();
});
$("back-settings").addEventListener("click", () => {
  settingsOpen = false;
  render();
  $("open-settings").focus({ preventScroll: true });
  window.scrollTo(0, settingsReturnY);
});
for (const tab of document.querySelectorAll("#settings .settings-tabs [role=tab]")) {
  tab.addEventListener("click", () => {
    settingsTab = tab.dataset.tab;
    renderSettings();
  });
}
$("sfx-enabled").addEventListener("change", (event) => {
  sfxPrefs.enabled = event.currentTarget.checked;
  saveSfxPrefs();
  if (sfxPrefs.enabled) playSfx("jink");
  renderSettings();
});
$("sfx-volume").addEventListener("input", (event) => {
  sfxPrefs.volume = Number(event.currentTarget.value) / 100;
  saveSfxPrefs();
  renderSettings();
});
$("sfx-preview").addEventListener("click", () => {
  for (const [kind, delay] of [["slash", 0], ["jink", 900], ["peach", 1800], ["duel", 2700]]) {
    setTimeout(() => playSfx(kind), delay);
  }
});
$("toggle-debug").addEventListener("click", () => {
  if (room) action(room.debugEnabled ? "debug-disable" : "debug-enable");
  else {
    debugOnCreate = !debugOnCreate;
    renderSettings();
  }
});
$("debug-pause").addEventListener("click", () => action(room.debugPausedAt ? "debug-resume" : "debug-pause"));
$("debug-turn").addEventListener("click", () => action("debug-turn"));
$("debug-step-response").addEventListener("click", () => action("debug-step-response"));
$("open-debug-deal").addEventListener("click", () => {
  debugSelectedCards.clear();
  $("debug-deal-filter").value = "";
  $("debug-deal-target").value = "";
  $("debug-deal-dialog").showModal();
  renderDebugDeal();
});
$("debug-deal-filter").addEventListener("input", () => {
  $("debug-card-list").scrollTop = 0;
  renderDebugDeal();
});
$("debug-card-list").addEventListener("change", (event) => {
  const checkbox = event.target;
  if (!(checkbox instanceof HTMLInputElement)) return;
  const id = Number(checkbox.dataset.debugCard);
  if (checkbox.checked) debugSelectedCards.add(id);
  else debugSelectedCards.delete(id);
  renderDebugDeal();
});
$("debug-deal-form").addEventListener("submit", (event) => {
  event.preventDefault();
  if (busy || $("debug-deal-submit").disabled) return;
  const target = Number($("debug-deal-target").value);
  $("debug-deal-dialog").close();
  action("debug-deal", { target, cardIds: [...debugSelectedCards] });
});
$("open-debug-hero").addEventListener("click", async () => {
  const dialog = $("debug-hero-dialog");
  const requestID = ++debugHeroRequest;
  debugHeroIDs = null;
  debugHeroError = "";
  $("debug-hero-filter").value = "";
  $("debug-hero-choice").replaceChildren();
  dialog.showModal();
  renderDebugHero();
  try {
    const data = await request(`${roomsPath}/debug/heroes`);
    if (requestID === debugHeroRequest && dialog.open) debugHeroIDs = data.heroes;
  } catch (error) {
    if (requestID === debugHeroRequest && dialog.open) debugHeroError = error.message;
  }
  renderDebugHero();
});
$("debug-hero-filter").addEventListener("input", renderDebugHero);
$("debug-hero-choice").addEventListener("change", () => {
  $("debug-hero-submit").disabled = busy || !$("debug-hero-choice").value;
});
$("debug-hero-form").addEventListener("submit", (event) => {
  event.preventDefault();
  if (busy || $("debug-hero-submit").disabled) return;
  const role = $("debug-hero-choice").value;
  $("debug-hero-dialog").close();
  action("debug-change-hero", { role });
});
$("ai-delay").addEventListener("input", () => {
  $("settings-status").textContent = "";
  renderSettings();
});
$("ai-difficulty").addEventListener("change", () => {
  $("settings-status").textContent = "";
  renderSettings();
});
$("settings-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const aiDelayMs = $("ai-delay").valueAsNumber;
  const aiDifficulty = Number(event.currentTarget.elements.aiDifficulty.value);
  const changes = {};
  if (aiDelayMs !== profile.aiDelayMs) changes.aiDelayMs = aiDelayMs;
  if (aiDifficulty !== (profile.aiDifficulty ?? 1)) changes.aiDifficulty = aiDifficulty;
  if (Object.keys(changes).length === 0) return;
  void submit("/api/settings", changes, (data) => {
    profile = data.user;
    $("ai-delay").value = profile.aiDelayMs;
    $("settings-form").elements.aiDifficulty.value = String(profile.aiDifficulty);
    $("settings-status").textContent = "已保存";
  });
});
$("open-admin").addEventListener("click", () => {
  adminReturnY = window.scrollY;
  adminOpen = true;
  adminTab = "heroes";
  adminPending = null;
  $("admin-hero-list").replaceChildren();
  render();
  $("admin-heading").focus();
  void loadAdminHeroes();
});
$("back-admin").addEventListener("click", () => {
  adminOpen = false;
  adminPending = null;
  render();
  $("open-admin").focus({ preventScroll: true });
  window.scrollTo(0, adminReturnY);
});
$("admin-tab-heroes").addEventListener("click", () => {
  adminTab = "heroes";
  adminPending = null;
  render();
  void loadAdminHeroes();
});
$("admin-tab-users").addEventListener("click", () => {
  adminTab = "users";
  adminPending = null;
  render();
  void loadAdminUsers();
});
for (const [id, mode] of Object.entries({ "create-solo": "solo", "create-room": "friend", "create-team": "team", "create-three": "3v3", "create-hulao": "hulao" })) {
  $(id).addEventListener("click", () => void submit(roomsPath, { mode, debugEnabled: debugOnCreate }, (data) => {
    debugOnCreate = false;
    setRoom(data.room);
  }));
}
$("join-form").addEventListener("submit", (event) => {
  event.preventDefault();
  void submit(`${roomsPath}/join`, { code: $("join-code").value }, (data) => setRoom(data.room));
});
shortLandscape.addEventListener("change", renderTableViewport);
phonePortrait.addEventListener("change", renderTableViewport);
$("landscape-toggle").addEventListener("click", () => {
  landscapeRequested = !landscapeRequested;
  hideHeroTip();
  renderTableViewport();
});
$("hand").addEventListener("touchstart", (event) => {
  rotatedHandTouch = null;
  const hand = event.currentTarget;
  if (!document.documentElement.classList.contains("table-rotated") ||
      event.touches.length !== 1 || hand.scrollWidth <= hand.clientWidth) return;
  const touch = event.touches[0];
  rotatedHandTouch = { x: touch.clientX, y: touch.clientY, left: hand.scrollLeft };
}, { passive: true });
$("hand").addEventListener("touchmove", (event) => {
  if (!rotatedHandTouch || event.touches.length !== 1 || !event.cancelable) return;
  const touch = event.touches[0];
  // 页内横屏时，沿屏幕纵轴的手势对应牌桌上的横向滑动。
  const dx = rotatedHandTouch.y - touch.clientY;
  if (Math.abs(dx) < 6 || Math.abs(dx) <= Math.abs(touch.clientX - rotatedHandTouch.x)) return;
  event.preventDefault();
  event.currentTarget.scrollLeft = rotatedHandTouch.left + dx;
}, { passive: false });
$("copy-code").addEventListener("click", () => void copyInvite(room.code, "已复制房间号。"));
$("copy-link").addEventListener("click", () => {
  const url = new URL("/", location.origin);
  url.searchParams.set("room", room.code);
  void copyInvite(url.href, "已复制邀请链接。");
});
$("lock-role").addEventListener("click", () => action("choose", { role: selectedRole }));
$("start-three").addEventListener("click", () => action("start-3v3"));
$("confirm-skill").addEventListener("click", () => {
  if (targeting?.type === "card" && targeting.targetCount > 1 && targeting.selectedTargets.length >= (targeting.minTargets ?? targeting.targetCount)) {
    fireTarget({ ...targeting, targets: [...targeting.selectedTargets] });
    return;
  }
  if (!selectedSkill || !validSkillSelection()) return;
  if (selectedSkill.targets) {
    if (targeting) fireTarget({ ...targeting, targets: [...targeting.selectedTargets] });
    return;
  }
  sendSkill(selectedSkill, [...skillCards]);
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
$("toggle-log").addEventListener("click", () => setLogOpen($("log-panel").hidden));
$("close-log").addEventListener("click", () => {
  setLogOpen(false);
  $("toggle-log").focus();
});
$("surrender").addEventListener("click", () => {
  $("surrender-copy").textContent = room?.twoVTwo || room?.threeVThree || room?.hulao
    ? "认输会让整支队伍告负。只需暂时离开时，可以关闭页面，回来后仍可继续。"
    : "对手将赢得这局。只需暂时离开时，可以关闭页面，回来后仍可继续。";
  $("surrender-dialog").returnValue = "cancel";
  $("surrender-dialog").showModal();
});
$("surrender-dialog").addEventListener("click", (event) => {
  if (event.target instanceof HTMLButtonElement && event.target.value === "surrender") action("surrender");
});
for (const id of ["end-game", "debug-end"]) {
  $(id).addEventListener("click", () => {
    const debug = id === "debug-end";
    $("end-game-copy").textContent = debug ? "结束本局并保留房间，可以再战。" : "牌局会直接解散，不判定胜负，所有人回到大厅。";
    $("confirm-end-game").value = id;
    $("end-game-dialog").returnValue = "cancel";
    $("end-game-dialog").showModal();
  });
}
$("end-game-dialog").addEventListener("close", (event) => {
  const type = event.currentTarget.returnValue;
  if (type === "end-game" || type === "debug-end") action(type);
});
$("direction-dialog").addEventListener("close", (event) => {
  const move = areaMove;
  areaMove = null;
  const direction = event.target.returnValue;
  if (move && (direction === "clockwise" || direction === "counterclockwise")) {
    action(move.type, { ...move.fields, direction }, move.origin);
  }
});
$("seats").addEventListener("click", (event) => {
  if (!targeting) return;
  const node = event.target.closest(".seat");
  if (!node) return;
  const seat = Number(node.dataset.seat);
  if (!targeting.candidates.includes(seat) && !targeting.selectedTargets?.includes(seat)) return;
  selectTarget(seat);
});
$("your-seat").addEventListener("click", (event) => {
  if (!targeting) return;
  const node = event.target.closest(".seat");
  if (!node) return;
  const seat = Number(node.dataset.seat);
  if (!targeting.candidates.includes(seat) && !targeting.selectedTargets?.includes(seat)) return;
  selectTarget(seat);
});
$("arena").addEventListener("keydown", (event) => {
  if (!targeting || (event.key !== "Enter" && event.key !== " ")) return;
  const node = event.target.closest(".seat");
  if (event.target !== node) return;
  event.preventDefault();
  const seat = Number(node.dataset.seat);
  if (!targeting.candidates.includes(seat) && !targeting.selectedTargets?.includes(seat)) return;
  selectTarget(seat);
});
$("cancel-target").addEventListener("click", cancelTargeting);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && targeting && !settingsOpen) {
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
  loaded = true;
  notify("");
  render();
  void syncRoom();
}

void start();
