// The app shell's copy of its drawers' docked records: data-shell-sidebar and
// data-shell-rail on .mail-shell mirror the sidebar's and the chat rail's
// data-docked. The shell's variants (sidebar-column and sidebar-footprint,
// app/assets/css/input.css) read the copy, an attribute on an ancestor. They
// must not find the drawers with :has() over the shell instead: the browser
// then re-tests every sidebar element against them on any change inside the
// shell, which made a keystroke in the label filter cost a visible frame. The
// server renders the copy with the page (layouts.ShellState's shellSidebar
// and shellRail); this keeps it in step as a record changes. setDocked fires
// drawer:docked as it writes the record, so the copy changes in the same task
// and no frame draws the two apart.

import * as Option from "effect/Option";

const SHELL = ".mail-shell";

// MIRRORS are the drawers the shell copies, by the attribute each copy is
// kept in.
const MIRRORS = [
  { attribute: "data-shell-sidebar", drawer: "[data-slot=drawer][data-mail-sidebar]" },
  { attribute: "data-shell-rail", drawer: "[data-slot=drawer][data-chat-rail]" },
] as const;

// mirror copies drawer's docked record onto the shell it is in.
function mirror(drawer: Element, attribute: string): void {
  Option.map(Option.fromNullishOr(drawer.closest(SHELL)), (shell) => {
    const docked = drawer.getAttribute("data-docked") ?? "expanded";
    if (shell.getAttribute(attribute) !== docked) shell.setAttribute(attribute, docked);
  });
}

document.addEventListener("drawer:docked", (event) => {
  if (!(event.target instanceof Element)) return;
  for (const { attribute, drawer } of MIRRORS) {
    if (event.target.matches(drawer)) mirror(event.target, attribute);
  }
});

// A record set before this ran is copied now.
for (const { attribute, drawer } of MIRRORS) {
  for (const el of document.querySelectorAll(`${SHELL} ${drawer}`)) mirror(el, attribute);
}
