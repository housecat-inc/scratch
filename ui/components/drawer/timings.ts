// The peek's timings, which ui/css/theme.css declares beside the sidebar's
// duration so they are tuned together: how long the pointer or keyboard
// focus rests in a collapsed column before it peeks, how long after both
// leave it folds back, and the quick-exit window, inside which leaving folds
// it at once. ./peek reads them from the root's computed style, once.

import * as Duration from "effect/Duration";
import * as Effect from "effect/Effect";
import * as Schema from "effect/Schema";
import * as SchemaTransformation from "effect/SchemaTransformation";
import * as Str from "effect/String";

import type { ClientErrorReporter } from "../../dom/reporter";
import { mismatched } from "../../dom/wire";

// Millis and Seconds are a CSS <time> in ms and in s, such as 150ms or
// 0.15s, decoded as a Duration. A time is never negative.
const Millis = Schema.TemplateLiteralParser([Schema.Finite.check(Schema.isGreaterThanOrEqualTo(0)), "ms"]).pipe(
  Schema.decodeTo(
    Schema.Duration,
    SchemaTransformation.transform({
      decode: ([n]) => Duration.millis(n),
      encode: (d) => [Duration.toMillis(d), "ms"] as const,
    }),
  ),
);
const Seconds = Schema.TemplateLiteralParser([Schema.Finite.check(Schema.isGreaterThanOrEqualTo(0)), "s"]).pipe(
  Schema.decodeTo(
    Schema.Duration,
    SchemaTransformation.transform({
      decode: ([n]) => Duration.seconds(n),
      encode: (d) => [Duration.toSeconds(d), "s"] as const,
    }),
  ),
);

// CssTime is a CSS <time> as a token holds it, decoded as a Duration.
export const CssTime = Schema.Union([Millis, Seconds]);

// PeekTimings are the peek's three timings.
export interface PeekTimings {
  readonly fold: Duration.Duration;
  readonly peek: Duration.Duration;
  readonly quickExit: Duration.Duration;
}

// TOKENS are the custom properties each timing is read from.
export const TOKENS: { readonly [K in keyof PeekTimings]: string } = {
  fold: "--shell-sidebar-fold-delay",
  peek: "--shell-sidebar-peek-delay",
  quickExit: "--shell-sidebar-quick-exit",
};

// DEFAULT_TIMINGS are theme.css' values, which stand in for a token that is
// missing or does not parse.
export const DEFAULT_TIMINGS: PeekTimings = {
  fold: Duration.millis(150),
  peek: Duration.millis(150),
  quickExit: Duration.millis(300),
};

// TokenSource is where the tokens are read: a computed style.
export type TokenSource = Pick<CSSStyleDeclaration, "getPropertyValue">;

// timingsFrom reads the peek's timings from style. A token that is missing
// or is not a CSS time is a bug, reported, and its default stands in.
export const timingsFrom = Effect.fnUntraced(function*(style: TokenSource) {
  const read = (key: keyof PeekTimings): Effect.Effect<Duration.Duration, never, ClientErrorReporter> =>
    Schema.decodeUnknownEffect(CssTime)(Str.trim(style.getPropertyValue(TOKENS[key]))).pipe(
      Effect.catchTag(
        "SchemaError",
        (error) =>
          mismatched(CssTime, { endpoint: "ui/css/theme.css", operation: `drawer.peek ${TOKENS[key]}` }, error.issue)
            .pipe(Effect.as(DEFAULT_TIMINGS[key])),
      ),
    );
  return {
    fold: yield* read("fold"),
    peek: yield* read("peek"),
    quickExit: yield* read("quickExit"),
  } satisfies PeekTimings;
});
