import { expect, test } from "vite-plus/test";
import { indexOfFrom } from "./search";

test.each(
  [
    ["abcabc", "a", 1, 3],
    ["abc", "b", 1.9, 1],
    ["abc", "a", -100, 0],
    ["abc", "", Number.POSITIVE_INFINITY, 3],
    ["abc", "a", Number.NaN, 0],
    ["a🤖a", "a", 1, 3],
    ["a🤖a", "🤖", 2, -1],
  ] as const,
)("offset search preserves string positions", (text, needle, start, expected) => {
  expect(indexOfFrom(text, needle, start)).toBe(expected);
});
