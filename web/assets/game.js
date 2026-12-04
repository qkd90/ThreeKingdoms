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
let teamLineup = [];
let seatRevealTimer = 0;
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
const hpCache = new Map();
const packNames = { standard: "标准包", jie: "界限突破", sp: "SP包", wind: "风包", woods: "林包", fire: "火包", mountain: "山包", yijiang: "一将成名" };
const kingdomNames = { wei: "魏", shu: "蜀", wu: "吴", qun: "群" };
const suitNames = { spade: "♠", heart: "♥", club: "♣", diamond: "♦" };
const rankNames = ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];
const targetedCards = new Set(["slash", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage"]);
const directedCards = new Set(["savage_assault", "archery_attack", "god_salvation", "amazing_grace"]);
const teamNames = ["暖方", "冷方"];
const threeSeatNames = ["主帅", "前锋一", "前锋二"];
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

function skinURL(roleId, skin) {
  return skin ? `/assets/skins/${roleId}-${skin}.jpg` : `/assets/generals/${roleId}.jpg`;
}

function heroPortrait(role, battle = false, skin = "") {
  const portrait = element("span", `portrait kingdom-${role.kingdom}`, role.name.slice(0, 2));
  portrait.setAttribute("aria-hidden", "true");
  const image = document.createElement("img");
  image.alt = "";
  image.loading = battle ? "eager" : "lazy";
  image.decoding = "async";
  const sources = [skin && skinURL(role.id, skin), `/assets/generals/${role.id}.jpg`, `/assets/portraits/${role.id}.webp`].filter(Boolean);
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
  const choosingOnTable = Boolean(next?.threeVThree && next.phase === "choosing");
  const enteringDraft = choosingOnTable && (previous?.phase !== "choosing" || previous.code !== next.code);
  if (enteringDraft || !choosingOnTable) {
    clearTimeout(seatRevealTimer);
    seatRevealTimer = 0;
  }
  if (enteringDraft) {
    setLogOpen(false);
    seatRevealTimer = setTimeout(() => {
      seatRevealTimer = 0;
      render();
      if (!$("match").hidden && !$("three-choosing").hidden) $("three-choose-title").focus({ preventScroll: true });
      if (!$("match").hidden) $("three-choose-title").focus({ preventScroll: true });
    }, 850);
  }
  if (enteringBoard) setLogOpen(true);
  if (room?.code !== next?.code || room?.phase !== next?.phase) selectedRole = "";
  if (room?.code !== next?.code || room?.threeVThree?.stage !== next?.threeVThree?.stage) teamLineup = [];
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
  if (enteringDraft && !$("match").hidden) window.scrollTo(0, 0);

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
  void submit(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: type, ...fields }, (data) => setRoom(data.room, "", handOrigin));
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
  if (room.phase === "waiting") turn.textContent = room.threeVThree && room.seats.length === 6 ? "等待开始" : "等待入席";
  else if (room.phase === "choosing") turn.textContent = "选将中";
  else if (room.phase === "playing") turn.textContent = `第 ${room.turnNumber} 回合`;
  else turn.textContent = "对局结束";
  if (!clock.hidden) {
    const now = Date.now();
    const three = room.threeVThree;
    const overtime = now >= three.overtimeAt;
    const left = Math.max(0, Math.ceil(((overtime ? three.deadlineAt : three.overtimeAt) - now) / 1000));
    const time = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    clock.textContent = `第 ${three.round} 轮 · ${overtime ? "加时 " : ""}${time}`;
  }
}

function renderPreGame() {
  if (room.threeVThree) {
    renderThreePreparation();
    return;
  }
  $("start-three").hidden = true;
  const choosing = room.phase === "choosing";
  const team = room.twoVTwo;
  const hulao = room.hulao;
  const seats = room.seats ?? [];
  const bots = seats.filter((seat) => seat.bot && (!hulao || seat.seat !== hulaoBossSeat));
  const humans = seats.filter((seat) => !seat.bot);
  const host = mySeat() === 0;
  const locked = humans.some((seat) => seat.ready);
  const waitingOnly = room.phase === "waiting";
  $("pre-kicker").textContent = hulao ? "联军挑战" : team ? "2v2 组队" : room.solo ? "单人对弈" : "好友对战";
  $("pre-heading").textContent = hulao ? "虎牢关" : team ? "2v2 房间" : room.solo ? "单人对弈" : "双人房间";
  $("pre-status").textContent = hulao
    ? `联军 ${seats.length - 1} / 3 席已就座${choosing ? ` · ${seats.filter((seat) => seat.seat !== hulaoBossSeat && seat.ready).length} 席已锁定` : ""}`
    : choosing
    ? `${seats.length} 人就座 · ${humans.filter((seat) => seat.ready).length} 人已锁定武将`
    : team ? `${humans.length} / 2 位玩家已入席` : "当前 1 / 2 人";
  $("invite-strip").hidden = Boolean(room.solo);
  $("invite-code-text").textContent = room.code;
  $("leave-early").disabled = busy;
  const seatOneEmpty = !seats.some((seat) => seat.seat === 1);
  $("add-teammate").hidden = !(host && team && seatOneEmpty && !locked && (waitingOnly || choosing));
  $("add-ai").hidden = !(host && (hulao ? waitingOnly : team
    ? bots.filter((seat) => seat.seat >= 2).length < 2 && !locked && (waitingOnly || choosing)
    : waitingOnly && seats.length === 1));
  $("add-ai").textContent = hulao ? "电脑补齐联军" : team ? "添加两个电脑" : "添加电脑对手";
  $("remove-ai").hidden = !(host && ((hulao && bots.length > 0) || (team && bots.length > 0 && !locked) || (room.solo && choosing)));
  $("add-teammate").disabled = busy;
  $("add-ai").disabled = busy;
  $("remove-ai").disabled = busy;

  let hint = "";
  if (hulao) hint = choosing ? "联军三席锁定武将后开战，由联军一号位先行动。" : "邀请好友加入联军，或由房主安排电脑补位。";
  else if (room.solo) hint = choosing ? "选择一名候选武将，电脑会从自己的候选中自动选择。" : "请选择武将。";
  else if (team) {
    if (waitingOnly) {
      hint = seatOneEmpty
        ? "把房间号发给好友；也可点「添加电脑队友」「添加两个电脑」，直接 2v2 开战。"
        : bots.filter((seat) => seat.seat >= 2).length < 2 ? "好友已入席，添加两个电脑即可开始选将。" : "正在准备牌局…";
    } else hint = "各自选择一名候选武将，全部锁定后开局。";
  } else hint = choosing ? "各自选择一名候选武将，双方锁定后开局。" : "等待好友凭房间号加入，或添加电脑对手立即对战。";
  $("pre-hint").textContent = hint;

  renderPreSeats(team || hulao ? 4 : 2, seats);
  $("choosing-room").hidden = !choosing;
  if (choosing) {
    $("choose-status").textContent = room.you.ready
      ? "已锁定，等待其他席位。"
      : room.choices?.length ? "选择一名武将并锁定。" : "暂无可选武将，等待管理员启用更多武将。";
    renderRoleChoices();
    renderRoleControls();
  }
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
    const teamLabel = hulao ? (i === hulaoBossSeat ? "守将 · 电脑" : `联军 · ${i + 1} 号位`)
      : three && teamNames[Math.floor(i / 3)];
    const computerSlot = three || (hulao && i !== hulaoBossSeat);
    if (three) slot.classList.add(i < 3 ? "warm" : "cool");
    if (hulao && i === hulaoBossSeat) slot.classList.add("hulao-boss");
    if (!info) {
      slot.classList.add("empty");
      slot.append(element("span", "pre-seat-tag", teamLabel || labels[i]));
      if (three) slot.append(element("span", "pre-seat-role", "空席"));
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
    const owner = info.bot ? "电脑" : info.isYou ? "你" : labels[i];
    slot.append(element("span", "pre-seat-tag", teamLabel ? `${teamLabel}${info.isYou ? " · 你" : ""}` : `${i + 1} 号位 · ${owner}`));
    const role = roles.get(info.role);
    if (role) {
      slot.append(heroPortrait(role, true));
      slot.append(element("span", "pre-seat-role", role.name));
      slot.append(element("span", "pre-seat-name", info.name));
      const hp = info.maxHp || role.hp + (three && info.captain ? 1 : 0);
      slot.append(element("span", "pre-seat-tag", kingdomNames[role.kingdom] + " · " + hp + " 体力"));
    } else {
      if (!three) slot.append(element("span", "pre-seat-role", info.ready ? "已锁定" : info.bot ? "待选将" : "未选将"));
      slot.append(element("span", "pre-seat-name", info.name));
    }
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
    ? (host ? "阵营已确定。开始后，双方各自在队内随机分配主帅和前锋。" : "阵营已确定，等待房主开始。")
    : "邀请好友入席，或由房主安排电脑补位。六席齐备后由房主开始。";
  $("invite-strip").hidden = false;
  $("invite-code-text").textContent = room.code;
  $("leave-early").disabled = busy;
  $("add-teammate").hidden = true;
  $("add-ai").hidden = !host || full;
  $("add-ai").disabled = busy;
  $("add-ai").textContent = "电脑补齐空席";
  $("remove-ai").hidden = !host || !room.seats.some((seat) => seat.bot);
  $("remove-ai").disabled = busy;
  $("start-three").hidden = !host;
  $("start-three").disabled = busy || !full;
  $("choosing-room").hidden = true;
  renderPreSeats(6, room.seats);
}

function renderThreeDraft() {
  const three = room.threeVThree;
  const captain = room.seats.find((seat) => seat.isYou)?.captain;
  const team = room.yourTeam;
  const picks = $("three-picks");
  picks.replaceChildren();
  for (const [side, ids] of three.picks.entries()) {
    const group = element("div", side === 0 ? "warm" : "cool");
    group.append(element("strong", "", `${teamNames[side]} ${ids?.length ?? 0}/6${three.ready[side] ? " · 已布阵" : ""}`));
    group.append(element("p", "muted", (ids ?? []).map((id) => roles.get(id)?.name ?? id).join("、")));
    picks.append(group);
  }
  const controls = $("three-choose-controls");
  const poolScroll = controls.querySelector(".three-pool")?.scrollTop ?? 0;
  controls.replaceChildren();
  const myDecision = three.decisionSeat === mySeat();
  const decisionMaker = seatName(three.decisionSeat);
  const stages = {
    "draft-order": ["决定选将顺序", myDecision ? "选择先挑武将的一方。" : "等待暖方主帅决定哪方先选将。"],
    "draft-pick": ["公开选将", myDecision ? "请选择一名候选武将。" : `等待 ${decisionMaker} 选将。`],
    deploy: ["布阵", three.ready[team] ? "本方阵容已锁定。" : captain ? "为本方三席分配三名不同武将。" : "等待本方主帅布阵。"],
    opening: ["阵容已公布", myDecision ? "选择首回合行动的主帅。" : "等待冷方主帅决定首回合。"]
  };
  const [title, status] = stages[three.stage] ?? ["选将", "正在同步选将状态。"];
  const emptyPool = ["draft-order", "draft-pick"].includes(three.stage) && !three.pool?.length;
  $("three-choose-title").textContent = title;
  $("three-choose-status").textContent = emptyPool ? "暂无可选武将，等待管理员启用更多武将。"
    : three.pool?.length ? `${status} 候选 ${three.pool.length} 名` : status;

  if (myDecision && (three.stage === "draft-order" || three.stage === "opening")) {
    const buttons = element("div", "three-stage-buttons");
    for (const [side, name] of teamNames.entries()) {
      const option = element("button", "pill-gold", `${name}${three.stage === "draft-order" ? "先选" : "主帅先行动"}`);
      option.type = "button";
      option.disabled = busy || emptyPool;
      option.addEventListener("click", () => action(three.stage, { target: side * 3 }));
      buttons.append(option);
    }
    controls.append(buttons);
  }

  if (three.stage === "draft-order" || three.stage === "draft-pick") {
    const pool = element("div", "three-pool");
    pool.setAttribute("role", "group");
    pool.setAttribute("aria-label", "候选武将");
    for (const id of three.pool ?? []) {
      const role = roles.get(id);
      if (!role) continue;
      const option = element("button", "three-draft-card");
      option.type = "button";
      option.disabled = busy || !myDecision || three.stage !== "draft-pick";
      option.title = role.skills.map((skill) => `${skill.name}：${skill.text}`).join("\n");
      option.append(heroPortrait(role), element("strong", "", role.name), element("span", "", `${kingdomNames[role.kingdom]} · ${role.hp} 体力`));
      option.addEventListener("click", () => action("draft-pick", { role: id }));
      pool.append(option);
    }
    controls.append(pool);
    pool.scrollTop = poolScroll;
  }

  if (three.stage === "deploy" && captain && !three.ready[team]) {
    const form = element("form", "three-deploy");
    const lock = element("button", "pill-gold", "锁定阵容");
    const selections = [];
    const update = () => { lock.disabled = busy || selections.some((select) => !select.value) || new Set(teamLineup).size !== 3; };
    for (const [offset, name] of threeSeatNames.entries()) {
      const label = element("label", "", name);
      const select = element("select");
      select.disabled = busy;
      select.append(element("option", "", "选择武将"));
      select.firstChild.value = "";
      for (const id of three.picks[team]) {
        const option = element("option", "", roles.get(id)?.name ?? id);
        option.value = id;
        select.append(option);
      }
      select.value = teamLineup[offset] ?? "";
      select.addEventListener("change", () => {
        teamLineup[offset] = select.value;
        update();
      });
      selections.push(select);
      label.append(select);
      form.append(label);
    }
    lock.type = "submit";
    form.append(lock);
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      if (!lock.disabled) action("deploy", { roles: [...teamLineup] });
    });
    update();
    controls.append(form);
  }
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
    const art = element("span", "gear-art");
    art.append(cardArt(item.kind));
    row.append(
      art,
      element("span", "gear-type", typeShort[type] ?? "装备"),
      element("span", "gear-name", cardInfo?.name ?? item.kind)
    );
    if (item.suit) {
      const red = item.suit === "heart" || item.suit === "diamond";
      row.append(element("span", `gear-rank${red ? " red" : ""}`, `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`));
    }
    gear.append(row);
  }
  return gear;
}

