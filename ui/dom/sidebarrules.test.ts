import * as Effect from "effect/Effect";
import * as Layer from "effect/Layer";
import * as Option from "effect/Option";
import { describe, expect, it } from "vite-plus/test";

import type { Docked } from "../components/drawer/records";
import { CookieJar } from "./cookies";
import { ClientErrorReporter } from "./reporter";
import { ShellPrefs } from "./shellprefs";
import { makeTabChoice, settled, type SidebarIn, type Toggle, toggled } from "./sidebarrules";

const cases: { name: string; in: SidebarIn; settled: Docked; toggled: Toggle }[] = [
  {
    name: "expanded with room",
    in: { collapsed: false, narrow: false, record: "expanded" },
    settled: "expanded",
    toggled: { _tag: "Save", collapsed: true },
  },
  {
    name: "collapsed by the user",
    in: { collapsed: true, narrow: false, record: "collapsed" },
    settled: "collapsed",
    toggled: { _tag: "Save", collapsed: false },
  },
  {
    name: "the user's choice drawn before it settles",
    in: { collapsed: true, narrow: false, record: "expanded" },
    settled: "collapsed",
    toggled: { _tag: "Save", collapsed: true },
  },
  {
    name: "peeking while collapsed by the user",
    in: { collapsed: true, narrow: false, record: "peek" },
    settled: "peek",
    toggled: { _tag: "Save", collapsed: false },
  },
  {
    name: "too narrow overrides expanded",
    in: { collapsed: false, narrow: true, record: "expanded" },
    settled: "collapsed",
    toggled: { _tag: "Peek" },
  },
  {
    name: "too narrow, collapsed",
    in: { collapsed: false, narrow: true, record: "collapsed" },
    settled: "collapsed",
    toggled: { _tag: "Peek" },
  },
  {
    name: "too narrow, peeking",
    in: { collapsed: false, narrow: true, record: "peek" },
    settled: "peek",
    toggled: { _tag: "Fold" },
  },
  {
    name: "room again while peeking expands",
    in: { collapsed: false, narrow: false, record: "peek" },
    settled: "expanded",
    toggled: { _tag: "Save", collapsed: false },
  },
];

describe("sidebar rules", () => {
  for (const c of cases) {
    it(`settles ${c.name}`, () => {
      expect(settled(c.in)).toBe(c.settled);
    });
    it(`toggles ${c.name}`, () => {
      expect(toggled(c.in)).toEqual(c.toggled);
    });
  }
});

// inTab runs effect with a tab's ShellPrefs over an in-memory jar that
// starts with cookie, which another tab shares.
function inTab<A>(cookie: string, effect: Effect.Effect<A, never, ShellPrefs | CookieJar>): A {
  const layer = ShellPrefs.layerFor({
    names: { chat_last: "hc_shell_chat_last", nav_sections: "hc_shell_nav_sections", sidebar: "hc_shell_sidebar" },
    path: "/mail",
  }).pipe(Layer.provideMerge(CookieJar.layerTest), Layer.provideMerge(ClientErrorReporter.layerTest));
  return Effect.runSync(
    Effect.andThen(CookieJar.use((jar) => jar.write(cookie)), effect).pipe(Effect.provide(layer)),
  );
}

const collapsedCookie = "hc_shell_sidebar=%7B%22collapsed%22%3Atrue%7D";
const expandedCookie = "hc_shell_sidebar=%7B%22collapsed%22%3Afalse%7D";

describe("a tab's sidebar choice", () => {
  const choiceOf = (drawn: Option.Option<boolean>) => Effect.flatMap(makeTabChoice(drawn), (tab) => tab.collapsed);

  it("starts from the choice the server drew the page with, whatever the cookie says by now", () => {
    expect(inTab(expandedCookie, choiceOf(Option.some(true)))).toBe(true);
    expect(inTab(collapsedCookie, choiceOf(Option.some(false)))).toBe(false);
  });

  it("with no sidebar drawn, starts from the saved choice", () => {
    expect(inTab(collapsedCookie, choiceOf(Option.none()))).toBe(true);
    expect(inTab("", choiceOf(Option.none()))).toBe(false);
  });

  it("keeps its own choice when another tab saves a different one", () => {
    const out = inTab(
      collapsedCookie,
      Effect.gen(function*() {
        const tab = yield* makeTabChoice(Option.some(true));
        yield* CookieJar.use((jar) => jar.write(expandedCookie));
        return yield* tab.collapsed;
      }),
    );
    expect(out).toBe(true);
  });

  it("holds what the user toggles in it, and saves it through ShellPrefs for the next page", () => {
    const out = inTab(
      expandedCookie,
      Effect.gen(function*() {
        const tab = yield* makeTabChoice(Option.some(false));
        yield* tab.save(true);
        const collapsed = yield* tab.collapsed;
        const saved = yield* ShellPrefs.use((prefs) => prefs.sidebarCollapsed);
        const jar = yield* CookieJar.use((j) => j.read);
        return { collapsed, jar, saved };
      }),
    );
    expect(out).toEqual({ collapsed: true, jar: collapsedCookie, saved: true });
  });
});
