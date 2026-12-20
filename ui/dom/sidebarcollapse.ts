// The docked sidebar's collapse: the app shell's sidebar (#mail-sidebar, a
// column drawer) is expanded or collapsed to its icon column from docked up,
// for one of two reasons:
//
//   - The user's preference, which the top bar's toggle (#sidebar-toggle)
//     and Ctrl+\ (Command+\ too on a Mac) change. Each tab keeps its own
//     (./sidebarrules' TabChoice): the choice the server drew its page
//     with, then what the user toggles in it. Every toggle saves it through
//     ShellPrefs, and the server draws the sidebar's docked record from
//     that, so the next page loads the way the user last left it.
//   - The viewport being too narrow for the expanded sidebar beside main's
//     minimum width, or beside that and the open chat rail as well
//     (viewport.ts' narrow and narrowWithRail). It is never saved, and it
//     wins while it holds: the sidebar is collapsed whatever the preference
//     says, and expands again by itself once there is room.
//
// The docked record is where both land: this module holds it at collapsed
// while either reason holds and at expanded otherwise, and leaves a peek
// (../components/drawer/peek) alone unless the sidebar should now be
// expanded. Toggling while too narrow changes no preference: it lays the
// expanded sidebar over the content once, a held peek, or folds that peek
// back. The page is already right before this runs: the server draws the
// preference, and CSS shows the column while the viewport is too narrow
// (app/assets/css/input.css' sidebar-column), so settling on load moves
// nothing.
//
// The toggle shows this tab's preference alone: its "expanded" face
// (panel-left-close, "Collapse sidebar") while the user chose the sidebar
// expanded, its "collapsed" face (panel-left-open, "Expand sidebar")
// otherwise. A peek, or the viewport being too narrow, never changes it; the
// server drew it from the same preference, so only a saved toggle repaints
// it.

import * as Effect from "effect/Effect";
import * as Option from "effect/Option";

import { setButtonState } from "../components/button/button_state";
import { fold, peek } from "../components/drawer/peek";
import { docked as dockedOf, setDocked } from "../components/drawer/records";
import { runShellPrefs, type ShellPrefs } from "./shellprefs";
import { makeTabChoice, settled, type SidebarIn, toggled } from "./sidebarrules";
import { docked as dockedQuery, narrow, narrowWithRail } from "./viewport";

const SIDEBAR = "[data-slot=drawer][data-mail-sidebar]";
const TOGGLE = "#sidebar-toggle";
const RAIL = "[data-slot=drawer][data-chat-rail]";

// The queries the sidebar settles on, made once: a MediaQueryList's matches
// is live.
const dockedMedia = dockedQuery();
const narrowMedia = narrow();
const narrowWithRailMedia = narrowWithRail();

// tooNarrow is whether the viewport is too narrow for the expanded sidebar
// now: beside main alone, or beside main and the open chat rail.
function tooNarrow(): boolean {
  if (narrowMedia.matches) return true;
  if (!narrowWithRailMedia.matches) return false;
  return Option.match(Option.fromNullishOr(document.querySelector(RAIL)), {
    onNone: () => false,
    onSome: (rail) => dockedOf(rail) === "expanded",
  });
}

// choice is this tab's preference, from the docked record the server drew
// the sidebar with, before anything here has settled it.
const choice = runShellPrefs(makeTabChoice(Option.map(sidebar(), (el) => dockedOf(el) === "collapsed")));

const sidebarIn = Effect.fnUntraced(function*(el: Element) {
  const collapsed = yield* choice.collapsed;
  return { collapsed, narrow: tooNarrow(), record: dockedOf(el) } satisfies SidebarIn;
});

// settle puts el's record where the preference and the viewport say.
const settle = Effect.fnUntraced(function*(el: Element) {
  const s = yield* sidebarIn(el);
  const next = settled(s);
  if (next !== s.record) setDocked(el, next);
});

// toggle does what the toggle does to el.
const toggle = Effect.fnUntraced(function*(el: Element) {
  const s = yield* sidebarIn(el);
  const next = toggled(s);
  switch (next._tag) {
    case "Fold":
      fold(el);
      break;
    case "Peek":
      peek(el, { hold: true });
      break;
    case "Save":
      yield* choice.save(next.collapsed);
      paintToggle(next.collapsed);
      setDocked(el, next.collapsed ? "collapsed" : "expanded");
      break;
  }
});

function sidebar(): Option.Option<Element> {
  return Option.fromNullishOr(document.querySelector(SIDEBAR));
}

function withSidebar(f: (el: Element) => Effect.Effect<void, never, ShellPrefs>): void {
  Option.match(sidebar(), { onNone: () => undefined, onSome: (el) => runShellPrefs(f(el)) });
}

// paintToggle shows collapsed, the preference, on the toggle.
function paintToggle(collapsed: boolean): void {
  const button = document.querySelector(TOGGLE);
  if (button) setButtonState(button, collapsed ? "collapsed" : "expanded");
}

document.addEventListener("drawer:docked", (event) => {
  if (event.target instanceof Element && event.target.matches(RAIL)) withSidebar(settle);
});

for (const query of [dockedMedia, narrowMedia, narrowWithRailMedia]) {
  query.addEventListener("change", () => withSidebar(settle));
}

document.addEventListener("click", (event) => {
  if (!(event.target instanceof Element) || !event.target.closest(TOGGLE)) return;
  event.preventDefault();
  withSidebar(toggle);
});

window.HousecatKeys.on(
  "body",
  {
    "ctrl+\\": () => shortcut(),
    "mod+\\": () => shortcut(),
  },
  { id: "sidebar-toggle", label: "Collapse or expand the sidebar", typing: "chords" },
);

// shortcut is the toggle from the keyboard, from docked up on a page with
// the sidebar; anywhere else the key is not taken.
function shortcut(): boolean {
  if (!dockedMedia.matches || Option.isNone(sidebar())) return false;
  withSidebar(toggle);
  return true;
}

withSidebar(settle);