function buildSeat(info) {
  const seat = element("div", "seat");
  seat.dataset.seat = info.seat;
  if (info.isYou) seat.classList.add("you");
  if (info.inTurn) seat.classList.add("in-turn");
  if (info.responding) seat.classList.add("responding");
  if (info.dead) seat.classList.add("dead");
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
  }
  const tag = info.isYou ? ["you", "你"] : info.isAlly ? ["ally", "队友"] : ["foe", "对手"];
  const identity = room.hulao ? (boss ? "守将" : "联军")
    : room.threeVThree ? `${teamNames[info.team ?? 0]}${threeSeatNames[info.seat % 3]}` : tag[1];
  const tagColor = room.hulao ? (boss ? "warm" : "cool") : room.threeVThree ? (info.team === 1 ? "cool" : "warm") : tag[0];
  card.append(element("span", `seat-tag ${tagColor}`, identity));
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
  const meta = element("div", "seat-meta");
  const name = element("div", "seat-name");
  name.title = `${tag[1]} · ${info.name}`;
  name.append(
    element("span", `seat-relation ${tag[0]}`, tag[1]),
    element("span", "seat-player-name", info.name)
  );
  meta.append(name);

  if (info.zaoxian) {
    const awakened = info.zaoxian === "awakened";
    const wake = element("span", `seat-wake ${info.zaoxian}`, awakened ? "凿险已觉醒" : "凿险待觉醒");
    wake.title = awakened ? "已获得急袭" : "下次进入准备阶段时自动觉醒";
    meta.append(wake);
  }
  const states = [];
  if (info.faceDown) states.push("翻面");
  if (info.chained) states.push("连环");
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
  if (gear) seat.append(gear);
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
  for (const info of room.seats ?? []) {
    const node = buildSeat(info);
    const rel = (order.indexOf(info.seat) - myPos + order.length) % order.length;
    node.classList.add(`rel-${rel}`);
    const selectedTarget = targeting?.selectedTargets?.includes(info.seat);
    if (targeting?.candidates.includes(info.seat) || selectedTarget) {
      node.classList.add("can-target");
      node.classList.toggle("selected-target", Boolean(selectedTarget));
      node.setAttribute("role", "button");
      node.tabIndex = 0;
      node.setAttribute("aria-label", `${info.name}，${selectedTarget ? "取消选择" : "选为目标"}`);
      if (selectedSkill?.targets) node.setAttribute("aria-pressed", String(Boolean(selectedTarget)));
    }
    (info.isYou ? self : container).append(node);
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
  for (const option of [{ key: "", name: "默认立绘" }, ...role.skins]) {
    const button = element("button", `skin-option${option.key === current ? " selected" : ""}`);
    button.type = "button";
    const image = document.createElement("img");
    image.src = skinURL(role.id, option.key);
    image.alt = "";
    image.loading = "lazy";
    button.append(image, element("span", "skin-name", option.name));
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
  const anchor = played.getBoundingClientRect();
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
  const anchor = $("played-card").getBoundingClientRect();
  const origin = handOrigin ?? sourceSeat.getBoundingClientRect();
  const hit = targetSeat.getBoundingClientRect();
  const fx = $("combat-fx");
  const bounds = fx.getBoundingClientRect();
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
    const rect = seatCard.getBoundingClientRect();
    const fx = $("combat-fx");
    const bounds = fx.getBoundingClientRect();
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
    if (!calm && sourceCard) flyToCenter(sourceCard.getBoundingClientRect());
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
    const anchor = played.getBoundingClientRect();
    const hit = seatCard.getBoundingClientRect();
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
    const rect = seatCard.getBoundingClientRect();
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
    title = `你的席位 · ${teamNames[room.yourTeam]}${threeSeatNames[mySeat() % 3]}`;
    note = seatRevealTimer ? "本局席位已分配。" : "双方主帅在牌桌上选将。";
  } else if (done) {
    title = room.won ? "对局胜利" : "对局结束";
    if (room.hulao) note = room.won ? "联军攻破虎牢关。" : "吕布守住虎牢关。";
    else if (room.surrendered) note = "已有一方认输。";
    else if (room.threeVThree?.timedOut) note = "对局已按限时规则裁定。";
    else note = room.threeVThree ? "一方主帅阵亡。" : "一方武将全部阵亡。";
  } else if (room.pendingKind === "team-turn") {
    title = responding ? "安排本方行动" : `等待 ${seatName(room.pendingTargetSeat)} 安排行动`;
    note = responding ? "选择一名尚未行动的本方角色。若选前锋，另一名可行动的前锋随后行动。" : "";
  } else if (responding) {
    title = responseTitle ?? "完成响应";
    const hasResponse = room.hand.some((card) => card.playable) || (room.skills ?? []).length;
    if (room.canQuestion) note = "选择质疑翻牌，或让声明生效。";
    else {
      note = hasResponse ? "选择可用的响应牌或技能，也可以直接结算。" : "没有可用响应，请直接结算。";
      if (room.pendingKind === "nullify") note = "可使用无懈可击抵消此锦囊，也可以允许其生效。";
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
  $("deck-count").textContent = room.deckCount;
  $("discard-count").textContent = room.discardCount;
  $("last-discard").textContent = cards.get(room.lastDiscard)?.name ?? "—";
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
    button.disabled = busy || room.you.dead || (!discarding && !selectedSkill && !c.playable) ||
      (selectedSkill?.id === "hulao-recast" && info.type !== "weapon");
    let badge = typeShort[info.type] ?? "";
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
            collateral: Boolean(room.threeVThree || room.hulao) && collateral }, "any", info.name);
          return;
        }
        if (room.threeVThree && !room.responding && directedCards.has(c.kind)) {
          chooseAreaDirection("play", { cardId: c.id }, info.name, button.getBoundingClientRect());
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
  const drafting = room.phase === "choosing" && Boolean(room.threeVThree);
  const done = room.phase === "finished";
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
  $("arena").classList.toggle("three-drafting", drafting);
  $("three-choosing").hidden = !drafting || Boolean(seatRevealTimer);
  if (!$("three-choosing").hidden) renderThreeDraft();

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
  $("accept-hit").hidden = !responding || ["yijue", "liyu-duel", "quhu-damage", "benghuai", "jushou-pick", "team-turn"].includes(room.pendingKind);
  $("accept-hit").disabled = busy;
  const acceptLabels = {
    guhuo: "不质疑", nullify: "允许生效", dying: room.pendingAimSeat === mySeat() ? "放弃自救" : "不救",
    grace: "自动选择", double_sword: "让对方摸牌", tiaoxin: "让对手弃牌", luanwu: "失去 1 点体力",
    collateral: "交出武器", fenwei: "不发动奋威", "yijue-heal": "不令其回复", fanjian: "失去 1 点体力",
    "liyu-take": "不发动利驭", qingjian: "不发动清俭", gongxin: "结束查看", fangzhu: "不发动放逐", jieming: "不发动节命",
    "shensu-judge": "进入判定阶段", "shensu-play": "进入出牌阶段", "shensu-discard": "进入弃牌阶段",
    "qiaobian-judge": "进入判定阶段", "qiaobian-play": "进入出牌阶段", "qiaobian-discard": "进入弃牌阶段", "qiaobian-move": "不移动",
    "jushou-offer": "不发动据守"
  };
  $("accept-hit").textContent = acceptLabels[room.pendingKind] ?? "承受伤害";
  const teamOptions = $("team-turn-options");
  const teamChoices = room.threeVThree?.turnChoices ?? [];
  teamOptions.hidden = teamChoices.length === 0;
  teamOptions.replaceChildren();
  for (const seat of teamChoices) {
    const option = element("button", "pill-gold", `${threeSeatNames[seat % 3]} · ${seatName(seat)}`);
    option.type = "button";
    option.disabled = busy;
    option.addEventListener("click", () => action("team-turn", { target: seat }));
    teamOptions.append(option);
  }
  $("question").hidden = !room.canQuestion;
  $("question").disabled = busy;
  $("cancel-discard").hidden = !discarding;
  $("cancel-discard").disabled = busy;
  $("confirm-discard").hidden = !discarding;
  $("confirm-discard").disabled = busy || selectedCards.size !== room.hand.length - room.handLimit;
  $("cancel-target").hidden = !targeting && !selectedSkill;
  $("cancel-target").disabled = busy;
  $("surrender").hidden = drafting || done || (Boolean(room.threeVThree) && mySeat() % 3 !== 0) || (Boolean(room.hulao) && mySeat() !== 0);
  $("surrender").disabled = busy || (room.you.dead && !room.hulao);
  $("end-game").hidden = drafting || done || (Boolean(room.threeVThree || room.hulao) && !room.isHost);
  $("end-game").disabled = busy;
  $("leave-draft").hidden = !drafting;
  $("leave-draft").disabled = busy;
  $("toggle-log").hidden = drafting;
  $("toggle-log").disabled = false;
  updateTargetHint();
  $("target-hint").hidden = !targeting;
  $("hand").classList.toggle("locked", done || room.you.dead);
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
  card.classList.toggle("defeat", !room.won && !draw);
  $("result-kicker").textContent = room.hulao ? (room.won ? "虎牢关攻克" : "虎牢关失利")
    : draw ? "对局平分" : team ? (room.won ? "队伍获胜" : "队伍落败") : room.won ? "对局胜利" : "对局结束";
  $("result-title").textContent = draw ? "平" : room.won ? "胜" : "败";
  let note = "";
  if (room.hulao) {
    if (room.hulao.supplyEnded) note = "第二次洗牌后的回合已结束，联军补给耗尽。";
    else if (room.surrendered) note = "联军已认输。";
    else note = room.won ? "联军在决战阶段击败了吕布。" : "三名联军全部阵亡。";
  } else if (room.surrendered) note = room.won ? "对方认输。" : "已认输。";
  else if (room.threeVThree?.timedOut) note = draw ? "双方存活人数和损失体力相同。" : `限时裁定，${room.winner}获胜。`;
  else if (room.threeVThree) note = room.won ? "敌方主帅阵亡。" : "我方主帅阵亡。";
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

function render() {
  if (!room || room.phase === "waiting" || room.phase === "choosing") hpCache.clear();
  if (!profile) {
    settingsOpen = false;
    adminOpen = false;
  }
  const overlay = settingsOpen || adminOpen;
  const preGame = Boolean(room && (room.phase === "waiting" || room.phase === "choosing" && !room.threeVThree));
  $("entry").hidden = Boolean(room) || overlay;
  $("auth").hidden = Boolean(profile);
  $("lobby").hidden = !profile;
  $("pre-game").hidden = !preGame || overlay;
  $("match").hidden = !room || preGame || overlay;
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
  else if (room) {
    $("arena").classList.toggle("duel", !room.twoVTwo && !room.threeVThree && !room.hulao);
    $("arena").classList.toggle("three-v-three", Boolean(room.threeVThree));
    $("arena").classList.toggle("hulao", Boolean(room.hulao));
    $("arena").classList.toggle("hulao-finale", room.hulao?.stage === 2);
    renderMatch();
  } else {
    hideHeroTip();
  }
  if (targeting && (!room || room.phase !== "playing")) targeting = null;
}

/* ---------------- 交互 ---------------- */

function renderSettings() {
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
$("create-solo").addEventListener("click", () => void submit(roomsPath, { mode: "solo" }, (data) => setRoom(data.room)));
$("create-room").addEventListener("click", () => void submit(roomsPath, { mode: "friend" }, (data) => setRoom(data.room)));
$("create-team").addEventListener("click", () => void submit(roomsPath, { mode: "team" }, (data) => setRoom(data.room)));
$("create-three").addEventListener("click", () => void submit(roomsPath, { mode: "3v3" }, (data) => setRoom(data.room)));
$("create-hulao").addEventListener("click", () => void submit(roomsPath, { mode: "hulao" }, (data) => setRoom(data.room)));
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
$("start-three").addEventListener("click", () => action("start-3v3"));
$("leave-draft").addEventListener("click", () => action("leave"));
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
$("end-game").addEventListener("click", () => {
  $("end-game-dialog").returnValue = "cancel";
  $("end-game-dialog").showModal();
});
$("end-game-dialog").addEventListener("click", (event) => {
  if (event.target instanceof HTMLButtonElement && event.target.value === "end-game") action("end-game");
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
