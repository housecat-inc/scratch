// The anchored popup: a native-popover positioner bound to a trigger. This
// module owns its opening and closing for every family that registers --
// the menu, the popover, the selectbox and the combobox -- so a fix to that
// lifecycle lands once.
//
// The browser opens and closes the positioner, from the trigger's
// popovertarget, a press outside, or a script. From there the module:
//
//   - hears the positioner's toggle event;
//   - keeps aria-expanded and data-popup-open on the trigger, and
//     aria-expanded on an opener, in step with whether it is open;
//   - holds the positioner against its anchor while it is open, and lets go
//     when it closes (floating's track and untrack);
//   - records the opener: the control a popup was opened from when that is
//     not its trigger, which it is then placed against;
//   - closes it when focus leaves it for somewhere else on the page;
//   - gives focus back to the opener, anchor or trigger as it closes, for
//     a family that asks for it;
//   - finishes a closing whose toggle event the browser folded into the
//     opening that followed it.
//
// A family keeps its own keys, items, hover and animation. The module reads
// only the slots a family names, so each family's script still acts on its
// own elements alone.

import { track, untrack } from "../floating/floating";
import { hide, isOpen, setAttributeIfChanged, setBooleanAttributeIfChanged, show, supportsTopLayer } from "./dom";
import { registerComponent } from "./lifecycle";
import { anchorFor, dismissesOnFocusOut, type FocusPlace, returnsFocus } from "./popuprules";

// Family is what a popup family registers once: the selectors of its own
// slots, and its policy.
export type Family = {
  // anchor names what the popup is placed against when no opener opened it
  // and that is not its trigger.
  anchor?: (popup: Popup) => HTMLElement | null;
  // closed runs once per closing, before focus goes back.
  closed?: (popup: Popup) => void;
  // dismissOnFocusOut answers whether focus leaving the popup closes it;
  // it does when unset.
  dismissOnFocusOut?: (popup: Popup) => boolean;
  // dismissOnFocusLost is whether focus leaving the popup for nothing -- to
  // another window, or a frame -- closes it too, as a select's list does; it
  // does not when unset, and a press outside is left to light dismiss.
  dismissOnFocusLost?: boolean;
  // focusOnTrigger is whether the trigger keeps focus while the popup is
  // open, as a select's does: focus leaving the trigger is then focus
  // leaving the popup.
  focusOnTrigger?: boolean;
  // opened runs once per opening, with the popup marked open and being
  // placed: the family moves focus into it here, or leaves focus alone.
  opened: (popup: Popup) => void;
  // opener matches the controls drawn apart from a root that open it, which
  // say they are expanded while it is open from them.
  opener?: string;
  popup: string;
  positioner: string;
  // returnFocus is whether a closing popup gives focus back from inside it
  // or from nothing; it does when unset. A family that says false leaves
  // focus to the browser.
  returnFocus?: boolean;
  root: string;
  // trigger matches the buttons in the root that open the popup. One counts
  // only when its popovertarget names this root's positioner.
  trigger: string;
};

// Popup is one root's anchored popup. Its parts are read from the root as
// they are asked for, so they follow a root whose children were replaced.
export type Popup = {
  // What the popup is placed against and gives focus back to: the opener,
  // else the anchor its family names, else the trigger.
  readonly anchor: HTMLElement | null;
  // close gives focus back and hides the popup.
  close: () => void;
  // from names the opener the next opening is from, for a caller that then
  // opens the popup itself or through its trigger.
  from: (opener: HTMLElement) => void;
  readonly open: boolean;
  // The opener the popup is open from, or about to open from.
  readonly opener: HTMLElement | null;
  readonly popup: HTMLElement | null;
  readonly positioner: HTMLElement | null;
  readonly root: HTMLElement;
  // show opens the popup now, ahead of its toggle event, and answers when it
  // is in place; null when it did not open.
  show: () => Promise<void> | null;
  readonly trigger: HTMLElement | null;
};

function invokerOf(event: ToggleEvent): HTMLElement | null {
  const source: unknown = "source" in event ? event.source : null;
  return source instanceof HTMLElement ? source : null;
}

