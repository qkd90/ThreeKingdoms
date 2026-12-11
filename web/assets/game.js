import { bindMobileTable, isMobileTable, tableRect } from "./table-mobile.js";

const $ = (id) => document.getElementById(id);

const roomsPath = "/api/room";
const huashenPrompt = "huashen-select";
const offlineMessage = "与服务器的连接中断，正在重试。";
const inviteCode = new URL(location.href).searchParams.get("room");
if (/^[A-Z2-9]{6}$/i.test(inviteCode ?? "")) $("join-code").value = inviteCode.toUpperCase();

let profile = null;
let room = null;
let roomTag = "";
let renderedBattleLog;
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
const debugSelectedCards = new Set();
let debugHeroIDs = null;
let debugHeroError = "";
let debugHeroRequest = 0;
let adminOpen = false;
let adminTab = "heroes";
let adminHeroPack = "all";
let adminUsers = [];
let adminDisabledHeroes = null;
let adminHeroesLoading = false;
let adminHeroesSaving = false;
const selectedHeroIDs = new Set();
let adminPending = null;
let adminUsersKey = "";
let adminMatches = [];
let adminMatchQuery = "";
let adminMatchCursor = 0;
let adminMatchLoading = false;
const selectedMatchIDs = new Set();
let adminReturnY = 0;
let settingsReturnY = 0;
let selectedRole = "";
let selectedSubRole = "";
let areaMove = null;
let selectedSkill = null;
let skillMenu = "";
let targeting = null;
const skillCards = new Set();
const combatQueue = [];
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
const packNames = { standard: "标准包", jie: "界限突破", sp: "SP包", wind: "风包", woods: "林包", fire: "火包", mountain: "山包", yijiang: "一将成名", kingdom: "国战", god: "神将", clan: "门阀士族", mou: "谋包", mo: "魔包", other: "其他" };
const kingdomNames = { wei: "魏", shu: "蜀", wu: "吴", qun: "群", jin: "晋", god: "神" };
const suitNames = { spade: "♠", heart: "♥", club: "♣", diamond: "♦" };
const rankNames = ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"];
const slashKinds = new Set(["slash", "fire_slash", "thunder_slash"]);
const targetedCards = new Set(["slash", "fire_slash", "thunder_slash", "fire_attack", "iron_chain", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage"]);
const fireAttackChoices = new Map([["fire-attack-show", "展示"], ["fire-attack-discard", "弃置"]]);
const directedCards = new Set(["savage_assault", "archery_attack", "god_salvation"]);
const pacedActions = new Set(["play", "recast", "skill", "draw", "end", "accept", "grace", "question", "skip-trick-nullify", "debug-turn", "debug-step-response", "debug-deal"]);
const teamNames = ["暖方", "冷方"];
const typeNames = { basic: "基本牌", trick: "锦囊牌", delayed: "延时锦囊", weapon: "武器", armor: "防具", "horse+1": "+1 坐骑", "horse-1": "-1 坐骑" };
const typeShort = { basic: "基本", trick: "锦囊", delayed: "延时", weapon: "武器", armor: "防具", "horse+1": "+1马", "horse-1": "-1马" };
const responseTitles = {
  strike: "应对杀", archery: "应对万箭齐发", savage: "应对南蛮入侵", duel: "应对决斗",
  guhuo: "是否质疑蛊惑", luanwu: "响应乱武", tiaoxin: "响应挑衅", collateral: "应对借刀杀人",
  nullify: "是否使用无懈可击", dying: "濒死求桃", grace: "五谷丰登", double_sword: "雌雄双股剑",
  "double-sword-invoke": "是否发动雌雄双股剑", blade: "是否用青龙偃月刀追击", axe: "是否发动贯石斧",
  ice_sword: "是否发动寒冰剑", kylin_bow: "是否发动麒麟弓",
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
let heroTipHideTimer;
const normalActionDelayMS = 2600;
const maxCombatVoiceRate = 1.85;
let activeCombat = null;
let combatScale = 1;
let activeAutoPass = null;
const cardFlights = [];

function element(tag, classes, content = "") {
  const node = document.createElement(tag);
  node.className = classes;
  node.textContent = content;
  return node;
}

function skillDisplayName(id) {
  if (id === "hulao-rally") return "救回队友";
  if (id === "hulao-recast") return "重铸武器";
  if (cards.has(id)) return cards.get(id).name;
  for (const role of roles.values()) {
    const skill = role.skills.find((item) => item.id === id);
    if (skill) return skill.name;
    for (const grant of role.futureSkills ?? []) {
      const gained = grant.skills.find((item) => item.id === id);
      if (gained) return gained.name;
    }
  }
  return id;
}

function skinURL(role, skin) {
  if (skin) return `/assets/skins/${role.artRole || role.id}-${skin}.jpg`;
  const portrait = role.portraitRole || role.artRole || (role.mediaPending ? "" : role.id);
  return portrait ? `/assets/generals/${portrait}.jpg` : "";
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
  return (rel < 0 || room?.twoVTwo || room?.threeVThree || room?.hulao || room?.kingdomWar) ? rel : rel ^ mySeat();
}

function seatName(seat) {
  const info = room?.seats?.find((item) => item.seat === seat);
  return roles.get(info?.role)?.name ?? roles.get(info?.subRole)?.name ?? info?.name ?? "";
}

function seatNode(seat) {
  return $("arena").querySelector(`.seat[data-seat="${seat}"]`);
}

function skinSignature(state) {
  return state?.seats?.map((seat) => `${seat.seat}:${seat.skin ?? ""}`).join("|") ?? "";
}

function playingEffects() {
  return Boolean(activeCombat || combatQueue.length);
}

function actionTimeScale(delay = room?.actionDelayMs ?? profile?.aiDelayMs ?? normalActionDelayMS) {
  return delay / normalActionDelayMS;
}

function combatTime(ms) {
  return ms * combatScale;
}

function setCombatScale(scale = actionTimeScale()) {
  combatScale = scale;
  document.documentElement.style.setProperty("--combat-time-scale", scale);
}

function setRoom(next, tag = "", handOrigin = null) {
  const previous = room;
  aiDueAt = typeof next?.aiWaitMs === "number" ? performance.now() + next.aiWaitMs : null;
  roomTag = tag;
  if (profile && next?.isHost && !next.closed) profile.debugEnabled = Boolean(next.debugEnabled);
  if (previous && next && previous.code === next.code && previous.revision === next.revision
    && previous.actionDelayMs === next.actionDelayMs && skinSignature(previous) === skinSignature(next)) return;
  const hasBoard = next?.phase === "playing" || next?.phase === "finished";
  const hadBoard = previous?.phase === "playing" || previous?.phase === "finished";
  const enteringBoard = hasBoard && (!hadBoard || previous.code !== next.code);
  if (enteringBoard) setLogOpen(!isMobileTable());
  if (room?.code !== next?.code || room?.phase !== next?.phase) {
    selectedRole = "";
    selectedSubRole = "";
  }
  if (!next || next.phase !== "choosing" || previous?.code !== next?.code) renderedChoices = null;
  if (room?.revision !== next?.revision || room?.code !== next?.code) {
    $("equipment-dialog").close();
    areaMove = null;
    selectedSkill = null;
    skillMenu = "";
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
  const pileDialog = $("pile-dialog");
  if (pileDialog.open && (!hasBoard || previous?.code !== next.code)) pileDialog.close();
  const incarnationDialog = $("incarnation-dialog");
  if (incarnationDialog.open) {
    if (!hasBoard || previous?.code !== next.code) incarnationDialog.close();
    else showIncarnationDialog();
  }
  const events = next?.combatEvents ?? [];
  const freshStart = previous?.phase === "choosing" && previous.code === next?.code;
  if (!hasBoard || enteringBoard) {
    clearTimeout(activeCombat?.timer);
    stopCombatSound();
    activeCombat = null;
    activeAutoPass = null;
    combatQueue.length = 0;
    for (const flight of cardFlights.splice(0)) flight.cancel();
    $("combat-fx").replaceChildren();
    showCallout("");
    renderGracePool([]);
    const shown = enteringBoard && !freshStart
      ? events.findLast((event) => !(event.type === "pool" && event.card === "amazing_grace" || event.type === "take" && event.against === "amazing_grace") &&
        (event.cards?.length || event.type === "discard" && event.count > 0 || event.card && (!event.type ||
          ["area", "declare", "discard", "give", "take", "judge", "replace", "reveal", "move"].includes(event.type))))
      : null;
    renderPlayedCards(shown, { quiet: true });
  }
  if (hasBoard && (!enteringBoard || freshStart)) {
    const previousID = previous?.combatEvents?.at(-1)?.id ?? 0;
    for (const event of events) {
      if (event.id <= previousID) continue;
      const fromHand = handOrigin && seatOf(event.source) === mySeat() &&
        (!event.type || event.type === "area" || event.type === "discard" && event.source === event.target);
      combatQueue.push({ event, handOrigin: fromHand ? handOrigin : null });
      if (fromHand) handOrigin = null;
    }
  }
  if (!activeCombat) setCombatScale();
  render();
}

async function syncRoom() {
  if (!profile || busy || syncing || document.hidden) return;
  clearTimeout(roomSyncTimer);
  syncing = true;
  const startedAt = mutation;
  let retry = false;
  try {
    const now = performance.now();
    // 无懈询问不下发电脑计时，等待方按普通同步频率尝试推进。
    const privateWait = room?.pending && !room.debugPausedAt && (!room.pendingKind || room.pendingKind === "nullify" && room.autoPass);
    const aiReady = !playingEffects() && (privateWait || aiDueAt !== null && now >= aiDueAt);
    const data = aiReady
      ? await request(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: "advance-ai" })
      : await request(roomsPath, undefined, roomTag);
    if (startedAt !== mutation) return;
    if ($("notice").textContent === offlineMessage) notify("");
    if (data && (room || data.room)) {
      const endedID = !data.room && ["choosing", "playing"].includes(room?.phase) ? room.matchId : null;
      setRoom(data.room, data.tag);
      if (endedID) notify(`对局 ID ${endedID}`, true);
    }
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
    if (profile && !document.hidden) {
      const delay = retry || room?.phase !== "playing" ? 950
        : aiDueAt === null || playingEffects() ? 450 : Math.min(450, Math.max(50, aiDueAt - performance.now()));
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
  if (!room || (pacedActions.has(type) && playingEffects())) return;
  void submit(`${roomsPath}/action`, { code: room.code, revision: room.revision, action: type, ...fields }, (data) => {
    if (type === "debug-end" && data.room?.debugEnded) settingsOpen = false;
    setRoom(data.room, "", handOrigin);
    if (!data.room && data.matchId) notify(`对局 ID ${data.matchId}`, true);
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
      if (payload.extraTarget != null && selected.length && !selected.includes(payload.extraTarget)) return seat.seat === payload.extraTarget;
      if (payload.skill === "anxu" && chosen.length) return chosen[0].handCount !== seat.handCount;
      if (payload.skill === "ganlu" && chosen.length) {
        const first = chosen[0].gear?.length ?? 0;
        const second = seat.gear?.length ?? 0;
        return first + second > 0 && Math.abs(first - second) <= room.you.maxHp - room.you.hp;
      }
      if (payload.skill === "chuli") return !factions.has(role?.kingdom);
      if (payload.skill === "lijian" && selected.length) {
        return seat.handCount > 0 || !(seat.skills ?? role?.skills ?? []).some((skill) => skill.id === "kongcheng");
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
    const skillIds = new Set((seat.skills ?? role?.skills ?? []).map((skill) => skill.id));
    const gear = seat.gear ?? [];
    if (!slashKinds.has(kind) && skillIds.has("weimu") && ["spade", "club"].includes(handCard.suit)) return false;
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
      case "fire_slash":
      case "thunder_slash":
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
  if (targeting.canRecast) {
    const chosen = targeting.selectedTargets.length;
    const range = targeting.targetCount > 1 ? "1 至 2" : "1";
    $("target-copy").textContent = targeting.targetCount === 0 ? "铁索连环 · 重铸摸一张牌"
      : `铁索连环 · 选 ${range} 名角色（已选 ${chosen}）${chosen ? "" : "，或重铸摸一张牌"}`;
    return;
  }
  if (targeting.collateral) {
    $("target-copy").textContent = `借刀杀人：先选装备武器的角色，再选被攻击的角色（已选 ${targeting.selectedTargets.length}/2）`;
    return;
  }
  if (targeting.type === "card" && targeting.targetCount > 1) {
    $("target-copy").textContent = `为「${targeting.label}」选 1 至 ${targeting.targetCount} 名目标（已选 ${targeting.selectedTargets.length}）`;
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
    if (room.pendingDeclared === "haoshi-give") {
      $("target-copy").textContent = `${selectedSkill.text} 已选 ${skillCards.size}/${selectedSkill.cards} 张手牌。`;
      return;
    }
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
  if (targeting.targetCount <= 1 && !targeting.canRecast && !selectedSkill?.targets) {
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
  skillMenu = "";
  skillCards.clear();
  if (target.type === "skill") {
    action("skill", { skill: target.skill, choice: target.choice, cardIds: target.cardIds ?? [], target: targets[0], targets: target.targets });
    return;
  }
  const handCard = $("hand").querySelector(`[data-card-id="${target.cardId}"]`);
  const origin = handCard ? tableRect(handCard) : null;
  if (target.canRecast && targets.length === 0) {
    action("recast", { cardId: target.cardId }, origin);
    return;
  }
  action("play", { cardId: target.cardId, target: targets[0], targets: target.targets }, origin);
}

function cancelTargeting() {
  areaMove = null;
  targeting = null;
  selectedSkill = null;
  skillMenu = "";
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
  box.hidden = ids.length === 0;
  box.style.setProperty("--candidate-count", Math.max(1, ids.length));
  for (const id of ids) {
    if (!roles.has(id)) continue;
    const button = element("button", "role-choice");
    button.type = "button";
    button.value = id;
    button.addEventListener("click", () => {
      const id = button.dataset.role;
      if (room.kingdomWar) {
        if (!selectedRole || id === selectedRole || selectedSubRole) {
          selectedRole = id === selectedRole ? "" : id;
          selectedSubRole = "";
        } else {
          const main = roles.get(selectedRole);
          const sub = roles.get(id);
          if (main?.kingdom === sub?.kingdom) selectedSubRole = id;
        }
      } else {
        selectedRole = id;
      }
      renderRoleControls();
    });
    box.append(button);
  }
}

function kingdomWarRoleHP(role) {
  return role.hpFish ? `${role.hpFish / 2} 阴阳鱼` : `${role.hp} 体力`;
}

function appendKingdomWarRoleDetails(box, role, position) {
  const heading = element("p", "choose-role-title");
  heading.append(element("strong", "", `${position} · ${role.name}`), element("span", "", `${kingdomNames[role.kingdom] ?? role.kingdom} · ${kingdomWarRoleHP(role)}`));
  box.append(heading);
  for (const group of [{ skills: role.skills }, ...(role.futureSkills ?? [])]) {
    for (const skill of group.skills) {
      const description = element("p", "choose-role-skill");
      description.append(element("strong", "", `${skill.name} `), document.createTextNode(skill.text));
      box.append(description);
    }
  }
}

function renderKingdomWarRoleControls() {
  const choices = room.choices ?? [];
  if (!choices.includes(selectedRole)) {
    selectedRole = "";
    selectedSubRole = "";
  }
  if (!choices.includes(selectedSubRole)) selectedSubRole = "";
  const main = roles.get(selectedRole);
  const sub = roles.get(selectedSubRole);
  if (main && sub && main.kingdom !== sub.kingdom) selectedSubRole = "";
  $("choose-variants").hidden = true;
  for (const option of $("roles").querySelectorAll(".role-choice")) {
    const id = option.value;
    const shown = roles.get(id);
    if (!shown) continue;
    const isMain = id === selectedRole;
    const isSub = id === selectedSubRole;
    option.disabled = busy || room.you.ready || Boolean(main && id !== selectedRole && shown.kingdom !== main.kingdom);
    option.className = `role-choice kingdom-${shown.kingdom}${isMain ? " selected-main" : ""}${isSub ? " selected-sub" : ""}`;
    option.setAttribute("aria-pressed", String(isMain || isSub));
    option.setAttribute("aria-label", `${shown.name}，${kingdomNames[shown.kingdom]}，${kingdomWarRoleHP(shown)}${isMain ? "，主将" : isSub ? "，副将" : ""}`);
    if (option.dataset.role !== shown.id) {
      option.dataset.role = shown.id;
      option.replaceChildren(heroPortrait(shown, true), element("span", "role-kingdom", kingdomNames[shown.kingdom] ?? shown.kingdom),
        element("span", "role-hp", shown.hpFish ? `◈ ${shown.hpFish / 2}` : `♥ ${shown.hp}`), element("span", "role-name", shown.name), element("span", "role-slot"));
    }
    const slot = option.querySelector(".role-slot");
    slot.textContent = isMain ? "主将" : isSub ? "副将" : "";
    slot.hidden = !isMain && !isSub;
  }
  $("lock-role").textContent = room.you.ready ? "已锁定" : main && sub ? `锁定 ${main.name} / ${sub.name}` : main ? "再选同势力副将" : "先选主将";
  $("lock-role").disabled = busy || room.you.ready || !main || !sub;
  if (!room.you.ready) $("choose-status").textContent = "先点主将，再点一张同势力副将；重复点击主将可重新选择。";
  const details = $("choose-details");
  details.hidden = !main;
  const key = main && sub ? `${main.id}|${sub.id}` : main?.id ?? "";
  if (details.dataset.role !== key) {
    details.dataset.role = key;
    details.replaceChildren();
    if (main) appendKingdomWarRoleDetails(details, main, "主将");
    if (sub) appendKingdomWarRoleDetails(details, sub, "副将");
    details.scrollTop = 0;
  }
}

function renderRoleControls() {
  if (room?.phase !== "choosing") return;
  if (room.kingdomWar) {
    renderKingdomWarRoleControls();
    return;
  }
  const variants = room.choiceVariants ?? {};
  const chosen = room.you.role || selectedRole;
  const choices = room.choices ?? [];
  const candidate = choices.includes(chosen) ? chosen : choices.find((id) => variants[id]?.includes(chosen) ||
    (room.you.ready && id.replace(/^(jie_|sp_)/, "") === chosen.replace(/^(jie_|sp_)/, "")));
  if (!candidate) selectedRole = "";
  const role = roles.get(room.you.role || selectedRole);
  for (const option of $("roles").querySelectorAll(".role-choice")) {
    const picked = option.value === candidate;
    option.setAttribute("aria-pressed", String(picked));
    option.disabled = busy || room.you.ready;
    const shown = picked ? role : roles.get(option.value);
    if (option.dataset.role === shown.id) continue;
    option.dataset.role = shown.id;
    option.className = `role-choice kingdom-${shown.kingdom}`;
    option.setAttribute("aria-label", `${shown.name}，${kingdomNames[shown.kingdom]}，${shown.hp} 点体力`);
    option.replaceChildren(
      heroPortrait(shown, true),
      element("span", "role-kingdom", kingdomNames[shown.kingdom]),
      element("span", "role-hp", `♥ ${shown.hp}`),
      element("span", "role-name", shown.name)
    );
  }
  const versions = !room.you.ready && variants[candidate]?.length ? [candidate, ...variants[candidate]] : [];
  $("choose-variants").hidden = versions.length === 0;
  const versionBox = $("choose-version-options");
  const versionKey = versions.join("|");
  if (versionBox.dataset.versions !== versionKey) {
    versionBox.dataset.versions = versionKey;
    versionBox.replaceChildren(...versions.map((id) => {
      const option = element("button", "pill", roles.get(id).name);
      option.type = "button";
      option.value = id;
      option.addEventListener("click", () => {
        selectedRole = id;
        renderRoleControls();
      });
      return option;
    }));
  }
  for (const option of versionBox.children) {
    option.disabled = busy;
    option.setAttribute("aria-pressed", String(option.value === selectedRole));
  }
  $("lock-role").textContent = room.you.ready ? "已锁定" : role ? `锁定${role.name}` : "锁定武将";
  $("lock-role").disabled = busy || room.you.ready || !selectedRole;
  const details = $("choose-details");
  details.hidden = !role;
  if (details.dataset.role !== (role?.id ?? "")) {
    details.dataset.role = role?.id ?? "";
    details.replaceChildren();
    if (role) {
      const heading = element("p", "choose-role-title");
      const identity = element("span", "");
      identity.append(element("strong", "", role.name), document.createTextNode(` · ${packNames[role.pack] ?? ""} · ${role.hp} 体力`));
      heading.append(identity);
      details.append(heading);
      for (const group of [{ skills: role.skills }, ...(role.futureSkills ?? [])]) {
        let section = details;
        if (group.source) {
          section = element("div", "choose-future");
          section.append(element("p", "choose-future-source", `「${group.source}」${group.when}`));
          details.append(section);
        }
        for (const skill of group.skills) {
          const description = element("p", "choose-role-skill");
          description.append(element("strong", "", `${skill.name} `), document.createTextNode(skill.text));
          section.append(description);
        }
      }
      const future = details.querySelector(".choose-future");
      if (future) {
        const jump = element("button", "choose-future-link", "后续技能");
        jump.type = "button";
        jump.addEventListener("click", () => {
          details.focus({ preventScroll: true });
          details.scrollTop = future.offsetTop;
        });
        heading.append(jump);
      }
      details.scrollTop = 0;
    }
  }
}

function renderTopbar() {
  const chip = $("room-chip");
  const turn = $("turn-chip");
  chip.hidden = !room || room.phase === "waiting";
  turn.hidden = chip.hidden;
  const round = $("three-round");
  round.hidden = !room?.threeVThree || room.phase !== "playing";
  if (chip.hidden) return;
  const mode = room.kingdomWar ? "8 人国战 · " : room.hulao ? "虎牢关 · " : room.threeVThree ? "3v3 · " : room.twoVTwo ? "2v2 · " : "";
  chip.textContent = room.solo ? "单人对弈" : `${mode}房间 ${room.code}`;
  if (room.debugEnabled) chip.textContent += room.debugPausedAt ? " · 已暂停" : " · 调试";
  if (room.phase === "choosing") turn.textContent = "选将中";
  else if (room.phase === "playing") turn.textContent = `第 ${room.turnNumber} 回合`;
  else turn.textContent = "对局结束";
  if (!round.hidden) round.textContent = `第 ${room.threeVThree.round} 轮`;
}

function renderPreGame() {
  const { hulao, threeVThree, twoVTwo, kingdomWar, solo, seats, seatCount, isHost, seatSwap } = room;
  const full = seats.length === seatCount;
  const bots = seats.filter((seat) => seat.bot && seat.seat !== hulao?.bossSeat);
  $("pre-heading").textContent = kingdomWar ? "8 人国战" : hulao ? "虎牢关" : threeVThree ? "3v3 组队" : twoVTwo ? "2v2 组队" : solo ? "1v1 单人对弈" : "1v1 好友对战";
  $("pre-status").textContent = hulao ? `联军 ${seats.length - 1} / ${seatCount - 1} 席已入座` : `${seats.length} / ${seatCount} 席已入座`;
  $("invite-strip").hidden = Boolean(solo);
  $("invite-code-text").textContent = room.code;
  $("leave-early").disabled = busy;
  $("add-ai").hidden = !isHost || full;
  $("add-ai").textContent = hulao ? "电脑补齐联军" : seatCount === 2 ? "添加电脑" : "电脑补齐空席";
  $("remove-ai").hidden = !isHost || bots.length === 0;
  $("remove-ai").textContent = bots.length > 1 ? "移除所有电脑" : "移除电脑";
  $("add-ai").disabled = busy;
  $("remove-ai").disabled = busy;
  $("start-room").hidden = !isHost;
  $("start-room").disabled = busy || !full;
  // 等待房间只按阵营入座，不指定位次。座位在开局时随机分配并由掷骰决定先手。
  const seatingHint = kingdomWar
    ? "八席开局随机分座，一号位先行动。每人从七名候选中依次选择同势力的主将和副将，双将开局暗置。"
    : hulao
      ? "联军座位在开局时随机分配。吕布坐二号位，联军一号位先行动。"
      : "座位在开局时随机分配，两方交叉入座，并掷骰决定哪一方坐一号位先出。";
  const moveHint = threeVThree ? "点击另一方的席位可以换队，与真人换队需对方同意。" : "";
  $("pre-hint").textContent = `${full && !isHost ? "等待房主开始。" : ""}${seatingHint}${moveHint}`;

  $("pre-swap").hidden = !seatSwap;
  const receiving = seatSwap?.to === mySeat();
  if (seatSwap) {
    $("pre-swap-status").textContent = receiving
      ? `${seatName(seatSwap.from)} 想与你互换阵营。`
      : `等待 ${seatName(seatSwap.to)} 确认换队。`;
  }
  $("accept-seat-swap").hidden = $("decline-seat-swap").hidden = !receiving;
  $("cancel-seat-swap").hidden = !seatSwap || receiving;
  for (const id of ["accept-seat-swap", "decline-seat-swap", "cancel-seat-swap"]) $(id).disabled = busy;

  const container = $("pre-seats");
  container.dataset.size = seatCount;
  const bySeat = new Map(seats.map((seat) => [seat.seat, seat]));
  const teamSize = seatCount / 2;
  const myTeam = bySeat.get(mySeat())?.team ?? 0;
  container.replaceChildren();
  for (let index = 0; index < seatCount; index++) {
    const info = bySeat.get(index);
    const boss = index === hulao?.bossSeat;
    const team = kingdomWar ? 0 : hulao ? (boss ? 1 : 0) : Math.floor(index / teamSize);
    const side = kingdomWar ? "势力未定" : hulao ? (boss ? "守将" : "联军") : teamNames[team];
    // 只有 3v3 可以换到另一方的席位。同队不区分位置，其他模式没有可换的席位。
    const movable = !info?.isYou && !boss && Boolean(threeVThree) && team !== myTeam;
    container.append(buildLobbySeat(index, info, { side, team, boss, movable }));
  }
}

function renderChoosing() {
  hideHeroTip();
  document.querySelector(".hand-dock").hidden = true;
  $("result").hidden = true;
  const { seats, seatCount, hulao, kingdomWar } = room;
  const locked = seats.filter((seat) => seat.ready).length;
  $("choose-count").textContent = `已锁定 ${locked} / ${seatCount}`;
  $("choose-status").textContent = room.you.ready ? "等待其他玩家锁定武将。"
    : room.choiceVariants ? "点选武将牌查看技能和可用版本。"
    : room.choices?.length ? "点选武将牌查看技能。" : "暂无可选武将，等待管理员启用。";

  const own = mySeat();
  const others = $("choose-seats");
  others.replaceChildren();
  $("choose-self").replaceChildren();
  // 从上家所在的左侧向右排，自己的下家在右侧，座位号沿逆时针递增。
  const positions = seatCount === 8 ? ["left", "upper-left", "upper-mid-left", "upper", "upper-mid-right", "upper-right", "right"] : seatCount === 6 ? ["left", "upper-left", "upper", "upper-right", "right"] : seatCount === 4 ? ["left", "upper", "right"] : ["upper"];
  for (let offset = 1; offset <= seatCount; offset++) {
    const index = (own + seatCount - offset) % seatCount;
    const info = seats.find((seat) => seat.seat === index);
    if (!info) continue;
    const boss = index === hulao?.bossSeat;
    const relation = info.isYou ? "self" : info.isAlly ? "ally" : "foe";
    // 一号位先出，卡片上加先手标记。
    const node = element("div", `draft-seat ${info.isYou ? "own" : positions[offset - 1]} ${relation}${index === 0 ? " first" : ""}`);
    node.dataset.seat = index;
    const portrait = element("div", "draft-seat-card");
    if (index === 0) portrait.append(element("span", "draft-seat-first", "先手"));
    const role = roles.get(info.role);
    if (role) portrait.append(heroPortrait(role, true, info.skin));
    else {
      const seal = element("span", "draft-seat-seal", "将");
      seal.setAttribute("aria-hidden", "true");
      portrait.append(seal);
    }
    const state = role?.name ?? (info.ready ? "已锁定" : "选将中");
    const status = element("span", `draft-seat-status${info.ready ? " ready" : ""}`, state);
    if (role) status.title = role.name;
    portrait.append(status);
    const name = element("strong", "draft-seat-name", info.name);
    name.title = info.name;
    const side = kingdomWar ? (info.faction ? kingdomNames[info.faction] ?? info.faction : "暗将") : hulao ? (boss ? "守将" : "联军") : teamNames[info.team ?? 0];
    node.append(portrait, name, element("span", "draft-seat-index", `${info.isYou ? "你" : side} · ${index + 1} 号位`));
    (info.isYou ? $("choose-self") : others).append(node);
  }
  // 开局掷骰定出的先手与座位号。
  const seating = $("choose-seating");
  if (kingdomWar) seating.textContent = "八席已随机分座，一号位先行动。双将保持暗置，明置第一张武将后确定势力。";
  else if (hulao) seating.textContent = `联军的座位已随机分配。吕布守在 ${hulao.bossSeat + 1} 号位，联军一号位先行动。`;
  else if (room.seating) {
    const { dice, first } = room.seating;
    seating.textContent = `掷骰定先手：${teamNames[0]} ${dice[0]} 点，${teamNames[1]} ${dice[1]} 点，${teamNames[first]}坐 1 号位先出。座位已随机分配，两方交叉入座。`;
  } else seating.textContent = "";
  renderRoleChoices();
  renderRoleControls();
}

function buildLobbySeat(index, info, context) {
  const { side, team, boss, movable } = context;
  // 等待房间不指定位次，卡片只标阵营。
  const label = side;
  const seat = element("div", `pre-seat ${team === 0 ? "warm" : "cool"}`);
  seat.dataset.seat = index;
  if (!info) seat.classList.add("empty");
  if (info?.isYou) seat.classList.add("self");
  const card = element(movable ? "button" : "div", "pre-seat-card");
  if (movable) {
    card.type = "button";
    card.disabled = busy;
    card.setAttribute("aria-label", info ? `与${label}的${info.name}换队` : `换到${label}的空席`);
    card.addEventListener("click", () => action("move-seat", { target: index }));
  }
  const bossRole = boss && roles.get(info?.role);
  if (bossRole) {
    card.append(heroPortrait(bossRole, true, info.skin));
  } else if (info?.lobbyAvatar) {
    const avatar = element("img", "pre-seat-avatar");
    avatar.src = `/assets/lobby-avatars/${info.lobbyAvatar}.jpg`;
    avatar.alt = "";
    avatar.decoding = "async";
    card.append(avatar);
  } else {
    const placeholder = element("span", "pre-seat-placeholder", info ? "席" : movable ? "+" : "—");
    placeholder.setAttribute("aria-hidden", "true");
    card.append(placeholder);
  }
  if (info) {
    const state = info.owner ? ["owner", info.isYou ? "房主 · 你" : "房主"]
      : boss ? ["fixed", "固定"] : info.bot ? ["bot", "电脑"] : info.isYou ? ["owner", "你"] : ["joined", "已入座"];
    card.append(element("span", `pre-seat-state ${state[0]}`, state[1]));
  }
  const meta = element("span", "pre-seat-meta");
  const name = element("strong", "pre-seat-name", info?.name ?? "空席");
  if (info) name.title = info.name;
  meta.append(name, element("span", "pre-seat-position", label));
  card.append(meta);
  seat.append(card);
  if (room.isHost && room.seatCount > 2 && !boss && (!info || info.bot)) {
    const tool = element("button", "pill pre-seat-tool", info ? "移除电脑" : "添加电脑");
    tool.type = "button";
    tool.disabled = busy;
    tool.setAttribute("aria-label", info ? `移除电脑 ${info.name}` : `在${label}的空席添加电脑`);
    tool.addEventListener("click", () => action(info ? "remove-ai" : "add-ai", { target: index, choice: "seat" }));
    seat.append(tool);
  }
  return seat;
}

/* ---------------- 牌桌渲染 ---------------- */

const gearSlots = [
  { type: "weapon", className: "weapon", mark: "武" },
  { type: "armor", className: "armor", mark: "防" },
  { type: "horse+1", className: "horse-up", mark: "+1" },
  { type: "horse-1", className: "horse-down", mark: "-1" },
];

function bindEquipmentCard(button, item, inDialog = false) {
  const canRespond = room.responseEquipment?.includes(item.id);
  const selected = skillCards.has(item.id);
  const skillAllowsCard = selectedSkill?.equipment && selectedSkill.excludedCard !== item.id &&
    (!selectedSkill.allowedCards || selectedSkill.allowedCards.includes(item.id));
  button.type = "button";
  button.dataset.cardId = item.id;
  button.disabled = busy || playingEffects() || room.you.dead ||
    !(selectedSkill ? skillAllowsCard : canRespond);
  button.classList.toggle("selected", selected);
  if (selectedSkill?.equipment) button.setAttribute("aria-pressed", String(selected));
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    const origin = tableRect(button);
    if (inDialog) $("equipment-dialog").close();
    if (selectedSkill) toggleSkillCard(item.id);
    else if (canRespond && room.pendingKind === "luanwu") {
      beginTarget({ type: "card", cardId: item.id, eligibleTargets: room.pendingTargets }, "any", "乱武·杀");
    } else if (canRespond) action("play", { cardId: item.id }, origin);
  });
}

function buildSeatGear(info, equipment, expanded = false) {
  const gear = element("div", expanded ? "equipment-list" : "seat-gear");
  gear.setAttribute("role", "group");
  gear.setAttribute("aria-label", "装备");
  for (const { type, className } of gearSlots) {
    const item = equipment.get(type);
    const cardInfo = cards.get(item?.kind);
    const label = typeNames[type];
    const name = cardInfo?.name ?? item?.kind ?? "空";
    const canSelect = info.isYou && Number.isInteger(item?.id);
    const row = element(canSelect ? "button" : "div", `gear-row ${className}`);
    row.classList.toggle("empty", !item);
    row.title = cardInfo ? `${label}：${name}。${cardInfo.text}` : `${label}栏为空`;
    if (expanded || !item) row.append(element("span", "gear-type", expanded ? label : typeShort[type]));
    if (item?.suit) {
      const red = item.suit === "heart" || item.suit === "diamond";
      row.append(element("span", `gear-rank${red ? " red" : ""}`, `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`));
    }
    row.append(element("span", "gear-name", name));
    const range = cardInfo?.range;
    if (type === "weapon" && range) row.append(element("span", "gear-range", expanded ? `范围 ${range}` : range));
    if (expanded && cardInfo) row.append(element("span", "gear-detail", cardInfo.text));
    if (canSelect) {
      row.setAttribute("aria-label", `${label} ${name}`);
      bindEquipmentCard(row, item, expanded);
    }
    gear.append(row);
  }
  return gear;
}

function renderEquipment() {
  const box = $("equipment");
  const focusedCard = box.contains(document.activeElement) ? document.activeElement.dataset.cardId : null;
  const equipped = room.you.gearCards?.length ? room.you.gearCards : (room.you.gear ?? []).map((kind) => ({ kind }));
  box.replaceChildren();
  for (const { type } of gearSlots) {
    const item = equipped.find(({ kind }) => cards.get(kind)?.type === type);
    const info = cards.get(item?.kind);
    const label = typeNames[type];
    const button = element("button", `equipment-slot ${item ? "equipped" : "empty"}`);
    button.type = "button";
    button.disabled = true;
    button.title = info ? `${info.name}：${info.text}` : `${label}栏为空`;
    button.setAttribute("aria-label", info ? `${label}：${info.name}` : button.title);
    button.append(element("span", "equipment-type", label), element("span", "equipment-name", info?.name ?? "空"));
    if (item?.suit) {
      const red = item.suit === "heart" || item.suit === "diamond";
      button.append(element("span", `equipment-rank${red ? " red" : ""}`, `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`));
    }
    if (type === "weapon" && info?.range) button.append(element("span", "equipment-range", info.range));
    if (Number.isInteger(item?.id)) bindEquipmentCard(button, item);
    box.append(button);
  }
  $("your-seat").querySelector(".seat-gear-button")?.classList.toggle("available", Boolean(box.querySelector("button:enabled")));
  if (focusedCard) box.querySelector(`[data-card-id="${focusedCard}"]:enabled`)?.focus({ preventScroll: true });
}

function buildKingdomWarGeneralSlot(role, revealed, position, skin) {
  const slot = element("div", `general-slot ${position}${revealed ? " revealed" : " concealed"}`);
  if (role) slot.append(heroPortrait(role, true, skin));
  else slot.append(element("span", "general-back", "国"));
  slot.append(element("span", "general-slot-position", position), element("span", "general-slot-name", revealed && role ? role.name : "暗置"));
  return slot;
}

function buildSeat(info) {
  const seat = element("div", "seat");
  seat.dataset.seat = info.seat;
  if (info.isYou) seat.classList.add("you");
  if (info.inTurn) seat.classList.add("in-turn");
  if (info.responding) seat.classList.add("responding");
  const awaitsDefeat = combatQueue.some(({ event }) => event.type === "defeat" && seatOf(event.target) === info.seat);
  const dead = info.dead && !awaitsDefeat;
  if (dead) seat.classList.add("dead");
  const boss = info.seat === room.hulao?.bossSeat;
  if (boss) seat.classList.add("hulao-boss");

  const role = roles.get(info.role);
  const card = element("div", "seat-card");
  if (room.kingdomWar) {
    card.classList.add("dual-general");
    const mainRole = roles.get(info.role);
    const subRole = roles.get(info.subRole);
    const revealedAll = room.phase === "finished";
    card.append(buildKingdomWarGeneralSlot(mainRole, revealedAll || info.mainRevealed, "主将", info.skin),
      buildKingdomWarGeneralSlot(subRole, revealedAll || info.subRevealed, "副将", ""));
    const kingdom = info.faction || mainRole?.kingdom || subRole?.kingdom;
    if (kingdom) card.classList.add(`kingdom-${kingdom}`);
    card.append(element("span", "seat-kingdom", info.ambitious ? "野" : info.faction ? kingdomNames[info.faction] ?? info.faction : "暗"));
  } else if (role) {
    card.append(heroPortrait(role, true, info.skin));
    const incarnation = roles.get(info.incarnationRole);
    const kingdom = incarnation?.kingdom ?? role.kingdom;
    card.classList.add(`kingdom-${kingdom}`);
    card.append(element("span", "seat-strip", role.name));
    const badge = element("span", "seat-kingdom", kingdomNames[kingdom]);
    if (incarnation) badge.title = `化身为 ${incarnation.name}`;
    card.append(badge);
  } else {
    card.append(element("span", "seat-strip", info.ready ? "已锁定" : "未选将"));
  }
  if (info.faceDown && !dead) {
    card.classList.add("face-down");
    card.append(element("span", "seat-face-down", "翻面"));
  }
  const relation = info.isYou ? "you" : info.isAlly ? "ally" : "foe";
  const relationText = info.isYou ? "你" : info.isAlly ? "友" : "敌";
  if (room.kingdomWar) {
    const identity = info.isYou ? "你" : info.ambitious ? "野心家" : info.faction ? `${kingdomNames[info.faction] ?? info.faction}${info.isAlly ? " · 同势力" : " · 异势力"}` : "暗将";
    const tagColor = info.isYou ? "you" : info.faction ? relation : "unknown";
    card.append(element("span", `seat-tag ${tagColor}`, identity));
  } else if (room.threeVThree) {
    card.append(element("span", `seat-badge ${relation}`, relationText));
  } else {
    const identity = room.hulao ? (boss ? "守将" : "联军") : info.isYou ? "你" : info.isAlly ? "队友" : "对手";
    const tagColor = room.hulao ? (boss ? "warm" : "cool") : relation;
    card.append(element("span", `seat-tag ${tagColor}`, identity));
  }
  if (info.maxHp) {
    const next = combatQueue.find(({ event }) => Number.isFinite(event.hp) && seatOf(event.target) === info.seat)?.event;
    const visibleHp = next ? next.hp + (next.type === "heal" ? -next.count : next.count) : info.hp;
    const hp = element("span", "seat-hp");
    hp.setAttribute("aria-hidden", "true");
    hp.title = `体力 ${visibleHp}/${info.maxHp}`;
    for (let i = 0; i < info.maxHp; i++) hp.append(element("i", i < visibleHp ? "hp-pip full" : "hp-pip"));
    hp.append(element("b", "hp-num", `${Math.max(0, visibleHp)}/${info.maxHp}`));
    if (info.shield > 0) {
      hp.append(element("b", "hp-num", `护甲 ${info.shield}`));
    }
    card.append(hp);
  }
  const hand = element("span", "seat-hand", String(info.handCount));
  hand.title = `手牌 ${info.handCount} 张`;
  card.append(hand);

  const piles = element("div", "seat-piles");
  if (info.incarnationCount) {
    const canInspect = info.isYou && room.you.incarnations?.length > 0;
    const chip = element(canInspect ? "button" : "span", "pile-chip", `化身 ${info.incarnationCount}`);
    chip.dataset.pile = "incarnation";
    if (canInspect) {
      chip.type = "button";
      chip.setAttribute("aria-label", info.role === "zuoci" ? `查看 ${info.incarnationCount} 项化身技能` : `查看 ${info.incarnationCount} 张化身牌`);
      chip.setAttribute("aria-haspopup", "dialog");
      chip.addEventListener("click", (event) => {
        event.stopPropagation();
        showIncarnationDialog();
      });
    }
    piles.append(chip);
  }
  for (const pile of info.piles ?? []) {
    const count = pile.cards.length;
    const chip = element("button", "pile-chip", `${pile.name} ${count}`);
    chip.dataset.pile = pile.id;
    chip.type = "button";
    chip.title = `查看${role?.name ?? info.name}的 ${count} 张「${pile.name}」`;
    chip.setAttribute("aria-label", chip.title);
    chip.setAttribute("aria-haspopup", "dialog");
    chip.addEventListener("click", (event) => {
      event.stopPropagation();
      showPileDialog(info.seat, pile.id);
    });
    piles.append(chip);
  }
  if (piles.childElementCount) card.append(piles);
  if (room.kingdomWar && (info.pioneer || info.pearl || info.yinYangFish)) {
    const markers = element("div", "kingdom-war-markers");
    if (info.pioneer) markers.append(element("span", "", "先驱"));
    if (info.pearl) markers.append(element("span", "", "珠联"));
    if (info.yinYangFish) markers.append(element("span", "", "阴阳鱼"));
    card.append(markers);
  }
  const avatar = element("div", "seat-avatar");
  avatar.append(card);
  if (info.chained && !info.dead) {
    const chain = element("span", "chain-marker");
    chain.setAttribute("role", "img");
    chain.setAttribute("aria-label", "连环");
    for (let i = 0; i < 5; i++) chain.append(element("i"));
    avatar.append(chain);
  }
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
  const equipped = info.gearCards?.length ? info.gearCards : (info.gear ?? []).map((kind) => ({ kind }));
  const equipment = new Map(equipped.map((item) => [cards.get(item.kind)?.type, item]));
  if (!info.isYou) card.append(buildSeatGear(info, equipment));
  if (!info.isYou || equipment.size) {
    const inspect = element("button", "seat-gear-button");
    inspect.type = "button";
    const title = `${role?.name ?? info.name}的装备`;
    inspect.setAttribute("aria-label", `查看${title}，共 ${equipment.size} 件`);
    inspect.setAttribute("aria-haspopup", "dialog");
    for (const { type, mark } of gearSlots) {
      const item = equipment.get(type);
      const slot = element("span", "gear-slot-mark", mark);
      slot.classList.toggle("equipped", Boolean(item));
      slot.title = `${typeNames[type]}：${cards.get(item?.kind)?.name ?? item?.kind ?? "空"}`;
      inspect.append(slot);
    }
    inspect.addEventListener("click", (event) => {
      event.stopPropagation();
      hideHeroTip();
      $("equipment-heading").textContent = title;
      $("equipment-content").replaceChildren(buildSeatGear(info, equipment, true));
      $("equipment-dialog").showModal();
    });
    avatar.append(inspect);
  }
  const meta = element("div", "seat-meta");
  const name = element("div", "seat-name");
  name.title = `${relationText} · ${info.name}`;
  name.append(
    element("span", `seat-relation ${relation}`, room.threeVThree ? teamNames[info.team ?? 0] : relationText),
    element("span", "seat-player-name", info.name)
  );
  meta.append(name);

  // 座位号沿逆时针（行动顺序）递增，开局掷骰胜出的一方坐一号位，先出牌。
  const order = element("div", "seat-order", `${info.seat + 1} 号位`);
  if (info.seat === 0) order.append(element("span", "seat-first", " · 先手"));
  if (info.distance) order.append(` · 距离 ${info.distance}`);
  meta.append(order);
  const status = element("div", "seat-status");
  if (info.zaoxian) {
    const awakened = info.zaoxian === "awakened";
    const wake = element("span", `seat-wake ${info.zaoxian}`, awakened ? "凿险已觉醒" : "凿险待觉醒");
    wake.title = awakened ? "已获得急袭" : "下次进入准备阶段时自动觉醒";
    status.append(wake);
  }
  const states = [];
  if (info.drunk) states.push("酒 · 杀 +1");
  if (info.broken) states.push("技能失效");
  if (states.length) {
    const summary = element("div", "seat-sub", states.join(" · "));
    summary.title = summary.textContent;
    status.append(summary);
  }

  if (info.delayed?.length) {
    const zone = element("div", "seat-delayed");
    for (const kind of info.delayed) {
      const chip = element("span", "gear-chip delayed-chip", delayedShort(kind));
      chip.title = cards.get(kind)?.name ?? kind;
      zone.append(chip);
    }
    status.append(zone);
  }
  if (status.childElementCount) meta.append(status);
  seat.append(avatar, meta);
  seat.addEventListener("mouseenter", () => showHeroTip(info, seat));
  seat.addEventListener("mouseleave", () => {
    if ($("hero-tip").classList.contains("scrollable")) heroTipHideTimer = setTimeout(hideHeroTip, 240);
    else hideHeroTip();
  });
  seat.addEventListener("focusin", (event) => {
    if (event.target.dataset.pile !== "incarnation") showHeroTip(info, seat);
  });
  seat.addEventListener("focusout", (event) => {
    if (!$("hero-tip").contains(event.relatedTarget)) hideHeroTip();
  });
  return seat;
}

function renderSeats() {
  hideHeroTip();
  const container = $("seats");
  const self = $("your-seat");
  container.replaceChildren();
  self.replaceChildren();
  $("arena").classList.toggle("targeting", Boolean(targeting));
  $("arena").classList.toggle("targeting-chain", Boolean(targeting?.canRecast || targeting?.choice === "iron_chain"));
  // 先排左侧的上家，再向右排到下家。双方阵营由服务端的席位决定。
  const { seats = [], seatCount } = room;
  const mine = mySeat();
  for (let offset = 1; offset <= seatCount; offset++) {
    const index = (mine + seatCount - offset) % seatCount;
    const info = seats.find((seat) => seat.seat === index);
    if (!info) continue;
    const node = buildSeat(info);
    if (!info.isYou) node.classList.add(`seat-pos-${offset}`);
    const selectedTarget = targeting?.selectedTargets?.includes(info.seat);
    if (targeting?.candidates.includes(info.seat) || selectedTarget) {
      node.classList.add("can-target");
      node.classList.toggle("selected-target", Boolean(selectedTarget));
      node.setAttribute("role", "button");
      node.tabIndex = 0;
      const state = info.faceDown ? "，翻面" : "";
      node.setAttribute("aria-label", `${info.name}${state}，${selectedTarget ? "取消选择" : "选为目标"}`);
      if (selectedSkill?.targets || targeting.canRecast || targeting.targetCount > 1) node.setAttribute("aria-pressed", String(Boolean(selectedTarget)));
    }
    if (info.isYou) {
      self.append(node);
    } else {
      container.append(node);
    }
  }
}

function cardArt(info) {
  const art = element("span", "card-art");
  const name = element("span", "card-name", info.name);
  const img = document.createElement("img");
  img.alt = "";
  img.decoding = "async";
  img.addEventListener("load", () => { name.hidden = true; }, { once: true });
  img.addEventListener("error", () => img.remove(), { once: true });
  art.append(name, img);
  img.src = `/assets/card-art/${info.id}.png`;
  return art;
}

const fxKinds = {
  slash: "slash", fire_slash: "slash", thunder_slash: "slash", analeptic: "peach", fire_attack: "trick",
  iron_chain: "chain",
  jink: "jink", peach: "peach", duel: "duel",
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

/* ---------------- 声音 ---------------- */

const sfxStorageKey = "jiangguan.sfx";
const sfxPrefs = { enabled: true, volume: 0.7 };
let musicVolume = 0.25;
try {
  const saved = JSON.parse(localStorage.getItem(sfxStorageKey) ?? "null");
  if (saved && typeof saved === "object") {
    if (typeof saved.enabled === "boolean") sfxPrefs.enabled = saved.enabled;
    if (typeof saved.volume === "number") sfxPrefs.volume = Math.min(1, Math.max(0, saved.volume));
    if (Number.isFinite(saved.musicVolume)) musicVolume = Math.min(1, Math.max(0, saved.musicVolume));
  }
} catch {
  // 隐私模式下读不到本地存储时沿用默认值。
}

function saveAudioPrefs() {
  try {
    localStorage.setItem(sfxStorageKey, JSON.stringify({ ...sfxPrefs, musicVolume }));
  } catch {
    // 存不了就只在本次会话内生效。
  }
}

const musicTrack = $("background-music");
let audioContext = null;
let sfxMaster = null;
let musicGain = null;
let musicActivated = false;

function gameAudio() {
  if (!audioContext) {
    const Ctor = window.AudioContext ?? window.webkitAudioContext;
    if (!Ctor) return null;
    audioContext = new Ctor();
  }
  if (audioContext.state !== "running") void audioContext.resume().catch(() => {});
  return audioContext;
}

function sfxAudio() {
  const ctx = gameAudio();
  if (!ctx) return null;
  if (!sfxMaster) {
    sfxMaster = ctx.createGain();
    sfxMaster.connect(ctx.destination);
  }
  sfxMaster.gain.value = sfxPrefs.volume;
  return ctx;
}

function syncMusic() {
  if (!musicActivated || musicVolume === 0 || document.hidden) {
    musicTrack.pause();
    return;
  }
  const ctx = gameAudio();
  if (ctx?.createMediaElementSource) {
    if (!musicGain) {
      // 独立增益用于背景音乐，也适用于不开放媒体元素音量的浏览器。
      musicGain = ctx.createGain();
      ctx.createMediaElementSource(musicTrack).connect(musicGain).connect(ctx.destination);
    }
    musicGain.gain.value = musicVolume;
  } else {
    musicTrack.volume = musicVolume;
  }
  if (musicTrack.paused) void musicTrack.play().catch(() => {});
}

function sfxTone(ctx, scale, { type = "sine", from, to = from, duration, delay = 0, gain = 0.16 }) {
  const osc = ctx.createOscillator();
  const amp = ctx.createGain();
  const start = ctx.currentTime + delay * scale;
  const end = start + duration * scale;
  osc.type = type;
  osc.frequency.setValueAtTime(from, start);
  if (to !== from) osc.frequency.exponentialRampToValueAtTime(to, end);
  amp.gain.setValueAtTime(0.0001, start);
  amp.gain.exponentialRampToValueAtTime(gain, start + 0.012 * scale);
  amp.gain.exponentialRampToValueAtTime(0.0001, end);
  osc.connect(amp).connect(sfxMaster);
  osc.start(start);
  osc.stop(end + 0.03 * scale);
}

function sfxNoise(ctx, scale, { duration, delay = 0, gain = 0.18, highpass = 1200 }) {
  const length = Math.max(1, Math.floor(ctx.sampleRate * duration * scale));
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
  source.start(ctx.currentTime + delay * scale);
}

const sfxVoices = {
  slash(ctx, scale) {
    sfxNoise(ctx, scale, { duration: 0.16, gain: 0.22, highpass: 1400 });
    sfxTone(ctx, scale, { type: "sawtooth", from: 520, to: 170, duration: 0.16, gain: 0.1 });
  },
  jink(ctx, scale) {
    sfxTone(ctx, scale, { type: "triangle", from: 880, to: 1320, duration: 0.12, gain: 0.14 });
  },
  peach(ctx, scale) {
    sfxTone(ctx, scale, { from: 523, to: 784, duration: 0.18, gain: 0.14 });
    sfxTone(ctx, scale, { from: 784, to: 1046, duration: 0.2, delay: 0.12, gain: 0.12 });
  },
  equip(ctx, scale) {
    sfxTone(ctx, scale, { type: "square", from: 240, to: 190, duration: 0.08, gain: 0.08 });
    sfxNoise(ctx, scale, { duration: 0.08, delay: 0.02, gain: 0.1, highpass: 2600 });
  },
  damage(ctx, scale) {
    sfxNoise(ctx, scale, { duration: 0.12, gain: 0.2, highpass: 440 });
    sfxTone(ctx, scale, { type: "triangle", from: 150, to: 65, duration: 0.16, gain: 0.18 });
  },
  trick(ctx, scale) {
    sfxTone(ctx, scale, { type: "triangle", from: 440, duration: 0.14, gain: 0.12 });
    sfxTone(ctx, scale, { type: "triangle", from: 660, duration: 0.18, delay: 0.1, gain: 0.12 });
  }
};

// 有人声的卡牌按出牌武将的性别选录音。
const spokenCards = new Set([
  "slash", "fire_slash", "thunder_slash", "jink", "analeptic", "duel", "fire_attack",
  "ex_nihilo", "snatch", "dismantlement", "collateral", "nullification",
  "amazing_grace", "god_salvation", "savage_assault", "archery_attack", "iron_chain", "indulgence",
  "lightning", "supply_shortage"
]);
const cardSoundRoot = "/assets/sfx/cards/";
const sfxClips = new Map();
const sfxMissing = new Set();
const generalVoiceRoot = "/assets/sfx/generals/";
let generalVoiceCatalog = null;
const combatSounds = { voice: null, effect: null };

function stopCombatSound() {
  for (const channel of Object.keys(combatSounds)) {
    combatSounds[channel]?.clip.pause();
    combatSounds[channel] = null;
  }
}

function prepareCombatCue(event) {
  if (!sfxPrefs.enabled || sfxPrefs.volume <= 0) return null;
  const card = !event.type || event.type === "area" ? cards.get(event.card) : null;
  const kind = event.type === "damage" || event.type === "loss" ? "damage"
    : card ? (equipTypes.has(card.type) ? "equip" : card.id) : "";
  const voice = event.voiceRole && (card || event.type === "skill" || event.type === "defeat");
  if (!kind && !voice) return null;
  const source = room?.seats?.find((seat) => seat.seat === seatOf(event.source));
  const role = (!source?.broken && source?.incarnationRole) || source?.role;
  const gender = event.voiceGender ?? roles.get(role)?.gender;
  if (!voice) return { kind, clip: cardSoundClip(kind, gender), spoken: spokenCards.has(kind) };
  generalVoiceCatalog ??= fetch(`${generalVoiceRoot}voices.json`, { cache: "no-cache" })
    .then((response) => response.ok ? response.json() : null)
    .catch(() => null);
  const clip = generalVoiceCatalog.then((catalog) => {
    const speaker = catalog?.[event.voiceRole] ? event.voiceRole : roles.get(event.voiceRole)?.artRole;
    const recording = catalog?.[speaker];
    const clips = event.type === "defeat" ? recording?.death : recording?.skills?.[event.skill];
    const file = clips?.length ? clips[Math.floor(Math.random() * clips.length)]?.file : "";
    if (!/^[\w-]+\.mp3$/i.test(file) || !/^[\w-]+$/.test(speaker ?? "")) return cardSoundClip(kind, gender);
    return new Audio(`${generalVoiceRoot}${speaker}/${file}`);
  });
  return { kind, clip, spoken: true };
}

function cardSoundClip(kind, gender) {
  let source = "";
  if (kind === "equip") source = "/assets/sfx/equip.mp3";
  else if (kind === "damage") source = "/assets/sfx/damage.mp3";
  else if (kind === "peach") source = `${cardSoundRoot}peach.ogg`;
  else if ((gender === "male" || gender === "female") && spokenCards.has(kind)) source = `${cardSoundRoot}${gender}/${kind}.ogg`;
  if (!source || sfxMissing.has(source)) return null;
  let clip = sfxClips.get(source);
  if (!clip) {
    clip = new Audio(source);
    clip.preload = "auto";
    clip.addEventListener("error", () => sfxMissing.add(source), { once: true });
    sfxClips.set(source, clip);
  }
  return clip;
}

async function playSoundClip(clip, scale, spoken) {
  try {
    clip.volume = sfxPrefs.volume;
    clip.playbackRate = spoken ? Math.min(1 / scale, maxCombatVoiceRate) : 1 / scale;
    clip.currentTime = 0;
    await clip.play();
    return true;
  } catch {
    return false;
  }
}

function playSynth(kind, scale) {
  const ctx = sfxAudio();
  // 未解锁时不排入合成音，避免恢复声音后补播已经结束的动作。
  if (ctx?.state === "running") (sfxVoices[kind] ?? sfxVoices.trick)(ctx, scale);
}

function playSfx(kind, gender, scale = actionTimeScale()) {
  if (!sfxPrefs.enabled || sfxPrefs.volume <= 0) return;
  const clip = cardSoundClip(kind, gender);
  if (clip) void playSoundClip(clip, scale, spokenCards.has(kind));
  else playSynth(kind, scale);
}

function waitForSound(promise, deadline) {
  let timer;
  const timeout = new Promise((resolve) => { timer = setTimeout(resolve, Math.max(0, deadline - performance.now()), null); });
  return Promise.race([promise, timeout]).finally(() => clearTimeout(timer));
}

async function playCombatCue(cue, scale, playback) {
  if (!cue) return;
  const deadline = performance.now() + 250;
  const clip = await waitForSound(cue.clip, deadline);
  if (activeCombat !== playback || !sfxPrefs.enabled || sfxPrefs.volume <= 0 || settingsOpen || adminOpen || document.hidden) return;
  if (clip) {
    const channel = cue.spoken ? "voice" : "effect";
    combatSounds[channel]?.clip.pause();
    const sound = { clip };
    combatSounds[channel] = sound;
    const started = await waitForSound(playSoundClip(clip, scale, cue.spoken), deadline);
    if (combatSounds[channel] !== sound || started) return;
    clip.pause();
    combatSounds[channel] = null;
  }
  if (activeCombat === playback && cue.kind) playSynth(cue.kind, scale);
}

// 浏览器要求先有用户操作才能出声，首次交互时解锁音频。
for (const type of ["pointerdown", "keydown"]) {
  window.addEventListener(type, () => {
    if (sfxPrefs.enabled) {
      sfxAudio();
      cardSoundClip("damage");
    }
  }, { once: true });
}
for (const type of ["click", "keydown"]) {
  window.addEventListener(type, (event) => {
    if (!event.isTrusted) return;
    musicActivated = true;
    if (musicTrack.paused || (audioContext && audioContext.state !== "running")) syncMusic();
  });
}

function typeClass(info) {
  return "t-" + info.type.replace("+", "plus").replace("-", "minus");
}

function cardKindName(info) {
  return typeNames[info.type] ?? "锦囊牌";
}

function buildCardFace(info, { suit, rank, badge, showCorner = false, tableFace = false } = {}) {
  const parts = [cardArt(info)];
  if (suit !== undefined || showCorner) {
    const corner = element("span", "card-corner");
    const symbol = suitNames[suit] ?? (suit === "red" ? "红" : suit === "black" ? "黑" : "");
    const red = suit === "heart" || suit === "diamond" || suit === "red";
    corner.append(element("span", red ? "card-suit red" : "card-suit", symbol || (showCorner ? "—" : "")),
      element("span", "card-rank", rankNames[rank] || (showCorner ? "—" : "")));
    if (tableFace) {
      corner.classList.add("table-card-heading");
      corner.append(element("span", "table-card-name", info.name));
    }
    parts.push(corner);
  }
  if (badge) parts.push(element("span", "card-badge", badge));
  return parts;
}

function showHeroTip(info, anchor) {
  clearTimeout(heroTipHideTimer);
  const tip = $("hero-tip");
  const role = roles.get(info.role);
  const subRole = roles.get(info.subRole);
  tip.replaceChildren();
  const title = room.kingdomWar
    ? `主将 ${role?.name ?? "暗置"} · 副将 ${subRole?.name ?? "暗置"}`
    : role ? role.name : "武将未揭晓";
  tip.append(element("h4", "", title));
  if (role || subRole) {
    if (room.kingdomWar) {
      const fish = [role, subRole].filter(Boolean).map((item) => `${item.name} ${kingdomWarRoleHP(item)}`).join(" · ");
      tip.append(element("p", "tip-meta", `${info.faction ? `势力 ${kingdomNames[info.faction] ?? info.faction}` : "势力未定"} · ${fish}`));
    } else {
      tip.append(element("p", "tip-meta", `${kingdomNames[role.kingdom]} · ${role.hp} 点体力`));
    }
    if (info.maxHp) tip.append(element("p", "tip-meta", `${info.name} · 体力 ${info.hp}/${info.maxHp} · 手牌 ${info.handCount}`));
    const skills = info.skills ?? role?.skills ?? subRole?.skills ?? [];
    for (const skill of skills) {
      const box = element("div", "tip-skill");
      box.append(element("strong", "", skill.name), element("p", "", skill.text));
      tip.append(box);
    }
    if (skills.length === 0) tip.append(element("p", "tip-empty", "当前没有生效的武将技能"));
  } else {
    tip.append(element("p", "tip-empty", `${info.name} 尚未揭晓武将`));
  }
  tip.style.left = "-9999px";
  tip.style.top = "0px";
  tip.hidden = false;
  tip.scrollTop = 0;
  const scrollable = tip.scrollHeight > tip.clientHeight;
  tip.classList.toggle("scrollable", scrollable);
  tip.tabIndex = scrollable ? 0 : -1;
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
  clearTimeout(heroTipHideTimer);
  $("hero-tip").hidden = true;
}

function delayedShort(kind) {
  return { indulgence: "乐", lightning: "电", supply_shortage: "兵" }[kind] ?? cards.get(kind)?.name ?? kind;
}

function showPileDialog(seat, kind) {
  const dialog = $("pile-dialog");
  const owner = room?.seats?.find((info) => info.seat === seat);
  const pile = owner?.piles?.find((item) => item.id === kind);
  const list = pile?.cards;
  if (!list?.length) {
    dialog.close();
    return;
  }
  const samePile = dialog.open && dialog.dataset.seat === String(seat) && dialog.dataset.kind === kind;
  const locked = busy || playingEffects();
  const canStart = kind === "ni" && room.skills?.some((skill) => skill.id === "xiansi-slash" && skill.eligibleTargets?.includes(seat));
  const name = seatName(seat);
  const box = $("pile-list");
  const scroll = samePile ? box.scrollTop : 0;
  dialog.dataset.seat = seat;
  dialog.dataset.kind = kind;
  $("pile-heading").textContent = `${name}的「${pile.name}」 · ${list.length} 张`;
  $("pile-actions").hidden = !canStart;
  $("pile-attack").disabled = locked || !canStart;
  box.replaceChildren();
  for (const item of list) {
    const info = cards.get(item.kind);
    const suitAndRank = `${suitNames[item.suit] ?? ""}${rankNames[item.rank] ?? ""}`;
    if (info) {
      const face = element("div", `played-card ${typeClass(info)} ${info.id}`);
      face.setAttribute("aria-label", `${info.name} ${suitAndRank}`);
      face.setAttribute("role", "img");
      face.append(...buildCardFace(info, { suit: item.suit, rank: item.rank, showCorner: true }));
      box.append(face);
      continue;
    }
    const row = element("div", "pile-row");
    const red = item.suit === "heart" || item.suit === "diamond";
    row.append(
      element("span", `pile-suit${red ? " red" : ""}`, suitAndRank),
      element("strong", "pile-name", info?.name ?? item.kind),
      element("span", "pile-type", info ? cardKindName(info) : "")
    );
    box.append(row);
  }
  if (!dialog.open) dialog.showModal();
  box.scrollTop = scroll;
}

function showIncarnationDialog() {
  const dialog = $("incarnation-dialog");
  const { role, incarnations, incarnationSkill, skills } = room.you;
  if (!incarnations?.length) {
    dialog.close();
    return;
  }
  hideHeroTip();
  const activeSkill = skills?.find((skill) => skill.id === incarnationSkill);
  const activeRole = room.seats.find((seat) => seat.isYou)?.incarnationRole;
  $("incarnation-heading").textContent = `${roles.get(role)?.name ?? "你的"}化身 · ${incarnations.length} ${role === "zuoci" ? "项" : "张"}`;
  $("incarnation-current").textContent = activeSkill ? `当前生效 · ${activeSkill.name}` : incarnationSkill ? "当前化身技能暂时失效" : "当前尚未选用化身技能";
  const list = $("incarnation-list");
  const scroll = dialog.open ? list.scrollTop : 0;
  list.replaceChildren();
  for (const incarnation of incarnations) {
    const skill = incarnation.skills?.[0];
    if (!skill) continue;
    const general = roles.get(incarnation.role);
    const entry = element("section", "incarnation-entry");
    const detail = element("div", "incarnation-detail");
    const current = activeSkill?.id === skill.id && (!activeRole || activeRole === incarnation.role);
    detail.append(element("h3", "", skill.name + (current ? " · 生效中" : "")),
      element("p", "incarnation-source", general?.name ?? "武将资料暂缺"), element("p", "", skill.text));
    if (role !== "zuoci" && general) entry.append(heroPortrait(general));
    else entry.classList.add("incarnation-ability");
    entry.append(detail);
    list.append(entry);
  }
  if (!dialog.open) dialog.showModal();
  list.scrollTop = scroll;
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

function renderPlayedCards(event, { flip = false, quiet = false } = {}) {
  const board = $("played-cards");
  let faces = event?.cards ?? [];
  const covered = event?.type === "declare" || (event?.skill === "guhuo" && event.card && !event.rank && faces.length === 0);
  if (faces.length === 0 && (covered || (event?.card && event.rank > 0))) {
    faces = [event];
  } else if (faces.length === 0 && event?.type === "discard") {
    faces = Array.from({ length: event.count ?? 1 }, () => ({}));
  }
  board.classList.toggle("spread", faces.length > 1);
  board.replaceChildren();
  if (faces.length === 0) return;
  const animate = !quiet && !reducedMotion.matches;
  const skill = cards.get(event.skill)?.name ?? (event.skill ? skillDisplayName(event.skill) : "");
  for (const face of faces) {
    const card = cards.get(face.kind ?? face.card);
    const played = element("div", "played-card");
    let faceLabel = skill;
    if (covered) {
      played.classList.add("declared-card");
      faceLabel = event.type === "declare" ? `声明 · ${card?.name ?? "牌"}` : "牌面未公开";
      played.append(element("span", "skill-name", faceLabel));
    } else if (card) {
      played.classList.add(typeClass(card), card.id);
      const suit = suitNames[face.suit] ?? (face.suit === "red" ? "红色" : face.suit === "black" ? "黑色" : "无花色");
      faceLabel = `${card.name} · ${suit}${rankNames[face.rank] ?? ""}`;
      played.append(...buildCardFace(card, { suit: face.suit, rank: face.rank, showCorner: true, tableFace: true }));
      if (flip && animate) played.append(element("span", "judge-back"));
    } else if (event.type === "discard") {
      played.classList.add("declared-card");
      faceLabel = "牌面未公开的弃牌";
    } else {
      played.classList.add("skill-card");
      played.append(element("span", "skill-mark", skill.slice(0, 1) || "技"), element("span", "skill-name", skill));
    }
    played.setAttribute("role", "img");
    played.setAttribute("aria-label", faceLabel);
    if (animate) played.classList.add(flip ? "judge-card" : "pop");
    board.append(played);
  }
}

function renderGracePool(faces, canPick = false) {
  const row = $("grace-pool");
  if (faces && (faces.length !== row.childElementCount ||
    faces.some((face, i) => String(face.id ?? "") !== row.children[i].dataset.cardId))) {
    row.replaceChildren();
    row.style.setProperty("--grace-slots", Math.max(1, faces.length));
    for (const [i, face] of faces.entries()) {
      const info = cards.get(face.kind);
      if (!info) continue;
      const button = element("button", `played-card ${typeClass(info)} ${info.id}`);
      button.type = "button";
      button.dataset.cardId = face.id ?? "";
      button.dataset.face = `${face.kind}:${face.suit}:${face.rank}`;
      button.style.gridColumn = String(i + 1);
      button.title = `${info.name} · ${suitNames[face.suit] ?? ""}${rankNames[face.rank] ?? ""}`;
      button.setAttribute("aria-label", button.title);
      button.append(...buildCardFace(info, { suit: face.suit, rank: face.rank, showCorner: true, tableFace: true }));
      button.addEventListener("click", () => action("grace", { cardId: face.id }));
      row.append(button);
    }
  }
  for (const button of row.children) button.disabled = !canPick || !button.dataset.cardId;
}

function flyGraceCard(picked, target, duration) {
  const fx = $("combat-fx");
  const bounds = tableRect(fx);
  const from = tableRect(picked);
  const to = tableRect(target);
  const dx = to.left + to.width / 2 - from.left - from.width / 2;
  const dy = to.top + to.height / 2 - from.top - from.height / 2;
  const face = element("div", `${picked.className} grace-flight`);
  face.style.left = `${from.left - bounds.left}px`;
  face.style.top = `${from.top - bounds.top}px`;
  face.style.setProperty("--shown-card-width", `${from.width}px`);
  face.append(...picked.cloneNode(true).children);
  fx.append(face);
  const flight = face.animate([
    { transform: "none", opacity: 1 },
    { transform: `translate(${dx * .52}px, ${dy * .52 - 18}px) rotate(-6deg) scale(1.08)`, opacity: 1, offset: .54 },
    { transform: `translate(${dx}px, ${dy}px) scale(.52)`, opacity: 0 }
  ], { duration: combatTime(duration), easing: "cubic-bezier(.28,.2,.24,1)", fill: "forwards" });
  cardFlights.push(flight);
  flight.onfinish = () => face.remove();
}

function flyToCenter(origin) {
  const playedCards = [...$("played-cards").children];
  const anchors = playedCards.map(tableRect);
  for (const [i, played] of playedCards.entries()) {
    const anchor = anchors[i];
    const dx = origin.left + origin.width / 2 - anchor.left - anchor.width / 2;
    const dy = origin.top + origin.height / 2 - anchor.top - anchor.height / 2;
    cardFlights.push(played.animate([
      { transform: `translate(${dx}px, ${dy}px) rotate(-14deg) scale(.55)`, opacity: .25 },
      { transform: "translateY(-5px) rotate(3deg) scale(1.06)", opacity: 1, offset: .82 },
      { transform: "none", opacity: 1 }
    ], { duration: combatTime(620), delay: combatTime(Math.min(i, 7) * 36), easing: "cubic-bezier(.18,.71,.33,1)", fill: "backwards" }));
  }
}

function showCallout(message, detail = "", hold = 1850) {
  const callout = $("combat-callout");
  clearTimeout(calloutTimer);
  if (!message) {
    callout.classList.remove("show");
    callout.replaceChildren();
    return;
  }
  callout.replaceChildren(element("strong", "", message));
  if (detail) callout.append(element("span", "combat-callout-detail", detail));
  callout.classList.add("show");
  calloutTimer = setTimeout(() => callout.classList.remove("show"), combatTime(hold));
}

function markCombatSeat(seat, label, tone, origin = null, delay = 0) {
  const node = seatNode(seat)?.querySelector(".seat-card");
  if (!node) return;
  const fx = $("combat-fx");
  const bounds = tableRect(fx);
  const rect = tableRect(node);
  const x = rect.left + rect.width / 2 - bounds.left;
  const y = rect.top + rect.height / 2 - bounds.top;
  const marker = element("span", `combat-marker combat-${tone}`);
  marker.dataset.seat = seat;
  marker.style.left = `${rect.left - bounds.left}px`;
  marker.style.top = `${rect.top - bounds.top}px`;
  marker.style.width = `${rect.width}px`;
  marker.style.height = `${rect.height}px`;
  marker.style.setProperty("--fx-delay", `${reducedMotion.matches ? 0 : combatTime(delay)}ms`);
  marker.append(element("b", "combat-marker-label", label));
  if (origin && !reducedMotion.matches) {
    const fromX = origin.left + origin.width / 2 - bounds.left;
    const fromY = origin.top + origin.height / 2 - bounds.top;
    const ray = element("span", `combat-ray combat-${tone}`);
    ray.style.left = `${fromX}px`;
    ray.style.top = `${fromY}px`;
    ray.style.width = `${Math.hypot(x - fromX, y - fromY)}px`;
    ray.style.transform = `rotate(${Math.atan2(y - fromY, x - fromX)}rad)`;
    ray.style.setProperty("--fx-delay", `${combatTime(delay)}ms`);
    fx.append(ray);
  }
  fx.append(marker);
}

function showSkillFx(seat, skillName, duration) {
  const node = seatNode(seat)?.querySelector(".seat-card:not(.face-down)");
  const fx = $("combat-fx");
  if (!node || !fx || !skillName) return;
  const bounds = tableRect(fx);
  const rect = tableRect(node);
  const x = rect.left + rect.width / 2 - bounds.left;
  const y = rect.top + rect.height / 2 - bounds.top;
  const general = roles.get(room?.seats?.find((item) => item.seat === seat)?.role)?.name ?? "";
  const glow = element("span", "skill-fx-glow");
  glow.style.left = `${rect.left - bounds.left}px`;
  glow.style.top = `${rect.top - bounds.top}px`;
  glow.style.width = `${rect.width}px`;
  glow.style.height = `${rect.height}px`;
  const ring = element("span", "skill-fx-ring");
  ring.style.left = `${x}px`;
  ring.style.top = `${y}px`;
  glow.style.setProperty("--skill-fx-time", `${duration}ms`);
  ring.style.setProperty("--skill-fx-time", `${duration}ms`);
  const plate = element("div", "skill-fx");
  plate.style.left = `${x}px`;
  plate.style.top = `${y}px`;
  if (general) plate.append(element("span", "skill-fx-owner", general));
  plate.append(element("span", "skill-fx-name", skillName));
  fx.append(glow, ring, plate);
}

function flyCombatCards(from, to, count, duration) {
  if (!from || !to || count < 1) return;
  const fx = $("combat-fx");
  const bounds = tableRect(fx);
  const origin = tableRect(from);
  const fromDeck = from.id === "round-badge-pile";
  if (fromDeck) {
    const glow = element("span", "combat-deck-glow");
    glow.style.left = `${origin.left - bounds.left}px`;
    glow.style.top = `${origin.top - bounds.top}px`;
    glow.style.width = `${origin.width}px`;
    glow.style.height = `${origin.height}px`;
    fx.append(glow);
  }
  if (reducedMotion.matches) return;
  const dest = tableRect(to);
  const x = origin.left + origin.width / 2;
  const y = origin.top + origin.height / 2;
  const dx = dest.left + dest.width / 2 - x;
  const dy = dest.top + dest.height / 2 - y;
  const travel = fromDeck ? Math.min(850, duration * .55) : Math.min(740, duration * .62);
  const interval = fromDeck ? Math.min(128, duration * .065) : Math.min(95, duration * .045);
  for (let i = 0; i < Math.min(count, 8); i++) {
    const back = element("span", "combat-card-back combat-flight");
    if (fromDeck) back.classList.add("from-deck");
    back.style.left = `${x - bounds.left}px`;
    back.style.top = `${y - bounds.top}px`;
    fx.append(back);
    back.animate([
      { transform: fromDeck ? "scale(.52)" : "scale(.65) rotate(-12deg)", opacity: fromDeck ? 1 : 0 },
      { transform: fromDeck ? "translateY(-7px) scale(.9) rotate(-8deg)" : "scale(1) rotate(0deg)", opacity: 1, offset: .15 },
      { transform: `translate(${dx * .55}px, ${dy * .55 - 14}px) rotate(9deg)`, opacity: 1, offset: .62 },
      { transform: `translate(${dx}px, ${dy}px) scale(.45) rotate(17deg)`, opacity: 0 }
    ], { duration: combatTime(travel), delay: combatTime(i * interval), easing: "ease-in-out", fill: fromDeck ? "forwards" : "both" });
  }
}

function animateCombat() {
  const queued = combatQueue.shift();
  const { event, handOrigin } = queued;
  const playback = { timer: 0 };
  activeCombat = playback;
  const cue = queued.cue ?? prepareCombatCue(event);
  const next = combatQueue[0];
  if (next) next.cue ??= prepareCombatCue(next.event);
  // 牌面与特效按结算时长推进，录音可以在下一段画面出现后继续播放。
  const scale = actionTimeScale();
  setCombatScale(scale);
  const duration = event.durationMs ?? 1850;
  const previousAutoPass = activeAutoPass;
  activeAutoPass = event.type === "auto-pass" ? event : null;
  if (Number.isFinite(event.hp) || event.type === "defeat") renderSeats();
  const src = seatOf(event.source);
  const dst = seatOf(event.target);
  const targets = (event.targets ?? (event.type === "area" || dst < 0 ? [] : [event.target])).map(seatOf);
  const sourceName = seatName(src);
  const targetName = seatName(dst);
  const targetNames = targets.map(seatName).filter(Boolean).join("、");
  const sourceCard = seatNode(src)?.querySelector(".seat-card");
  const targetCard = seatNode(dst)?.querySelector(".seat-card");
  const card = cards.get(event.card);
  const cardName = card?.name ?? "";
  const skill = cards.get(event.skill)?.name ?? (event.skill ? skillDisplayName(event.skill) : "");
  const against = cards.get(event.against)?.name ?? (event.against === "luanwu" ? "乱武" : event.against === "tiaoxin" ? "挑衅" : "");
  const name = cardName ? `「${cardName}」` : "";
  const sourceSkill = skill ? `「${skill}」` : "";
  const count = event.count ?? 1;
  const slot = $("played-cards");
  const gracePool = $("grace-pool");
  const deck = $("round-badge-pile");
  const fx = $("combat-fx");
  const calm = reducedMotion.matches;
  let message = "";
  let detail = "";
  fx.replaceChildren();
  for (const flight of cardFlights.splice(0)) flight.cancel();
  if (gracePool.childElementCount && slot.childElementCount) renderPlayedCards(null);

  switch (event.type) {
    case "opening-draw":
    case "draw":
    case "deal":
      message = event.type === "deal" ? `房主给 ${targetName} 发了 ${count} 张牌`
        : event.type === "opening-draw" ? `${targetName} 获得 ${count} 张起始手牌`
        : `${targetName} 从牌堆摸了 ${count} 张牌`;
      flyCombatCards(deck, targetCard, count, duration);
      markCombatSeat(dst, `+${count} 张`, "draw", null, Math.min(450, duration * .28));
      break;
    case "turn":
      message = `第 ${count} 回合 · ${targetName}`;
      detail = event.detail ?? "";
      markCombatSeat(dst, event.detail ? "跳过回合" : "回合开始", "source");
      break;
    case "stage":
      message = `${targetName} 进入决战阶段`;
      detail = "重置体力与手牌";
      markCombatSeat(dst, "决战", "attack");
      break;
    case "discard":
      message = event.detail === "重铸" ? `${sourceName} 重铸了${name}`
        : event.detail === "移去「逆」" ? `${sourceName} 移去了${targetName}的 ${count} 张「逆」`
        : src !== dst ? `${sourceName} 弃置了 ${targetName} 的${name || ` ${count} 张牌`}`
        : `${sourceName} 弃置了${name || ` ${count} 张牌`}`;
      detail = sourceSkill;
      renderPlayedCards(event, { quiet: true });
      if (!calm && (handOrigin || targetCard)) flyToCenter(handOrigin ?? tableRect(targetCard));
      markCombatSeat(dst, `−${count} 张`, "source");
      break;
    case "give":
    case "take":
      if (event.type === "take" && event.against === "amazing_grace") {
        message = `${targetName} 选取了${name}`;
        detail = `${suitNames[event.suit] ?? ""}${rankNames[event.rank] ?? ""}`;
        const picked = [...gracePool.children].find((button) => event.cardId && button.dataset.cardId
          ? Number(button.dataset.cardId) === event.cardId
          : button.dataset.face === `${event.card}:${event.suit}:${event.rank}`);
        const flightDuration = Math.min(940, duration * .72);
        const flying = picked && targetCard && !calm;
        if (flying) flyGraceCard(picked, targetCard, flightDuration);
        picked?.remove();
        markCombatSeat(dst, "收下选牌", "draw", null, flying ? flightDuration - 100 : 0);
        break;
      }
      if (event.type === "take") {
        message = `${targetName} 获得了${name}`;
      } else if (event.skill === "rende" || event.skill === "qingjian" || event.skill === "haoshi") {
        message = `${sourceName} 交给 ${targetName} ${count} 张牌`;
      } else {
        message = `${targetName} 获得了 ${sourceName} 的${name || ` ${count} 张牌`}`;
      }
      detail = sourceSkill || (against ? `来自「${against}」` : "");
      if (card) renderPlayedCards(event, { quiet: true });
      flyCombatCards(event.type === "take" ? (slot.childElementCount ? slot : slot.parentElement) : sourceCard, targetCard, count, duration);
      markCombatSeat(dst, `+${count} 张`, "draw", null, 240);
      break;
    case "effect": {
      message = `${name} · ${targetName}`;
      detail = event.detail ?? (event.card === "savage_assault" ? "打出「杀」或承受伤害"
        : event.card === "archery_attack" ? "打出「闪」或承受伤害" : "开始结算");
      if (event.card === "amazing_grace" && gracePool.childElementCount) {
        message = `${targetName} 选牌`;
        detail = "";
        markCombatSeat(dst, "选牌", "target", tableRect(gracePool));
        break;
      }
      if (event.cards?.length || (card && event.rank > 0)) renderPlayedCards(event, { quiet: true });
      const hostile = event.card === "savage_assault" || event.card === "archery_attack";
      markCombatSeat(dst, event.detail || "结算", hostile ? "attack" : "target", card ? tableRect(slot) : null);
      break;
    }
    case "blocked":
      message = skill ? `${sourceName} 发动${sourceSkill}` : `${name}对 ${targetName} 无效`;
      detail = skill ? `${name}对 ${targetNames} 无效` : event.detail ?? "";
      for (const target of targets) markCombatSeat(target, "无效", "guard");
      break;
    case "damage":
    case "loss":
      message = event.type === "damage" ? `${targetName} 受到 ${count} 点伤害` : `${targetName} 失去 ${count} 点体力`;
      if (event.type === "damage") detail = [src !== dst && sourceName, name].filter(Boolean).join(" · ");
      markCombatSeat(dst, `−${count} 体力`, "damage");
      break;
    case "heal":
      message = `${targetName} 回复 ${count} 点体力`;
      markCombatSeat(dst, `+${count} 体力`, "heal");
      break;
    case "defeat":
      message = `${targetName} 阵亡`;
      markCombatSeat(dst, "阵亡", "damage");
      break;
    case "auto-pass":
      markCombatSeat(src, src === mySeat() ? "自动跳过" : "跳过", "guard");
      break;
    case "pass":
      message = `${sourceName} ${event.detail ?? "跳过响应"}`;
      if (against && src !== dst) detail = `${targetName} ·「${against}」`;
      markCombatSeat(src, "跳过", "guard");
      break;
    case "pool":
      message = `${sourceName} 为${name}亮出了 ${count} 张牌`;
      if (event.card === "amazing_grace") {
        renderPlayedCards(null);
        renderGracePool(event.cards ?? []);
      } else if (event.cards?.length) renderPlayedCards(event);
      markCombatSeat(src, "亮牌", "source");
      break;
    case "grace-clear":
      renderGracePool([]);
      message = `「五谷丰登」剩余 ${count} 张牌进入弃牌堆`;
      break;
    case "judge":
    case "replace":
    case "reveal": {
      if (event.cards?.length) {
        message = `${sourceName} ${sourceSkill ? `以${sourceSkill}` : ""}${event.detail ?? "亮出牌面"}`;
        detail = `${event.cards.length} 张牌`;
        renderPlayedCards(event);
        markCombatSeat(src, "亮牌", "guard");
        break;
      }
      const face = `${suitNames[event.suit] ?? ""}${rankNames[event.rank] ?? ""}${name}`;
      const judge = event.type === "judge";
      const replace = event.type === "replace";
      const verb = replace ? "替换判定牌" : "亮出牌面";
      message = judge ? `${targetName} 判定` : `${sourceName} ${event.detail ?? (sourceSkill ? `以${sourceSkill}${verb}` : verb)}`;
      detail = face;
      renderPlayedCards(event, { flip: true });
      markCombatSeat(dst, event.type === "reveal" ? "亮牌" : "判定", "guard");
      break;
    }
    case "lightning":
      message = `${targetName} 被「闪电」命中`;
      markCombatSeat(dst, "闪电", "guard");
      if (targetCard && !calm) {
        const rect = tableRect(targetCard);
        const bounds = tableRect(fx);
        const bolt = element("span", "lightning-bolt");
        bolt.style.left = `${rect.left + rect.width / 2 - bounds.left}px`;
        bolt.style.top = `${rect.top + rect.height * .15 - bounds.top}px`;
        bolt.style.height = `${Math.max(180, rect.height * 1.6)}px`;
        bolt.append(element("span", "lightning-bolt-core"));
        fx.append(bolt);
      }
      break;
    case "move":
      message = `${sourceName} 的${name}移到 ${targetName}`;
      renderPlayedCards(event, { quiet: true });
      if (sourceCard && !calm) flyToCenter(tableRect(sourceCard));
      markCombatSeat(dst, "移入判定区", "target", tableRect(slot), 400);
      break;
    case "skill":
      message = `${sourceName} 发动${sourceSkill}`;
      showSkillFx(src, skill, duration);
      break;
    default: {
      const declaration = event.type === "declare";
      const defensive = event.card === "jink" || event.response && ["savage_assault", "archery_attack", "duel"].includes(event.against);
      const equip = card && equipTypes.has(card.type);
      const attack = ["savage_assault", "archery_attack", "slash", "fire_slash", "thunder_slash", "duel"].includes(event.card);
      const tone = defensive || event.card === "nullification" ? "guard" : attack ? "attack" : "target";
      const verb = event.response ? "打出" : equip ? (src === dst ? "装备" : "为目标装备") : "使用";
      if (declaration) message = `${sourceName} 发动${sourceSkill}，声明${name}`;
      else if (event.detail) message = `${sourceName} 发动${sourceSkill}，${event.detail}`;
      else if (card) message = `${sourceName} ${skill ? `以${sourceSkill}` : ""}${verb}${name}`;
      else message = `${sourceName} 发动${sourceSkill}`;
      if (event.response && against) {
        detail = event.card === "nullification" ? `应对「${against}」对 ${targetName} 的效果`
          : `响应「${against}」${defensive || !targetName ? "" : ` · 目标 ${targetName}`}`;
      } else if (!declaration && targets.length > 0 && (targets.length > 1 || src !== dst)) {
        detail = `目标 · ${targetNames}`;
      } else if (event.type === "area" && targets.length === 0) detail = "没有有效目标";
      if (card || declaration || event.cards?.length) {
        renderPlayedCards(event, { quiet: true });
        if (!calm && (handOrigin || sourceCard)) flyToCenter(handOrigin ?? tableRect(sourceCard));
      }
      if (defensive || declaration) {
        markCombatSeat(src, declaration ? "声明" : "响应", tone, null, 260);
      } else {
        const showSource = !targets.includes(src) && src >= 0;
        if (showSource) markCombatSeat(src, card && !event.response ? "出牌" : event.response ? "响应" : "发动", "source");
        const anchor = card && slot.childElementCount ? tableRect(slot) : null;
        for (const [i, target] of targets.entries()) {
          const label = target === src ? (event.response ? "响应" : equip ? "装备" : card ? "使用" : "发动")
            : event.card === "collateral" ? (i % 2 === 0 ? "持刀者" : "被攻击者") : "目标";
          const delay = 460 + i * 65;
          markCombatSeat(target, label, tone, anchor, delay);
          if (!calm && attack && target !== src) {
            const node = seatNode(target)?.querySelector(".seat-card");
            if (!node) continue;
            const rect = tableRect(node);
            const bounds = tableRect(fx);
            const strike = element("span", `combat-slash fx-${fxKeyFor(card)}`);
            strike.style.left = `${rect.left + rect.width / 2 - bounds.left}px`;
            strike.style.top = `${rect.top + rect.height / 2 - bounds.top}px`;
            strike.style.setProperty("--fx-delay", `${combatTime(delay)}ms`);
            strike.append(element("span", "combat-glyph", cardName.slice(0, 1)));
            fx.append(strike);
          }
        }
      }
      break;
    }
  }

  showCallout(message, detail, duration + 350);
  void playCombatCue(cue, scale, playback);
  playback.timer = setTimeout(() => {
    activeCombat = null;
    fx.replaceChildren();
    if (combatQueue.length && !settingsOpen && !adminOpen && !document.hidden) animateCombat();
    else {
      activeAutoPass = null;
      setCombatScale();
      render();
      void syncRoom();
    }
  }, combatTime(duration));
  if (activeAutoPass || previousAutoPass) renderMatch();
}

function renderRoundBadge() {
  const badge = $("round-badge");
  const show = Boolean(room) && room.phase !== "waiting" && room.phase !== "choosing";
  badge.hidden = !show;
  if (!show) return;
  $("round-badge-round").textContent = room.phase === "finished" ? "对局结束" : `第 ${room.turnNumber} 回合`;
  $("round-badge-deck").textContent = `牌堆 ${room.deckCount} 张`;
  const hulao = room.hulao;
  const hulaoStatus = $("hulao-status");
  hulaoStatus.hidden = !hulao;
  if (hulao) {
    const phase = hulao.stage === 2 ? "决战" : "守关";
    hulaoStatus.textContent = `${phase} · 洗牌 ${Math.min(2, hulao.reshuffles)}/2 · ${hulao.rallyUsed ? "救援已用" : "可救回一人"}`;
  }
}

function renderTable(discardPrompt) {
  const done = room.phase === "finished";
  const seats = room.seats ?? [];
  const current = seats.find((seat) => seat.inTurn);
  const active = room.phase === "playing" && room.yourTurn && !room.pending && !room.you.dead;
  const responding = !done && room.responding;
  let title = "";
  let note = "";

  let responseTitle = responseTitles[room.pendingKind];
  if (room.pendingName && cards.has(room.pendingDeclared) && !["nullify", "dying", "fenwei", "tianxiang"].includes(room.pendingKind)) {
    responseTitle = room.pendingKind === "guhuo" ? `蛊惑声明「${room.pendingName}」` : `应对「${room.pendingName}」`;
  }
  if (room.pendingKind === "prompt") responseTitle = room.promptName ? `${room.promptName} · 请选择` : "技能询问";
  if (room.phase === "choosing") {
    title = "选择武将";
    note = "锁定武将后等待其余席位。";
  } else if (activeAutoPass) {
    const responder = seatOf(activeAutoPass.source);
    title = activeAutoPass.detail || responseTitles[activeAutoPass.against] || "响应询问";
    note = responder === mySeat() ? "已自动跳过本次响应" : `${seatName(responder)} 已跳过本次响应`;
  } else if (playingEffects() && (active || responding || done)) {
    title = "正在展示行动";
    note = done ? "本次结算完成后显示战果。" : "效果播放完毕后可继续。";
  } else if (done) {
    title = room.won ? "对局胜利" : "对局结束";
    if (room.debugEnded) note = "房主已通过调试模式结束本局。";
    else if (room.hulao) note = room.won ? "联军攻破虎牢关。" : "吕布守住虎牢关。";
    else if (room.surrendered) note = "已有一方认输。";
    else if (room.threeVThree?.timedOut) note = "对局已按旧版限时规则裁定。";
    else note = "一方武将全部阵亡。";
  } else if (room.debugPausedAt && !active && !responding) {
    title = "对局已暂停";
    if (!room.isHost) note = "等待房主继续对局。";
    else if (room.pending && !room.pendingKind) note = "继续后将处理当前结算。";
    else if (room.debugCanStep) note = "可让电脑响应一步，查看当前结算。";
    else if (room.pending) note = `继续后由 ${seatName(room.pendingTargetSeat)} 响应。`;
    else if (!room.you.dead) note = "可切到自己的回合试牌。";
  } else if (areaMove) {
    title = `${areaMove.name} · 选择结算方向`;
    note = "逆时针从下家开始，顺时针从上家开始。";
  } else if (discardPrompt && selectedSkill) {
    title = `还需弃 ${selectedSkill.max} 张`;
    if (room.pendingDeclared === "yongsi") title = `庸肆 · ${title}`;
    if (selectedSkill.equipment) note = "可选手牌或装备";
  } else if (responding) {
    title = responseTitle ?? "完成响应";
    const asksForJink = ["strike", "archery"].includes(room.pendingKind);
    const asksForSlash = ["savage", "duel"].includes(room.pendingKind);
    if (asksForJink) title = "请打出【闪】";
    else if (asksForSlash) title = "请打出【杀】";
    const hasResponse = room.hand.some((card) => card.playable) || room.responseEquipment?.length || room.skills?.length;
    const longdan = room.skills?.find((skill) => ["longdan", "longdan_jie"].includes(skill.id));
    if (room.canQuestion) note = "选择质疑翻牌，或让声明生效。";
    else {
      note = hasResponse ? "选择可用的响应牌或技能，也可以直接结算。" : "没有可用响应，请直接结算。";
      if (asksForJink) note = longdan?.choice === "jink" ? "龙胆可将【杀】当【闪】。" : "";
      else if (asksForSlash) note = longdan?.choice === "slash" ? "龙胆可将【闪】当【杀】。" : "";
      if (room.pendingKind === "prompt") note = room.promptText ?? "请完成选择。";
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
      if (room.pendingKind === "dying") {
        if (room.pendingAimSeat !== mySeat()) note = "使用桃救援，或不救。";
        else if (room.skills?.some(({ id }) => id === "niepan" || id === "fuli")) {
          note = "可用牌或限定技自救。放弃本次自救会保留限定技次数。";
        } else note = "使用合规的桃或酒自救，或放弃自救。";
      }
      if (room.pendingKind === "grace") note = "点击桌面上的一张亮牌。";
      if (room.pendingKind === "double_sword") note = "弃置一张手牌，或让对方摸一张牌。";
      if (room.pendingKind === "double-sword-invoke") note = `可令 ${seatName(room.pendingAimSeat)} 弃一张手牌或让你摸一张牌。`;
      if (room.pendingKind === "blade") note = `选一张可当杀的牌，追击 ${seatName(room.pendingAimSeat)}。`;
      if (room.pendingKind === "axe") note = "选择两张手牌或其他装备，让这张杀命中。";
      if (room.pendingKind === "ice_sword") note = "可防止这次伤害，改为随机弃置目标两张手牌或装备。";
      if (room.pendingKind === "kylin_bow") note = "可选择弃置目标的一张坐骑，再结算伤害。";
      if (room.skills?.some((skill) => skill.id === "eight_diagram" || skill.id === "bazhen")) {
        note = "可选择判定，也可直接打出闪。";
      }
      if (room.pendingGuards > 1) note += `需连续打出 ${room.pendingGuards} 张闪。`;
      if (room.pendingDamage) note += `基础伤害 ${room.pendingDamage} 点。`;
    }
    if (room.autoPass) note = "正在自动跳过本次响应。";
  } else if (room.pending && !room.pendingKind) {
    title = "正在结算";
  } else if (room.pending) {
    const responder = seatName(room.pendingTargetSeat) || "对手";
    title = room.pendingKind === "grace" ? `等待 ${responder} 选牌` : `等待 ${responder} 响应`;
    note = responseTitle ?? "对方正在响应。";
  } else if (room.you.dead) {
    title = "你已阵亡";
    note = room.hulao && !room.hulao.rallyUsed ? "队友仍可用本局的共享救援让你返回。" : "观战中，队友仍在作战。";
  } else if (active) {
    const menuName = skillMenu && room.you.skills?.find((skill) => skill.id === skillMenu)?.name;
    if (selectedSkill) title = `发动${selectedSkill.name}`;
    else if (menuName) title = `${menuName} · 请选择`;
    else if (room.canDraw) title = "摸牌阶段";
    else if (!room.skipPlay || room.earlyPlay) title = "出牌阶段";
  } else if (current) {
    title = `${seatName(current.seat)} 的回合`;
    note = current.bot ? "电脑正在行动。" : "等待其行动。";
  } else {
    title = "等待开局";
  }
  if (selectedSkill && !discardPrompt && !areaMove && !activeAutoPass) {
    note = selectedSkill.targets
      ? `${selectedSkill.text} 已选 ${skillCards.size} 张牌、${targeting?.selectedTargets?.length ?? 0}/${selectedSkill.targets} 名角色`
      : `${selectedSkill.text} 已选择 ${skillCards.size}/${selectedSkill.max || selectedSkill.cards} 张`;
  }
  const turnTitle = $("turn-title");
  turnTitle.textContent = title;
  turnTitle.hidden = !title;
  const automaticRescue = activeAutoPass?.against === "dying";
  const dyingSeat = automaticRescue ? seatOf(activeAutoPass.target)
    : !done && room.pendingKind === "dying" && room.pending ? room.pendingAimSeat : -1;
  const dying = seats.find((seat) => seat.seat === dyingSeat);
  const peachesNeeded = dying ? Math.max(0, automaticRescue ? activeAutoPass.count ?? 0 : 1 - dying.hp) : 0;
  const rescue = $("dying-peaches");
  rescue.hidden = peachesNeeded === 0;
  rescue.textContent = peachesNeeded > 0 ? `${dying.isYou ? "你" : seatName(dying.seat)} 还需 ${peachesNeeded} 张桃` : "";
  const turnNote = $("turn-note");
  turnNote.textContent = note;
  turnNote.hidden = !note || (Boolean(targeting) && !activeAutoPass);
  turnTitle.parentElement.classList.toggle("active", active || responding || done || Boolean(activeAutoPass));
  $("hand-count").textContent = `手牌 ${room.hand.length}${discardPrompt ? "" : `/${room.handLimit}`}`;
  renderRoundBadge();
}

function toggleSkillCard(id) {
  if (!selectedSkill) return;
  if (selectedSkill.allowedCards && !selectedSkill.allowedCards.includes(id)) return;
  const max = selectedSkill.max || selectedSkill.cards;
  if (skillCards.has(id)) skillCards.delete(id);
  else {
    if (max === 1) skillCards.clear();
    if (skillCards.size < max) skillCards.add(id);
  }
  if (selectedSkill.targets && targeting) {
    targeting.cardIds = [...skillCards];
    targeting.selectedTargets = [];
    targeting.candidates = targetCandidates(targeting, targeting.aim).map((seat) => seat.seat);
  }
  renderMatch();
}

function validSkillSelection() {
  if (!selectedSkill) return false;
  const min = selectedSkill.max ? selectedSkill.min ?? 0 : selectedSkill.cards;
  const max = selectedSkill.max || selectedSkill.cards;
  if (skillCards.size < min || skillCards.size > max) return false;
  if (!selectedSkill.targets) return true;
  const chosen = targeting?.selectedTargets ?? [];
  if (chosen.length < (selectedSkill.allowNoTargets ? 0 : selectedSkill.minTargets ?? selectedSkill.targets) || chosen.length > selectedSkill.targets) return false;
  if (selectedSkill.id !== "dimeng") return true;
  const first = room.seats.find((seat) => seat.seat === chosen[0]);
  const second = room.seats.find((seat) => seat.seat === chosen[1]);
  return Boolean(first && second && skillCards.size === Math.abs(first.handCount - second.handCount));
}

function renderHand() {
  const hand = $("hand");
  const scroll = hand.scrollLeft;
  const focusedCard = document.activeElement?.dataset.cardId;
  const prompt = room.responding && room.pendingKind === "prompt" ? room.pendingDeclared : "";
  const pindianPrompt = prompt === "zhuikong" || prompt === "pindian";
  const fireChoice = fireAttackChoices.get(prompt);
  const directPrompt = (pindianPrompt || fireChoice) && room.skills?.length === 1 && room.skills[0].cards === 1 ? room.skills[0] : null;
  const handSkill = selectedSkill ?? directPrompt;
  hand.replaceChildren();
  if (!room.hand.length) hand.append(element("p", "empty-hand", room.you.dead ? "已阵亡" : "当前没有手牌"));
  for (const c of room.hand) {
    const info = cards.get(c.kind);
    const button = element("button", `hand-card ${typeClass(info)} ${info.id}`);
    button.type = "button";
    button.dataset.cardId = c.id;
    const allowed = !handSkill?.allowedCards || handSkill.allowedCards.includes(c.id);
    const selectable = handSkill ? allowed : c.playable || c.canRecast;
    button.disabled = busy || playingEffects() || Boolean(areaMove) || room.you.dead || !selectable ||
      c.id === selectedSkill?.excludedCard || (selectedSkill?.id === "hulao-recast" && info.type !== "weapon");
    let badge = "";
    const wineReason = !selectedSkill && c.kind === "analeptic" ? c.blockedReason : "";
    if (!selectedSkill && !room.responding && c.kind === "analeptic") {
      if (c.playable) badge = "饮酒";
      else if (wineReason) badge = "不可饮酒";
    }
    if (prompt === "hand-discard" && c.discardExempt) badge = "不计入上限";
    if (room.responding && c.playable) badge = room.pendingKind === "dying" ? (room.pendingAimSeat === mySeat() ? "自救" : "救援") : room.pendingKind === "nullify" ? "无懈" : "应对";
    if (pindianPrompt && handSkill) badge = "拼点";
    if (fireChoice && allowed) badge = `可${fireChoice}`;
    button.append(...buildCardFace(info, { suit: c.suit, rank: c.rank, badge, tableFace: true }));
    button.title = `${info.name}：${info.text}${wineReason ? `\n${wineReason}` : ""}`;
    button.setAttribute("aria-label", `${info.name} ${suitNames[c.suit] ?? ""}${rankNames[c.rank] ?? ""}${wineReason ? `，${wineReason}` : ""}`);
    const selected = selectedSkill ? skillCards.has(c.id) : targeting?.canRecast && targeting.cardId === c.id;
    button.classList.toggle("selected", Boolean(selected));
    if (handSkill || c.canRecast) button.setAttribute("aria-pressed", String(Boolean(selected)));
    button.addEventListener("click", () => {
      if (handSkill) {
        selectedSkill ??= handSkill;
        toggleSkillCard(c.id);
        return;
      }
      if ((!c.playable && !c.canRecast) || busy) return;
      if (c.canRecast) {
        beginTarget({ type: "card", cardId: c.id, targetCount: c.maxTargets ?? 0, minTargets: 0,
          eligibleTargets: c.eligibleTargets ?? [], canRecast: true }, "any", info.name);
        return;
      }
      if (room.responding && room.pendingKind === "luanwu") {
        beginTarget({ type: "card", cardId: c.id, eligibleTargets: room.pendingTargets }, "any", "乱武·杀");
        return;
      }
      if (!room.responding && targetedCards.has(c.kind)) {
        const slashTargets = c.maxTargets ?? (slashKinds.has(c.kind) && room.tianyiWon && room.twoVTwo ? 2 : 1);
        const collateral = c.kind === "collateral";
        beginTarget({ type: "card", cardId: c.id, targetCount: collateral ? 2 : slashTargets,
          minTargets: slashTargets > 1 ? 1 : undefined, eligibleTargets: c.eligibleTargets,
          collateral, extraTarget: c.extraTarget }, "any", info.name);
        return;
      }
      if (room.threeVThree && !room.responding && directedCards.has(c.kind)) {
        chooseAreaDirection("play", { cardId: c.id }, info.name, tableRect(button));
        return;
      }
      action("play", { cardId: c.id }, tableRect(button));
    });
    hand.append(button);
  }
  hand.scrollLeft = scroll;
  if (focusedCard) hand.querySelector(`[data-card-id="${focusedCard}"]`)?.focus({ preventScroll: true });
}

function renderCardPicker() {
  const box = $("grace-pick");
  const cardsBox = $("grace-cards");
  const area = room.responding && room.areaPick;
  const showRevealed = room.pendingKind === "gongxin" && room.responding;
  const skillPool = room.responding && room.promptPool?.length;
  const pool = skillPool ? room.promptPool : showRevealed ? room.revealedHand ?? [] : [];
  const opening = box.hidden;
  const locked = busy || playingEffects();
  const focusedChoice = document.activeElement?.dataset.areaChoice;
  const focusedCard = cardsBox.contains(document.activeElement) ? document.activeElement.dataset.cardId : null;
  const scroll = box.scrollLeft;
  box.hidden = Boolean(room.autoPass) || playingEffects() || (!area && pool.length === 0);
  box.setAttribute("aria-label", showRevealed ? "仅你可见的目标手牌" : "可选牌");
  cardsBox.replaceChildren();
  if (box.hidden) return;
  const groups = area ? [
    { name: "手牌区", handCount: area.hand?.length ? undefined : area.handCount, cards: area.hand ?? [] },
    { name: "装备区", cards: area.equipment ?? [] },
    { name: "判定区", cards: area.delayed ?? [] }
  ].filter((group) => group.cards.length || group.handCount) : [{ cards: pool }];
  for (const group of groups) {
    let row = cardsBox;
    if (area) {
      const zone = element("section", "area-pick-zone");
      zone.append(element("h3", "area-pick-heading", `${group.name} · ${group.handCount ?? group.cards.length} 张`));
      row = element("div", "area-pick-row");
      zone.append(row);
      cardsBox.append(zone);
    }
    for (let slot = 1; slot <= (group.handCount ?? 0); slot++) {
      const button = element("button", "hand-card combat-card-back");
      button.type = "button";
      button.disabled = locked;
      button.dataset.areaChoice = `hand:${slot}`;
      button.setAttribute("aria-label", `第 ${slot} 张手牌`);
      button.addEventListener("click", () => action("skill", { skill: "area-pick", choice: button.dataset.areaChoice }));
      row.append(button);
    }
    for (const c of group.cards) {
      const info = cards.get(c.kind);
      const button = element(showRevealed ? "div" : "button", `hand-card ${typeClass(info)} ${info.id}`);
      if (!showRevealed) {
        button.type = "button";
        button.disabled = locked;
        if (area) {
          button.dataset.areaChoice = String(c.id);
          button.addEventListener("click", () => action("skill", { skill: "area-pick", choice: button.dataset.areaChoice }));
        } else if (skillPool) {
          const usableSkills = room.skills.filter((skill) => (skill.max || skill.cards) && skill.allowedCards?.includes(c.id));
          button.disabled ||= usableSkills.length === 0;
          button.classList.toggle("selected", skillCards.has(c.id));
          button.setAttribute("aria-pressed", String(skillCards.has(c.id)));
          button.addEventListener("click", () => {
            if (!selectedSkill && usableSkills.length === 1) selectedSkill = usableSkills[0];
            toggleSkillCard(c.id);
          });
        }
      }
      button.dataset.cardId = c.id;
      button.append(...buildCardFace(info, { suit: c.suit, rank: c.rank }));
      if (area) button.append(element("span", "area-pick-card-name", info.name));
      button.title = `${info.name}：${info.text}`;
      button.setAttribute("aria-label", `${info.name} ${suitNames[c.suit] ?? ""}${rankNames[c.rank] ?? ""}`);
      row.append(button);
    }
  }
  box.scrollLeft = opening ? 0 : scroll;
  if (area && !locked) {
    const focus = opening ? cardsBox.querySelector("button")
      : focusedChoice && cardsBox.querySelector(`[data-area-choice="${focusedChoice}"]`);
    focus?.focus({ preventScroll: true });
  } else if (focusedCard && !locked) {
    cardsBox.querySelector(`[data-card-id="${focusedCard}"]`)?.focus({ preventScroll: true });
  }
}

function renderSkillButtons(available, inActions, locked) {
  const rail = $("skills");
  const options = $("turn-skill-options");
  const railScroll = rail.scrollTop;
  const optionScroll = options.scrollLeft;
  const ownSkills = room.you.skills ?? [];
  const activeGroups = new Map();
  const responseRail = (skill) => room.responding && ["longdan", "longdan_jie"].includes(skill.id);
  for (const skill of available) {
    if (inActions && !responseRail(skill)) continue;
    if (!activeGroups.has(skill.id)) activeGroups.set(skill.id, []);
    activeGroups.get(skill.id).push(skill);
  }

  const skillButton = (skill, inline, opensMenu = false) => {
    const selected = selectedSkill?.id === skill.id && selectedSkill?.choice === skill.choice;
    const pressed = opensMenu ? skillMenu === skill.id : selected;
    let name = skill.name;
    if (opensMenu) {
      name = ownSkills.find((item) => item.id === skill.id)?.name ?? skill.name.split("·")[0].trim();
    } else if (inline && skill.id === "prompt") {
      name = skill.choice || (room.promptSkip ? skill.name : skill.targets ? "选择目标" : skill.cards || skill.max ? "选择牌" : "继续");
    }
    const countHint = skill.max > (skill.min ?? 0) ? `选 ${skill.min ?? 0}–${skill.max} 张` : skill.cards ? `选 ${skill.cards} 张` : "";
    const button = element("button", `skill-btn${pressed ? " active" : ""}`, name);
    if (countHint && !opensMenu) button.append(element("span", "skill-card-count", countHint));
    button.type = "button";
    button.disabled = locked;
    const incarnation = inline && room.pendingDeclared === huashenPrompt && room.you.incarnations?.find((item) => item.choice === skill.choice);
    button.title = incarnation?.skills?.[0]?.text ?? skill.text;
    if (opensMenu) {
      button.setAttribute("aria-expanded", String(pressed));
      button.setAttribute("aria-controls", options.id);
    } else {
      button.setAttribute("aria-pressed", String(pressed));
    }
    button.addEventListener("click", () => {
      if (locked) return;
      selectedSkill = null;
      targeting = null;
      skillCards.clear();
      if (opensMenu) {
        skillMenu = pressed ? "" : skill.id;
        renderMatch();
        if (skillMenu) options.querySelector("button")?.focus({ preventScroll: true });
        return;
      }
      if (!inline) skillMenu = "";
      if (selected) {
        renderMatch();
        return;
      }
      button.animate([{ transform: "scale(1)" }, { transform: "scale(1.08)" }, { transform: "scale(1)" }],
        { duration: 220 * actionTimeScale(), easing: "ease-out" });
      if (!skill.cards && !skill.max && !skill.targets) {
        sendSkill(skill, []);
        return;
      }
      selectedSkill = skill;
      if (skill.targets) sendSkill(skill, []);
      else renderMatch();
    });
    return button;
  };

  rail.replaceChildren();
  for (const group of activeGroups.values()) {
    rail.append(skillButton(group[0], false, group.length > 1));
  }
  for (const skill of ownSkills) {
    if (activeGroups.has(skill.id)) continue;
    const button = element("button", "skill-btn", skill.name);
    button.type = "button";
    button.disabled = true;
    button.title = `${skill.text}\n当前不可主动发动`;
    rail.append(button);
  }
  rail.scrollTop = railScroll;

  const choices = inActions ? available.filter((skill) => !responseRail(skill)) : activeGroups.get(skillMenu) ?? [];
  options.replaceChildren(...choices.map((skill) => skillButton(skill, true)));
  options.hidden = choices.length === 0;
  options.scrollLeft = optionScroll;
}

function renderMatch() {
  const done = room.phase === "finished";
  const actionsLocked = busy || playingEffects();
  const graceResolving = actionsLocked && !room.pending && $("grace-pool").childElementCount > 0;
  document.querySelector(".hand-dock").hidden = false;
  const active = room.phase === "playing" && room.yourTurn && !room.pending && !room.you.dead && !activeAutoPass && !graceResolving;
  const responding = !done && room.responding && !room.autoPass && !activeAutoPass;
  const selectingNi = responding && room.pendingDeclared === "xiansi-slash";
  const selectingIncarnation = responding && room.pendingKind === "prompt" && room.pendingDeclared === huashenPrompt;
  const choosingDirection = Boolean(areaMove);
  const fireChoice = responding && room.pendingKind === "prompt" ? fireAttackChoices.get(room.pendingDeclared) : "";
  const haoshiGiving = responding && room.pendingDeclared === "haoshi-give";
  const discardPrompt = responding && room.pendingKind === "prompt" && ["yongsi", "hand-discard"].includes(room.pendingDeclared);
  if (selectedSkill && !(room.skills ?? []).some((skill) => skill.id === selectedSkill.id && skill.choice === selectedSkill.choice)) {
    selectedSkill = null;
    skillCards.clear();
  }
  if (discardPrompt || selectingNi) selectedSkill = room.skills?.[0] ?? null;
  renderTopbar();
  renderSeats();
  renderEquipment();
  renderTable(discardPrompt);
  if (playingEffects()) {
    renderGracePool(null);
  } else {
    renderGracePool(room.gracePool ?? [], responding && room.pendingKind === "grace" && !actionsLocked);
    if (room.gracePool?.length && $("played-cards").childElementCount) renderPlayedCards(null);
  }

  const availableSkills = (active || responding) && !choosingDirection ? (room.skills ?? []).filter((skill) =>
    !(room.areaPick && skill.id === "area-pick") && !(skill.id === "prompt" && (discardPrompt || fireChoice || selectingNi)) &&
    !(haoshiGiving && selectedSkill?.id === skill.id && selectedSkill?.choice === skill.choice)) : [];
  renderSkillButtons(availableSkills, responding || room.canDraw, actionsLocked);

  const cardSelection = targeting?.type === "card" && (targeting.targetCount > 1 || targeting.canRecast);
  $("confirm-skill").textContent = discardPrompt ? "确认弃牌" : selectingNi ? "确认出杀" : targeting?.canRecast ? (targeting.selectedTargets.length ? "使用" : "重铸") : fireChoice ? `确认${fireChoice}` : haoshiGiving ? "交牌" : "确定";
  $("confirm-skill").hidden = choosingDirection || !selectedSkill && !cardSelection;
  $("confirm-skill").disabled = actionsLocked || (cardSelection
    ? targeting.selectedTargets.length < (targeting.minTargets ?? targeting.targetCount)
    : !validSkillSelection());
  $("normal-draw").hidden = !active || !room.canDraw || Boolean(selectedSkill) || choosingDirection;
  $("normal-draw").disabled = actionsLocked;
  $("end-turn").hidden = !active || room.canDraw || Boolean(skillMenu) || Boolean(selectedSkill) || Boolean(targeting) || choosingDirection;
  $("end-turn").disabled = actionsLocked;
  $("end-turn").textContent = room.earlyPlay ? "结束当先" : room.skipPlay ? "进入弃牌" : "结束";
  $("end-turn").setAttribute("aria-label", room.earlyPlay ? "结束当先，进入准备阶段" : room.skipPlay ? "进入弃牌阶段" : "结束回合");
  $("accept-hit").hidden = !responding ||
    (["yijue", "liyu-duel", "quhu-damage", "benghuai", "jushou-pick", "area-pick"].includes(room.pendingKind) && room.pendingDeclared !== "pojun") ||
    (room.pendingKind === "prompt" && !room.promptSkip);
  $("accept-hit").disabled = actionsLocked;
  const acceptLabels = {
    guhuo: "不质疑", nullify: "不出无懈", dying: room.pendingAimSeat === mySeat() ? "放弃自救" : "不救",
    prompt: "不发动", "area-pick": "结束移出",
    grace: "自动选择", double_sword: "让对方摸牌", tiaoxin: "让对手弃牌", luanwu: "失去 1 点体力",
    "double-sword-invoke": "不发动雌雄双股剑", blade: "不追击", axe: "不发动贯石斧",
    ice_sword: "保留伤害", kylin_bow: "保留坐骑",
    collateral: "交出武器", fenwei: "不发动奋威", "yijue-heal": "不令其回复", fanjian: "失去 1 点体力",
    "liyu-take": "不发动利驭", qingjian: "不发动清俭", gongxin: "结束查看", fangzhu: "不发动放逐", jieming: "不发动节命",
    "shensu-judge": "进入判定阶段", "shensu-play": "进入出牌阶段", "shensu-discard": "进入弃牌阶段",
    "qiaobian-judge": "进入判定阶段", "qiaobian-play": "进入出牌阶段", "qiaobian-discard": "进入弃牌阶段", "qiaobian-move": "不移动",
    "jushou-offer": "不发动据守"
  };
  $("accept-hit").textContent = selectingIncarnation ? "保留当前技能" : selectingNi ? "取消出杀" : fireChoice === "弃置" ? "不弃置" : acceptLabels[room.pendingKind] ?? "承受伤害";
  $("skip-trick-nullify").hidden = !responding || !room.canSkipGroupNullify;
  $("skip-trick-nullify").disabled = actionsLocked;
  $("question").hidden = !responding || !room.canQuestion;
  $("question").disabled = actionsLocked;
  for (const direction of ["counterclockwise", "clockwise"]) {
    $("direction-" + direction).hidden = !choosingDirection;
    $("direction-" + direction).disabled = actionsLocked;
  }
  $("cancel-target").hidden = discardPrompt || selectingNi || (!targeting && !selectedSkill && !skillMenu && !choosingDirection);
  $("cancel-target").disabled = busy;
  $("surrender").hidden = done || (Boolean(room.hulao) && !room.isHost);
  $("surrender").disabled = busy || Boolean(room.debugPausedAt) || (room.you.dead && !room.hulao);
  $("end-game").hidden = done || (Boolean(room.threeVThree || room.hulao || room.kingdomWar) && !room.isHost);
  $("end-game").disabled = busy;
  $("toggle-log").hidden = false;
  $("toggle-log").disabled = false;
  updateTargetHint();
  $("target-hint").hidden = !targeting;
  $("hand").classList.toggle("locked", done || (Boolean(room.debugPausedAt) && !active && !responding) || Boolean(room.you.dead));
  renderHand();
  renderCardPicker();
  const pileDialog = $("pile-dialog");
  if (pileDialog.open) showPileDialog(Number(pileDialog.dataset.seat), pileDialog.dataset.kind);
  renderLogPanel();
  renderResult(done && !playingEffects());
}

function setLogOpen(open) {
  $("log-panel").hidden = !open;
  $("arena").classList.toggle("log-open", open);
  $("toggle-log").setAttribute("aria-expanded", String(open));
  if (open) $("battle-log").scrollTop = 0;
}

function renderLogPanel() {
  const list = $("battle-log");
  const lines = room.log ?? [];
  const sameMatch = renderedBattleLog && renderedBattleLog.code === room.code && renderedBattleLog.matchId === room.matchId;
  if (sameMatch && lines.length === renderedBattleLog.lines.length && lines.every((line, i) => line === renderedBattleLog.lines[i])) return;
  const scroll = sameMatch ? list.scrollTop : 0;
  const rows = [];
  let actions = [];
  const suits = { 黑桃: "♠", 红桃: "♥", 梅花: "♣", 方块: "♦" };
  for (const line of lines.slice().reverse()) {
    const turn = /^第\s*(\d+)\s*回合，轮到\s*(.+)$/.exec(line);
    if (turn) {
      const row = element("li", "battle-log-turn");
      row.append(element("strong", "", `第 ${turn[1]} 回合 · ${turn[2]}`));
      rows.push(row, ...actions);
      actions = [];
      continue;
    }
    const row = element("li", "battle-log-action");
    let end = 0;
    for (const match of line.matchAll(/(「[^」]+」|【[^】]+】)(?:(黑桃|红桃|梅花|方块)(10|[2-9AJQK]))?/g)) {
      const [text, name, suit, rank] = match;
      const card = element("span", suit ? "battle-log-card battle-log-face" : "battle-log-card", name);
      if (suit) {
        const pip = element("span", `battle-log-pip${suit === "红桃" || suit === "方块" ? " red" : ""}`, suits[suit] + rank);
        pip.setAttribute("aria-label", suit + rank);
        card.append(pip);
      }
      row.append(line.slice(end, match.index), card);
      end = match.index + text.length;
    }
    row.append(line.slice(end));
    actions.push(row);
  }
  list.replaceChildren(...rows, ...actions);
  list.scrollTop = scroll;
  renderedBattleLog = { code: room.code, matchId: room.matchId, lines };
}

function renderResult(done) {
  $("result").hidden = !done;
  if (!done) return;
  const card = $("result").querySelector(".result-card");
  const team = room.twoVTwo || room.threeVThree || room.hulao;
  const draw = room.threeVThree?.timedOut && !room.winner;
  const debugEnded = room.debugEnded;
  card.classList.toggle("defeat", !debugEnded && !room.won && !draw);
  $("result-kicker").textContent = debugEnded ? "调试模式" : room.kingdomWar ? (room.won ? "势力获胜" : "势力落败") : room.hulao ? (room.won ? "虎牢关攻克" : "虎牢关失利")
    : draw ? "对局平分" : team ? (room.won ? "队伍获胜" : "队伍落败") : room.won ? "对局胜利" : "对局结束";
  $("result-title").textContent = debugEnded ? "已结束" : draw ? "平" : room.won ? "胜" : "败";
  let note = "";
  if (debugEnded) note = "房主已结束对局，可以在原房间再战。";
  else if (room.kingdomWar) note = `${room.winner}。${room.won ? "你的势力完成了胜利目标。" : "你的势力未能完成胜利目标。"}`;
  else if (room.hulao) {
    if (room.hulao.supplyEnded) note = "第二次洗牌后的回合已结束，联军补给耗尽。";
    else if (room.surrendered) note = "联军已认输。";
    else note = room.won ? "联军在决战阶段击败了吕布。" : "三名联军全部阵亡。";
  } else if (room.surrendered) note = room.won ? "对方认输。" : "已认输。";
  else if (room.threeVThree?.timedOut) note = draw ? "旧版限时规则判为平局。" : `旧版限时裁定，${room.winner}获胜。`;
  else if (room.threeVThree) note = room.won ? "敌方武将全部阵亡。" : "我方武将全部阵亡。";
  else if (room.twoVTwo) note = room.won ? "敌方武将全部阵亡。" : "我方武将全部阵亡。";
  else note = room.won ? "对手体力归零。" : "你的体力归零。";
  $("result-note").textContent = note;
  $("result-match-id").hidden = !room.matchId;
  $("result-match-id").textContent = room.matchId ? `对局 ID ${room.matchId}` : "";
  $("leave-result").disabled = busy;
  $("rematch").hidden = Boolean(room.closed);
  $("rematch").disabled = busy || room.you.rematch;
  let rematchStatus = "";
  if (room.closed) rematchStatus = "其他玩家已返回大厅。";
  else if (room.you.rematch) rematchStatus = room.threeVThree || room.kingdomWar ? "已发起再战，等待其他玩家确认。" : room.twoVTwo || room.hulao ? "已发起再战，等待队友确认。" : "已发起再战，等待对手确认。";
  else if ((room.threeVThree || room.hulao) && room.seats.some((seat) => seat.rematch && !seat.isYou)) rematchStatus = "有玩家邀请你再战一局。";
  else if (room.twoVTwo && (room.seats ?? []).some((seat) => seat.rematch && !seat.isYou)) rematchStatus = "队友邀请你再战一局。";
  else if (room.rival?.rematch) rematchStatus = "对手邀请你再战一局。";
  $("rematch-status").textContent = rematchStatus;
  $("rematch-status").hidden = !rematchStatus;
}

function sendSkill(skill, cardIds) {
  if (skill.id === "xiansi-slash" && skill.eligibleTargets?.length === 1) {
    action("skill", { skill: skill.id, target: skill.eligibleTargets[0] });
    return;
  }
  const convertsCard = ["qice", "taoluan", "jiaozhao-use"].includes(skill.id);
  if (skill.aim) {
    beginTarget({ type: "skill", skill: skill.id, choice: skill.choice, cardIds, targetCount: skill.targets ?? 1,
      minTargets: skill.allowNoTargets ? 0 : skill.minTargets, eligibleTargets: skill.eligibleTargets,
      collateral: convertsCard && skill.choice === "collateral" }, skill.aim, skill.name);
    return;
  }
  const fields = { skill: skill.id, choice: skill.choice, cardIds };
  if (room.threeVThree && (skill.id === "luanji" || convertsCard && directedCards.has(skill.choice))) {
    chooseAreaDirection("skill", fields, skill.name);
    return;
  }
  action("skill", fields);
}

function chooseAreaDirection(type, fields, name, origin) {
  areaMove = { type, fields, name, origin };
  renderMatch();
  $("direction-counterclockwise").focus({ preventScroll: true });
}

/* ---------------- 后台管理 ---------------- */

const adminPackOrder = ["standard", "wind", "woods", "fire", "mountain", "yijiang", "jie", "sp", "kingdom", "god", "clan", "mou", "mo", "other"];
const mythPacks = new Set(["wind", "woods", "fire", "mountain"]);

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

const matchModes = { friend: "好友对战", solo: "单人对弈", team: "2v2", "3v3": "3v3", hulao: "虎牢关" };
const matchTime = new Intl.DateTimeFormat("zh-CN", { dateStyle: "short", timeStyle: "short", timeZone: "Asia/Shanghai" });
const matchActions = {
  "create-room": "创建房间", "join-room": "入席", "add-ai": "添加电脑", "remove-ai": "移除电脑", "move-seat": "换队",
  "start-room": "开始选将", "start-team": "开始选将", "start-3v3": "开始选将", choose: "锁定武将", play: "出牌", recast: "重铸", skill: "发动技能", draw: "摸牌",
  end: "结束回合", accept: "结算响应", grace: "五谷丰登选牌", question: "质疑", surrender: "认输", timeout: "限时结算",
  "advance-ai": "电脑行动", "auto-response": "自动跳过响应", "end-game": "解散房间", leave: "离席", rematch: "再战", "resume-recording": "从现有局面开始记录",
  "debug-enable": "开启调试", "debug-disable": "关闭调试", "debug-pause": "暂停", "debug-resume": "继续", "debug-end": "调试结束",
  "debug-deal": "调试发牌", "debug-step-response": "单步响应", "debug-turn": "切换回合", "debug-change-hero": "更换武将",
  "hero-availability": "调整武将启停", "account-deleted": "删除账号并解散房间"
};

async function loadAdminMatches(more = false) {
  if (adminMatchLoading) return;
  adminMatchLoading = true;
  if (!more) {
    adminMatches = [];
    adminMatchCursor = 0;
    adminMatchQuery = $("admin-match-id").value.trim();
    selectedMatchIDs.clear();
  }
  renderAdminMatches();
  try {
    const query = new URLSearchParams();
    if (adminMatchQuery) query.set("id", adminMatchQuery);
    if (more && adminMatchCursor) query.set("before", adminMatchCursor);
    const data = await adminRequest(`/api/admin/matches?${query}`, "GET");
    adminMatches.push(...data.matches);
    adminMatchCursor = data.nextBefore ?? 0;
  } catch (error) {
    notify(error.message);
  } finally {
    adminMatchLoading = false;
    if (adminOpen && adminTab === "matches") renderAdminMatches();
  }
}

function renderAdminMatches() {
  const box = $("admin-match-list");
  const updateSelection = () => {
    const count = selectedMatchIDs.size;
    $("admin-match-delete").disabled = busy || adminMatchLoading || count === 0;
    $("admin-match-status").textContent = adminMatchLoading ? "正在读取对局记录…"
      : count > 0 ? `已选 ${count} 局` : adminMatches.length ? "" : "没有找到对局记录。";
  };
  $("admin-match-search").disabled = busy || adminMatchLoading;
  $("admin-match-more").hidden = !adminMatchCursor;
  $("admin-match-more").disabled = busy || adminMatchLoading;
  box.replaceChildren();
  for (const match of adminMatches) {
    const row = element("div", "admin-user");
    const select = element("label", "admin-match-select");
    const checkbox = document.createElement("input");
    checkbox.type = "checkbox";
    checkbox.checked = selectedMatchIDs.has(match.id);
    checkbox.disabled = busy || adminMatchLoading;
    checkbox.setAttribute("aria-label", `选择对局 ${match.id}`);
    checkbox.addEventListener("change", () => {
      if (checkbox.checked && selectedMatchIDs.size >= 100) {
        checkbox.checked = false;
        notify("一次最多选择 100 局。");
      } else if (checkbox.checked) selectedMatchIDs.add(match.id);
      else selectedMatchIDs.delete(match.id);
      updateSelection();
    });
    const info = element("span", "admin-user-info");
    info.append(element("strong", "", `#${match.id} · ${matchModes[match.mode]} · ${match.players.join("、")}`),
      element("span", "admin-meta", `${matchTime.format(match.endedAt)} · ${match.result} · ${match.stepCount} 步${match.partial ? " · 从中途记录" : ""}`));
    select.append(checkbox, info);
    const details = element("button", "pill", "查看步骤");
    details.type = "button";
    details.disabled = busy || adminMatchLoading;
    details.addEventListener("click", () => void loadMatchSteps(match.id));
    row.append(select, details);
    box.append(row);
  }
  updateSelection();
}

async function loadMatchSteps(id, after = 0) {
  const dialog = $("admin-match-dialog");
  const list = $("admin-match-steps");
  const more = $("admin-match-steps-more");
  const status = $("admin-match-detail-status");
  const download = $("admin-match-export");
  const path = `/api/admin/matches/${id}`;
  const requestID = String(Number(dialog.dataset.request ?? 0) + 1);
  dialog.dataset.request = requestID;
  if (!after) {
    dialog.dataset.match = id;
    $("admin-match-heading").textContent = `对局 #${id}`;
    list.replaceChildren();
    more.hidden = true;
    download.hidden = true;
    dialog.showModal();
  }
  more.disabled = true;
  status.textContent = "正在读取步骤…";
  try {
    const data = await adminRequest(after ? `${path}?after=${after}` : path, "GET");
    if (!dialog.open || dialog.dataset.request !== requestID) return;
    for (const step of data.steps) {
      const item = element("li", "");
      const detail = element("details", "");
      const { seat, action, input } = step.command;
      const actor = seat >= 0 ? `${seat + 1} 号位` : "系统";
      detail.append(element("summary", "", `${step.revision} · ${actor} ${matchActions[action] ?? action} · ${matchTime.format(step.recordedAt)}`));
      const heroIDs = input?.roles?.length ? input.roles : input?.role ? [input.role] : [];
      if (heroIDs.length) detail.append(element("p", "", `武将 ${heroIDs.map((id) => roles.get(id)?.name ?? id).join("、")}`));
      for (const event of step.events ?? []) {
        if (event.message) detail.append(element("p", "", event.message));
        else if (event.move) {
          const move = event.move;
          const role = move.role ? `「${roles.get(move.role)?.name ?? move.role}」` : "";
          detail.append(element("p", "", `${event.seat + 1} 号位电脑 ${matchActions[move.action] ?? move.action}${role}`));
        } else if (event.effect?.card || event.effect?.cards?.length) {
          const effect = event.effect;
          const names = effect.cards?.map((face) => `${suitNames[face.suit] ?? ""}${rankNames[face.rank] ?? ""}「${cards.get(face.kind)?.name ?? face.kind}」`).join("、")
            || (cards.has(effect.card) ? `「${cards.get(effect.card).name}」` : "");
          const targets = (effect.targets ?? [effect.target]).filter((target) => target >= 0).map((target) => `${target + 1} 号位`);
          if (names && targets.length) detail.append(element("p", "", `${names} · ${targets.join("、")}`));
        }
      }
      item.append(detail);
      list.append(item);
    }
    status.textContent = `${matchModes[data.match.mode]} · ${data.match.players.join("、")} · ${data.match.stepCount} 步`;
    download.href = `${path}/export`;
    download.hidden = false;
    more.dataset.after = data.nextAfter ?? "";
    more.hidden = !data.nextAfter;
  } catch (error) {
    if (dialog.open && dialog.dataset.request === requestID) status.textContent = error.message;
  } finally {
    if (dialog.dataset.request === requestID) more.disabled = false;
  }
}

function changeAdminHeroes(ids, enabled) {
  if (busy || !adminDisabledHeroes || !ids.length) return;
  const target = ids.length === 1 ? roles.get(ids[0]).name : `所选 ${ids.length} 名武将`;
  adminHeroesSaving = true;
  void adminRun(async () => {
    try {
      const data = await adminRequest("/api/admin/heroes", "POST", { ids, enabled });
      adminDisabledHeroes = new Set(data.disabledHeroes);
    } finally {
      adminHeroesSaving = false;
    }
  }, `已${enabled ? "启用" : "停用"}${target}`);
}

function buildAdminHeroes(box) {
  const groups = new Map();
  for (const role of roles.values()) {
    if (!groups.has(role.pack)) groups.set(role.pack, []);
    groups.get(role.pack).push(role);
  }
  const rank = (pack) => {
    const index = adminPackOrder.indexOf(pack);
    return index < 0 ? adminPackOrder.length : index;
  };
  const filters = new Map([["all", "全部"]]);
  for (const pack of [...groups.keys()].sort((a, b) => rank(a) - rank(b))) {
    const list = groups.get(pack);
    const section = element("section", "admin-pack");
    section.dataset.pack = pack;
    const filter = mythPacks.has(pack) ? "myth" : pack;
    section.dataset.packFilter = filter;
    filters.set(filter, filter === "myth" ? "风林火山" : packNames[pack] ?? pack);
    section.append(element("h2", ""));
    const grid = element("div", "admin-hero-grid");
    for (const role of list) {
      const card = element("article", "admin-hero");
      card.dataset.roleId = role.id;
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
      toggle.addEventListener("click", () => changeAdminHeroes([role.id], adminDisabledHeroes?.has(role.id)));
      const check = element("input", "admin-hero-select");
      check.type = "checkbox";
      check.setAttribute("aria-label", `勾选${role.name}以停用`);
      check.addEventListener("change", () => {
        if (check.checked) selectedHeroIDs.add(role.id);
        else selectedHeroIDs.delete(role.id);
        renderAdminHeroes();
      });
      const select = element("label", "admin-hero-check");
      select.append(check, "勾选");
      actions.append(element("span", "admin-meta admin-hero-state"), toggle, select);
      details.append(actions, skills);
      card.append(heroPortrait(role), details);
      grid.append(card);
    }
    section.append(grid);
    box.append(section);
  }
  const buttons = Array.from(filters, ([filter, label]) => {
    const button = element("button", "", label);
    button.type = "button";
    button.dataset.packFilter = filter;
    button.setAttribute("aria-controls", "admin-hero-list");
    return button;
  });
  $("admin-hero-packs").replaceChildren(...buttons);
}

function renderAdminHeroes() {
  const box = $("admin-hero-list");
  if (!box.childElementCount) buildAdminHeroes(box);
  for (const button of $("admin-hero-packs").children) {
    button.setAttribute("aria-pressed", String(button.dataset.packFilter === adminHeroPack));
  }
  $("admin-hero-status").textContent = adminHeroesLoading ? "正在读取启停状态…"
    : adminHeroesSaving ? "正在保存启停状态…"
    : adminDisabledHeroes ? "" : "未读取到启停状态，可点击「武将与技能」重试。";
  for (const id of selectedHeroIDs) {
    if (adminDisabledHeroes?.has(id)) selectedHeroIDs.delete(id);
  }
  const query = $("admin-hero-search").value.trim().toLowerCase();
  const canEdit = !busy && adminDisabledHeroes !== null;
  let total = 0;
  let visible = 0;
  let visibleEligible = 0;
  let visibleSelected = 0;
  for (const section of box.children) {
    const inPack = adminHeroPack === "all" || section.dataset.packFilter === adminHeroPack;
    const heroes = section.querySelectorAll(".admin-hero");
    if (inPack) total += heroes.length;
    let packVisible = 0;
    for (const card of heroes) {
      const id = card.dataset.roleId;
      const role = roles.get(id);
      const disabled = adminDisabledHeroes?.has(id);
      const selected = selectedHeroIDs.has(id);
      const matches = inPack && (role.name.toLowerCase().includes(query) || id.includes(query));
      card.hidden = !matches;
      if (matches) {
        packVisible++;
        if (disabled === false) visibleEligible++;
        if (selected) visibleSelected++;
      }
      const toggle = card.querySelector(".admin-hero-toggle");
      toggle.disabled = !canEdit;
      toggle.textContent = disabled ? "启用" : "停用";
      toggle.setAttribute("aria-label", toggle.textContent + role.name);
      card.querySelector(".admin-hero-state").textContent = disabled === undefined ? "状态未知" : disabled ? "已停用" : "已启用";
      card.classList.toggle("hero-disabled", disabled === true);
      const check = card.querySelector(".admin-hero-select");
      check.disabled = !canEdit || disabled === true;
      check.checked = selected;
    }
    section.hidden = packVisible === 0;
    const pack = section.dataset.pack;
    section.firstElementChild.textContent = `${packNames[pack] ?? pack}（${packVisible} 名）`;
    visible += packVisible;
  }
  const count = selectedHeroIDs.size;
  const all = $("admin-hero-select-all");
  all.disabled = !canEdit || visibleEligible === 0;
  all.checked = visibleEligible > 0 && visibleSelected === visibleEligible;
  all.indeterminate = visibleSelected > 0 && !all.checked;
  const disable = $("admin-hero-disable-selected");
  disable.textContent = count ? `停用所选（${count}）` : "停用所选";
  disable.disabled = !canEdit || count === 0;
  $("admin-hero-clear").hidden = count === 0;
  $("admin-hero-clear").disabled = busy;
  const result = visible ? `显示 ${visible} / ${total} 名武将` : "没有匹配的武将。";
  $("admin-hero-results").textContent = count > visibleSelected ? `${result} · ${count - visibleSelected} 名已选武将在当前结果之外` : result;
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
  for (const tab of ["heroes", "users", "matches"]) {
    $("admin-tab-" + tab).setAttribute("aria-selected", String(adminTab === tab));
    $("admin-" + tab).hidden = adminTab !== tab;
  }
  if (adminTab === "heroes") renderAdminHeroes();
  else if (adminTab === "users") renderAdminUsers();
  else renderAdminMatches();
}

function render() {
  if (!profile) {
    settingsOpen = false;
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
  const showMatch = Boolean(room) && !preGame && !overlay;
  $("match").hidden = !showMatch;
  document.body.classList.toggle("in-match", showMatch);
  $("stage").classList.toggle("in-match", showMatch);
  $("choose-stage").hidden = !choosing;
  $("arena").classList.toggle("choosing", choosing);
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
  for (const id of ["create-solo", "create-room", "create-team", "create-three", "create-kingdom-war", "create-hulao"]) $(id).disabled = busy;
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
    $("arena").classList.toggle("duel", !room.twoVTwo && !room.threeVThree && !room.hulao && !room.kingdomWar);
    $("arena").classList.toggle("three-v-three", Boolean(room.threeVThree));
    $("arena").classList.toggle("kingdom-war", Boolean(room.kingdomWar));
    $("arena").classList.toggle("two-v-two", Boolean(room.twoVTwo));
    $("arena").classList.toggle("hulao", Boolean(room.hulao));
    $("arena").classList.toggle("hulao-finale", false);
    renderChoosing();
  }
  else if (room) {
    $("arena").classList.toggle("duel", !room.twoVTwo && !room.threeVThree && !room.hulao && !room.kingdomWar);
    $("arena").classList.toggle("three-v-three", Boolean(room.threeVThree));
    $("arena").classList.toggle("kingdom-war", Boolean(room.kingdomWar));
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
  if (!overlay && !busy && !document.hidden && !activeCombat && combatQueue.length) animateCombat();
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

  $("sfx-enabled").checked = sfxPrefs.enabled;
  $("sfx-volume").disabled = !sfxPrefs.enabled;
  for (const [id, volume] of [["music-volume", musicVolume], ["sfx-volume", sfxPrefs.volume]]) {
    const input = $(id);
    input.value = String(Math.round(volume * 100));
    const label = `${input.value}%`;
    $(`${id}-value`).value = label;
    input.setAttribute("aria-valuetext", label);
    input.style.setProperty("--range-fill", label);
  }

  const slider = $("ai-delay");
  const delay = slider.valueAsNumber;
  const label = `${(1 / actionTimeScale(delay)).toFixed(2)}×`;
  $("ai-delay-value").value = label;
  $("ai-delay-hint").textContent = room && !room.isHost
    ? `当前房间采用房主的 ${(1 / actionTimeScale()).toFixed(2)} 倍速。这里保存的设置用于你创建的房间。`
    : "调节出牌、特效、音效和电脑行动节奏。语音最高 1.85 倍速。保存后从下一段结算生效。";
  slider.setAttribute("aria-valuetext", label);
  slider.style.setProperty("--range-fill", `${100 * (delay - Number(slider.min)) / (Number(slider.max) - Number(slider.min))}%`);
  slider.disabled = busy;
  $("ai-difficulty").disabled = busy;
  const difficulty = Number($("settings-form").elements.aiDifficulty.value);
  $("save-settings").disabled = busy || (delay === profile.aiDelayMs && difficulty === (profile.aiDifficulty ?? 1));

  const debugEnabled = Boolean(profile.debugEnabled);
  $("toggle-debug").textContent = debugEnabled ? "关闭调试模式" : "打开调试模式";
  $("toggle-debug").disabled = busy;
  let status = debugEnabled ? "账号已开启调试，你创建的房间会沿用此设置，直到手动关闭。" : "开启后，你创建的房间会自动开启调试。";
  if (room && !room.isHost) status += " 当前房间的调试由房主控制。";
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
    $(id).disabled = busy || (playingEffects() && ["debug-turn", "debug-step-response", "open-debug-deal"].includes(id));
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
  $("debug-deal-submit").disabled = busy || playingEffects() || !target.value || !debugSelectedCards.size;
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
  stopCombatSound();
  $("ai-delay").value = profile.aiDelayMs;
  $("settings-form").elements.aiDifficulty.value = String(profile.aiDifficulty ?? 1);
  $("settings-status").textContent = "";
  render();
  $("settings-heading").focus();
});
$("back-settings").addEventListener("click", () => {
  settingsOpen = false;
  for (const clip of sfxClips.values()) clip.pause();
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
$("music-volume").addEventListener("input", (event) => {
  musicVolume = event.currentTarget.valueAsNumber / 100;
  syncMusic();
  saveAudioPrefs();
  renderSettings();
});
$("sfx-enabled").addEventListener("change", (event) => {
  sfxPrefs.enabled = event.currentTarget.checked;
  saveAudioPrefs();
  if (sfxPrefs.enabled) playSfx("jink", "male");
  else {
    stopCombatSound();
    for (const clip of sfxClips.values()) clip.pause();
    if (sfxMaster) sfxMaster.gain.value = 0;
  }
  renderSettings();
});
$("sfx-volume").addEventListener("input", (event) => {
  sfxPrefs.volume = Number(event.currentTarget.value) / 100;
  if (sfxPrefs.volume === 0) stopCombatSound();
  for (const sound of Object.values(combatSounds)) if (sound) sound.clip.volume = sfxPrefs.volume;
  for (const clip of sfxClips.values()) clip.volume = sfxPrefs.volume;
  if (sfxMaster) sfxMaster.gain.value = sfxPrefs.volume;
  saveAudioPrefs();
  renderSettings();
});
$("sfx-preview").addEventListener("click", () => {
  const scale = actionTimeScale($("ai-delay").valueAsNumber);
  for (const [index, [kind, gender]] of [["slash", "male"], ["slash", "female"], ["jink", "male"], ["jink", "female"]].entries()) {
    setTimeout(() => {
      if (settingsOpen && !document.hidden) playSfx(kind, gender, scale);
    }, index * 900 * scale);
  }
});
$("toggle-debug").addEventListener("click", () => {
  void submit("/api/settings", { debugEnabled: !profile.debugEnabled }, (data) => {
    profile = data.user;
    if (data.room) setRoom(data.room);
  });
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
    if (data.room) setRoom(data.room);
    $("ai-delay").value = profile.aiDelayMs;
    $("settings-form").elements.aiDifficulty.value = String(profile.aiDifficulty);
    $("settings-status").textContent = "已保存";
  });
});
$("open-admin").addEventListener("click", () => {
  adminReturnY = window.scrollY;
  stopCombatSound();
  adminOpen = true;
  adminTab = "heroes";
  adminHeroPack = "all";
  adminPending = null;
  selectedHeroIDs.clear();
  $("admin-hero-search").value = "";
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
$("admin-hero-packs").addEventListener("click", (event) => {
  const button = event.target.closest("button[data-pack-filter]");
  if (!button) return;
  adminHeroPack = button.dataset.packFilter;
  renderAdminHeroes();
});
$("admin-hero-search").addEventListener("input", renderAdminHeroes);
$("admin-hero-select-all").addEventListener("change", (event) => {
  const checked = event.currentTarget.checked;
  const cards = $("admin-hero-list").querySelectorAll(".admin-hero:not([hidden]):not(.hero-disabled)");
  for (const card of cards) {
    if (checked) selectedHeroIDs.add(card.dataset.roleId);
    else selectedHeroIDs.delete(card.dataset.roleId);
  }
  renderAdminHeroes();
});
$("admin-hero-clear").addEventListener("click", () => {
  selectedHeroIDs.clear();
  renderAdminHeroes();
  $("admin-hero-search").focus({ preventScroll: true });
});
$("admin-hero-disable-selected").addEventListener("click", () => changeAdminHeroes([...selectedHeroIDs], false));
$("admin-tab-users").addEventListener("click", () => {
  adminTab = "users";
  adminPending = null;
  render();
  void loadAdminUsers();
});
$("admin-tab-matches").addEventListener("click", () => {
  adminTab = "matches";
  render();
  void loadAdminMatches();
});
$("admin-match-filter").addEventListener("submit", (event) => {
  event.preventDefault();
  if (!busy) void loadAdminMatches();
});
$("admin-match-more").addEventListener("click", () => void loadAdminMatches(true));
$("admin-match-steps-more").addEventListener("click", (event) => {
  void loadMatchSteps(Number($("admin-match-dialog").dataset.match), Number(event.currentTarget.dataset.after));
});
$("admin-match-delete").addEventListener("click", () => {
  const dialog = $("admin-match-delete-dialog");
  $("admin-match-delete-summary").textContent = `删除所选的 ${selectedMatchIDs.size} 局对局和全部复盘数据？`;
  dialog.returnValue = "cancel";
  dialog.showModal();
});
$("admin-match-delete-dialog").addEventListener("close", (event) => {
  if (event.currentTarget.returnValue !== "delete" || !selectedMatchIDs.size) return;
  const ids = [...selectedMatchIDs];
  void adminRun(async () => {
    const data = await adminRequest("/api/admin/matches/delete", "POST", { ids });
    notify(`已删除 ${data.deleted} 局对局记录。`);
    await loadAdminMatches();
  });
});
for (const [id, mode] of Object.entries({ "create-solo": "solo", "create-room": "friend", "create-team": "team", "create-three": "3v3", "create-kingdom-war": "kingdom-war", "create-hulao": "hulao" })) {
  $(id).addEventListener("click", () => void submit(roomsPath, { mode }, (data) => setRoom(data.room)));
}
$("join-form").addEventListener("submit", (event) => {
  event.preventDefault();
  void submit(`${roomsPath}/join`, { code: $("join-code").value }, (data) => setRoom(data.room));
});
const renderTableViewport = bindMobileTable({ setLogOpen, hideHeroTip, notify });
$("copy-code").addEventListener("click", () => void copyInvite(room.code, "已复制房间号。"));
$("copy-link").addEventListener("click", () => {
  const url = new URL("/", location.origin);
  url.searchParams.set("room", room.code);
  void copyInvite(url.href, "已复制邀请链接。");
});
$("lock-role").addEventListener("click", () => action("choose", room?.kingdomWar ? { roles: [selectedRole, selectedSubRole] } : { role: selectedRole }));
$("start-room").addEventListener("click", () => action("start-room"));
for (const choice of ["accept", "decline", "cancel"]) {
  $(`${choice}-seat-swap`).addEventListener("click", () => action("move-seat", { choice }));
}
$("confirm-skill").addEventListener("click", () => {
  if (targeting?.type === "card" && (targeting.targetCount > 1 || targeting.canRecast) &&
      targeting.selectedTargets.length >= (targeting.minTargets ?? targeting.targetCount)) {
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
$("pile-attack").addEventListener("click", () => {
  const dialog = $("pile-dialog");
  const seat = Number(dialog.dataset.seat);
  dialog.close();
  action("skill", { skill: "xiansi-slash", target: seat });
});
$("close-pile").addEventListener("click", () => $("pile-dialog").close());
$("normal-draw").addEventListener("click", () => action("draw"));
$("question").addEventListener("click", () => action("question"));
$("accept-hit").addEventListener("click", () => action("accept"));
$("skip-trick-nullify").addEventListener("click", () => action("skip-trick-nullify"));
$("end-turn").addEventListener("click", () => action("end"));
$("leave-early").addEventListener("click", () => action("leave"));
$("add-ai").addEventListener("click", () => action("add-ai", { choice: "fill" }));
$("remove-ai").addEventListener("click", () => action("remove-ai"));
$("leave-result").addEventListener("click", () => action("leave"));
$("rematch").addEventListener("click", () => action("rematch"));
$("toggle-log").addEventListener("click", () => setLogOpen($("log-panel").hidden));
$("close-log").addEventListener("click", () => {
  setLogOpen(false);
  $("toggle-log").focus();
});
$("surrender").addEventListener("click", () => {
  $("surrender-copy").textContent = room?.kingdomWar ? "认输后你会揭晓双将并阵亡，其余角色继续对局。"
    : room?.twoVTwo || room?.threeVThree || room?.hulao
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
for (const direction of ["counterclockwise", "clockwise"]) {
  $("direction-" + direction).addEventListener("click", () => {
    const move = areaMove;
    if (!move) return;
    areaMove = null;
    action(move.type, { ...move.fields, direction }, move.origin);
  });
}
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
$("hero-tip").addEventListener("mouseenter", () => clearTimeout(heroTipHideTimer));
$("hero-tip").addEventListener("mouseleave", hideHeroTip);
$("hero-tip").addEventListener("focusout", hideHeroTip);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape") hideHeroTip();
  if (event.key === "Escape" && (targeting || areaMove || skillMenu) && !settingsOpen && !document.querySelector("dialog[open]")) {
    event.preventDefault();
    cancelTargeting();
  }
});
document.addEventListener("visibilitychange", () => {
  syncMusic();
  if (document.hidden) {
    stopCombatSound();
    return;
  }
  render();
  void syncRoom();
});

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
