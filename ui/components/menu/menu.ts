// The delegated script every menu on a page shares. The browser opens and
// closes the popup from the trigger's popovertarget and dismisses it on an
// outside press; this module places it, opens it from the keyboard, moves the
// highlight through the items, and closes it when one is chosen -- the WAI-ARIA
// Authoring Practices menu button pattern.
//
// A menu can also open from an opener (OpenerAttributes): a button drawn
// apart from it, such as one of many rows' buttons sharing one menu. Before
// it opens, menu:before-open goes to the menu's root naming the opener, so
// the page can fill the menu in for that row; the menu is then placed
// against the opener and gives focus back to it.
//
// The opening and closing themselves -- the toggle event, the trigger's and
// the opener's open state, placement, the opener record, closing when focus
// leaves, and giving focus back -- belong to the anchored popup module
// (ui/dom/popup.ts), which the menu registers with as a family.
//
// Every selector here is a menu-* data-slot or data-menu-opener, and
// popover.ts and selectbox.ts read only their own, so the scripts never act
// on each other's elements even though all three ride the same native
// popover.

import { supportsTopLayer } from "../../dom/dom";
import { editable } from "../../dom/keyinfo";
import { on } from "../../dom/keys";
import { type Popup, registerPopup } from "../../dom/popup";
import { isTypeaheadKey, typeahead } from "../../dom/typeahead";
import { navigating } from "../collection/collection";

const ROOT = "[data-slot=menu]";
const TRIGGER = "[data-slot=menu-trigger]";
const POSITIONER = "[data-slot=menu-positioner]";
const POPUP = "[data-slot=menu-popup]";
const ITEM = "[data-slot=menu-item]";
const OPENER = "[data-menu-opener]";

// One buffer serves every menu on the page, since only one is open at a time.
const buffer = typeahead();

// A menu opened by the pointer focuses the popup with nothing highlighted, as
// Base UI's does, so the arrow keys still have somewhere to start from. One a
// key opened takes the same focus for a moment, before openAt moves it to
// the item the key asked for.
const menuOf = registerPopup({
  closed: () => buffer.clear(),
  opened: (menu) => {
    const active = document.activeElement;
    if (!active || menu.positioner?.contains(active) !== true) menu.popup?.focus({ preventScroll: true });
  },
  opener: OPENER,
  popup: POPUP,
  positioner: POSITIONER,
  root: ROOT,
  trigger: TRIGGER,
});

// openerOf is what the menu trigger sits in was opened from, and so what it
// is placed against and gives focus back to: an opener, or the trigger.
export function openerOf(trigger: HTMLElement): HTMLElement {
  return menuOf(trigger)?.opener ?? trigger;
}

// activateMenu opens the menu trigger sits in from anchor, by its trigger,
// as a press on the trigger would.
export function activateMenu(trigger: HTMLElement, anchor: HTMLElement): void {
  menuOf(trigger)?.from(anchor);
  trigger.click();
}

// MenuBeforeOpen is the detail of menu:before-open: the opener the menu is
// about to open from.
export type MenuBeforeOpen = { opener: HTMLElement };

declare global {
  interface GlobalEventHandlersEventMap {
    "menu:before-open": CustomEvent<MenuBeforeOpen>;
  }
}

// Pick chooses the item a menu a key opened highlights.
type Pick = (items: HTMLElement[]) => HTMLElement | undefined;

// openerMenu is the menu an opener names by its Root's id, which the
// positioner wears.
function openerMenu(opener: HTMLElement): Popup | null {
  const positioner = document.getElementById(opener.dataset.menuOpener ?? "");
  return positioner?.matches(POSITIONER) === true ? menuOf(positioner) : null;
}

// The items the keys, typeahead and pointer can reach, in order. A disabled
// item stays in the list a reader hears but is never highlighted; a hidden
// one, or one in a hidden group, is not in the menu at all.
function itemsOf(menu: Popup): HTMLElement[] {
  return Array.from(menu.popup?.querySelectorAll<HTMLElement>(ITEM) ?? []).filter(
    (item) => !item.hasAttribute("data-disabled") && !item.closest("[hidden]"),
  );
}