function mount(family: Family, root: HTMLElement, signal: AbortSignal): Popup {
  // Whether the triggers say the popup is open. It trails the positioner by
  // the task the toggle event takes to arrive.
  let open = false;
  // show() opened the popup and its toggle event is still to come.
  let awaited = false;
  let opener: HTMLElement | null = null;
  let placed = Promise.resolve();
  // The positioner this opening is of, which floating holds while it has an
  // anchor.
  let tracked: HTMLElement | null = null;

  // A part is the root's own: a family nested in the popup has its own root.
  const own = (selector: string, within: Element): HTMLElement[] =>
    Array.from(within.querySelectorAll<HTMLElement>(selector)).filter((el) => el.closest(family.root) === root);
  const positionerOf = (): HTMLElement | null => own(family.positioner, root)[0] ?? null;
  // A button in the root that opens some other popup -- another family's,
  // drawn beside this one -- is not this popup's trigger.
  const triggersOf = (positioner: HTMLElement | null): HTMLElement[] =>
    positioner?.id
      ? own(family.trigger, root).filter((el) =>
        el.getAttribute("popovertarget") === positioner.id && !positioner.contains(el)
      )
      : [];
  const anchorOf = (positioner: HTMLElement | null): HTMLElement | null =>
    anchorFor(opener, family.anchor?.(popup) ?? null, triggersOf(positioner)[0] ?? null);

  function placeOf(el: Element | null, positioner: HTMLElement | null): FocusPlace {
    if (!el || el === document.body) return "nowhere";
    if (positioner?.contains(el) === true) return "inside";
    return triggersOf(positioner).some((trigger) => trigger.contains(el)) ? "trigger" : "elsewhere";
  }

  function mark(positioner: HTMLElement | null, on: boolean): void {
    for (const trigger of triggersOf(positioner)) {
      setAttributeIfChanged(trigger, "aria-expanded", String(on));
      setBooleanAttributeIfChanged(trigger, "data-popup-open", on);
    }
    markOpener(on);
  }

  // Any other opener -- the mail row a swipe tray's card opens a row's menu
  // against -- is not a button for the popup and is left alone.
  function markOpener(on: boolean): void {
    if (opener && family.opener !== undefined && opener.matches(family.opener)) {
      setAttributeIfChanged(opener, "aria-expanded", String(on));
    }
  }

  // expand marks the popup open and holds it against its anchor, once per
  // opening. The platform's invoker is the opener when nothing named one and
  // it is not one of the root's own triggers.
  function expand(positioner: HTMLElement, invoker: HTMLElement | null): Promise<void> {
    open = true;
    if (!opener && invoker && !positioner.contains(invoker) && !triggersOf(positioner).includes(invoker)) {
      opener = invoker;
    }
    mark(positioner, true);
    const anchor = anchorOf(positioner);
    tracked = positioner;
    // track never rejects: a placement that fails is reported where it ran.
    placed = anchor ? track(anchor, positioner) : Promise.resolve();
    replaced.observe(root, { childList: true, subtree: true });
    family.opened(popup);
    return placed;
  }

  function giveFocusBack(): void {
    if (family.returnFocus === false) return;
    const positioner = positionerOf();
    if (!returnsFocus(placeOf(document.activeElement, positioner))) return;
    anchorOf(positioner)?.focus({ preventScroll: true });
  }

  // shut is the closing: placement let go, the trigger and opener marked
  // closed, and focus given back unless another opening has already taken it.
  function shut(giveBack: boolean): void {
    replaced.disconnect();
    if (tracked) untrack(tracked);
    tracked = null;
    awaited = false;
    open = false;
    mark(positionerOf(), false);
    family.closed?.(popup);
    if (giveBack) giveFocusBack();
    opener = null;
  }

  // An open positioner taken out of a root that stays -- its children
  // replaced by a swap -- fires no toggle event, so its opening is finished
  // here, as it leaves: placement let go and the trigger marked closed.
  // Focus is left alone. It watches only while the popup is open.
  const replaced = new MutationObserver(() => {
    if (tracked && !tracked.isConnected) shut(false);
  });

  // A key or press that hides the popup and another that opens it again can
  // both land before the toggle event, and the browser folds the closing's
  // event into the opening's. A caller about to open it finishes that
  // closing first, so the last opening's opener and placement never outlive
  // it.
  function finishUnheard(positioner: HTMLElement | null): void {
    if (open && !(positioner && isOpen(positioner))) shut(true);
  }

  const popup: Popup = {
    get anchor() {
      return anchorOf(positionerOf());
    },
    close() {
      giveFocusBack();
      const positioner = positionerOf();
      if (positioner) hide(positioner);
    },
    from(next) {
      finishUnheard(positionerOf());
      if (open && opener !== next) markOpener(false);
      opener = next;
    },
    get open() {
      const positioner = positionerOf();
      return positioner !== null && isOpen(positioner);
    },
    get opener() {
      return opener;
    },
    get popup() {
      const positioner = positionerOf();
      return positioner ? own(family.popup, positioner)[0] ?? null : null;
    },
    get positioner() {
      return positionerOf();
    },
    root,
    show() {
      const positioner = positionerOf();
      finishUnheard(positioner);
      // An opening something cancelled keeps the opener from() named: the
      // menu card, which opens in the popup's place below docked, reads it.
      if (!positioner || !show(positioner) || !isOpen(positioner)) return null;
      if (open) return placed;
      awaited = true;
      return expand(positioner, null);
    },
    get trigger() {
      return triggersOf(positionerOf())[0] ?? null;
    },
  };

  root.addEventListener(
    "toggle",
    (event) => {
      const positioner = positionerOf();
      if (!positioner || event.target !== positioner || !positioner.isConnected) return;
      if (event.newState !== "open") {
        shut(true);
        return;
      }
      // show() already ran this opening.
      if (awaited) {
        awaited = false;
        return;
      }
      // Still marked open from an opening whose closing was never heard: the
      // popup was hidden and shown again before either event, by something
      // other than this module. Focus belongs to the new opening.
      if (open) shut(false);
      void expand(positioner, invokerOf(event));
    },
    { capture: true, signal },
  );

  // Focus leaving the popup -- or the trigger, for a family whose trigger
  // keeps focus while it is open -- for somewhere else on the page closes it.
  // A popup nested in this one answers for its own focus.
  const holdsFocus = (from: Element, positioner: HTMLElement): boolean =>
    from.closest(family.positioner) === positioner
    || (family.focusOnTrigger === true && triggersOf(positioner).some((trigger) => trigger.contains(from)));
  root.addEventListener("focusout", (event) => {
    const positioner = positionerOf();
    const from = event.target;
    if (!positioner || !(from instanceof Element) || !holdsFocus(from, positioner)) return;
    if (!isOpen(positioner)) return;
    const next = event.relatedTarget instanceof Element ? event.relatedTarget : null;
    const dismissible = family.dismissOnFocusOut?.(popup) ?? true;
    if (dismissesOnFocusOut(placeOf(next, positioner), dismissible, family.dismissOnFocusLost === true)) {
      hide(positioner);
    }
  }, { signal });

  signal.addEventListener("abort", () => {
    replaced.disconnect();
    if (tracked) untrack(tracked);
    tracked = null;
  }, { once: true });

  return popup;
}

// registerPopup registers a popup family, mounting the lifecycle on each of
// its roots as the root joins the page. It answers a lookup: the popup of
// the root an element sits in, or null when there is none -- which is always
// in a browser without the popover API, where nothing is mounted.
export function registerPopup(family: Family): (el: Element) => Popup | null {
  // The mounted roots, each dropped as its mount is released.
  const mounted = new Map<HTMLElement, Popup>();
  if (supportsTopLayer()) {
    registerComponent(family.root, (root, signal) => {
      mounted.set(root, mount(family, root, signal));
      signal.addEventListener("abort", () => mounted.delete(root), { once: true });
    });
  }
  return (el) => {
    const root = el.closest<HTMLElement>(family.root);
    return root ? mounted.get(root) ?? null : null;
  };
}
