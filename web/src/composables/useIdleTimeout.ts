import { onBeforeUnmount } from "vue";

type IdleOpts = {
  idleMs: number;
  warnMsBefore?: number;
  onWarn?: (remainingMs: number) => void;
  onActivity?: (ev?: Event) => void;
  onIdle: () => void;
  crossTab?: boolean;
  isExcluded?: () => boolean;      // true: no programa ni ejecuta nada (p.ej. /login)
  lockDuringWarning?: () => boolean; // true: ignora actividad durante aviso
  debug?: boolean;
};

const EVENTS = ["mousemove","mousedown","keydown","scroll","touchstart","wheel","click"];

export function useIdleTimeout(opts: IdleOpts) {
  const {
    idleMs,
    warnMsBefore = 0,
    onWarn,
    onActivity,
    onIdle,
    crossTab = true,
    isExcluded,
    lockDuringWarning,
    debug = false,
  } = opts;

  let started = false;
  let idleTimer: number | null = null;
  let warnTimer: number | null = null;
  let warnInterval: number | null = null;
  let lastActivity = Date.now();
  const STORAGE_KEY = "app_last_activity";

  function log(...a: any[]) { if (debug) console.log("[idle]", ...a); }

  function resetTimers() {
    if (idleTimer) clearTimeout(idleTimer);
    if (warnTimer) clearTimeout(warnTimer);
    if (warnInterval) clearInterval(warnInterval);
    idleTimer = warnTimer = warnInterval = null;
  }

  function schedule() {
    resetTimers();
    if (isExcluded?.()) { log("schedule skipped (excluded)"); return; }

    const now = Date.now();
    const elapsed = now - lastActivity;
    const remaining = Math.max(0, idleMs - elapsed);

    if (warnMsBefore > 0 && warnMsBefore < idleMs && onWarn) {
      const startWarnIn = remaining - warnMsBefore;
      if (startWarnIn > 0) {
        warnTimer = window.setTimeout(() => {
          let left = warnMsBefore;
          onWarn(left);
          warnInterval = window.setInterval(() => {
            left -= 1000;
            if (left <= 0) {
              clearInterval(warnInterval!);
              warnInterval = null;
            }
            onWarn(left);
          }, 1000);
        }, startWarnIn);
      }
    } else if (warnMsBefore >= idleMs && debug) {
      log("warnMsBefore >= idleMs; sin aviso previo");
    }

    idleTimer = window.setTimeout(() => {
      resetTimers();
      if (!isExcluded?.()) {
        log("onIdle()");
        onIdle();
      } else {
        log("idle fired but excluded; ignored");
      }
    }, remaining);

    log("scheduled", { remainingMs: remaining });
  }

  function activityHandler(ev?: Event) {
    onActivity?.(ev);
    if (isExcluded?.()) return;
    if (lockDuringWarning?.()) return;
    lastActivity = Date.now();
    if (crossTab) localStorage.setItem(STORAGE_KEY, String(lastActivity));
    schedule();
  }

  function visibilityHandler() {
    if (!document.hidden) activityHandler();
  }

  function start() {
    if (started) { log("start ignored (already started)"); return; }
    if (isExcluded?.()) { log("start blocked (excluded)"); return; }
    started = true;
    EVENTS.forEach(e => window.addEventListener(e, activityHandler, { passive: true }));
    document.addEventListener("visibilitychange", visibilityHandler);
    if (crossTab) {
      window.addEventListener("storage", (ev) => {
        if (isExcluded?.()) return;
        if (ev.key === STORAGE_KEY && ev.newValue) {
          const ts = Number(ev.newValue);
          if (!Number.isNaN(ts) && ts > lastActivity) {
            lastActivity = ts;
            schedule();
          }
        }
      });
    }
    log("started");
    schedule();
  }

  function stop() {
    if (!started) { log("stop ignored (not started)"); return; }
    started = false;
    EVENTS.forEach(e => window.removeEventListener(e, activityHandler));
    document.removeEventListener("visibilitychange", visibilityHandler);
    resetTimers();
    log("stopped");
  }

  function reset() {
    lastActivity = Date.now();
    schedule();
    log("reset");
  }

  onBeforeUnmount(stop);

  return { start, stop, reset };
}
