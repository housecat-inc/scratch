// Peek: a column drawer (data-collapse=column) that is collapsed opens over
// the content for as long as the user is looking at it, and folds back when
// they leave. It is the docked record's third state (./records): the panel is
// drawn at its docked width over the content beside it, which does not
// reflow, and folding back is the record going back to collapsed.
//
// From docked up, on any column drawer:
//
//   - A pointer that hovers (a mouse or a pen, not a finger, which has no
//     hover) entering the collapsed column, or keyboard focus moving into it,
//     peeks after the peek delay. Leaving before then cancels it, so a
//     pointer crossing the column on its way somewhere else opens nothing.
//   - Once the user stops looking at it, it folds back after the fold delay,
//     and coming back meanwhile keeps it open. Looking is the pointer in the
//     drawer, keyboard focus in it, or a menu or popover open in it (an open
//     popover=auto inside it, such as its account menu or a label's menu),
//     which holds the peek wherever the pointer goes until it closes. A
//     popover the drawer opened is a descendant in the DOM, so a pointer on
//     it is in the drawer. Focus a click gave a control, such as a section
//     header, is not looking: only focus the keyboard moved (:focus-visible)
//     is.
//   - Quick exit: leaving within the quick-exit window of the entry that
//     started the wait -- a peek open no longer than the window less the
//     peek delay -- folds it at once, with no fold delay.
//   - A followed link in it folds it back at once, and Escape folds it back.
//
// The three timings are tokens in ui/css/theme.css (./timings), read once,
// when a peek first needs one.
//
// peek with hold is the one-off overlay a caller opens on purpose, such as a
// toggle pressed while the drawer cannot expand: leaving does not fold it,
// since the pointer that opened it is on the toggle, outside. A press
// outside the drawer and its controls folds it, as do Escape, a followed
// link and fold. Crossing below docked folds every peek, so crossing back up
// finds the drawer collapsed.
//
// Each drawer has at most one timer, a fiber on the shared runtime, which a
// new one replaces. A timer that fires checks again that what it was set for
// still holds, and one that had been replaced but not yet interrupted changes
// nothing.

import * as Duration from "effect/Duration";
import * as Effect from "effect/Effect";
import * as Fiber from "effect/Fiber";

import { keys as keyRouter } from "../../dom/keys";
import { runFork, runSync } from "../../dom/runtime";
import { compact, docked as dockedQuery } from "../../dom/viewport";
import { docked, setDocked } from "./records";
import { type PeekTimings, timingsFrom } from "./timings";

// COLUMN is a drawer that collapses to a column, the only kind that peeks
// on its own.
export const COLUMN = "[data-slot=drawer][data-collapse=column]";

// dockedMedia is the docked query, made once: a MediaQueryList's matches is
// live.
const dockedMedia = dockedQuery();

// A menu or popover open in a drawer: a popover=auto, as menus, popovers
// and listboxes are, and not a tooltip, which is manual.
const OPEN_POPOVER = ":popover-open:not([popover=manual])";

// timings are the peek's timings, read from the root's computed style the
// first time one is needed, when the stylesheet has long since loaded.
let read: PeekTimings | undefined;
function timings(): PeekTimings {
  read ??= runSync(timingsFrom(getComputedStyle(document.documentElement)));
  return read;
}

type PeekState = {
  // entered is when the entry that started the wait for this peek came,
  // on performance.now()'s clock, or null for a peek a caller opened.
  entered: number | null;
  focus: boolean;
  held: boolean;
  hover: boolean;
  timer: Fiber.Fiber<void> | null;
};

const states = new WeakMap<Element, PeekState>();

function stateOf(el: Element): PeekState {
  let state = states.get(el);
  if (!state) {
    state = { entered: null, focus: false, held: false, hover: false, timer: null };
    states.set(el, state);
  }
  return state;
}

function cancel(state: PeekState): void {
  if (state.timer) runFork(Fiber.interrupt(state.timer));
  state.timer = null;
}

// after runs then once delay has passed, in place of whatever state's timer
// was waiting to do. A timer another has replaced does nothing, even if it
// fires before its interruption lands.
function after(state: PeekState, delay: Duration.Input, then: () => void): void {
  cancel(state);
  const timer = runFork(Effect.andThen(
    Effect.sleep(delay),
    Effect.sync(() => {
      if (state.timer !== timer) return;
      state.timer = null;
      then();
    }),
  ));
  state.timer = timer;
}

// looking is whether the user is looking at el: the pointer or keyboard
// focus in it, or a menu or popover open in it.
function looking(el: Element, state: PeekState): boolean {
  return state.hover || state.focus || el.querySelector(OPEN_POPOVER) !== null;
}

export type PeekOptions = { hold?: boolean };

// peek lays el's expanded panel over the content now. With hold it stays
// until a press outside, Escape, a followed link or fold, rather than until
// the pointer and focus leave. It answers false, changing nothing, for a
// drawer that is not collapsed to a column from docked up.
export function peek(el: Element, options: PeekOptions = {}): boolean {
  if (!el.matches(COLUMN) || !dockedMedia.matches || docked(el) === "expanded") return false;
  stateOf(el).entered = null;
  return open(el, options.hold === true);
}

// open lays el's expanded panel over the content, for peek or for the wait
// an entry started, which keeps when it started.
function open(el: Element, held: boolean): boolean {
  const state = stateOf(el);
  cancel(state);
  state.held = held;
  return setDocked(el, "peek");
}

