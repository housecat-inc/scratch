import * as Effect from "effect/Effect";
import * as Schema from "effect/Schema";
import { describe, expect, it } from "vite-plus/test";

import { cookieEntry, CookieJar, decodeCookie, readCookie, writeCookie } from "./cookies";

const Saved = Schema.Struct({ id: Schema.String });

// outcome is what an effect succeeds with, or the tag it fails with.
const outcome = <A, E extends { readonly _tag: string }>(effect: Effect.Effect<A, E>): A | string =>
  Effect.runSync(Effect.match(effect, { onFailure: (error) => error._tag, onSuccess: (value) => value }));

describe("cookieEntry", () => {
  it("encodes the value with its Schema as JSON and scopes the cookie to the site", () => {
    expect(outcome(cookieEntry(Saved, "saved", { id: "a b&c" }, "1 minute"))).toBe(
      "saved=%7B%22id%22%3A%22a%20b%26c%22%7D; Max-Age=60; Path=/; SameSite=Lax",
    );
  });
  it("fails with SchemaError for a value its Schema does not encode", () => {
    const Short = Schema.Struct({ id: Schema.String.check(Schema.isMaxLength(2)) });
    expect(outcome(cookieEntry(Short, "saved", { id: "too long" }, "1 minute"))).toBe("SchemaError");
  });
  it("fails with CookiesError for a name a cookie can't have", () => {
    expect(outcome(cookieEntry(Saved, "no name", { id: "x" }, "1 minute"))).toBe("CookiesError");
  });
});

describe("decodeCookie", () => {
  const cases: { cookies: string; name: string; out: { id: string } | string }[] = [
    { cookies: "", name: "absent from an empty jar", out: "CookieAbsent" },
    { cookies: "saved=%7B%22id%22%3A%22t9%22%7D", name: "the only cookie", out: { id: "t9" } },
    {
      cookies: "x_saved=%7B%22id%22%3A%22no%22%7D; saved=%7B%22id%22%3A%22yes%22%7D",
      name: "not a cookie whose name ends the same",
      out: { id: "yes" },
    },
    { cookies: "saved=%E0%A4%A", name: "broken escaping", out: "SchemaError" },
    { cookies: "saved=thread-9", name: "not JSON", out: "SchemaError" },
    { cookies: "saved=%7B%22id%22%3A9%7D", name: "JSON of another shape", out: "SchemaError" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(outcome(decodeCookie(Saved, c.cookies, "saved"))).toEqual(c.out);
    });
  }
});

describe("CookieJar.layerTest", () => {
  it("reads back what writeCookie saved, the latest under each name", () => {
    const out = Effect.runSync(
      Effect.gen(function*() {
        yield* writeCookie(Saved, "saved", { id: "first" }, "1 minute");
        yield* writeCookie(Saved, "other", { id: "o" }, "1 minute");
        yield* writeCookie(Saved, "saved", { id: "second" }, "1 minute");
        return yield* readCookie(Saved, "saved");
      }).pipe(Effect.provide(CookieJar.layerTest)),
    );
    expect(out).toEqual({ id: "second" });
  });
});
