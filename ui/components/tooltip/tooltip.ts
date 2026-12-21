// The delegated script every tooltip on a page shares: one set of document
// listeners opens and closes any tooltip root, so a page with a hundred of
// them costs the same as a page with one.
//
// Each root is mounted and keeps its trigger wiring and open state in its
// mount; each positioner is mounted for its presence (ui/dom/presence.ts),
// which marks it in and out, as it does the popover's. Hover intent, from
// the same module, times the opening.

import { hide, leaves, setBooleanAttributeIfChanged, show, supportsTopLayer } from "../../dom/dom";
import { observe } from "../../dom/keys";
import { discoverComponents, registerComponent } from "../../dom/lifecycle";
import { hoverGroup, hoverIntentOn, registerPresence } from "../../dom/presence";
import { track, untrack } from "../../floating/floating";

const ROOT = "[data-slot=tooltip]";
const TRIGGER = "[data-slot=tooltip-trigger]";
const POSITIONER = "[data-slot=tooltip-positioner]";
const POPUP = "[data-slot=tooltip-popup]";

// Every tooltip waits the same OPEN_DELAY, so a pointer crossing a row of
// chips does not flash a label at each one. Keyboard focus never waits, and a
// tooltip opened within GROUP_TIMEOUT of another closing opens at once, which
// keeps a sweep along a dense row quick without a longer or shorter delay per
// call site.
const OPEN_DELAY = 700;
const GROUP_TIMEOUT = 400;

type Parts = {
  popup: HTMLElement;
  positioner: HTMLElement;
  trigger: HTMLElement;
};

// Tip is one mounted root's tooltip.
type Tip = {
  // adopt hears a positioner mount in the root, and closes an opening of
  // another positioner the new one replaced.
  adopt: (positioner: HTMLElement) => void;
  // enter is the pointer arriving at the trigger, and focus keyboard focus.
  enter: () => void;
  focus: () => void;
  hide: (instant: boolean) => void;
  // letGo hears a positioner leave, and closes the opening it was showing.
  letGo: (positioner: HTMLElement) => void;
  readonly open: boolean;
  show: () => void;
};

// When a tooltip closed moments ago the next one opens with no delay, so
// sweeping along a row of icon buttons reads as one continuous hover.
const group = hoverGroup(GROUP_TIMEOUT);

const presenceOf = registerPresence({ popup: POPUP, positioner: POSITIONER });

// The mounted roots, which the document listeners look up and Escape walks,
// each dropped as its mount is released.
const tips = new Map<Element, Tip>();

function partsOf(root: Element): Parts | null {
  const trigger = root.querySelector<HTMLElement>(TRIGGER);
  const positioner = root.querySelector<HTMLElement>(POSITIONER);
  const popup = positioner?.querySelector<HTMLElement>(POPUP) ?? null;
  if (!trigger || !positioner || !popup) return null;
  return { popup, positioner, trigger };
}

// A trigger that wraps an inline element has no box of its own to anchor to.
function anchorOf(trigger: HTMLElement): Element {
  const rect = trigger.getBoundingClientRect();
  if (rect.width || rect.height || !trigger.firstElementChild) return trigger;
  return trigger.firstElementChild;
}

function mount(root: HTMLElement, signal: AbortSignal): Tip {
  let open = false;
  // The parts the last opening showed, which a swap may since have replaced.
  let shown: Parts | null = null;
  // Watches a popup that was empty when the tooltip was asked to open, in
  // case its text turns up while the pointer is still resting on the trigger.
  let waiting: MutationObserver | null = null;

  const intent = hoverIntentOn(signal, { close: () => conceal(false), group, open: reveal });

  // A popup filled after the pointer arrived would otherwise stay shut until the
  // pointer left and came back, since show() runs once per hover and a DOM change
  // is not a pointer event. The observer is armed only when a tooltip was asked
  // to open and had nothing to say, and hide() disconnects it, so its presence
  // means the pointer is still there and the tooltip is still wanted. It opens
  // with no delay because the wait already happened.
  function watchForText(popup: HTMLElement): void {
    if (waiting) return;
    waiting = new MutationObserver(() => {
      if (!popup.textContent.trim()) return;
      stopWaiting();
      reveal();
    });
    waiting.observe(popup, { characterData: true, childList: true, subtree: true });
  }

  function stopWaiting(): void {
    waiting?.disconnect();
    waiting = null;
  }

  function reveal(): void {
    intent.cancel();
    const parts = partsOf(root);
    if (!parts || root.hasAttribute("data-disabled")) return;
    // No text, no tooltip, decided here and nowhere else. The parts render
    // whatever the label is, so this is the only thing standing between an empty
    // popup and the screen -- and an empty popup still paints its box, which
    // reads as a grey pill chasing the pointer. A tooltip is a short text label,
    // so text is the whole test: an htmx swap that leaves an empty element behind
    // leaves a popup painting its box around nothing.
    //
    // Deciding it here rather than while rendering is what lets a label arrive
    // late. A popup carries its own attributes, so an expression can write into
    // one after the page is running, and emptiness is a state to wait out rather
    // than a verdict -- which is watchForText's job.
    if (!parts.popup.textContent.trim()) {
      watchForText(parts.popup);
      return;
    }
    stopWaiting();
    // A positioner a script put in this root in the same task has not been
    // discovered yet: mount it first, so it has its presence to open with and
    // adopt() lets the opening of the one it replaced go.
    if (!presenceOf(parts.positioner) && parts.positioner.isConnected) discoverComponents(parts.positioner);
    shown = parts;
    if (!show(parts.positioner)) return;
    open = true;
    presenceOf(parts.positioner)?.enter();
    setBooleanAttributeIfChanged(parts.trigger, "data-popup-open", true);
    // track never rejects: a placement that fails is reported where it ran.
    void track(anchorOf(parts.trigger), parts.positioner);
  }

  function conceal(instant: boolean): void {
    intent.cancel();
    stopWaiting();
    if (!open) return;
    const parts = shown ?? partsOf(root);
    open = false;
    intent.closed();
    if (!parts) return;
    const positioner = parts.positioner;
    untrack(positioner);
    setBooleanAttributeIfChanged(parts.trigger, "data-popup-open", false);
    // The positioner can leave the DOM while it closes, and one that left has
    // no presence to wait out.
    const presence = presenceOf(positioner);
    if (presence) presence.exit(() => hide(positioner), instant);
    else hide(positioner);
  }

  signal.addEventListener("abort", () => {
    conceal(true);
    const parts = shown ?? partsOf(root);
    if (parts) untrack(parts.positioner);
  }, { once: true });

  return {
    adopt(positioner) {
      if (shown && shown.positioner !== positioner) {
        conceal(true);
        shown = null;
      }
      stopWaiting();
    },
    enter() {
      if (!root.hasAttribute("data-disabled")) intent.enter(OPEN_DELAY, open);
    },
    focus() {
      if (!root.hasAttribute("data-disabled")) intent.focus(open);
    },
    hide: conceal,
    letGo(positioner) {
      stopWaiting();
      if (shown?.positioner !== positioner) return;
      conceal(true);
      shown = null;
    },
    get open() {
      return open;
    },
    show: reveal,
  };
}

