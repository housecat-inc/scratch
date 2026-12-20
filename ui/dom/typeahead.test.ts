import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { typeahead, TYPEAHEAD_RESET } from "./typeahead";

const items = ["Apple", "Apricot", "Banana"].map((textContent) => ({ textContent }) as HTMLElement);
const textOf = (item: HTMLElement) => item.textContent;

afterEach(() => vi.restoreAllMocks());

describe("typeahead", () => {
  it("cycles matching items when a letter is repeated, including wrapping", () => {
    vi.spyOn(performance, "now").mockReturnValue(2000);
    const buffer = typeahead();
    const first = buffer.next(items, "a", null, textOf);
    const second = buffer.next(items, "a", first, textOf);
    expect(first).toBe(items[0]);
    expect(second).toBe(items[1]);
    expect(buffer.next(items, "a", second, textOf)).toBe(first);
  });

  it("narrows a prefix from the original position and returns null for no match", () => {
    vi.spyOn(performance, "now").mockReturnValue(2000);
    const buffer = typeahead();
    const first = buffer.next(items, "a", null, textOf);
    const second = buffer.next(items, "p", first, textOf);
    expect(second).toBe(first);
    expect(buffer.next(items, "r", second, textOf)).toBe(items[1]);
    expect(buffer.next(items, "z", items[1], textOf)).toBeNull();
  });

  it("starts a new query after the reset interval", () => {
    const clock = vi.spyOn(performance, "now").mockReturnValue(2000);
    const buffer = typeahead();
    const first = buffer.next(items, "a", null, textOf);
    clock.mockReturnValue(2000 + TYPEAHEAD_RESET + 1);
    expect(buffer.next(items, "b", first, textOf)).toBe(items[2]);
  });

  it("clears the previous query when a list closes", () => {
    vi.spyOn(performance, "now").mockReturnValue(2000);
    const buffer = typeahead();
    buffer.next(items, "a", null, textOf);
    buffer.clear();
    expect(buffer.next(items, "b", null, textOf)).toBe(items[2]);
  });
});