// The highlight is focus: focusin marks the focused item data-highlighted, so
// the pointer, the keys and typeahead all move it the same way.
function highlight(target: HTMLElement | undefined | null): void {
  target?.focus({ preventScroll: false });
}

// A key on the trigger opens the menu and highlights the item the key asks
// for. The item is focused as soon as the popup shows, ahead of the toggle
// event, so a key pressed straight after lands in the menu. The popup only
// takes the height it scrolls in once it is placed, so the item is scrolled
// into view again then: End on a long menu would otherwise leave it below.
function openAt(menu: Popup, pick: Pick): void {
  const placed = menu.show();
  if (!placed) return;
  const target = pick(itemsOf(menu)) ?? menu.popup;
  highlight(target);
  void placed.then(() => target?.scrollIntoView({ block: "nearest" }));
}

function labelOf(item: HTMLElement): string {
  return item.textContent;
}

// pickFor is the item a key on a menu button -- the trigger or an opener --
// opens the menu at: the first for Enter, Space and ArrowDown, the last for
// ArrowUp. The arrows stay with a list the button sits in while that list is
// moving through its rows.
function pickFor(event: KeyboardEvent, button: HTMLElement): Pick | null {
  if ((event.key === "ArrowDown" || event.key === "ArrowUp") && navigating(button)) return null;
  switch (event.key) {
    case "Enter":
    case " ":
    case "ArrowDown":
      return (items) => items[0];
    case "ArrowUp":
      return (items) => items.at(-1);
  }
  return null;
}

// openFrom opens the menu from an opener: menu:before-open first, then the
// menu against the opener, at pick's item when a key opened it and as a click
// opens it otherwise. A press on another opener while the menu is open has
// already hidden it -- by focus leaving the popup, or by light dismiss -- and
// naming the new opener finishes that closing first, so the page fills the
// menu in for the new row with the last opening behind it.
function openFrom(menu: Popup, opener: HTMLElement, pick?: Pick): void {
  menu.from(opener);
  const detail: MenuBeforeOpen = { opener };
  menu.root.dispatchEvent(new CustomEvent("menu:before-open", { bubbles: true, detail }));
  if (pick) openAt(menu, pick);
  else menu.trigger?.click();
}

// onTriggerKey and onMenuKey answer whether they claim the key, which their
// bindings pass to the router: it prevents a claimed key and stops it, so a
// page shortcut on the same key -- j and k, or Escape closing the drawer the
// menu sits in -- never also acts. A listener ahead of the router that
// prevented the key first changes nothing. Tab acts without claiming: it
// hands focus to the trigger and leaves the key to move on from there.
function onTriggerKey(event: KeyboardEvent, menu: Popup, trigger: HTMLElement): boolean {
  const pick = pickFor(event, trigger);
  if (pick) openAt(menu, pick);
  return pick !== null;
}

function onMenuKey(event: KeyboardEvent, menu: Popup, item: HTMLElement | null): boolean {
  const items = itemsOf(menu);
  const at = item ? items.indexOf(item) : -1;
  switch (event.key) {
    case "ArrowDown":
      highlight(items[(at + 1) % items.length]);
      return true;
    case "ArrowUp":
      highlight(items[at > 0 ? at - 1 : items.length - 1]);
      return true;
    case "Home":
      highlight(items[0]);
      return true;
    case "End":
      highlight(items.at(-1));
      return true;
    case "Escape":
      menu.close();
      return true;
    // Focus goes back to the trigger first, so Tab and Shift+Tab move on from
    // the menu button rather than from wherever the hidden popup sat.
    case "Tab":
      menu.close();
      return false;
    case "Enter":
    case " ":
      // Clicking, rather than leaving the key to the browser, activates an
      // anchor on Space too, and still activates it when the page has already
      // claimed Enter for itself. A key held down from opening the menu does
      // not go on to choose the first item.
      if (item && !event.repeat) item.click();
      return true;
  }
  if (!isTypeaheadKey(event)) return false;
  const next = buffer.next(items, event.key, at >= 0 ? item : null, labelOf);
  if (next) highlight(next);
  return true;
}

