// The rules ./sidebarcollapse follows, apart from the page so a test can
// read them: which docked record the sidebar holds, what its toggle does,
// and the preference a tab holds it to.

import * as Effect from "effect/Effect";
import * as Option from "effect/Option";
import * as Ref from "effect/Ref";

import type { Docked } from "../components/drawer/records";
import { ShellPrefs } from "./shellprefs";

// TabChoice is the sidebar preference one tab keeps: the choice the server
// drew the page with, read once as it loads, and then whatever the user
// toggles in this tab. Every toggle
// still saves the choice through ShellPrefs, the cookies' one writer, so a
// new tab or a reload starts from the latest, but another tab's save is
// never read here: this tab's sidebar does not change under the user while
// they do something unrelated, such as opening the chat rail.
export interface TabChoice {
  // collapsed is whether the user collapsed the sidebar, as this tab holds it.
  readonly collapsed: Effect.Effect<boolean>;
  // save keeps collapsed as this tab's choice and saves it for the next page.
  readonly save: (collapsed: boolean) => Effect.Effect<void>;
}

// makeTabChoice starts the tab's own choice from drawn, whether the server
// drew the sidebar collapsed. That is the saved choice as the page was
// drawn, which a cookie read now may no longer be: another tab may have
// saved since, or the page may have come from the cache. With nothing
// drawn it reads the saved choice.
export const makeTabChoice = Effect.fnUntraced(function*(drawn: Option.Option<boolean>) {
  const prefs = yield* ShellPrefs;
  const choice = yield* Ref.make(Option.isSome(drawn) ? drawn.value : yield* prefs.sidebarCollapsed);
  return {
    collapsed: Ref.get(choice),
    save: (collapsed: boolean) => Effect.andThen(Ref.set(choice, collapsed), prefs.saveSidebarCollapsed(collapsed)),
  } satisfies TabChoice;
});

// SidebarIn is what decides the sidebar's docked record: whether the user
// collapsed it, whether the viewport is too narrow for it, and the record it
// holds now.
export type SidebarIn = { readonly collapsed: boolean; readonly narrow: boolean; readonly record: Docked };

// settled is the record the sidebar should hold: collapsed while the user
// collapsed it or the viewport is too narrow, else expanded. A peek stays a
// peek unless the sidebar should now be expanded, which it then is.
export function settled(s: SidebarIn): Docked {
  const want: Docked = s.collapsed || s.narrow ? "collapsed" : "expanded";
  return s.record === "peek" && want === "collapsed" ? "peek" : want;
}

// Toggle is what the toggle does: save and show a new preference, or, while
// the viewport is too narrow, lay the sidebar over the content or fold it.
export type Toggle =
  | { readonly _tag: "Fold" }
  | { readonly _tag: "Peek" }
  | { readonly _tag: "Save"; readonly collapsed: boolean };

// toggled is what pressing the toggle does to s. Docked, an expanded sidebar
// collapses and a collapsed or peeking one expands; too narrow, a peek folds
// and anything else peeks.
export function toggled(s: SidebarIn): Toggle {
  if (s.narrow) return { _tag: s.record === "peek" ? "Fold" : "Peek" };
  return { _tag: "Save", collapsed: s.record === "expanded" };
}
