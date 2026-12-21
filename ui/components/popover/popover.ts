// The delegated script every popover on a page shares. Unlike the tooltip it
// rides the browser's own popovertarget wiring: the button opens and closes the
// positioner without script. The anchored popup module (ui/dom/popup.ts),
// which the popover registers with as a family, hears the toggle event,
// keeps the trigger's open state, places the positioner and closes it when
// focus leaves; this module labels, focuses and animates the popup, opens it
// on hover, and traps focus in a modal one, with the presence module
// (ui/dom/presence.ts) marking it in and out and timing the hover, as it does
// for the tooltip. Focus goes back as the browser hands it back, and no
// further.

import { tabbable } from "tabbable";
import { hide, intAttr, isOpen, leaves, show, supportsTopLayer } from "../../dom/dom";
import { layer } from "../../dom/keys";
import { discoverComponents, registerComponent } from "../../dom/lifecycle";
import { type Popup, registerPopup } from "../../dom/popup";
import { type HoverIntent, hoverIntentOn, registerPresence } from "../../dom/presence";

const ROOT = "[data-slot=popover]";
// A popover's trigger is whichever button in its root opens it: the Trigger
// part, or a button of another component wearing TriggerAttributes.
const TRIGGER = "[popovertarget]:not([popovertargetaction=hide])";
const POSITIONER = "[data-slot=popover-positioner]";
const POPUP = "[data-slot=popover-popup]";
const TITLE = "[data-slot=popover-title]";
const DESCRIPTION = "[data-slot=popover-description]";
// A modal popover's positioner is its Root's own child. Callers lay the parts
// out that way; one they wrap is an ordinary popover, and a non-modal popover
// nested inside a modal one is never modal itself.
const MODAL_POSITIONER = ROOT + "[data-modal] > " + POSITIONER;

const DEFAULT_DELAY = 300;

const presenceOf = registerPresence({ popup: POPUP, positioner: POSITIONER });

// Hover is a positioner's hover intent, and whether its opening about to
// happen is the pointer's, which leaves focus where it was.
type Hover = {
  byHover: boolean;
  intent: HoverIntent;
};

// The mounted positioners' hover intents, each dropped as its mount is
// released.
const hovers = new Map<Element, Hover>();

// hoverAt answers a positioner's hover, first mounting one the pointer reached
// ahead of the discovery observer: one a script inserted in the same task.
function hoverAt(positioner: HTMLElement): Hover | undefined {
  if (!hovers.has(positioner) && positioner.isConnected) discoverComponents(positioner);
  return hovers.get(positioner);
}

function triggerSelector(positioner: HTMLElement): string {
  return '[popovertarget="' + CSS.escape(positioner.id) + '"]:not([popovertargetaction=hide])';
}

function triggersOf(positioner: HTMLElement): HTMLElement[] {
  if (!positioner.id) return [];
  return Array.from(document.querySelectorAll<HTMLElement>(triggerSelector(positioner)));
}

// A popover anchors to the trigger inside its own root when it has one, so a
// popover repeated down a list places against its own row rather than the
// first row's trigger.
function anchorOf(positioner: HTMLElement): HTMLElement | null {
  const root = positioner.closest(ROOT);
  const own = root && positioner.id ? root.querySelector<HTMLElement>(triggerSelector(positioner)) : null;
  if (own) return own;
  const first = triggersOf(positioner)[0] as HTMLElement | undefined;
  return first ?? null;
}

function positionerOf(trigger: Element): HTMLElement | null {
  const id = trigger.getAttribute("popovertarget");
  const positioner = id ? document.getElementById(id) : null;
  return positioner?.matches(POSITIONER) === true ? positioner : null;
}

function label(popup: HTMLElement | null, positioner: HTMLElement): void {
  if (!popup) return;
  const title = positioner.querySelector(TITLE);
  const description = positioner.querySelector(DESCRIPTION);
  if (title?.id) popup.setAttribute("aria-labelledby", title.id);
  if (description?.id) popup.setAttribute("aria-describedby", description.id);
}

function focusInto(popup: HTMLElement | null): void {
  if (!popup) return;
  const first = tabbable(popup, { displayCheck: "full" })[0] as HTMLElement | SVGElement | undefined;
  (first ?? popup).focus({ preventScroll: true });
}

