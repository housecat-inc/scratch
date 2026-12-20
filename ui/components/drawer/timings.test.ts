import * as Arr from "effect/Array";
import * as Duration from "effect/Duration";
import * as Effect from "effect/Effect";
import * as Ref from "effect/Ref";
import { describe, expect, it } from "vite-plus/test";

import { ClientErrorReporter, ClientErrorReports } from "../../dom/reporter";
import { DEFAULT_TIMINGS, timingsFrom, TOKENS, type TokenSource } from "./timings";

// styleOf is a computed style that holds values, by token.
function styleOf(values: Record<string, string>): TokenSource {
  return { getPropertyValue: (name: string) => values[name] ?? "" };
}

// read reads the timings from values, and answers them in millis with the
// tags of what was reported.
function read(values: Record<string, string>): { millis: Record<string, number>; reported: readonly string[] } {
  return Effect.runSync(
    Effect.gen(function*() {
      const t = yield* timingsFrom(styleOf(values));
      const reported = Arr.map(yield* Ref.get(yield* ClientErrorReports), (r) => r.name);
      return {
        millis: {
          fold: Duration.toMillis(t.fold),
          peek: Duration.toMillis(t.peek),
          quickExit: Duration.toMillis(t.quickExit),
        },
        reported,
      };
    }).pipe(Effect.provide(ClientErrorReporter.layerTest)),
  );
}

describe("peek timings", () => {
  it("reads each token as a CSS time, in ms or s, as a minifier writes it (.3s), around any whitespace", () => {
    expect(read({ [TOKENS.fold]: "0.2s", [TOKENS.peek]: " 120ms", [TOKENS.quickExit]: ".3s " })).toEqual({
      millis: { fold: 200, peek: 120, quickExit: 300 },
      reported: [],
    });
  });

  it("reports a token that is missing or is not a time, and takes its default", () => {
    expect(read({ [TOKENS.fold]: "fast", [TOKENS.peek]: "150ms", [TOKENS.quickExit]: "-5ms" })).toEqual({
      millis: { fold: Duration.toMillis(DEFAULT_TIMINGS.fold), peek: 150, quickExit: 300 },
      reported: ["SchemaMismatch", "SchemaMismatch"],
    });
    expect(read({}).millis).toEqual({ fold: 150, peek: 150, quickExit: 300 });
  });
});
