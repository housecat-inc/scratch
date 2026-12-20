import { describe, expect, it } from "vite-plus/test";
import { createOptimisticState } from "./optimistic";

describe("optimistic reducers", () => {
  it("rebases pending increments over an external mutation", () => {
    const state = createOptimisticState({ value: 0, version: 0 }, (a, b) => a - b);
    for (const id of ["A", "B", "C"]) state.set(id, (n) => n + 1);
    expect(state.get()).toBe(3);
    state.receive({ value: 2, version: 2 }, ["A"]);
    expect(state.get()).toBe(4);
    state.receive({ value: 3, version: 3 }, ["A", "B"]);
    expect(state.get()).toBe(4);
    state.receive({ value: 4, version: 4 }, ["A", "B", "C"]);
    expect(state.get()).toBe(4);
    expect(state.pending()).toEqual([]);
  });

  it("does not replay mutations already included in a response that arrives first", () => {
    const state = createOptimisticState({ value: 0, version: 0 }, (a, b) => a - b);
    for (const id of ["A", "B", "C"]) state.set(id, (n) => n + 1);
    state.receive({ value: 4, version: 4 }, ["A", "B", "C"]);
    state.receive({ value: 2, version: 2 }, ["A"]);
    state.receive({ value: 3, version: 3 }, ["A", "B"]);
    expect(state.get()).toBe(4);
  });

  it("uses explicit acknowledgements when server processing order differs", () => {
    const state = createOptimisticState({ value: 0, version: 0 }, (a, b) => a - b);
    for (const id of ["A", "B", "C"]) state.set(id, (n) => n + 1);
    state.receive({ value: 2, version: 2 }, ["C"]);
    expect(state.get()).toBe(4);
    state.receive({ value: 3, version: 3 }, ["C", "A"]);
    expect(state.get()).toBe(4);
    state.receive({ value: 4, version: 4 }, ["C", "A", "B"]);
    expect(state.get()).toBe(4);
  });

  it("replays generic reducers in intent order and removes failures", () => {
    const initial = { title: "old", tags: [] as string[] };
    const state = createOptimisticState({ value: initial, version: 0 }, (a, b) => a - b);
    state.set("rename", (value) => ({ ...value, title: "new" }));
    state.set("tag", (value) => ({ ...value, tags: [...value.tags, value.title] }));
    expect(state.get()).toEqual({ title: "new", tags: ["new"] });
    state.remove("rename");
    expect(state.get()).toEqual({ title: "old", tags: ["old"] });
    state.receive({ value: { title: "external", tags: ["server"] }, version: 1 }, []);
    expect(state.get()).toEqual({ title: "external", tags: ["server", "external"] });
    expect(initial).toEqual({ title: "old", tags: [] });
  });
});
