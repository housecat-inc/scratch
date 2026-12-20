import { describe, expect, it } from "vite-plus/test";

import { merged } from "./history";

describe("merged", () => {
  const cases: { base: unknown; name: string; out: Record<string, unknown>; patch: Record<string, unknown> }[] = [
    {
      name: "spreads the base and sets the patch",
      base: { htmx: true },
      patch: { hcChatDepth: 1 },
      out: { hcChatDepth: 1, htmx: true },
    },
    {
      name: "deletes a key the patch sets to undefined",
      base: { hcChatDepth: 2, htmx: true },
      patch: { hcChatDepth: undefined },
      out: { htmx: true },
    },
    {
      name: "starts from nothing when the base is not an object",
      base: null,
      patch: { htmx: true },
      out: { htmx: true },
    },
  ];
  // Every case also checks that the base is left as it was, against a
  // snapshot taken before the call.
  for (const c of cases) {
    it(c.name, () => {
      const before = structuredClone(c.base);
      expect(merged(c.base, c.patch)).toEqual(c.out);
      expect(c.base).toEqual(before);
    });
  }
});
