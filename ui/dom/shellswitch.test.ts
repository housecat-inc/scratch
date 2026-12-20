import { describe, expect, it } from "vite-plus/test";

import { index, type ShellSwitchIn } from "./shellswitch";

// The same literal table as TestShellSwitchIndex
// (app/ui/layouts/app_layout_test.go), which renders the server's switch for
// each row: the two rules are one, and a change to either table is a change
// to both.
describe("index", () => {
  const cases: { in: ShellSwitchIn; name: string; out: -1 | 0 | 1 }[] = [
    { in: { card: false, chat: false, rail: true }, name: "mail page with the rail: Mail", out: 0 },
    { in: { card: false, chat: true, rail: true }, name: "chat open with the rail: Chat", out: 1 },
    { in: { card: true, chat: false, rail: true }, name: "settings card with the rail, chat closed: nothing", out: -1 },
    { in: { card: true, chat: true, rail: true }, name: "settings card with the rail, chat open: Chat", out: 1 },
    { in: { card: false, chat: false, rail: false }, name: "no rail: nothing", out: -1 },
    { in: { card: false, chat: true, rail: false }, name: "no rail, chat in the URL: nothing", out: -1 },
    { in: { card: true, chat: false, rail: false }, name: "no rail over the card: nothing", out: -1 },
    { in: { card: true, chat: true, rail: false }, name: "no rail over the card, chat in the URL: nothing", out: -1 },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(index(c.in)).toBe(c.out);
    });
  }
});
