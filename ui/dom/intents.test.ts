import * as Effect from "effect/Effect";
import * as Fiber from "effect/Fiber";
import * as Semaphore from "effect/Semaphore";
import { describe, expect, it, vi } from "vite-plus/test";

import { type Change, createIntentStore, installLeaveFlush, type IntentOptions } from "./intents";

type Body = { addLabelIds: string[]; removeLabelIds: string[] };

type Sent = {
  body: Body;
  keepalive: boolean;
  reject: (err: Error) => void;
  resolve: (result?: string) => void;
  scope: string;
};

// harness wires a store to a sender the test answers by hand, folding
// booleans into add and remove lists the way the mail adapter does.
function harness(extra: Pick<IntentOptions<boolean, Body, string | undefined>, "confirm"> = {}) {
  const sent: Sent[] = [];
  const answered: { result: string | undefined; scope: string }[] = [];
  const failed: { changes: Change<boolean>[]; scope: string }[] = [];
  const store = createIntentStore<boolean, Body, string | undefined>({
    ...extra,
    fold(changes) {
      const body: Body = { addLabelIds: [], removeLabelIds: [] };
      for (const c of changes) (c.value ? body.addLabelIds : body.removeLabelIds).push(c.key);
      return body.addLabelIds.length || body.removeLabelIds.length ? body : null;
    },
    send(scope, body, keepalive) {
      return new Promise<string | undefined>((resolve, reject) => {
        sent.push({ body, keepalive, reject, resolve, scope });
      });
    },
    answered(scope, result) {
      answered.push({ result, scope });
    },
    failed(scope, changes) {
      failed.push({ changes, scope });
    },
  }, { Effect, Fiber, Semaphore });
  return { answered, failed, sent, store };
}

// settle lets the Effect scheduler and adapter promises make progress.
async function settle(): Promise<void> {
  await new Promise<void>((resolve) => setTimeout(resolve, 0));
}

const T = "t1";
const signal = () => new AbortController().signal;

describe("set", () => {
  it("folds several changes made in one task into one request", async () => {
    const { sent, store } = harness();
    store.set(T, "A", true);
    store.set(T, "B", true);
    await settle();
    expect(sent).toHaveLength(1);
    expect(sent[0].body).toEqual({ addLabelIds: ["A", "B"], removeLabelIds: [] });
    expect(sent[0].keepalive).toBe(false);
  });

  it("works out the body when the request's turn comes, so a change undone before then sends nothing", async () => {
    const { sent, store } = harness();
    store.seed(T, "B", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "B", true);
    store.set(T, "B", false);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(1);
  });

  it("sends changes made while a request is in flight as one request after it", async () => {
    const { sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    store.set(T, "B", true);
    store.set(T, "C", false);
    await settle();
    expect(sent).toHaveLength(1);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(2);
    expect(sent[1].body).toEqual({ addLabelIds: ["B"], removeLabelIds: ["C"] });
  });

  it("measures pending against the value in flight, so an untick behind a held tick is sent after it", async () => {
    const { sent, store } = harness();
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "A", false);
    store.set(T, "A", true);
    store.set(T, "A", false);
    await settle();
    expect(sent).toHaveLength(1);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(2);
    expect(sent[1].body).toEqual({ addLabelIds: [], removeLabelIds: ["A"] });
  });

  it("redraws subscribers at once and does not send what the server already has", async () => {
    const { sent, store } = harness();
    const drawn: [string, boolean][] = [];
    store.seed(T, "A", true);
    store.subscribe(T, "A", (key, value) => drawn.push([key, value]), signal());
    store.set(T, "A", true);
    await settle();
    expect(drawn).toEqual([["A", true], ["A", true]]);
    expect(sent).toHaveLength(0);
  });
});