// refreshTooltip re-places an open tooltip whose label has changed in place,
// since placement is measured from the popup's size when it opens. A closed
// tooltip needs nothing: it measures again when it next opens.
export function refreshTooltip(root: Element): void {
  const tip = tips.get(root);
  if (tip?.open === true) tip.show();
}

// tipAt answers root's tooltip, first mounting a root an event reached ahead
// of the discovery observer: one a script inserted and pointed at in the same
// task.
function tipAt(root: Element): Tip | undefined {
  if (!tips.has(root) && root.isConnected) discoverComponents(root);
  return tips.get(root);
}

// tipOf answers the mounted root a trigger an event reached belongs to, and
// that trigger: every handler needs the trigger to tell a real boundary
// crossing from a move between its own children, and the root to act on.
function tipOf(target: EventTarget | null): { tip: Tip; trigger: HTMLElement } | null {
  if (!(target instanceof Element)) return null;
  const trigger = target.closest<HTMLElement>(TRIGGER);
  const root = trigger?.closest(ROOT);
  const tip = root ? tipAt(root) : undefined;
  if (!trigger || !tip) return null;
  return { tip, trigger };
}

function install(): void {
  document.addEventListener("pointerover", (event) => {
    if (event.pointerType === "touch") return;
    const hit = tipOf(event.target);
    if (!hit || !leaves(hit.trigger, event.relatedTarget)) return;
    hit.tip.enter();
  });

  document.addEventListener("pointerout", (event) => {
    const hit = tipOf(event.target);
    if (!hit || !leaves(hit.trigger, event.relatedTarget)) return;
    hit.tip.hide(false);
  });

  document.addEventListener("focusin", (event) => {
    const hit = tipOf(event.target);
    if (!hit || !(event.target instanceof Element) || !event.target.matches(":focus-visible")) return;
    hit.tip.focus();
  });

  document.addEventListener("focusout", (event) => {
    const hit = tipOf(event.target);
    if (!hit || !leaves(hit.trigger, event.relatedTarget)) return;
    hit.tip.hide(false);
  });

  // A press hides its trigger's tooltip, and cancels one still waiting out its
  // delay. The listener runs in the capture phase, ahead of the trigger's own
  // handlers, so one that stops propagation -- a composer's Minimize, a row's
  // inline action -- cannot leave its label floating or keep a removed root
  // counted open.
  document.addEventListener(
    "click",
    (event) => {
      tipOf(event.target)?.tip.hide(true);
    },
    true,
  );

  // Every Escape hides the open tooltips, whoever claims the key: an observer
  // sees each key before any binding and never claims one.
  observe((event) => {
    if (event.key !== "Escape") return;
    tips.forEach((tip) => {
      if (tip.open) tip.hide(true);
    });
  });

  // A tooltip's positioner closed by something other than hide -- the
  // crossing into the compact view closes every open popover (ui/dom/
  // crossing.ts) -- closes the tooltip's record with it, so it is no longer
  // marked open or placed. hide's own close finds the record already closed.
  document.addEventListener("toggle", (event) => {
    const positioner = event.target;
    if (!(positioner instanceof Element) || !positioner.matches(POSITIONER) || event.newState !== "closed") return;
    const root = positioner.closest(ROOT);
    const tip = root ? tips.get(root) : undefined;
    if (tip?.open === true) tip.hide(true);
  }, true);

  // The trigger wiring and open state are the root's; a positioner a swap
  // replaces inside a root that stays tells the root, which lets the old
  // one's opening go.
  registerComponent(ROOT, (root, signal) => {
    tips.set(root, mount(root, signal));
    signal.addEventListener("abort", () => tips.delete(root), { once: true });
    if (root.hasAttribute("data-default-open")) tips.get(root)?.show();
  });
  registerComponent(POSITIONER, (positioner, signal) => {
    const root = positioner.closest(ROOT);
    const tip = root ? tips.get(root) : undefined;
    if (!tip) return;
    tip.adopt(positioner);
    signal.addEventListener("abort", () => tip.letGo(positioner), { once: true });
    if (root?.hasAttribute("data-default-open") === true && !tip.open) tip.show();
  });
}

if (supportsTopLayer()) install();
