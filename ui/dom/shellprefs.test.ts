import * as Effect from "effect/Effect";
import * as Layer from "effect/Layer";
import * as Ref from "effect/Ref";
import { describe, expect, it } from "vite-plus/test";

import { CookieJar } from "./cookies";
import { ClientErrorReporter, ClientErrorReports } from "./reporter";
import { type ShellPage, ShellPrefs } from "./shellprefs";

const page: ShellPage = {
  names: { chat_last: "hc_shell_chat_last", nav_sections: "hc_shell_nav_sections", sidebar: "hc_shell_sidebar" },
  path: "/mail",
};

// run runs effect with ShellPrefs for p over an empty in-memory jar, and
// answers what it gave, the jar after it, and the tags of what was reported.
function run<A>(
  effect: Effect.Effect<A, never, ShellPrefs | CookieJar>,
  p: ShellPage = page,
): { jar: string; out: A; reported: ReadonlyArray<string> } {
  const layer = ShellPrefs.layerFor(p).pipe(
    Layer.provideMerge(CookieJar.layerTest),
    Layer.provideMerge(ClientErrorReporter.layerTest),
  );
  return Effect.runSync(
    Effect.gen(function*() {
      const out = yield* effect;
      const jar = yield* CookieJar.use((j) => j.read);
      const reported = (yield* Ref.get(yield* ClientErrorReports)).map((r) => r.name);
      return { jar, out, reported };
    }).pipe(Effect.provide(layer)),
  );
}

const given = (cookie: string) => CookieJar.use((jar) => jar.write(cookie));
const navSections = ShellPrefs.use((prefs) => prefs.navSections);

// The same literal table as TestShellSectionsCookie (app/srv/shell_state_test.go),
// which reads each cookie with the server's decoder: the sections a click
// saves are the sections the next page draws, and a change to either table
// is a change to both.
const sectionCases: { cookie: string; name: string; sections: Record<string, boolean> }[] = [
  { cookie: "%7B%7D", name: "nothing saved", sections: {} },
  {
    cookie: "%7B%22chats%22%3Afalse%2C%22more%22%3Atrue%7D",
    name: "a section opened and one closed",
    sections: { chats: false, more: true },
  },
  {
    cookie: "%7B%22L%3ALabel_1%22%3Atrue%2C%22labels-more%22%3Atrue%7D",
    name: "More and a label folder opened",
    sections: { "L:Label_1": true, "labels-more": true },
  },
];

describe("nav sections", () => {
  for (const c of sectionCases) {
    it(`saves ${c.name}`, () => {
      const { jar } = run(ShellPrefs.use((prefs) => prefs.saveNavSections(c.sections)));
      expect(jar).toBe("hc_shell_nav_sections=" + c.cookie);
    });
    it(`reads ${c.name}`, () => {
      expect(run(Effect.andThen(given("hc_shell_nav_sections=" + c.cookie), navSections)).out).toEqual(c.sections);
    });
  }
  it("reads nothing saved as no sections", () => {
    expect(run(navSections)).toEqual({ jar: "", out: {}, reported: [] });
  });
  it("does not read a cookie under the name it had before its value was JSON", () => {
    const { out, reported } = run(Effect.andThen(given("hc_mail_nav=more%3Dopen%26chats%3Dclosed"), navSections));
    expect({ out, reported }).toEqual({ out: {}, reported: [] });
  });
  it("reports a value that doesn't decode, and reads it as no sections", () => {
    const { out, reported } = run(
      Effect.andThen(given("hc_shell_nav_sections=more%3Dopen%26chats%3Dclosed"), navSections),
    );
    expect({ out, reported }).toEqual({ out: {}, reported: ["SchemaMismatch"] });
  });
  it("on a page without the shell-cookies script reads nothing and saves nothing", () => {
    const blank: ShellPage = { names: null, path: "/story" };
    expect(run(ShellPrefs.use((prefs) => prefs.saveNavSections({ more: true })), blank).jar).toBe("");
    expect(run(Effect.andThen(given("hc_shell_nav_sections=%7B%22more%22%3Atrue%7D"), navSections), blank).out)
      .toEqual({});
  });
});

describe("chat last", () => {
  it("saves the chat as ChatLast's JSON", () => {
    expect(run(ShellPrefs.use((prefs) => prefs.saveChatLast("thread-9"))).jar).toBe(
      "hc_shell_chat_last=%7B%22id%22%3A%22thread-9%22%7D",
    );
  });
});

// The same cookies as TestReadShellState's sidebar rows (app/srv/
// shell_state_test.go), which read them with the server's decoder.
describe("sidebar", () => {
  const sidebarCollapsed = ShellPrefs.use((prefs) => prefs.sidebarCollapsed);
  it("saves collapsed as SidebarPreference's JSON", () => {
    expect(run(ShellPrefs.use((prefs) => prefs.saveSidebarCollapsed(true))).jar).toBe(
      "hc_shell_sidebar=%7B%22collapsed%22%3Atrue%7D",
    );
  });
  it("saves expanded as SidebarPreference's JSON", () => {
    expect(run(ShellPrefs.use((prefs) => prefs.saveSidebarCollapsed(false))).jar).toBe(
      "hc_shell_sidebar=%7B%22collapsed%22%3Afalse%7D",
    );
  });
  it("reads what it saved", () => {
    const saved = Effect.andThen(ShellPrefs.use((prefs) => prefs.saveSidebarCollapsed(true)), sidebarCollapsed);
    expect(run(saved).out).toBe(true);
  });
  it("reads nothing saved as expanded", () => {
    expect(run(sidebarCollapsed)).toEqual({ jar: "", out: false, reported: [] });
  });
  it("reports a value that doesn't decode, and reads it as expanded", () => {
    const { out, reported } = run(
      Effect.andThen(given("hc_shell_sidebar=%7B%22collapsed%22%3A%22yes%22%7D"), sidebarCollapsed),
    );
    expect({ out, reported }).toEqual({ out: false, reported: ["SchemaMismatch"] });
  });
});