function install(): void {
  // The menu's keys are router bindings on its popup and its trigger, so a key
  // the menu acts on never reaches a page shortcut on the same key -- a list
  // moving its cursor on the arrows, or opening the row under it on Enter.
  // The router also prevents the keyup of every key the menu claimed, so a
  // Space that opened the menu or chose an item never goes on to press what
  // focus moved to. The router resolves a key a script dispatched at the
  // document to the item that has focus.
  on(
    POPUP,
    (event, popup, target) => {
      const menu = menuOf(popup);
      if (menu?.open !== true) return false;
      return onMenuKey(event, menu, target.closest<HTMLElement>(ITEM));
    },
    { typing: "never" },
  );
  on(
    TRIGGER,
    (event, trigger) => {
      const menu = menuOf(trigger);
      return !!menu && trigger instanceof HTMLElement && onTriggerKey(event, menu, trigger);
    },
    { typing: "never" },
  );
  on(
    OPENER,
    (event, opener) => {
      if (!(opener instanceof HTMLElement)) return false;
      const menu = openerMenu(opener);
      const pick = menu ? pickFor(event, opener) : null;
      if (!menu || !pick) return false;
      openFrom(menu, opener, pick);
      return true;
    },
    { typing: "never" },
  );

  // A press on the opener the menu is open from finds it closing under it --
  // focus leaving the popup, or light dismiss -- so the click that follows
  // leaves it shut, as a second press on the trigger closes the menu. A click
  // on any other opener opens the menu from that one.
  let pressedOpen: HTMLElement | null = null;
  document.addEventListener(
    "pointerdown",
    (event) => {
      const opener = event.target instanceof Element ? event.target.closest<HTMLElement>(OPENER) : null;
      const menu = opener ? openerMenu(opener) : null;
      pressedOpen = menu?.open === true && menu.opener === opener ? opener : null;
    },
    true,
  );
  document.addEventListener("click", (event) => {
    const opener = event.target instanceof Element ? event.target.closest<HTMLElement>(OPENER) : null;
    const shut = opener !== null && opener === pressedOpen;
    pressedOpen = null;
    const menu = opener ? openerMenu(opener) : null;
    if (!opener || !menu) return;
    event.preventDefault();
    if (!shut) openFrom(menu, opener);
  });

  // Choosing an item closes the menu once the item's own click has run, so a
  // submit item still posts and a link is still followed.
  document.addEventListener("click", (event) => {
    if (!(event.target instanceof Element)) return;
    const item = event.target.closest(ITEM);
    if (!item || item.hasAttribute("data-prevent-close")) return;
    menuOf(item)?.close();
  });

  // The pointer moves the highlight, which is focus, except away from a field
  // that sits with the menu in its positioner: a hand resting on the item that
  // showed the field would otherwise take focus back on its next move, sending
  // what is typed to typeahead and its Space to whichever item that
  // highlighted.
  document.addEventListener("pointermove", (event) => {
    if (!(event.target instanceof Element)) return;
    const item = event.target.closest<HTMLElement>(ITEM);
    if (!item || item.hasAttribute("data-disabled")) return;
    const active = document.activeElement;
    if (active === item || (editable(active) && item.closest(POSITIONER)?.contains(active) === true)) return;
    item.focus({ preventScroll: true });
  });

  // Moving the pointer off the items -- onto a label, a separator, a disabled
  // item or out of the menu -- clears the highlight, leaving focus on the
  // popup so the keys carry on from there.
  document.addEventListener("pointerout", (event) => {
    if (!(event.target instanceof Element)) return;
    const item = event.target.closest<HTMLElement>(ITEM);
    if (!item || document.activeElement !== item) return;
    const next = event.relatedTarget;
    if (next instanceof Element && next.closest(ITEM) && !next.closest("[data-disabled]")) return;
    item.closest<HTMLElement>(POPUP)?.focus({ preventScroll: true });
  });

  document.addEventListener("focusin", (event) => {
    if (event.target instanceof Element && event.target.matches(ITEM)) {
      event.target.setAttribute("data-highlighted", "");
    }
  });

  document.addEventListener("focusout", (event) => {
    if (event.target instanceof Element && event.target.matches(ITEM)) {
      event.target.removeAttribute("data-highlighted");
    }
  });
}

if (supportsTopLayer()) install();
