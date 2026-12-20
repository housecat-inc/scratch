import * as Effect from "effect/Effect";
import * as Fiber from "effect/Fiber";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { chatHref, type ChatPanelHost, createChatPanel, FIELD, mounted, STARTED, unsettled } from "./chatpanel";

const runtime = { Effect, Fiber };

function nameOf(el: unknown): string {
  return (el as { name: string }).name;
}

// panelOf is a chat panel showing thread, "" for a new chat, whose composer
// field is named "<name> field" for the log. started gives it a message, and
// added marks the panel or its composer field as htmx-added, as htmx does
// until it settles them; a test clears it to settle them.
type PanelState = { added?: "field" | "panel" | undefined; started?: boolean | undefined };

function panelOf(name: string, thread: string, state: PanelState = {}): Element {
  const field = {
    closest: (selector: string) => (selector === ".htmx-added" && state.added ? {} : null),
    name: name + " field",
  };
  const message = {};
  return {
    classList: { contains: (token: string) => token === "htmx-added" && state.added === "panel" },
    getAttribute: (attr: string) => (attr === "data-selected-thread" ? thread : null),
    hasAttribute: (attr: string) => attr === "data-chat",
    name,
    querySelector: (
      selector: string,
    ) => (selector === FIELD ? field : selector === STARTED && state.started === true ? message : null),
  } as unknown as Element;
}

// fakeHost records what the lane does to the document, in order: a request,
// its abort, a cancelled frame. frame() runs the frames pending now, as one
// animation frame would; settle() swaps the panel and fires
// htmx:after:settle.
function fakeHost(first: Element | null) {
  let shown = first;
  let nextFrame = 1;
  const frames = new Map<number, () => void>();
  const settles = new Set<() => void>();
  const log: string[] = [];
  const host: ChatPanelHost = {
    cancelAnimationFrame(id) {
      if (frames.delete(id)) log.push("cancel frame");
    },
    onSettle(listener) {
      settles.add(listener);
      return () => {
        settles.delete(listener);
      };
    },
    panel: () => shown,
    request(url) {
      log.push("request " + url);
      return () => {
        log.push("abort " + url);
      };
    },
    requestAnimationFrame(callback) {
      const id = nextFrame++;
      frames.set(id, callback);
      return id;
    },
  };
  return {
    frame() {
      const due = [...frames.values()];
      frames.clear();
      due.forEach((fn) => fn());
    },
    frames: () => frames.size,
    host,
    log,
    settle(next: Element) {
      shown = next;
      [...settles].forEach((fn) => fn());
    },
    settles: () => settles.size,
  };
}

// readyAs logs each call as "ready <label> <field>" and answers from answers
// in turn, repeating the last.
function readyAs(log: string[], label: string, answers: boolean[]): (field: HTMLTextAreaElement) => boolean {
  let call = 0;
  return (field) => {
    log.push(`ready ${label} ${nameOf(field)}`);
    return answers[Math.min(call++, answers.length - 1)];
  };
}

// tick lets the Effect scheduler run what is queued on it.
async function tick(): Promise<void> {
  for (let i = 0; i < 5; i++) await vi.advanceTimersByTimeAsync(0);
}

const C2 = "/codex?surface=mail&chat=c2";
const C3 = "/codex?surface=mail&chat=c3";
const NEW = "/codex?surface=mail&chat=new";

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("chatHref", () => {
  const cases: { name: string; id: string; out: string }[] = [
    { name: "a chat", id: "c1", out: "/codex?surface=mail&chat=c1" },
    { name: "a new chat", id: "new", out: "/codex?surface=mail&chat=new" },
    { name: "an id that needs encoding", id: "a b&c", out: "/codex?surface=mail&chat=a+b%26c" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(chatHref(c.id)).toBe(c.out);
    });
  }
});

describe("mounted", () => {
  const cases: { fresh?: boolean; name: string; id: string; out: boolean; started?: boolean; thread: string }[] = [
    { name: "the chat the panel shows", id: "c1", out: true, thread: "c1" },
    { name: "the chat the panel shows, holding messages", id: "c1", out: true, started: true, thread: "c1" },
    {
      fresh: true,
      name: "the chat the panel shows, holding messages, fresh",
      id: "c1",
      out: true,
      started: true,
      thread: "c1",
    },
    { name: "another chat", id: "c2", out: false, thread: "c1" },
    { name: "a new chat on a new chat's panel", id: "new", out: true, thread: "" },
    { fresh: true, name: "a fresh new chat on a new chat's panel", id: "new", out: true, thread: "" },
    { name: "a new chat on a new chat's panel holding a message", id: "new", out: true, started: true, thread: "" },
    {
      fresh: true,
      name: "a fresh new chat on a new chat's panel holding a message",
      id: "new",
      out: false,
      started: true,
      thread: "",
    },
    { name: "a new chat on a chat's panel", id: "new", out: false, thread: "c1" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(mounted(panelOf("A", c.thread, { started: c.started }), c.id, c.fresh)).toBe(c.out);
    });
  }
});

