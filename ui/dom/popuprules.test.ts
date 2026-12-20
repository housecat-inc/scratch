import { describe, expect, it } from "vite-plus/test";

import { anchorFor, dismissesOnFocusOut, type FocusPlace, returnsFocus } from "./popuprules";

describe("dismissesOnFocusOut", () => {
  it.each<{ dismissible: boolean; lost: boolean; name: string; next: FocusPlace; out: boolean }>([
    {
      dismissible: true,
      lost: false,
      name: "focus moving elsewhere on the page closes the popup",
      next: "elsewhere",
      out: true,
    },
    { dismissible: true, lost: false, name: "focus moving within the popup keeps it open", next: "inside", out: false },
    {
      dismissible: true,
      lost: false,
      name: "focus moving to the trigger leaves closing to its click",
      next: "trigger",
      out: false,
    },
    {
      dismissible: true,
      lost: false,
      name: "focus going nowhere leaves closing to light dismiss",
      next: "nowhere",
      out: false,
    },
    {
      dismissible: false,
      lost: false,
      name: "a modal popover stays open when focus leaves it",
      next: "elsewhere",
      out: false,
    },
    {
      dismissible: true,
      lost: true,
      name: "a list that closes on lost focus closes when focus goes nowhere",
      next: "nowhere",
      out: true,
    },
    {
      dismissible: true,
      lost: true,
      name: "a list that closes on lost focus still closes when focus goes elsewhere",
      next: "elsewhere",
      out: true,
    },
    {
      dismissible: true,
      lost: true,
      name: "a list that closes on lost focus stays open when focus moves within it",
      next: "inside",
      out: false,
    },
    {
      dismissible: true,
      lost: true,
      name: "a list that closes on lost focus leaves the trigger to its click",
      next: "trigger",
      out: false,
    },
    {
      dismissible: false,
      lost: true,
      name: "lost focus never closes a popup that refuses focus out",
      next: "nowhere",
      out: false,
    },
  ])("$name", ({ dismissible, lost, next, out }) => {
    expect(dismissesOnFocusOut(next, dismissible, lost)).toBe(out);
  });
});

describe("returnsFocus", () => {
  it.each<{ active: FocusPlace; name: string; out: boolean }>([
    { active: "inside", name: "focus inside the closing popup goes back", out: true },
    { active: "nowhere", name: "focus left on nothing goes back", out: true },
    { active: "elsewhere", name: "focus moved elsewhere stays there", out: false },
    { active: "trigger", name: "focus already on the trigger stays there", out: false },
  ])("$name", ({ active, out }) => {
    expect(returnsFocus(active)).toBe(out);
  });
});

describe("anchorFor", () => {
  it.each<{ name: string; named: string | null; opener: string | null; out: string | null; trigger: string | null }>([
    { name: "the opener comes first", named: "named", opener: "opener", out: "opener", trigger: "trigger" },
    { name: "then the anchor the family names", named: "named", opener: null, out: "named", trigger: "trigger" },
    { name: "then the trigger", named: null, opener: null, out: "trigger", trigger: "trigger" },
    { name: "a popup with none of them has no anchor", named: null, opener: null, out: null, trigger: null },
  ])("$name", ({ named, opener, out, trigger }) => {
    expect(anchorFor(opener, named, trigger)).toBe(out);
  });
});