describe("answers", () => {
  it("confirms the carried keys on success and reports the answer", async () => {
    const { answered, sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    sent[0].resolve("ok");
    await settle();
    expect(store.get(T, "A")).toBe(true);
    expect(answered).toEqual([{ result: "ok", scope: T }]);
    store.set(T, "A", true);
    await settle();
    expect(sent).toHaveLength(1);
  });

  it("on failure puts back only the keys the user has not changed since, and reports once", async () => {
    const { failed, sent, store } = harness();
    const drawn: [string, boolean][] = [];
    store.seed(T, "A", false);
    store.seed(T, "B", false);
    store.subscribe(T, null, (key, value) => drawn.push([key, value]), signal());
    drawn.length = 0;
    store.set(T, "A", true);
    store.set(T, "B", true);
    await settle();
    expect(sent).toHaveLength(1);
    store.set(T, "B", false);
    sent[0].reject(new Error("HTTP 500"));
    await settle();
    expect(drawn).toEqual([["A", true], ["B", true], ["B", false], ["A", false]]);
    expect(failed).toHaveLength(1);
    expect(failed[0].changes).toEqual([{ key: "A", value: true }, { key: "B", value: true }]);
    expect(store.get(T, "A")).toBe(false);
    expect(store.get(T, "B")).toBe(false);
    expect(sent).toHaveLength(1);
  });

  it("keeps a wish made after a failed request went and sends it next", async () => {
    const sent: { reject: () => void; resolve: () => void; value: string }[] = [];
    const store = createIntentStore<string, string, void>({
      fold: (changes) => changes.map((c) => c.value).join(","),
      send: (_scope, body) =>
        new Promise<void>((resolve, reject) =>
          sent.push({ reject: () => reject(new Error("no")), resolve, value: body })
        ),
    }, { Effect, Fiber, Semaphore });
    store.seed(T, "A", "x");
    store.set(T, "A", "y");
    await settle();
    store.set(T, "A", "z");
    sent[0].reject();
    await settle();
    expect(store.get(T, "A")).toBe("z");
    expect(sent.map((s) => s.value)).toEqual(["y", "z"]);
  });

  it("keeps a wish the server has not got yet while a later request still carries another value", async () => {
    const { sent, store } = harness();
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "A", false);
    store.flush();
    expect(sent).toHaveLength(2);
    store.set(T, "A", true);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(3);
    expect(sent[2].body).toEqual({ addLabelIds: ["A"], removeLabelIds: [] });
    sent[1].resolve();
    sent[2].resolve();
    await settle();
    expect(store.get(T, "A")).toBe(true);
    await expect(store.settled(T)).resolves.toBeUndefined();
  });

  it("releases the carried values when answered throws, so the key is not left in flight", async () => {
    const sent: { resolve: () => void }[] = [];
    const store = createIntentStore<boolean, string, void>({
      answered: () => {
        throw new Error("counts element missing");
      },
      fold: (changes) => changes.map((c) => c.key).join(","),
      send: () => new Promise<void>((resolve) => sent.push({ resolve })),
    }, { Effect, Fiber, Semaphore });
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    sent[0].resolve();
    await settle();
    expect(store.get(T, "A")).toBe(true);
    store.seed(T, "A", false);
    expect(store.get(T, "A")).toBe(false);
    store.set(T, "A", true);
    await settle();
    expect(sent).toHaveLength(2);
  });

  it("treats a send that throws instead of rejecting as a failed request, from the lane and from a flush", async () => {
    const failed: string[] = [];
    const store = createIntentStore<boolean, string, void>({
      failed: (scope) => failed.push(scope),
      fold: (changes) => changes.map((c) => c.key).join(","),
      send: () => {
        throw new TypeError("bad url");
      },
    }, { Effect, Fiber, Semaphore });
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    expect(failed).toEqual([T]);
    expect(store.get(T, "A")).toBe(false);
    store.set(T, "A", true);
    store.set("s2", "B", true);
    expect(() => store.flush()).not.toThrow();
    await settle();
    expect(failed).toEqual([T, T, "s2"]);
    expect(store.get(T, "A")).toBe(false);
    store.seed(T, "A", true);
    expect(store.get(T, "A")).toBe(true);
    await expect(store.settled(T)).resolves.toBeUndefined();
  });

  it("a flush does not hide the answer of the request before it", async () => {
    const { answered, sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    store.set(T, "B", true);
    store.flush();
    expect(sent).toHaveLength(2);
    sent[0].resolve("first");
    await settle();
    expect(answered).toEqual([{ result: "first", scope: T }]);
    sent[1].resolve("second");
    await settle();
    expect(answered).toEqual([{ result: "first", scope: T }, { result: "second", scope: T }]);
  });

  it("a request the lane sends after a flush is the latest, not the flush", async () => {
    const { answered, sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    sent[0].resolve("first");
    await settle();
    store.set(T, "B", true);
    store.flush();
    store.set(T, "C", true);
    await settle();
    expect(sent).toHaveLength(3);
    sent[2].resolve("third");
    sent[1].resolve("flushed");
    await settle();
    expect(answered.map((a) => a.result)).toEqual(["first", "third"]);
  });

  it("accepts the server's confirmation of a superseded write without resending", async () => {
    const { sent, store } = harness({
      confirm: (_scope, changes, result) =>
        result === "superseded" ? changes.map((c) => ({ ...c, value: false })) : changes,
    });
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "A", false);
    store.flush();
    sent[1].resolve();
    await settle();
    sent[0].resolve("superseded");
    await store.settled(T);
    expect(store.get(T, "A")).toBe(false);
    expect(sent).toHaveLength(2);
  });
});

describe("eviction", () => {
  it("drops a scope once its work has settled and its last subscriber has gone", async () => {
    const { sent, store } = harness();
    const controller = new AbortController();
    store.seed(T, "A", false);
    store.subscribe(T, "A", () => undefined, controller.signal);
    store.set(T, "A", true);
    await vi.waitFor(() => expect(sent).toHaveLength(1));
    sent[0].resolve();
    await store.settled(T);
    expect(store.get(T, "A")).toBe(true);
    controller.abort();
    expect(store.get(T, "A")).toBeUndefined();
    await expect(store.settled(T)).resolves.toBeUndefined();
  });

  it("keeps a scope with a wish outstanding or a request in flight", async () => {
    const { sent, store } = harness();
    const controller = new AbortController();
    store.subscribe(T, "A", () => undefined, controller.signal);
    store.set(T, "A", true);
    controller.abort();
    expect(store.get(T, "A")).toBe(true);
    await vi.waitFor(() => expect(sent).toHaveLength(1));
    expect(store.get(T, "A")).toBe(true);
    sent[0].resolve();
    await store.settled(T);
    expect(store.get(T, "A")).toBeUndefined();
  });
});

describe("scopes", () => {
  it("runs one scope's requests one after another and scopes independently", async () => {
    const { sent, store } = harness();
    store.set("s1", "A", true);
    store.set("s2", "A", true);
    await settle();
    expect(sent.map((s) => s.scope)).toEqual(["s1", "s2"]);
    store.set("s1", "B", true);
    await settle();
    expect(sent).toHaveLength(2);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(3);
    expect(sent[2].scope).toBe("s1");
  });

  it("run waits its turn in the lane and its failure reaches only its caller", async () => {
    const { sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    let ran = false;
    const done = store.run(T, () => {
      ran = true;
      return Promise.reject(new Error("create failed"));
    });
    await settle();
    expect(ran).toBe(false);
    sent[0].resolve();
    await expect(done).rejects.toThrow("create failed");
    store.set(T, "B", true);
    await vi.waitFor(() => expect(sent).toHaveLength(2));
    sent[1].resolve();
    await store.settled(T);
  });

  it("settled resolves once nothing is pending, queued or in flight", async () => {
    const { sent, store } = harness();
    await expect(store.settled(T)).resolves.toBeUndefined();
    store.set(T, "A", true);
    let settledAt = "";
    const waiting = store.settled(T).then(() => {
      settledAt = "done";
    });
    await settle();
    expect(settledAt).toBe("");
    store.set(T, "B", true);
    sent[0].resolve();
    await settle();
    expect(settledAt).toBe("");
    sent[1].resolve();
    await waiting;
    expect(settledAt).toBe("done");
  });
});

describe("flush", () => {
  it("sends every pending change not already in flight, with keepalive, and never sends it again", async () => {
    const { sent, store } = harness();
    store.set(T, "A", true);
    await settle();
    store.set(T, "B", true);
    store.set(T, "C", false);
    store.flush();
    expect(sent).toHaveLength(2);
    expect(sent[1].keepalive).toBe(true);
    expect(sent[1].body).toEqual({ addLabelIds: ["B"], removeLabelIds: ["C"] });
    sent[1].resolve();
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(2);
    expect(store.get(T, "B")).toBe(true);
    expect(store.get(T, "C")).toBe(false);
  });

  it("carries an untick held behind an in-flight tick", async () => {
    const { sent, store } = harness();
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "A", false);
    store.flush();
    expect(sent).toHaveLength(2);
    expect(sent[1].body).toEqual({ addLabelIds: [], removeLabelIds: ["A"] });
    sent[0].resolve();
    sent[1].resolve();
    await settle();
    expect(sent).toHaveLength(2);
    expect(store.get(T, "A")).toBe(false);
  });

  it("is a request like any other if the page lives on: a failed flush puts its keys back", async () => {
    const { failed, sent, store } = harness();
    const drawn: [string, boolean][] = [];
    store.seed(T, "B", false);
    store.subscribe(T, "B", (key, value) => drawn.push([key, value]), signal());
    store.set(T, "A", true);
    await settle();
    store.set(T, "B", true);
    store.flush();
    sent[1].reject(new Error("HTTP 500"));
    await settle();
    expect(failed).toHaveLength(1);
    expect(drawn).toEqual([["B", false], ["B", true], ["B", false]]);
    sent[0].resolve();
    await settle();
    expect(sent).toHaveLength(2);
    await expect(store.settled(T)).resolves.toBeUndefined();
  });

  it("sends nothing when nothing is pending", () => {
    const { sent, store } = harness();
    store.seed(T, "A", true);
    store.flush();
    expect(sent).toHaveLength(0);
  });
});

describe("seed and subscribe", () => {
  it("seed is ignored for a key with a change pending or in flight, and says whether it was taken", async () => {
    const { sent, store } = harness();
    store.set(T, "A", true);
    expect(store.seed(T, "A", false)).toBe(false);
    expect(store.get(T, "A")).toBe(true);
    await settle();
    expect(store.seed(T, "A", false)).toBe(false);
    expect(store.get(T, "A")).toBe(true);
    sent[0].resolve();
    await settle();
    expect(store.seed(T, "A", false)).toBe(true);
    expect(store.get(T, "A")).toBe(false);
  });

  it("seed is taken again once a failed request's key, reverted meanwhile, has nothing pending or in flight", async () => {
    const { sent, store } = harness();
    store.seed(T, "A", false);
    store.set(T, "A", true);
    await settle();
    store.set(T, "A", false);
    sent[0].reject(new Error("HTTP 500"));
    await settle();
    expect(sent).toHaveLength(1);
    store.seed(T, "A", true);
    expect(store.get(T, "A")).toBe(true);
  });

  it("queues the save even when a subscriber throws on the redraw", async () => {
    const { sent, store } = harness();
    store.subscribe(
      T,
      "A",
      () => {
        throw new Error("render failed");
      },
      signal(),
    );
    expect(() => store.set(T, "A", true)).toThrow("render failed");
    await settle();
    expect(sent).toHaveLength(1);
  });

  it("seed redraws a key whose confirmed value changed", () => {
    const { store } = harness();
    const drawn: [string, boolean][] = [];
    store.subscribe(T, "A", (key, value) => drawn.push([key, value]), signal());
    store.seed(T, "A", true);
    expect(store.seed(T, "A", true)).toBe(true);
    store.seed(T, "A", false);
    expect(drawn).toEqual([["A", true], ["A", false]]);
  });

  it("subscribe draws what is known at once, by key or for the whole scope, until its signal aborts", () => {
    const { store } = harness();
    store.seed(T, "A", true);
    store.seed(T, "B", false);
    const byKey: [string, boolean][] = [];
    const whole: [string, boolean][] = [];
    const controller = new AbortController();
    store.subscribe(T, "A", (key, value) => byKey.push([key, value]), controller.signal);
    store.subscribe(T, null, (key, value) => whole.push([key, value]), controller.signal);
    expect(byKey).toEqual([["A", true]]);
    expect(whole).toEqual([["A", true], ["B", false]]);
    controller.abort();
    store.set(T, "A", false);
    expect(byKey).toHaveLength(1);
    expect(whole).toHaveLength(2);
  });
});

describe("installLeaveFlush", () => {
  it("flushes on pagehide and when the page is hidden, not when it shows again", () => {
    const flush = vi.fn();
    const listeners: Record<string, () => void> = {};
    const target = {
      addEventListener: (type: string, listener: () => void) => {
        listeners[type] = listener;
      },
      document: {
        addEventListener: (type: string, listener: () => void) => {
          listeners[type] = listener;
        },
        visibilityState: "visible",
      },
    };
    installLeaveFlush({ flush }, target);
    listeners.pagehide();
    expect(flush).toHaveBeenCalledTimes(1);
    target.document.visibilityState = "hidden";
    listeners.visibilitychange();
    expect(flush).toHaveBeenCalledTimes(2);
    target.document.visibilityState = "visible";
    listeners.visibilitychange();
    expect(flush).toHaveBeenCalledTimes(2);
  });
});
