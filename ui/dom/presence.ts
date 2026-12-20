// Presence and hover intent for a popup that animates in and out and may
// open on hover: the popover and the tooltip. A fix to either lands once.
//
// Presence is how the popup is marked as it comes and goes. It owns
// data-open and data-closed on the positioner and the popup,
// data-starting-style for the first frame of an opening, and
// data-ending-style until the exit ends: at the first transitionend from the
// popup or its positioner, or at a timeout, whichever comes first. It is
// mounted per positioner, and its timer and animation frame go with the
// mount.
//
// Hover intent is ./hoverintent's schedule on the window's clock, released
// with the mount that asks for it.

import { setBooleanAttributeIfChanged, supportsTopLayer } from "./dom";
import { type HoverIntent, hoverIntent, type HoverIntentOptions } from "./hoverintent";
import { registerComponent } from "./lifecycle";

export { hoverGroup, type HoverIntent } from "./hoverintent";

// ENDING_TIMEOUT ends an exit whose transition never fires: one with no
// transition, one the browser skipped, or one under reduced motion.
const ENDING_TIMEOUT = 300;

export type Presence = {
  // enter marks the popup open. An opening, not a popup already open, holds
  // data-starting-style for one frame, and it stops an exit in its tracks.
  enter: () => void;
  // exit marks an open popup closed and holds data-ending-style until the
  // exit ends, then runs done; at once, with no ending style, when instant.
  // done runs at once for a popup that is not open, and never for one that
  // opened again or left the page first.
  exit: (done?: () => void, instant?: boolean) => void;
};

// Slots names a family's positioner and the popup in it.
export type Slots = {
  popup: string;
  positioner: string;
};

type Phase = "closed" | "ending" | "open";

function mount(positioner: HTMLElement, slots: Slots, signal: AbortSignal): Presence {
  let phase: Phase = "closed";
  let frame = 0;
  let timer = 0;
  // The popup the running exit or opening marked, which the positioner's
  // children may since have replaced.
  let marked: HTMLElement | null = null;
  let done: (() => void) | null = null;

  const popupOf = (): HTMLElement | null => positioner.querySelector<HTMLElement>(slots.popup);

  function style(name: string, on: boolean, popup: HTMLElement | null): void {
    setBooleanAttributeIfChanged(positioner, name, on);
    if (popup) setBooleanAttributeIfChanged(popup, name, on);
  }

  function mark(open: boolean, popup: HTMLElement | null): void {
    style("data-open", open, popup);
    style("data-closed", !open, popup);
  }

  function stopStarting(): void {
    if (frame) cancelAnimationFrame(frame);
    frame = 0;
    style("data-starting-style", false, marked);
  }

  // stopEnding ends a running exit without running its done.
  function stopEnding(): void {
    if (timer) clearTimeout(timer);
    timer = 0;
    done = null;
    style("data-ending-style", false, marked);
  }

  function finish(): void {
    if (phase !== "ending") return;
    const then = done;
    stopEnding();
    phase = "closed";
    then?.();
  }

  positioner.addEventListener("transitionend", (event) => {
    if (event.target === positioner || (marked !== null && event.target === marked)) finish();
  }, { signal });

  signal.addEventListener("abort", () => {
    stopStarting();
    stopEnding();
  }, { once: true });

  return {
    enter() {
      const popup = popupOf();
      const opening = phase !== "open";
      if (phase === "ending") stopEnding();
      phase = "open";
      mark(true, popup);
      if (!opening) return;
      stopStarting();
      marked = popup;
      style("data-starting-style", true, popup);
      // Style the starting frame before the next one takes it away.
      void positioner.offsetWidth;
      frame = requestAnimationFrame(() => {
        frame = 0;
        style("data-starting-style", false, popup);
      });
    },
    exit(then, instant = false) {
      if (phase !== "open") {
        if (phase === "closed") then?.();
        return;
      }
      const popup = popupOf();
      stopStarting();
      mark(false, popup);
      if (instant) {
        phase = "closed";
        then?.();
        return;
      }
      phase = "ending";
      marked = popup;
      done = then ?? null;
      style("data-ending-style", true, popup);
      timer = window.setTimeout(finish, ENDING_TIMEOUT);
    },
  };
}

// registerPresence mounts presence on each positioner of a family as it joins
// the page, and answers a lookup from a positioner to its presence: null
// before it mounts and after it leaves the page, and always in a browser
// without the popover API, where nothing is mounted.
export function registerPresence(slots: Slots): (positioner: Element) => Presence | null {
  // The mounted positioners, each dropped as its mount is released.
  const mounted = new Map<Element, Presence>();
  if (supportsTopLayer()) {
    registerComponent(slots.positioner, (positioner, signal) => {
      mounted.set(positioner, mount(positioner, slots, signal));
      signal.addEventListener("abort", () => mounted.delete(positioner), { once: true });
    });
  }
  return (positioner) => mounted.get(positioner) ?? null;
}

const windowClock = {
  clearTimeout: (timer: number) => clearTimeout(timer),
  now: () => performance.now(),
  setTimeout: (run: () => void, ms: number) => window.setTimeout(run, ms),
};

// hoverIntentOn is hover intent on the window's clock, cancelled when signal
// aborts so no timer of it fires afterwards.
export function hoverIntentOn(signal: AbortSignal, options: Omit<HoverIntentOptions, "clock">): HoverIntent {
  const intent = hoverIntent({ ...options, clock: windowClock });
  signal.addEventListener("abort", () => intent.cancel(), { once: true });
  return intent;
}
