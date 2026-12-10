const phonePortrait = matchMedia("(orientation: portrait) and (max-width: 600px)");
const shortLandscape = matchMedia("(orientation: landscape) and (max-width: 1100px) and (max-height: 500px)");
const root = document.documentElement;

export function isMobileTable() {
  return phonePortrait.matches || shortLandscape.matches;
}

export function tableRect(node) {
  const rect = node.getBoundingClientRect();
  if (!root.classList.contains("table-rotated")) return rect;
  // 牌桌和浮层一起旋转，飞牌与武将提示使用旋转前的牌桌坐标。
  const body = document.body.getBoundingClientRect();
  const left = rect.top - body.top;
  const top = body.right - rect.right;
  return { left, top, right: left + rect.height, width: rect.height, height: rect.width };
}

export function bindMobileTable({ setLogOpen, hideHeroTip, notify }) {
  const match = document.getElementById("match");
  const toggle = document.getElementById("landscape-toggle");

  function renderViewport() {
    const onTable = !match.hidden;
    const mobile = onTable && isMobileTable();
    if (mobile && !root.classList.contains("table-landscape")) setLogOpen(false);
    root.classList.toggle("table-landscape", mobile);
    root.classList.toggle("table-rotated", mobile && phonePortrait.matches);
    toggle.hidden = !mobile;
    toggle.textContent = document.fullscreenElement ? "退出全屏" : "全屏对战";
    if (!onTable && document.fullscreenElement) void document.exitFullscreen().catch(() => {});
  }

  shortLandscape.addEventListener("change", renderViewport);
  phonePortrait.addEventListener("change", renderViewport);
  document.addEventListener("fullscreenchange", renderViewport);
  toggle.addEventListener("click", async () => {
    hideHeroTip();
    if (document.fullscreenElement) {
      await document.exitFullscreen().catch(() => {});
      return;
    }
    try {
      await root.requestFullscreen({ navigationUI: "hide" });
    } catch {
      notify("当前浏览器不支持全屏。");
      return;
    }
    const lock = screen.orientation?.lock?.("landscape");
    if (lock) await lock.catch(() => {});
  });

  for (const id of ["hand", "grace-pick", "turn-skill-options"]) {
    const strip = document.getElementById(id);
    let scrollStart = null;
    strip.addEventListener("touchstart", (event) => {
      scrollStart = null;
      if (!root.classList.contains("table-rotated") ||
          event.touches.length !== 1 || strip.scrollWidth <= strip.clientWidth) return;
      const touch = event.touches[0];
      scrollStart = { x: touch.clientX, y: touch.clientY, left: strip.scrollLeft };
    }, { passive: true });
    strip.addEventListener("touchmove", (event) => {
      if (!scrollStart || event.touches.length !== 1 || !event.cancelable) return;
      const touch = event.touches[0];
      // 页内横屏时，沿屏幕纵轴的手势对应牌桌上的横向滑动。
      const dx = scrollStart.y - touch.clientY;
      if (Math.abs(dx) < 6 || Math.abs(dx) <= Math.abs(touch.clientX - scrollStart.x)) return;
      event.preventDefault();
      strip.scrollLeft = scrollStart.left + dx;
    }, { passive: false });
  }

  return renderViewport;
}