describe("unsettled", () => {
  const cases: { added?: PanelState["added"]; name: string; out: boolean }[] = [
    { name: "a settled panel", out: false },
    { added: "panel", name: "a panel htmx has swapped in and not settled", out: true },
    { added: "field", name: "a composer htmx has swapped in and not settled", out: true },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(unsettled(panelOf("A", "c1", { added: c.added }))).toBe(c.out);
    });
  }
});

describe("createChatPanel", () => {
  it("keeps the chat the panel holds and reads its composer without a request", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [true]));
    await tick();
    expect(f.log).toEqual(["ready c1 A field"]);
    expect(f.settles()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  for (const added of ["panel", "field"] as const) {
    it(`keeps the chat the panel holds and, while its ${added} is unsettled, waits for a settle and one frame`, async () => {
      const state: PanelState = { added };
      const panel = panelOf("A", "c1", state);
      const f = fakeHost(panel);
      const lane = createChatPanel(runtime, f.host);
      lane.open("c1", readyAs(f.log, "c1", [true]));
      await tick();
      expect(f.log).toEqual([]);
      expect(f.settles()).toBe(1);
      expect(f.frames()).toBe(0);
      f.settle(panel);
      await tick();
      expect(f.settles()).toBe(0);
      expect(f.frames()).toBe(1);
      expect(f.log).toEqual([]);
      state.added = undefined;
      f.frame();
      await tick();
      expect(f.log).toEqual(["ready c1 A field"]);
      expect(lane.busy()).toBe(false);
    });
  }

  it("waits for another settle when the panel is still unsettled a frame after one", async () => {
    const state: PanelState = { added: "panel" };
    const panel = panelOf("A", "c1", state);
    const f = fakeHost(panel);
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [true]));
    await tick();
    f.settle(panel);
    await tick();
    f.frame();
    await tick();
    expect(f.log).toEqual([]);
    expect(f.settles()).toBe(1);
    f.settle(panel);
    await tick();
    state.added = undefined;
    f.frame();
    await tick();
    expect(f.log).toEqual(["ready c1 A field"]);
    expect(lane.busy()).toBe(false);
  });

  it("keeps a new chat's panel for a new chat", async () => {
    const f = fakeHost(panelOf("A", ""));
    const lane = createChatPanel(runtime, f.host);
    lane.open("new", readyAs(f.log, "new", [true]));
    await tick();
    expect(f.log).toEqual(["ready new A field"]);
  });

  it("keeps a new chat's panel whose first message is under way for a reopen of the new chat", async () => {
    const f = fakeHost(panelOf("A", "", { started: true }));
    const lane = createChatPanel(runtime, f.host);
    lane.open("new", readyAs(f.log, "new", [true]));
    await tick();
    expect(f.log).toEqual(["ready new A field"]);
    expect(f.settles()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  it("fetches a fresh new chat over a new chat's panel whose first message is under way", async () => {
    const f = fakeHost(panelOf("A", "", { started: true }));
    const lane = createChatPanel(runtime, f.host);
    lane.open("new", readyAs(f.log, "new", [true]), { fresh: true });
    await tick();
    expect(f.log).toEqual(["request " + NEW]);
    f.settle(panelOf("B", ""));
    await tick();
    f.frame();
    await tick();
    expect(f.log).toEqual(["request " + NEW, "ready new B field"]);
    expect(lane.busy()).toBe(false);
  });

  it("fetches another chat, then waits for its panel to settle and one frame", async () => {
    const first = panelOf("A", "c1");
    const f = fakeHost(first);
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    expect(f.log).toEqual(["request " + C2]);
    expect(f.settles()).toBe(1);
    f.settle(first);
    await tick();
    expect(f.settles()).toBe(1);
    expect(f.frames()).toBe(0);
    f.settle(panelOf("B", "c2"));
    await tick();
    expect(f.settles()).toBe(0);
    expect(f.frames()).toBe(1);
    expect(f.log).toEqual(["request " + C2]);
    f.frame();
    await tick();
    expect(f.log).toEqual(["request " + C2, "ready c2 B field"]);
    expect(lane.busy()).toBe(false);
  });

  it("fetches another chat and, when a settle elsewhere ends the wait before its panel's own, waits for that", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    const state: PanelState = { added: "panel" };
    f.settle(panelOf("B", "c2", state));
    await tick();
    f.frame();
    await tick();
    expect(f.log).toEqual(["request " + C2]);
    expect(f.settles()).toBe(1);
    f.settle(f.host.panel()!);
    await tick();
    state.added = undefined;
    f.frame();
    await tick();
    expect(f.log).toEqual(["request " + C2, "ready c2 B field"]);
    expect(lane.busy()).toBe(false);
  });

  it("asks ready once a frame until it answers true", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [false, false, true]));
    await tick();
    expect(f.log).toHaveLength(1);
    f.frame();
    await tick();
    expect(f.log).toHaveLength(2);
    f.frame();
    await tick();
    expect(f.log).toHaveLength(3);
    expect(f.frames()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  it("a second open interrupts the first and the lane is the second's until it ends", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "first", [false]));
    await tick();
    lane.open("c1", readyAs(f.log, "second", [false]));
    await tick();
    expect(f.log).toEqual(["ready first A field", "cancel frame", "ready second A field"]);
    expect(lane.busy()).toBe(true);
    lane.close();
    await tick();
    expect(f.log).toEqual(["ready first A field", "cancel frame", "ready second A field", "cancel frame"]);
    expect(lane.busy()).toBe(false);
    f.frame();
    await tick();
    expect(f.log).toHaveLength(4);
  });

  it("a second open aborts the first one's request and fetches its own", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    lane.open("c3", readyAs(f.log, "c3", [true]));
    await tick();
    expect(f.log).toEqual(["request " + C2, "abort " + C2, "request " + C3]);
    expect(f.settles()).toBe(1);
    f.settle(panelOf("C", "c3"));
    await tick();
    f.frame();
    await tick();
    expect(f.log.at(-1)).toBe("ready c3 C field");
    expect(lane.busy()).toBe(false);
  });

  it("follow lets an open of the same chat under way go on", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    lane.follow("c2");
    await tick();
    expect(f.log).toEqual(["request " + C2]);
    expect(f.settles()).toBe(1);
    f.settle(panelOf("B", "c2"));
    await tick();
    f.frame();
    await tick();
    expect(f.log).toEqual(["request " + C2, "ready c2 B field"]);
    expect(lane.busy()).toBe(false);
  });

  it("follow to the chat the panel shows ends an open of another chat and aborts its request", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    lane.follow("c1");
    await tick();
    expect(f.log).toEqual(["request " + C2, "abort " + C2]);
    expect(f.settles()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  it("follow to the chat the panel shows aborts a request the deadline left to land", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    await vi.advanceTimersByTimeAsync(5000);
    await tick();
    expect(lane.busy()).toBe(false);
    lane.follow("c1");
    expect(f.log).toEqual(["request " + C2, "abort " + C2]);
  });

  it("follow to another chat interrupts an open under way and fetches it", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    lane.follow("c3");
    await tick();
    expect(f.log).toEqual(["request " + C2, "abort " + C2, "request " + C3]);
    expect(f.settles()).toBe(1);
    f.settle(panelOf("C", "c3"));
    await tick();
    f.frame();
    await tick();
    expect(lane.busy()).toBe(false);
  });

  it("follow fetches a chat the panel does not show with nothing under way", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.follow("c2");
    await tick();
    expect(f.log).toEqual(["request " + C2]);
    expect(lane.busy()).toBe(true);
  });

  for (const started of [false, true]) {
    it(`follow to a new chat keeps a new chat's panel${started ? " whose first message is under way" : ""}`, async () => {
      const f = fakeHost(panelOf("A", "", { started }));
      const lane = createChatPanel(runtime, f.host);
      lane.follow("new");
      await tick();
      expect(f.log).toEqual([]);
      expect(lane.busy()).toBe(false);
    });
  }

  it("close aborts the request in flight and stops listening for its settle", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    lane.close();
    await tick();
    expect(f.log).toEqual(["request " + C2, "abort " + C2]);
    expect(f.settles()).toBe(0);
    expect(lane.busy()).toBe(false);
    f.settle(panelOf("B", "c2"));
    f.frame();
    await tick();
    expect(f.log).toHaveLength(2);
  });

  it("close cancels the frame the poll is waiting on", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [false]));
    await tick();
    lane.close();
    await tick();
    expect(f.log).toEqual(["ready c1 A field", "cancel frame"]);
    expect(f.frames()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  it("the deadline ends the poll after five seconds", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [false]));
    await tick();
    f.frame();
    await tick();
    await vi.advanceTimersByTimeAsync(5000);
    await tick();
    expect(f.log).toEqual(["ready c1 A field", "ready c1 A field", "cancel frame"]);
    expect(f.frames()).toBe(0);
    expect(lane.busy()).toBe(false);
  });

  it("the deadline leaves a slow request to land, and a later close still aborts it", async () => {
    const f = fakeHost(panelOf("A", "c1"));
    const lane = createChatPanel(runtime, f.host);
    lane.open("c2", readyAs(f.log, "c2", [true]));
    await tick();
    await vi.advanceTimersByTimeAsync(5000);
    await tick();
    expect(f.log).toEqual(["request " + C2]);
    expect(f.settles()).toBe(0);
    expect(lane.busy()).toBe(false);
    lane.close();
    expect(f.log).toEqual(["request " + C2, "abort " + C2]);
  });

  it("a page without the panel asks for nothing", async () => {
    const f = fakeHost(null);
    const lane = createChatPanel(runtime, f.host);
    lane.open("c1", readyAs(f.log, "c1", [true]));
    await tick();
    expect(f.log).toEqual([]);
    expect(lane.busy()).toBe(false);
  });
});