// fold puts a peeking el back to its collapsed column now. Keyboard focus
// a fold leaves in the column -- on a followed link, after Escape or the
// toggle -- is not the user looking at it any more, so it neither holds a
// later hover peek open nor peeks a passing pointer; moving focus with the
// keyboard again counts once more.
export function fold(el: Element): void {
  const state = stateOf(el);
  cancel(state);
  state.focus = false;
  state.held = false;
  state.entered = null;
  if (docked(el) === "peek") setDocked(el, "collapsed");
}

// enter starts the wait before a peek. The wait holds only while what
// started it stays in the drawer: a pointer that passes over the column
// while focus sits in it opens nothing. Keyboard focus moving in starts a
// wait of its own, while the pointer leaves a wait already running alone.
function enter(el: Element, kind: "focus" | "hover"): void {
  const state = stateOf(el);
  state[kind] = true;
  if (docked(el) === "peek") {
    cancel(state);
    return;
  }
  if (docked(el) !== "collapsed" || !dockedMedia.matches || (state.timer && kind === "hover")) return;
  state.entered = performance.now();
  after(state, timings().peek, () => {
    if (state[kind] && docked(el) === "collapsed" && dockedMedia.matches) open(el, false);
  });
}

function leave(el: Element, kind: "focus" | "hover"): void {
  const state = stateOf(el);
  state[kind] = false;
  if (looking(el, state)) return;
  if (docked(el) !== "peek") {
    cancel(state);
    return;
  }
  if (state.held) return;
  if (state.entered !== null && performance.now() - state.entered < Duration.toMillis(timings().quickExit)) {
    fold(el);
    return;
  }
  foldLater(el, state);
}

// foldLater folds el back after the fold delay, unless the user is looking
// at it again by then.
function foldLater(el: Element, state: PeekState): void {
  after(state, timings().fold, () => {
    if (!looking(el, state) && !state.held) fold(el);
  });
}

// column is the column drawer node is in, if any.
function column(node: EventTarget | null): Element | null {
  return node instanceof Element ? node.closest(COLUMN) : null;
}

document.addEventListener("pointerover", (event) => {
  if (event.pointerType === "touch") return;
  const el = column(event.target);
  if (el && column(event.relatedTarget) !== el) enter(el, "hover");
});

document.addEventListener("pointerout", (event) => {
  if (event.pointerType === "touch") return;
  const el = column(event.target);
  if (el && column(event.relatedTarget) !== el) leave(el, "hover");
});

// Focus that the keyboard moved peeks and holds a peek open. Focus a click
// gave a control does neither: the pointer that clicked is what is looking,
// and once it leaves the peek folds, wherever focus was left.
document.addEventListener("focusin", (event) => {
  const el = column(event.target);
  if (!el) return;
  if (event.target instanceof Element && event.target.matches(":focus-visible")) enter(el, "focus");
  else stateOf(el).focus = false;
});

document.addEventListener("focusout", (event) => {
  const el = column(event.target);
  if (el && column(event.relatedTarget) !== el) leave(el, "focus");
});

// A followed link folds the drawer it is in, on the click's way down, so the
// page it leads to lands with the drawer folded. A link that opens a menu or
// dialog in place is still a link the user followed out of the drawer. The
// focus the click leaves on the link is not the user looking at the drawer
// (fold), so it neither holds a later peek open nor peeks a passing pointer.
// A link opened in another tab or window leaves the user here, and the peek
// open.
document.addEventListener(
  "click",
  (event) => {
    if (!(event.target instanceof Element) || !event.target.closest("a[href]")) return;
    if (event.ctrlKey || event.metaKey || event.shiftKey) return;
    const el = column(event.target);
    if (el) fold(el);
  },
  true,
);

// A press outside a held peek folds it, unless it is on a control for the
// drawer (aria-controls names it), which decides for itself.
document.addEventListener(
  "pointerdown",
  (event) => {
    const target = event.target instanceof Element ? event.target : null;
    for (const el of document.querySelectorAll(`${COLUMN}[data-docked=peek]`)) {
      if (!stateOf(el).held || (target && el.contains(target))) continue;
      if (el.id && target?.closest(`[aria-controls~="${CSS.escape(el.id)}"]`)) continue;
      fold(el);
    }
  },
  true,
);

// A menu or popover opening in a peek holds it, so a fold already waiting
// is called off. Once it closes with neither the pointer nor keyboard focus
// in the drawer, the peek folds after the fold delay. A toggle event does
// not bubble, so it is heard on its way down.
document.addEventListener(
  "toggle",
  (event) => {
    if (!(event.target instanceof Element) || !event.target.matches("[popover]:not([popover=manual])")) return;
    const el = column(event.target);
    if (!el || docked(el) !== "peek") return;
    const state = stateOf(el);
    if (event instanceof ToggleEvent && event.newState === "open") {
      cancel(state);
      return;
    }
    if (!looking(el, state) && !state.held) foldLater(el, state);
  },
  true,
);

compact().addEventListener("change", (event) => {
  if (!event.matches) return;
  for (const el of document.querySelectorAll(`${COLUMN}[data-docked=peek]`)) fold(el);
});

// Escape folds every peek. It declines while an auto popover is open, so the
// router's Escape order closes that first, or the browser's light dismiss
// does, and the next Escape folds the peek.
keyRouter.on(
  `body:has(${COLUMN}[data-docked=peek])`,
  {
    Escape: () => {
      if (document.querySelector(OPEN_POPOVER)) return false;
      const peeking = document.querySelectorAll(`${COLUMN}[data-docked=peek]`);
      for (const el of peeking) fold(el);
      return peeking.length > 0;
    },
  },
  { id: "drawer-peek-fold", label: "Fold the peeking sidebar back", typing: "chords" },
);