function opened({ popup, positioner }: Popup): void {
  if (!positioner) return;
  presenceOf(positioner)?.enter();
  label(popup, positioner);
  // A popover opened by hover leaves focus where it was: moving the caret out
  // of what someone is reading or typing is worse than an unfocused popup.
  const hover = hovers.get(positioner);
  if (hover?.byHover !== true) focusInto(popup);
  if (hover) hover.byHover = false;
}

function closed({ positioner }: Popup): void {
  if (!positioner) return;
  hovers.get(positioner)?.intent.closed();
  presenceOf(positioner)?.exit();
}

function hoverTriggerOf(target: EventTarget | null): HTMLElement | null {
  if (!(target instanceof Element)) return null;
  return target.closest<HTMLElement>("[popovertarget][data-open-on-hover]");
}

// stays keeps a popover open while the pointer travels between the trigger and
// the popup, which are not in the same subtree once the popup is in the top
// layer.
function stays(positioner: HTMLElement, related: EventTarget | null): boolean {
  if (!(related instanceof Element)) return false;
  if (positioner.contains(related)) return true;
  return !!related.closest(triggerSelector(positioner));
}

function install(): void {
  registerPopup({
    // The trigger in the popover's own root, which the module takes by
    // default, or else the first button on the page that names it.
    anchor: ({ positioner, trigger }) => trigger ?? (positioner ? anchorOf(positioner) : null),
    closed,
    // A modal popover is a key router layer, which brings focus back on the
    // next key, so focus leaving it does not close it; a press outside still
    // does, through the browser's light dismiss.
    dismissOnFocusOut: ({ positioner }) => positioner?.matches(MODAL_POSITIONER) !== true,
    opened,
    popup: POPUP,
    positioner: POSITIONER,
    returnFocus: false,
    root: ROOT,
    trigger: TRIGGER,
  });

  document.addEventListener("pointerover", (event) => {
    if (event.pointerType === "touch") return;
    const trigger = hoverTriggerOf(event.target);
    if (trigger && leaves(trigger, event.relatedTarget)) {
      const positioner = positionerOf(trigger);
      if (positioner) {
        hoverAt(positioner)?.intent.enter(intAttr(trigger, "data-delay", DEFAULT_DELAY), isOpen(positioner));
      }
      return;
    }
    if (!(event.target instanceof Element)) return;
    const entered = event.target.closest<HTMLElement>(POSITIONER);
    if (entered && leaves(entered, event.relatedTarget)) hoverAt(entered)?.intent.hold();
  });

  document.addEventListener("pointerout", (event) => {
    const trigger = hoverTriggerOf(event.target);
    if (trigger && leaves(trigger, event.relatedTarget)) {
      const positioner = positionerOf(trigger);
      if (positioner && !stays(positioner, event.relatedTarget)) {
        hoverAt(positioner)?.intent.leave(intAttr(trigger, "data-close-delay", 0));
      }
      return;
    }
    if (!(event.target instanceof Element)) return;
    const left = event.target.closest<HTMLElement>(POSITIONER);
    if (!left || !leaves(left, event.relatedTarget) || stays(left, event.relatedTarget)) return;
    const hoverTrigger = anchorOf(left);
    if (hoverTrigger?.hasAttribute("data-open-on-hover") === true) {
      hoverAt(left)?.intent.leave(intAttr(hoverTrigger, "data-close-delay", 0));
    }
  });

  registerComponent(POSITIONER, (positioner, signal) => {
    const hover: Hover = {
      byHover: false,
      intent: hoverIntentOn(signal, {
        close: () => hide(positioner),
        open: () => {
          hover.byHover = true;
          show(positioner);
        },
      }),
    };
    hovers.set(positioner, hover);
    signal.addEventListener("abort", () => hovers.delete(positioner), { once: true });
    if (positioner.closest(ROOT)?.hasAttribute("data-default-open") === true) show(positioner);
  });

  // A modal popover is a router layer while it is open: Tab wraps inside it,
  // a key aimed outside goes back into it, and Escape closes it.
  layer({
    escape: (_event, positioner) => {
      if (positioner instanceof HTMLElement) hide(positioner);
      return true;
    },
    id: "popover-modal",
    match: MODAL_POSITIONER + ":popover-open",
    regions: (positioner) => [positioner ?? null],
  });
}

if (supportsTopLayer()) install();
